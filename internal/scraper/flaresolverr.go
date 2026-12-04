package scraper

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
	"tubarr/internal/domain/consts"
	"tubarr/internal/domain/keys"
	"tubarr/internal/domain/logger"
	"tubarr/internal/models"
	"tubarr/internal/siterules"

	"github.com/TubarrApp/gocommon/abstractions"
	"github.com/TubarrApp/gocommon/sharedvalidation"
	"github.com/gocolly/colly"
)

const (
	// flareSolverrResponseHeadroom is how much longer than its solve time limit FlareSolverr is given to respond.
	flareSolverrResponseHeadroom = 30 * time.Second
	flareSolverrEndpointSuffix   = "/v1"
)

// flareSolverrSolution holds the cookies and user agent FlareSolverr's browser got past Cloudflare with.
type flareSolverrSolution struct {
	cookies   []*http.Cookie
	userAgent string
	headers   [][2]string // Request headers FlareSolverr's browser sends, in order (nil if they couldn't be copied).
	gen       int         // Higher for each solve, so stale solutions can be told apart.
	solvedAt  time.Time
}

// flareSolverrRequest is the body of a FlareSolverr API request.
type flareSolverrRequest struct {
	Cmd        string `json:"cmd"`
	URL        string `json:"url"`
	MaxTimeout int64  `json:"maxTimeout"`
}

// flareSolverrResponse is the relevant part of a FlareSolverr API response.
type flareSolverrResponse struct {
	Status   string `json:"status"`
	Message  string `json:"message"`
	Solution struct {
		URL       string `json:"url"` // Final page URL, after any redirects.
		Status    int    `json:"status"`
		UserAgent string `json:"userAgent"`
		Response  string `json:"response"`
		Cookies   []struct {
			Name     string  `json:"name"`
			Value    string  `json:"value"`
			Domain   string  `json:"domain"`
			Path     string  `json:"path"`
			Expires  float64 `json:"expires"`
			HTTPOnly bool    `json:"httpOnly"`
			Secure   bool    `json:"secure"`
		} `json:"cookies"`
	} `json:"solution"`
}

// ValidateFlareSolverrURL checks a FlareSolverr base URL is a usable http(s) URL.
func ValidateFlareSolverrURL(baseURL string) error {
	u, err := flareSolverrEndpoint(baseURL)
	logger.Pl.D(3, "FlareSolverr URL %q validated as %q", baseURL, u)
	return err
}

// flareSolverrEndpoint validates a FlareSolverr base URL and returns its API endpoint.
func flareSolverrEndpoint(baseURL string) (string, error) {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if !sharedvalidation.IsHTTPURL(baseURL) {
		return "", fmt.Errorf("invalid FlareSolverr URL %q (expected e.g. http://localhost:8191)", baseURL)
	}
	if !strings.HasSuffix(baseURL, flareSolverrEndpointSuffix) {
		baseURL += flareSolverrEndpointSuffix
	}
	return baseURL, nil
}

// solveFlareSolverr has FlareSolverr load pageURL, and returns the cookies and user agent its browser ended up with,
// plus the page's HTTP status.
//
// FlareSolverr may spend up to timeout solving the challenge and loading the page.
func solveFlareSolverr(ctx context.Context, baseURL, pageURL string, timeout time.Duration) (sol *flareSolverrSolution, status int, err error) {
	fsResp, err := flareSolverrGet(ctx, baseURL, pageURL, timeout)
	if err != nil {
		return nil, 0, err
	}
	if fsResp.Solution.UserAgent == "" {
		return nil, 0, fmt.Errorf("FlareSolverr returned no user agent for %q", pageURL)
	}

	// A cookie without a domain belongs to the host of the page that set it.
	var pageHost string
	if u, err := url.Parse(cmp.Or(fsResp.Solution.URL, pageURL)); err == nil {
		pageHost = u.Hostname()
	}

	sol = &flareSolverrSolution{userAgent: fsResp.Solution.UserAgent}
	for _, c := range fsResp.Solution.Cookies {
		//nolint:gosec // A cookie FlareSolverr's browser got, with the attributes it gave, for the cookie file.
		cookie := &http.Cookie{Name: c.Name, Value: c.Value, Domain: cmp.Or(c.Domain, pageHost), Path: c.Path, HttpOnly: c.HTTPOnly, Secure: c.Secure}
		if c.Expires > 0 {
			cookie.Expires = time.Unix(int64(c.Expires), 0)
		}
		sol.cookies = append(sol.cookies, cookie)
	}
	return sol, fsResp.Solution.Status, nil
}

// flareSolverrGet has FlareSolverr's browser load pageURL, taking up to timeout, and returns FlareSolverr's response.
func flareSolverrGet(ctx context.Context, baseURL, pageURL string, timeout time.Duration) (*flareSolverrResponse, error) {
	endpoint, err := flareSolverrEndpoint(baseURL)
	if err != nil {
		return nil, err
	}

	payload, err := json.Marshal(flareSolverrRequest{Cmd: "request.get", URL: pageURL, MaxTimeout: timeout.Milliseconds()})
	if err != nil {
		return nil, fmt.Errorf("failed to build FlareSolverr request: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, timeout+flareSolverrResponseHeadroom)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("failed to build FlareSolverr request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("flaresolverr request to %q failed: %w", endpoint, err)
	}
	if resp == nil {
		return nil, fmt.Errorf("flaresolverr response body nil from endpoint %q", endpoint)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			logger.Pl.W("Failed to close FlareSolverr response body: %v", err)
		}
	}()

	var fsResp flareSolverrResponse
	if err := json.NewDecoder(resp.Body).Decode(&fsResp); err != nil {
		return nil, fmt.Errorf("failed to decode FlareSolverr response (HTTP %d): %w", resp.StatusCode, err)
	}
	if fsResp.Status != "ok" {
		return nil, fmt.Errorf("FlareSolverr could not load %q: %s", pageURL, fsResp.Message)
	}
	return &fsResp, nil
}

// flareSolverrSolution returns the cached FlareSolverr solution for pageURL's hostname, solving through FlareSolverr
// if there is none, or it is no newer than generation staleGen (0 accepts any cached solution).
//
// Solves against the site's homepage, since Cloudflare's clearance covers the whole site, and FlareSolverr can time out
// on heavier pages (e.g. Rumble channel pages) that the solved cookies get past fine.
//
// A failure is logged once and remembered for the rest of the crawl session, so callers can fall back to normal requests
// without waiting on FlareSolverr again for every page.
func (cm *CookieManager) flareSolverrSolution(ctx context.Context, pageURL, channelName string, staleGen int) (*flareSolverrSolution, error) {
	u, err := url.Parse(pageURL)
	if err != nil {
		return nil, fmt.Errorf("invalid URL %q: %w", pageURL, err)
	}
	host := u.Hostname()
	homeURL := u.Scheme + "://" + u.Host + "/"

	cm.fsMu.Lock()
	defer cm.fsMu.Unlock()

	if sol, ok := cm.fsSolutions[host]; ok && sol.gen > staleGen {
		if staleGen > 0 {
			logger.Pl.Channel(channelName).I("Using the FlareSolverr solve from %s for %q (newer than the one that was blocked)", sol.solvedAt.Format(time.TimeOnly), host)
		}
		return sol, nil
	}
	if err, failed := cm.fsFailures[host]; failed {
		return nil, err
	}

	baseURL := abstractions.GetString(keys.FlareSolverrURL)
	if baseURL == "" {
		return nil, cm.flareSolverrFailed(host, channelName, http.StatusNotFound, errors.New("no FlareSolverr URL is set in settings"))
	}

	logger.Pl.Channel(channelName).I("Solving %q through FlareSolverr at %q...", homeURL, baseURL)
	timeout := consts.FlareSolverrDefaultTimeout
	if rules, ok := siterules.MatchAny(pageURL); ok && rules.FlareSolverrTimeout > 0 {
		timeout = rules.FlareSolverrTimeout
	}
	sol, statusCode, err := solveFlareSolverr(ctx, baseURL, homeURL, timeout)
	if err != nil {
		if ctx.Err() != nil {
			return nil, err // Canceled, not a FlareSolverr failure.
		}
		return nil, cm.flareSolverrFailed(host, channelName, statusCode, err)
	}
	if !cm.fsHeadersTried {
		cm.fsHeadersTried = true
		if cm.fsHeaders, err = flareSolverrBrowserHeaders(ctx, baseURL); err != nil {
			logger.Pl.Channel(channelName).W("Could not copy FlareSolverr's browser headers, so Tubarr will send its own Chrome headers: %v", err)
		} else {
			logger.Pl.Channel(channelName).D(2, "Copied %d request headers from FlareSolverr's browser", len(cm.fsHeaders))
		}
	}
	sol.headers = cm.fsHeaders

	cm.fsGen++
	sol.gen, sol.solvedAt = cm.fsGen, time.Now()
	cm.fsSolutions[host] = sol

	logger.Pl.Channel(channelName).S("FlareSolverr solved %q (%d cookies, user agent %q)", homeURL, len(sol.cookies), sol.userAgent)
	return sol, nil
}

// flareSolverrFailed logs and remembers a FlareSolverr failure for host for the rest of the crawl session.
//
// Must be called with cm.fsMu held.
func (cm *CookieManager) flareSolverrFailed(host, channelName string, statusCode int, err error) error {
	err = fmt.Errorf("FlareSolverr unavailable for %q (status %d): %w", host, statusCode, err)
	cm.fsFailures[host] = err
	logger.Pl.Channel(channelName).W("%v. Falling back to normal requests for %q for the rest of this crawl.", err, host)
	return err
}

// flareSolverrResolver returns a function that solves pageURL through FlareSolverr again (unless already solved since
// staleGen), and rewrites cu's cookie file with the new cookies on top of baseCookies.
//
// The solves are made under ctx, the context of the crawl or download job the cookies are for.
func (cm *CookieManager) flareSolverrResolver(ctx context.Context, cu *models.ChannelURL, pageURL string, baseCookies []*http.Cookie) func(staleGen int) (models.FlareSolverrSolve, error) {
	cookiePath := cu.Session.CookiePath
	return func(staleGen int) (models.FlareSolverrSolve, error) {
		sol, err := cm.flareSolverrSolution(ctx, pageURL, cu.ChannelName, staleGen)
		if err != nil {
			return models.FlareSolverrSolve{}, err
		}
		if err := saveCookiesToFile(mergeCookies(sol.cookies, baseCookies), cookiePath, cu.ChannelName); err != nil {
			return models.FlareSolverrSolve{}, fmt.Errorf("failed to save FlareSolverr cookies for %q: %w", pageURL, err)
		}
		return sol.ytDLPSolve(), nil
	}
}

// flareSolverrNewer returns a function that, if a solve newer than gen has been made for pageURL (e.g. by Tubarr's own
// requests), rewrites cu's cookie file with its cookies on top of baseCookies and returns it. It never contacts FlareSolverr.
func (cm *CookieManager) flareSolverrNewer(cu *models.ChannelURL, pageURL string, baseCookies []*http.Cookie) func(gen int) (models.FlareSolverrSolve, bool, error) {
	cookiePath := cu.Session.CookiePath
	return func(gen int) (models.FlareSolverrSolve, bool, error) {
		u, err := url.Parse(pageURL)
		if err != nil {
			return models.FlareSolverrSolve{}, false, fmt.Errorf("invalid URL %q: %w", pageURL, err)
		}
		cm.fsMu.Lock()
		sol, ok := cm.fsSolutions[u.Hostname()]
		cm.fsMu.Unlock()
		if !ok || sol.gen <= gen {
			return models.FlareSolverrSolve{}, false, nil
		}

		if err := saveCookiesToFile(mergeCookies(sol.cookies, baseCookies), cookiePath, cu.ChannelName); err != nil {
			return models.FlareSolverrSolve{}, false, fmt.Errorf("failed to save FlareSolverr cookies for %q: %w", pageURL, err)
		}
		cu.Log().I("Using the newer FlareSolverr solve from %s for %q", sol.solvedAt.Format(time.TimeOnly), u.Hostname())
		return sol.ytDLPSolve(), true, nil
	}
}

// ytDLPSolve returns the parts of the solution yt-dlp uses (its cookies go in the cookie file).
func (sol *flareSolverrSolution) ytDLPSolve() models.FlareSolverrSolve {
	return models.FlareSolverrSolve{UserAgent: sol.userAgent, Headers: sol.headers, Gen: sol.gen}
}

// isCloudflareChallenge reports whether a response is a Cloudflare challenge page.
func isCloudflareChallenge(status int, header http.Header, body []byte) bool {
	if strings.EqualFold(header.Get("Cf-Mitigated"), "challenge") {
		return true
	}
	if status != http.StatusForbidden && status != http.StatusServiceUnavailable {
		return false
	}
	return bytes.Contains(body, []byte("challenge-platform")) || bytes.Contains(body, []byte("Just a moment"))
}

// logCloudflareChallenge logs the details of a Cloudflare challenge response, to help diagnose why it was challenged.
func logCloudflareChallenge(urlStr, channelName string, r *colly.Response) {
	logger.Pl.Channel(channelName).I("Cloudflare challenge for %q: HTTP %d, cf-mitigated %q, cf-ray %q",
		urlStr, r.StatusCode, r.Headers.Get("Cf-Mitigated"), r.Headers.Get("Cf-Ray"))
}

// TestFlareSolverr solves a simple page through the FlareSolverr instance at baseURL, to check it works.
func TestFlareSolverr(ctx context.Context, baseURL string) (status int, userAgent string, cookies int, elapsed time.Duration, err error) {
	start := time.Now()
	sol, status, err := solveFlareSolverr(ctx, baseURL, "https://example.com", consts.FlareSolverrDefaultTimeout)
	if err != nil {
		return 0, "", 0, time.Since(start), err
	}
	return status, sol.userAgent, len(sol.cookies), time.Since(start), nil
}

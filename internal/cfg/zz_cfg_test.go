package cfg

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"tubarr/internal/app"
	"tubarr/internal/cmd"
	"tubarr/internal/contracts"
	"tubarr/internal/database"
	"tubarr/internal/domain/consts"
	"tubarr/internal/domain/keys"
	"tubarr/internal/domain/logger"
	"tubarr/internal/domain/paths"
	"tubarr/internal/models"
	"tubarr/internal/parsing"
	"tubarr/internal/repo"
	"tubarr/internal/siterules"

	"github.com/TubarrApp/gocommon/sharedconsts"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

// ******************************** Available *****************************************************************************************

func TestParsePicks(t *testing.T) {
	tests := []struct {
		input   string
		want    []int
		wantErr bool
	}{
		{input: "", want: nil},
		{input: "2", want: []int{2}},
		{input: "1,3,5-7", want: []int{1, 3, 5, 6, 7}},
		{input: "1, 3 4", want: []int{1, 3, 4}},
		{input: "3-4,4,1", want: []int{3, 4, 1}},
		{input: "ALL", want: []int{1, 2, 3, 4, 5, 6, 7, 8}},
		{input: "0", wantErr: true},
		{input: "9", wantErr: true},
		{input: "5-3", wantErr: true},
		{input: "2-9", wantErr: true},
		{input: "x", wantErr: true},
		{input: "1-", wantErr: true},
	}
	for _, tt := range tests {
		got, err := parsePicks(tt.input, 8)
		if (err != nil) != tt.wantErr {
			t.Errorf("parsePicks(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			continue
		}
		if !tt.wantErr && !slices.Equal(got, tt.want) {
			t.Errorf("parsePicks(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

// ******************************** Channel commands **********************************************************************************

// TestIgnoreCrawlByChannelID tests ignore-crawl finds a channel by its ID, as crawl does.
func TestIgnoreCrawlByChannelID(t *testing.T) {
	cs := newSettingsTestStore(t)
	store, err := repo.InitStores(cs.GetDB())
	if err != nil {
		t.Fatal(err)
	}
	c, err := addSettingsChannel(t, cs, "ignorebyid", nil, nil)
	if err != nil {
		t.Fatal(err)
	}

	// yt-dlp records that it ran and finds nothing.
	bin := t.TempDir()
	runs := filepath.Join(bin, "runs")
	script := "#!/bin/sh\necho run >> '" + runs + "'\necho '{\"entries\":[]}'\n"
	if err := os.WriteFile(filepath.Join(bin, sharedconsts.ProgramYTDLP), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	if err := runSettingsCmd(ignoreCrawl(t.Context(), cs, store), keys.ChannelID, fmt.Sprint(c.ID), nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(runs); err != nil {
		t.Errorf("ignore-crawl --%s=%d didn't crawl the channel: %v", keys.ChannelID, c.ID, err)
	}
}

// ******************************** Global settings ***********************************************************************************

// preRun runs the root command's pre-run with args over a new database's settings, returning them.
func preRun(t *testing.T, args ...string) (contracts.TubarrSettingsStore, error) {
	t.Helper()
	logger.Pl.Console = io.Discard
	paths.HomeTubarrDir = t.TempDir()
	paths.DBFilePath = filepath.Join(paths.HomeTubarrDir, "tubarr.db")
	db, err := database.InitDB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	store, err := repo.InitStores(db)
	if err != nil {
		t.Fatal(err)
	}

	// The flags, given to viper as Execute binds them.
	c := &cobra.Command{Use: "tubarr"}
	cmd.InitProgramFlags(c)
	if err := c.ParseFlags(args); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{keys.ScrapeConfigFile, keys.FlareSolverrURL} {
		viper.Set(k, c.Flags().Lookup(k).Value.String())
	}
	for _, k := range []string{keys.VideoCompressionThresholds, keys.AudioCompressionThresholds} {
		lines, err := c.Flags().GetStringArray(k)
		if err != nil {
			t.Fatal(err)
		}
		viper.Set(k, lines)
	}
	settingsStore = store.TubarrSettingsStore()
	t.Cleanup(func() {
		settingsStore = nil
		viper.Set(keys.ScrapeConfigFile, nil)
		viper.Set(keys.FlareSolverrURL, nil)
		viper.Set(keys.VideoCompressionThresholds, nil)
		viper.Set(keys.AudioCompressionThresholds, nil)
		siterules.Reset()
	})
	return settingsStore, rootCmd.PersistentPreRunE(c, nil)
}

// TestGlobalFlagsAreForTheRun tests the scrape rules file and FlareSolverr URL flags apply to their run, leaving the
// saved settings the Settings page uses alone.
func TestGlobalFlagsAreForTheRun(t *testing.T) {
	const fsURL = "http://127.0.0.1:8191"
	rules := filepath.Join(t.TempDir(), "rules.yaml")
	tss, err := preRun(t, "--"+keys.FlareSolverrURL+"="+fsURL, "--"+keys.ScrapeConfigFile+"="+rules)
	if err != nil {
		t.Fatal(err)
	}
	if got := viper.GetString(keys.FlareSolverrURL); got != fsURL {
		t.Errorf("FlareSolverr URL for the run = %q, want the flag's %q", got, fsURL)
	}
	for _, k := range []string{keys.FlareSolverrURL, keys.ScrapeConfigFile} {
		if val, found, err := tss.GetSetting(k); err != nil || found {
			t.Errorf("--%s saved as %q (%v), want it left unsaved", k, val, err)
		}
	}
}

// TestBrokenScrapeRulesFileKeepsCommandsRunning tests a scrape rules file that can't be read leaves commands running on
// the built-in rules, rather than failing every command.
func TestBrokenScrapeRulesFileKeepsCommandsRunning(t *testing.T) {
	rules := filepath.Join(t.TempDir(), "rules.yaml")
	if err := os.WriteFile(rules, []byte("sites: [unclosed\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := preRun(t, "--"+keys.ScrapeConfigFile+"="+rules); err != nil {
		t.Errorf("pre-run = %v, want commands to run on the built-in rules", err)
	}
	if _, ok := siterules.MatchAny("https://rumble.com/c/cats"); !ok {
		t.Error("built-in scrape rules not registered")
	}
}

// TestCompressionThresholdsFromSettings tests saved compression thresholds are used unless a flag sets them for the run,
// and a flag's are checked.
func TestCompressionThresholdsFromSettings(t *testing.T) {
	// A flag's crossed thresholds are refused.
	if _, err := preRun(t, "--"+keys.VideoCompressionThresholds+"=h264:hc<7M,lc>3M"); err == nil {
		t.Error("crossed thresholds from a flag were accepted")
	}

	// Saved thresholds are loaded for the next run.
	tss, err := preRun(t)
	if err != nil {
		t.Fatal(err)
	}
	if err := tss.SetSetting(keys.VideoCompressionThresholds, "h264:lc>7M\nav1:hc<2M"); err != nil {
		t.Fatal(err)
	}
	c := &cobra.Command{Use: "tubarr"}
	cmd.InitProgramFlags(c)
	if err := c.ParseFlags(nil); err != nil {
		t.Fatal(err)
	}
	if err := rootCmd.PersistentPreRunE(c, nil); err != nil {
		t.Fatal(err)
	}
	if got := viper.GetStringSlice(keys.VideoCompressionThresholds); !slices.Equal(got, []string{"h264:lc>7M", "av1:hc<2M"}) {
		t.Errorf("saved thresholds loaded as %q", got)
	}

	// A flag's replace them for its run.
	c = &cobra.Command{Use: "tubarr"}
	cmd.InitProgramFlags(c)
	if err := c.ParseFlags([]string{"--" + keys.VideoCompressionThresholds + "=hevc:lc>5M"}); err != nil {
		t.Fatal(err)
	}
	viper.Set(keys.VideoCompressionThresholds, []string{"hevc:lc>5M"})
	if err := rootCmd.PersistentPreRunE(c, nil); err != nil {
		t.Fatal(err)
	}
	if got := viper.GetStringSlice(keys.VideoCompressionThresholds); !slices.Equal(got, []string{"hevc:lc>5M"}) {
		t.Errorf("thresholds with a flag set = %q, want the flag's", got)
	}
}

// ******************************** Profiles ******************************************************************************************

// addCLIProfile adds a profile with the given settings.
func addCLIProfile(t *testing.T, cs *repo.ChannelStore, name string, s *models.Settings, m *models.MetarrArgs) *models.Profile {
	t.Helper()
	p := &models.Profile{Name: name, ProfileSettings: s, ProfileMetarrArgs: m}
	if err := cs.AddProfile(p); err != nil {
		t.Fatal(err)
	}
	return p
}

// TestUpdateChannelSavesOwnSettings tests that update-channel saves the channel's own settings, not its profile's.
func TestUpdateChannelSavesOwnSettings(t *testing.T) {
	cs := newSettingsTestStore(t)
	if _, err := addSettingsChannel(t, cs, "chan", nil, nil); err != nil {
		t.Fatal(err)
	}
	p := addCLIProfile(t, cs, "music", &models.Settings{Retries: 5}, &models.MetarrArgs{OutputExt: "mp4"})
	if err := cs.SetChannelProfile(consts.QChanName, "chan", p.ID); err != nil {
		t.Fatal(err)
	}

	if err := runSettingsCmd(updateChannelSettingsCmd(cs), keys.ChannelName, "chan", []settingsKey{{key: keys.CrawlFreq, val: 45}}); err != nil {
		t.Fatal(err)
	}
	c := savedSettingsChannel(t, cs, "chan")
	if s, m := c.ChanSettings, c.ChanMetarrArgs; s.CrawlFreq != 45 || s.Retries != 0 || m.OutputExt != "" {
		t.Errorf("saved channel: crawl frequency %d, retries %d, output extension %q; want 45 and none of its profile's", s.CrawlFreq, s.Retries, m.OutputExt)
	}
}

// TestAddChannelWithProfiles tests that a channel config file chooses the channel's and its URL's profiles by name.
func TestAddChannelWithProfiles(t *testing.T) {
	cs := newSettingsTestStore(t)
	music := addCLIProfile(t, cs, "music", nil, nil)
	podcasts := addCLIProfile(t, cs, "podcasts", nil, nil)

	const url = "https://example.com/@chan"
	cfg := map[string]any{
		keys.ChannelName: "chan",
		keys.ChannelURLs: []string{url},
		keys.VideoDir:    t.TempDir(),
		keys.Profile:     "music",
		"url-settings":   map[string]any{url: map[string]any{keys.Profile: "podcasts"}},
	}
	input, err := parsing.LoadChannelInputFile(writeSettingsConfig(t, cfg))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.AddChannelFromInput(cs, input); err != nil {
		t.Fatal(err)
	}
	c := savedSettingsChannel(t, cs, "chan")
	if c.ProfileID != music.ID || c.URLModels[0].ProfileID != podcasts.ID {
		t.Errorf("channel profile %d and URL profile %d, want %d and %d", c.ProfileID, c.URLModels[0].ProfileID, music.ID, podcasts.ID)
	}

	if _, err := addSettingsChannel(t, cs, "unknown", []settingsKey{{key: keys.Profile, val: "missing"}}, nil); err == nil {
		t.Error("added a channel with a profile that doesn't exist")
	}
}

// TestUpdateChannelProfileWithVideoDir tests that update-channel can switch to a profile with a video directory while
// clearing the channel's own, and back again, but leaves the channel with one.
func TestUpdateChannelProfileWithVideoDir(t *testing.T) {
	cs := newSettingsTestStore(t)
	if _, err := addSettingsChannel(t, cs, "chan", nil, nil); err != nil {
		t.Fatal(err)
	}
	p := addCLIProfile(t, cs, "with folder", &models.Settings{VideoDir: t.TempDir()}, nil)
	update := func(in ...settingsKey) error {
		return runSettingsCmd(updateChannelSettingsCmd(cs), keys.ChannelName, "chan", in)
	}

	if err := update(settingsKey{key: keys.Profile, val: "with folder"}, settingsKey{key: keys.VideoDir, val: ""}); err != nil {
		t.Fatalf("switching to the profile's video directory: %v", err)
	}
	if c := savedSettingsChannel(t, cs, "chan"); c.ProfileID != p.ID || c.ChanSettings.VideoDir != "" {
		t.Fatalf("channel profile %d, video directory %q; want %d and none of its own", c.ProfileID, c.ChanSettings.VideoDir, p.ID)
	}

	if err := update(settingsKey{key: keys.Profile, val: ""}); err == nil {
		t.Error("removed the profile of a channel relying on it for a video directory")
	}
	dir := t.TempDir()
	if err := update(settingsKey{key: keys.Profile, val: ""}, settingsKey{key: keys.VideoDir, val: dir}); err != nil {
		t.Fatalf("switching back to its own video directory: %v", err)
	}
	if c := savedSettingsChannel(t, cs, "chan"); c.ProfileID != 0 || c.ChanSettings.VideoDir != dir {
		t.Errorf("channel profile %d, video directory %q; want none and %q", c.ProfileID, c.ChanSettings.VideoDir, dir)
	}
}

// TestUpdateURLSettingsProfile tests that update-url-settings sets a URL's profile, and clearing all its settings
// clears it.
func TestUpdateURLSettingsProfile(t *testing.T) {
	cs := newSettingsTestStore(t)
	if _, err := addSettingsChannel(t, cs, "chan", nil, nil); err != nil {
		t.Fatal(err)
	}
	p := addCLIProfile(t, cs, "podcasts", nil, nil)

	if err := runSettingsCmd(updateChannelURLSettingsCmd(cs), keys.ChannelName, "chan", []settingsKey{{key: keys.Profile, val: "podcasts"}}); err != nil {
		t.Fatal(err)
	}
	if got := savedSettingsChannel(t, cs, "chan").URLModels[0].ProfileID; got != p.ID {
		t.Errorf("URL profile %d, want %d", got, p.ID)
	}
	if err := runSettingsCmd(updateChannelURLSettingsCmd(cs), keys.ChannelName, "chan", []settingsKey{{key: keys.ClearAllSettings, val: true}}); err != nil {
		t.Fatal(err)
	}
	if got := savedSettingsChannel(t, cs, "chan").URLModels[0].ProfileID; got != 0 {
		t.Errorf("after clearing all settings, URL profile %d, want none", got)
	}
}

// TestProfileCommands tests renaming a profile, and that profiles can't be paused or replace inherited lists.
func TestProfileCommands(t *testing.T) {
	cs := newSettingsTestStore(t)
	addCLIProfile(t, cs, "music", nil, nil)

	if err := runSettingsCmd(addProfileCmd(cs), keys.ProfileName, "paused", []settingsKey{{key: keys.Pause, val: true}}); err == nil {
		t.Error("added a paused profile")
	}
	for _, name := range replaceInheritedFlags {
		if err := runSettingsCmd(editProfileCmd(cs), keys.ProfileName, "music", []settingsKey{{key: name, val: true}}); err == nil {
			t.Errorf("--%s accepted for a profile", name)
		}
	}
	if err := runSettingsCmd(editProfileCmd(cs), keys.ProfileName, "music", []settingsKey{{key: keys.ChangeNameTo, val: "songs"}}); err != nil {
		t.Fatal(err)
	}
	if _, found, err := cs.GetProfile(consts.QProfileName, "songs"); !found || err != nil {
		t.Errorf("after renaming, GetProfile(songs) = found %t, %v", found, err)
	}
	if err := runSettingsCmd(deleteProfileCmd(cs), keys.ProfileName, "songs", nil); err != nil {
		t.Errorf("deleting the profile: %v", err)
	}
}

// ******************************** Settings input ************************************************************************************

// settingsKey is one channel setting, as a config file key or update flag.
type settingsKey struct {
	key    string
	field  string // The Settings or MetarrArgs field it sets.
	metarr bool   // A MetarrArgs field (in a URL's 'metarr' config section).
	val    any    // A string, int, float64, bool or []string.
	empty  any    // The value clearing it.
}

// settingsPath applies settings one way, returning the channel's or URL's settings as saved.
//
// base is applied when the channel is added, for the paths changing an existing channel.
type settingsPath struct {
	name  string
	apply func(t *testing.T, cs *repo.ChannelStore, name string, base, in []settingsKey) (*models.Settings, *models.MetarrArgs, error)
}

// settingsPaths are the ways a channel's, URL's or profile's settings are read from config files and flags.
var settingsPaths = []settingsPath{
	{"add", func(t *testing.T, cs *repo.ChannelStore, name string, _, in []settingsKey) (*models.Settings, *models.MetarrArgs, error) {
		c, err := addSettingsChannel(t, cs, name, in, nil)
		if err != nil {
			return nil, nil, err
		}
		return c.ChanSettings, c.ChanMetarrArgs, nil
	}},
	{"add url-settings", func(t *testing.T, cs *repo.ChannelStore, name string, _, in []settingsKey) (*models.Settings, *models.MetarrArgs, error) {
		c, err := addSettingsChannel(t, cs, name, nil, in)
		if err != nil {
			return nil, nil, err
		}
		return urlSettings(c)
	}},
	{"reload", func(t *testing.T, cs *repo.ChannelStore, name string, base, in []settingsKey) (*models.Settings, *models.MetarrArgs, error) {
		c, err := addSettingsChannel(t, cs, name, base, nil)
		if err != nil {
			t.Fatal(err)
		}
		c.ChannelConfigFile = writeSettingsConfig(t, settingsMap(in))
		if err := cs.UpdateChannelFromConfig(c); err != nil {
			return nil, nil, err
		}
		c = savedSettingsChannel(t, cs, name)
		return c.ChanSettings, c.ChanMetarrArgs, nil
	}},
	{"update-channel", func(t *testing.T, cs *repo.ChannelStore, name string, base, in []settingsKey) (*models.Settings, *models.MetarrArgs, error) {
		if _, err := addSettingsChannel(t, cs, name, base, nil); err != nil {
			t.Fatal(err)
		}
		if err := runSettingsCmd(updateChannelSettingsCmd(cs), keys.ChannelName, name, in); err != nil {
			return nil, nil, err
		}
		c := savedSettingsChannel(t, cs, name)
		return c.ChanSettings, c.ChanMetarrArgs, nil
	}},
	{"update-url-settings", func(t *testing.T, cs *repo.ChannelStore, name string, base, in []settingsKey) (*models.Settings, *models.MetarrArgs, error) {
		if _, err := addSettingsChannel(t, cs, name, nil, base); err != nil {
			t.Fatal(err)
		}
		if err := runSettingsCmd(updateChannelURLSettingsCmd(cs), keys.ChannelName, name, in); err != nil {
			return nil, nil, err
		}
		return urlSettings(savedSettingsChannel(t, cs, name))
	}},
	{"profile add", func(t *testing.T, cs *repo.ChannelStore, name string, _, in []settingsKey) (*models.Settings, *models.MetarrArgs, error) {
		if err := runSettingsCmd(addProfileCmd(cs), keys.ProfileName, name, withoutChannelOnly(in)); err != nil {
			return nil, nil, err
		}
		return savedProfile(t, cs, name)
	}},
	{"profile edit", func(t *testing.T, cs *repo.ChannelStore, name string, base, in []settingsKey) (*models.Settings, *models.MetarrArgs, error) {
		if err := runSettingsCmd(addProfileCmd(cs), keys.ProfileName, name, withoutChannelOnly(base)); err != nil {
			t.Fatal(err)
		}
		if err := runSettingsCmd(editProfileCmd(cs), keys.ProfileName, name, withoutChannelOnly(in)); err != nil {
			return nil, nil, err
		}
		return savedProfile(t, cs, name)
	}},
}

// TestSettingsInputPaths tests that every way of reading settings gives the same settings for the same input.
func TestSettingsInputPaths(t *testing.T) {
	in, wantS, wantM := settingsFixture(t)

	// The fields a path can't set, with the value it leaves. Profiles don't pause or replace inherited lists.
	profileUnset := map[string]string{
		"Paused":                                     "false",
		"FiltersReplaceInherited":                    "false",
		"MoveOpsReplaceInherited":                    "false",
		"Metarr.MetaOpsReplaceInherited":             "false",
		"Metarr.FilteredMetaOpsReplaceInherited":     "false",
		"Metarr.FilenameOpsReplaceInherited":         "false",
		"Metarr.FilteredFilenameOpsReplaceInherited": "false",
	}
	known := map[string]map[string]string{
		"profile add":  profileUnset,
		"profile edit": profileUnset,
	}

	for _, p := range settingsPaths {
		t.Run(p.name, func(t *testing.T) {
			s, m, err := p.apply(t, newSettingsTestStore(t), "chan", nil, in)
			if err != nil {
				t.Fatal(err)
			}
			got := fieldDiffs("", s, wantS)
			maps.Copy(got, fieldDiffs("Metarr.", m, wantM))
			if !maps.Equal(got, known[p.name]) {
				t.Errorf("fields differing from the expected settings:\n got %v\nwant %v", got, known[p.name])
			}
		})
	}
}

// TestSettingsInputEmptyValues tests what giving each setting its empty value does, on a channel with every setting set.
func TestSettingsInputEmptyValues(t *testing.T) {
	full, wantS, wantM := settingsFixture(t)

	// The settings a path doesn't clear, and what it does instead. A channel needs a video directory, and VAAPI (set on
	// every channel and URL here) needs a GPU node.
	channel := map[string]string{
		keys.VideoDir: "error",
	}
	updated := maps.Clone(channel)
	updated[keys.TranscodeGPUNode] = "error"
	known := map[string]map[string]string{
		"add":                 channel,
		"reload":              updated,
		"update-channel":      updated,
		"update-url-settings": {keys.TranscodeGPUNode: "error"},
		"profile edit":        {keys.TranscodeGPUNode: "error"},
	}

	for _, p := range settingsPaths {
		t.Run(p.name, func(t *testing.T) {
			cs := newSettingsTestStore(t)
			got := map[string]string{}
			for i, k := range full {
				k.val = k.empty
				s, m, err := p.apply(t, cs, fmt.Sprintf("c%d", i), full, []settingsKey{k})
				if err != nil {
					t.Logf("%s: %v", k.key, err)
					got[k.key] = "error"
					continue
				}
				gotField := reflect.ValueOf(s).Elem().FieldByName(k.field)
				fullField := reflect.ValueOf(wantS).Elem().FieldByName(k.field)
				if k.metarr {
					gotField = reflect.ValueOf(m).Elem().FieldByName(k.field)
					fullField = reflect.ValueOf(wantM).Elem().FieldByName(k.field)
				}
				switch {
				case isCleared(gotField):
				case sameValue(gotField, fullField):
					got[k.key] = "kept"
				case gotField.Kind() == reflect.String && gotField.String() == s.VideoDir:
					got[k.key] = "set to the video directory"
				default:
					got[k.key] = "set to " + showValue(gotField)
				}
			}
			if !maps.Equal(got, known[p.name]) {
				t.Errorf("settings not cleared:\n got %v\nwant %v", got, known[p.name])
			}
		})
	}
}

// TestCrawlNNegativeIsAll tests that a negative crawl-n in a config file is saved as checking every video, on a channel
// and on a URL.
func TestCrawlNNegativeIsAll(t *testing.T) {
	cs := newSettingsTestStore(t)
	in := []settingsKey{{key: keys.CrawlN, field: "CrawlN", val: -5}}
	c, err := addSettingsChannel(t, cs, "negative", in, in)
	if err != nil {
		t.Fatal(err)
	}
	if c.ChanSettings.CrawlN != models.CrawlNAll {
		t.Errorf("channel %s = %d, want %d", keys.CrawlN, c.ChanSettings.CrawlN, models.CrawlNAll)
	}
	s, _, err := urlSettings(c)
	if err != nil {
		t.Fatal(err)
	}
	if s.CrawlN != models.CrawlNAll {
		t.Errorf("URL %s = %d, want %d", keys.CrawlN, s.CrawlN, models.CrawlNAll)
	}
}

// TestClearSettingNamesEveryFlag tests that --clear-setting accepts every URL settings flag, with or without "--".
func TestClearSettingNamesEveryFlag(t *testing.T) {
	c := &cobra.Command{}
	var f models.ChannelFlagValues
	setChannelSettingsFlags(c, &f)
	cmd.SetFileDirFlags(c, nil, &f.JSONDir, &f.VideoDir)
	c.Flags().VisitAll(func(fl *pflag.Flag) {
		for _, name := range []string{fl.Name, "--" + fl.Name} {
			if err := clearURLSettings(&models.Settings{}, &models.MetarrArgs{}, []string{name}); err != nil {
				t.Error(err)
			}
		}
	})
	if err := clearURLSettings(&models.Settings{}, &models.MetarrArgs{}, []string{keys.ChannelName}); err == nil {
		t.Errorf("--%s accepted %q, which isn't a setting", keys.ClearSetting, keys.ChannelName)
	}
}

// TestClearSettingClearsEachURLSetting tests that --clear-setting clears each setting of a URL with every setting set.
func TestClearSettingClearsEachURLSetting(t *testing.T) {
	full, _, _ := settingsFixture(t)
	cs := newSettingsTestStore(t)
	for i, k := range full {
		name := fmt.Sprintf("c%d", i)
		if _, err := addSettingsChannel(t, cs, name, nil, full); err != nil {
			t.Fatal(err)
		}
		err := runSettingsCmd(updateChannelURLSettingsCmd(cs), keys.ChannelName, name, []settingsKey{{key: keys.ClearSetting, val: k.key}})
		if k.key == keys.TranscodeGPUNode { // The URL's GPU still needs a node.
			if err == nil {
				t.Errorf("%s: cleared, leaving a GPU without the node it needs", k.key)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", k.key, err)
			continue
		}
		s, m, err := urlSettings(savedSettingsChannel(t, cs, name))
		if err != nil {
			t.Fatal(err)
		}
		field := reflect.ValueOf(s).Elem().FieldByName(k.field)
		if k.metarr {
			field = reflect.ValueOf(m).Elem().FieldByName(k.field)
		}
		if !field.IsZero() {
			t.Errorf("%s: not cleared, got %s", k.key, showValue(field))
		}
	}
}

// TestURLSettingsSaveAsLoad tests that URL settings a channel can't load are refused when saved.
func TestURLSettingsSaveAsLoad(t *testing.T) {
	cs := newSettingsTestStore(t)
	_, err := addSettingsChannel(t, cs, "chan", nil, []settingsKey{{key: keys.MOutputExt, metarr: true, val: "xyz"}})
	if err != nil {
		return
	}
	if c := savedSettingsChannel(t, cs, "chan"); c.LoadErr != nil {
		t.Errorf("saved URL settings the channel can't load: %v", c.LoadErr)
	}
}

// settingsFixture returns every channel setting with a valid value, and the settings they should give.
func settingsFixture(t *testing.T) ([]settingsKey, *models.Settings, *models.MetarrArgs) {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Skip("uses VAAPI, which is Linux only")
	}
	dir := t.TempDir()
	mkdir := func(name string) string {
		p := filepath.Join(dir, name)
		if err := os.Mkdir(p, 0o750); err != nil {
			t.Fatal(err)
		}
		return p
	}
	mkfile := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	videoDir, jsonDir, moveDir, outDir := mkdir("videos"), mkdir("json"), mkdir("moved"), mkdir("out")
	var (
		filters             = []string{"title:contains:cat:must"}
		moveOps             = []string{"title:contains:cat||" + moveDir}
		filenameOps         = []string{"prefix:[CAT] "}
		filteredFilenameOps = []string{"title:contains:cat||prefix:[CAT] "}
		metaOps             = []string{"title:set:Cats"}
		filteredMetaOps     = []string{"title:contains:cat||title:set:Cats"}
	)
	filterFile := mkfile("filters.txt", filters[0]+"\n")
	moveFile := mkfile("moves.txt", moveOps[0]+"\n")
	filenameOpsFile := mkfile("filename-ops.txt", filenameOps[0]+"\n")
	filteredFilenameOpsFile := mkfile("filtered-filename-ops.txt", filteredFilenameOps[0]+"\n")
	metaOpsFile := mkfile("meta-ops.txt", metaOps[0]+"\n")
	filteredMetaOpsFile := mkfile("filtered-meta-ops.txt", filteredMetaOps[0]+"\n")
	gpuNode := mkfile("renderD128", "")

	in := []settingsKey{
		{keys.DownloadConcurrency, "DownloadConcurrency", false, 3, 0},
		{keys.CookiesFromBrowser, "CookiesFromBrowser", false, "firefox", ""},
		{keys.CrawlFreq, "CrawlFreq", false, 45, 0},
		{keys.CrawlN, "CrawlN", false, 25, 0},
		{keys.ExternalDownloader, "ExternalDownloader", false, "aria2c", ""},
		{keys.ExternalDownloaderArgs, "ExternalDownloaderArgs", false, "-x 4", ""},
		{keys.MaxFilesize, "MaxFilesize", false, "100MB", ""},
		{keys.MaxResolution, "MaxResolution", false, "1080p", ""},
		{keys.DLRetries, "Retries", false, 2, 0},
		{keys.UseGlobalCookies, "UseGlobalCookies", false, true, false},
		{keys.YtdlpOutputExt, "YtdlpOutputExt", false, "MKV", ""},
		{keys.YTDLPPreferredVideoCodecs, "YTDLPPreferredVideoCodecs", false, []string{"AV1"}, []string{}},
		{keys.YTDLPPreferredAudioCodecs, "YTDLPPreferredAudioCodecs", false, []string{"Opus"}, []string{}},
		{keys.ExtraYTDLPVideoArgs, "ExtraYTDLPVideoArgs", false, "--no-part", ""},
		{keys.ExtraYTDLPMetaArgs, "ExtraYTDLPMetaArgs", false, "--no-cache-dir", ""},
		{keys.ExtraYTDLPCrawlArgs, "ExtraYTDLPCrawlArgs", false, "--lazy-playlist", ""},
		{keys.FilterOpsInput, "Filters", false, filters, []string{}},
		{keys.FilterOpsFile, "FilterFile", false, filterFile, ""},
		{keys.MoveOps, "MetaFilterMoveOps", false, moveOps, []string{}},
		{keys.MoveOpsFile, "MetaFilterMoveOpFile", false, moveFile, ""},
		{keys.FilterOpsReplaceInherited, "FiltersReplaceInherited", false, true, false},
		{keys.MoveOpsReplaceInherited, "MoveOpsReplaceInherited", false, true, false},
		{keys.FromDate, "FromDate", false, "2024-01-02", ""},
		{keys.ToDate, "ToDate", false, "2025-02-03", ""},
		{keys.JSONDir, "JSONDir", false, jsonDir, ""},
		{keys.VideoDir, "VideoDir", false, videoDir, ""},
		{keys.Pause, "Paused", false, true, false},
		{keys.AutoDownload, "AutoDownload", false, true, false},

		{keys.MOutputExt, "OutputExt", true, "MKV", ""},
		{keys.MFilenameOps, "FilenameOps", true, filenameOps, []string{}},
		{keys.MFilenameOpsFile, "FilenameOpsFile", true, filenameOpsFile, ""},
		{keys.MFilteredFilenameOps, "FilteredFilenameOps", true, filteredFilenameOps, []string{}},
		{keys.MFilteredFilenameOpsFile, "FilteredFilenameOpsFile", true, filteredFilenameOpsFile, ""},
		{keys.MMetaOps, "MetaOps", true, metaOps, []string{}},
		{keys.MMetaOpsFile, "MetaOpsFile", true, metaOpsFile, ""},
		{keys.MFilteredMetaOps, "FilteredMetaOps", true, filteredMetaOps, []string{}},
		{keys.MFilteredMetaOpsFile, "FilteredMetaOpsFile", true, filteredMetaOpsFile, ""},
		{keys.MMetaOpsReplaceInherited, "MetaOpsReplaceInherited", true, true, false},
		{keys.MFilteredMetaOpsReplaceInherited, "FilteredMetaOpsReplaceInherited", true, true, false},
		{keys.MFilenameOpsReplaceInherited, "FilenameOpsReplaceInherited", true, true, false},
		{keys.MFilteredFilenameOpsReplaceInherited, "FilteredFilenameOpsReplaceInherited", true, true, false},
		{keys.MRenameStyle, "RenameStyle", true, "spaces", ""},
		{keys.MExtraFFmpegArgs, "ExtraFFmpegArgs", true, "-map 0", ""},
		{keys.MOutputDir, "OutputDir", true, outDir, ""},
		{keys.MMetaPurge, "MetaPurge", true, "JSON", ""},
		{keys.MWriteNFO, "WriteNFO", true, true, false},
		{keys.MConcurrency, "MetarrConcurrency", true, 2, 0},
		{keys.MMaxCPU, "MaxCPU", true, 50.0, 0.0},
		{keys.MMinFreeMem, "MinFreeMem", true, "2G", ""},
		{keys.TranscodeGPU, "TranscodeGPU", true, "VAAPI", ""},
		{keys.TranscodeGPUNode, "TranscodeGPUNode", true, gpuNode, ""},
		{keys.TranscodeCodec, "TranscodeVideoCodecs", true, []string{"h264"}, []string{}},
		{keys.TranscodeAudioCodec, "TranscodeAudioCodecs", true, []string{"aac"}, []string{}},
		{keys.TranscodeVideoArgs, "TranscodeVideoArgs", true, []string{"av1:-crf 35"}, []string{}},
		{keys.TranscodeAudioArgs, "TranscodeAudioArgs", true, []string{"aac:-b:a 128k"}, []string{}},
		{keys.TranscodeMinSaving, "TranscodeMinSaving", true, "25%", ""},
		{keys.TranscodeMinVMAF, "TranscodeMinVMAF", true, "93.50", ""},
		{keys.TranscodeMinAvgVMAF, "TranscodeMinAvgVMAF", true, "95", ""},
	}

	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	yes := true
	wantS := &models.Settings{
		DownloadConcurrency:       3,
		CookiesFromBrowser:        "firefox",
		CrawlFreq:                 45,
		CrawlN:                    25,
		ExternalDownloader:        "aria2c",
		ExternalDownloaderArgs:    "-x 4",
		MaxFilesize:               "100m",
		MaxResolution:             "1080",
		Retries:                   2,
		UseGlobalCookies:          &yes,
		YtdlpOutputExt:            "mkv",
		YTDLPPreferredVideoCodecs: []string{"av1"},
		YTDLPPreferredAudioCodecs: []string{"opus"},
		ExtraYTDLPVideoArgs:       "--no-part",
		ExtraYTDLPMetaArgs:        "--no-cache-dir",
		ExtraYTDLPCrawlArgs:       "--lazy-playlist",
		FilterFile:                filterFile,
		MetaFilterMoveOpFile:      moveFile,
		FromDate:                  "20240102",
		ToDate:                    "20250203",
		FiltersReplaceInherited:   true,
		MoveOpsReplaceInherited:   true,
		JSONDir:                   jsonDir,
		VideoDir:                  videoDir,
		Paused:                    true,
		AutoDownload:              &yes,
	}
	var err error
	wantS.Filters, err = parsing.ParseFilterOps(filters, true)
	must(err)
	wantS.MetaFilterMoveOps, err = parsing.ParseMetaFilterMoveOps(moveOps)
	must(err)

	wantM := &models.MetarrArgs{
		OutputExt:               "mkv",
		FilenameOpsFile:         filenameOpsFile,
		FilteredFilenameOpsFile: filteredFilenameOpsFile,
		RenameStyle:             "spaces",
		MetaOpsFile:             metaOpsFile,
		FilteredMetaOpsFile:     filteredMetaOpsFile,
		OutputDir:               outDir,
		MetaPurge:               "json",
		WriteNFO:                &yes,
		MetarrConcurrency:       2,
		MaxCPU:                  50,
		MinFreeMem:              "2G",
		TranscodeGPU:            "vaapi",
		TranscodeGPUNode:        gpuNode,
		TranscodeVideoCodecs:    []string{"h264"},
		TranscodeAudioCodecs:    []string{"aac"},
		TranscodeVideoArgs:      []string{"av1:-crf 35"},
		TranscodeAudioArgs:      []string{"aac:-b:a 128k"},
		ExtraFFmpegArgs:         "-map 0",
		TranscodeMinSaving:      "25",
		TranscodeMinVMAF:        "93.5",
		TranscodeMinAvgVMAF:     "95",

		MetaOpsReplaceInherited:             true,
		FilteredMetaOpsReplaceInherited:     true,
		FilenameOpsReplaceInherited:         true,
		FilteredFilenameOpsReplaceInherited: true,
	}
	wantM.FilenameOps, err = parsing.ParseFilenameOps(filenameOps)
	must(err)
	wantM.FilteredFilenameOps, err = parsing.ParseFilteredFilenameOps(filteredFilenameOps)
	must(err)
	wantM.MetaOps, err = parsing.ParseMetaOps(metaOps)
	must(err)
	wantM.FilteredMetaOps, err = parsing.ParseFilteredMetaOps(filteredMetaOps)
	must(err)

	return in, wantS, wantM
}

// newSettingsTestStore returns a channel store on a fresh database.
func newSettingsTestStore(t *testing.T) *repo.ChannelStore {
	t.Helper()
	logger.Pl.Console = io.Discard
	paths.HomeTubarrDir = t.TempDir()
	paths.DBFilePath = filepath.Join(paths.HomeTubarrDir, "tubarr.db")
	db, err := database.InitDB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	cs, err := repo.GetChannelStore(db)
	if err != nil {
		t.Fatal(err)
	}
	return cs
}

// addSettingsChannel adds channel name from a config file, with chanKeys as its settings and urlKeys as its URL's.
func addSettingsChannel(t *testing.T, cs *repo.ChannelStore, name string, chanKeys, urlKeys []settingsKey) (*models.Channel, error) {
	t.Helper()
	url := "https://example.com/@" + name
	cfg := map[string]any{
		keys.ChannelName: name,
		keys.ChannelURLs: []string{url},
		keys.VideoDir:    t.TempDir(),
	}
	maps.Copy(cfg, settingsMap(chanKeys))
	if urlKeys != nil {
		settings, metarr := map[string]any{}, map[string]any{}
		for _, k := range urlKeys {
			if k.metarr {
				metarr[k.key] = k.val
			} else {
				settings[k.key] = k.val
			}
		}
		cfg["url-settings"] = map[string]any{url: map[string]any{"settings": settings, "metarr": metarr}}
	}
	input, err := parsing.LoadChannelInputFile(writeSettingsConfig(t, cfg))
	if err != nil {
		return nil, err
	}
	if _, err := app.AddChannelFromInput(cs, input); err != nil {
		return nil, err
	}
	return savedSettingsChannel(t, cs, name), nil
}

// savedSettingsChannel loads channel name as saved.
func savedSettingsChannel(t *testing.T, cs *repo.ChannelStore, name string) *models.Channel {
	t.Helper()
	c, found, err := cs.GetChannelModel(consts.QChanName, name, false)
	if err != nil || !found {
		t.Fatalf("loading channel %q: found %t, error %v", name, found, err)
	}
	return c
}

// urlSettings returns the settings of the channel's one URL, empty if it has none of its own.
func urlSettings(c *models.Channel) (*models.Settings, *models.MetarrArgs, error) {
	if len(c.URLModels) != 1 {
		return nil, nil, fmt.Errorf("channel has %d URLs, want 1", len(c.URLModels))
	}
	s, m := c.URLModels[0].ChanURLSettings, c.URLModels[0].ChanURLMetarrArgs
	if s == nil {
		s = &models.Settings{}
	}
	if m == nil {
		m = &models.MetarrArgs{}
	}
	return s, m, nil
}

// settingsMap returns settings as config file keys and values.
func settingsMap(in []settingsKey) map[string]any {
	m := make(map[string]any, len(in))
	for _, k := range in {
		m[k.key] = k.val
	}
	return m
}

// writeSettingsConfig writes cfg as a JSON channel config file, returning its path.
func writeSettingsConfig(t *testing.T, cfg map[string]any) string {
	t.Helper()
	b, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "channel.json")
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// savedProfile returns profile name's settings as saved.
func savedProfile(t *testing.T, cs *repo.ChannelStore, name string) (*models.Settings, *models.MetarrArgs, error) {
	t.Helper()
	p, found, err := cs.GetProfile(consts.QProfileName, name)
	if err != nil || !found {
		t.Fatalf("loading profile %q: found %t, error %v", name, found, err)
	}
	return p.ProfileSettings, p.ProfileMetarrArgs, nil
}

// withoutChannelOnly returns the settings bar pausing and replacing inherited lists, which profiles don't have.
func withoutChannelOnly(in []settingsKey) []settingsKey {
	return slices.DeleteFunc(slices.Clone(in), func(k settingsKey) bool {
		return k.key == keys.Pause || slices.Contains(replaceInheritedFlags, k.key)
	})
}

// runSettingsCmd runs a command on the channel or profile name, given by the nameFlag flag, with settings in as flags,
// skipping any it has no flag for.
func runSettingsCmd(c *cobra.Command, nameFlag, name string, in []settingsKey) error {
	args := []string{"--" + nameFlag + "=" + name}
	for _, k := range in {
		if c.Flags().Lookup(k.key) == nil {
			continue
		}
		vals, ok := k.val.([]string)
		if !ok {
			args = append(args, fmt.Sprintf("--%s=%v", k.key, k.val))
			continue
		}
		if len(vals) == 0 {
			args = append(args, "--"+k.key+"=")
		}
		for _, v := range vals {
			args = append(args, "--"+k.key+"="+v)
		}
	}
	c.SetArgs(args)
	c.SetOut(io.Discard)
	c.SetErr(io.Discard)
	return c.Execute()
}

// fieldDiffs returns got's fields that differ from want's, by prefixed name, with got's values.
func fieldDiffs(prefix string, got, want any) map[string]string {
	g, w := reflect.ValueOf(got).Elem(), reflect.ValueOf(want).Elem()
	diffs := map[string]string{}
	for i := range g.NumField() {
		if !sameValue(g.Field(i), w.Field(i)) {
			diffs[prefix+g.Type().Field(i).Name] = showValue(g.Field(i))
		}
	}
	return diffs
}

// sameValue reports whether a and b are equal, treating nil and empty slices alike.
func sameValue(a, b reflect.Value) bool {
	if a.Kind() == reflect.Slice && a.Len() == 0 && b.Len() == 0 {
		return true
	}
	return reflect.DeepEqual(a.Interface(), b.Interface())
}

// isCleared reports whether v is its zero value, an empty slice, or a pointer to a zero value.
func isCleared(v reflect.Value) bool {
	switch {
	case v.Kind() == reflect.Slice:
		return v.Len() == 0
	case v.Kind() == reflect.Pointer && !v.IsNil():
		return v.Elem().IsZero()
	}
	return v.IsZero()
}

// showValue formats v, following a pointer.
func showValue(v reflect.Value) string {
	if v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return "<nil>"
		}
		v = v.Elem()
	}
	return fmt.Sprintf("%+v", v.Interface())
}

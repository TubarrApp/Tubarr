// Package keys holds various keys for software operations, such as terminal input keys and internal Viper keys.
package keys

// Channel identifiers.
const (
	ChannelURLs    string = "channel-urls"
	ChannelName    string = "channel-name"
	ChannelID      string = "channel-id"
	ChannelURLName string = "name" // A URL's name, in its url-settings entry.
)

// Profiles.
const (
	Profile      string = "profile"
	ProfileName  string = "profile-name"
	ChangeNameTo string = "change-name-to"
)

// Auth.
const (
	AuthUsername string = "auth-username"
	AuthPassword string = "auth-password"
	AuthURL      string = "auth-url"
	AuthDetails  string = "auth-details"
)

// Notification.
const (
	Notify string = "notify"
)

// Files and directories.
const (
	ChannelConfigFile string = "channel-config-file"
	ScrapeConfigFile  string = "scrape-config-file"
	FlareSolverrURL   string = "flaresolverr-url"
	VideoDir          string = "video-directory"
	JSONDir           string = "json-directory"
)

// Transcoding.
const (
	TranscodeGPU               string = "metarr-transcode-gpu"
	TranscodeGPUNode           string = "metarr-transcode-gpu-node"
	TranscodeCodec             string = "metarr-transcode-video-codecs"
	TranscodeAudioCodec        string = "metarr-transcode-audio-codecs"
	TranscodeVideoArgs         string = "metarr-transcode-video-args"
	TranscodeAudioArgs         string = "metarr-transcode-audio-args"
	VideoCompressionThresholds string = "metarr-video-compression-thresholds"
	AudioCompressionThresholds string = "metarr-audio-compression-thresholds"
	TranscodeMinSaving         string = "metarr-transcode-min-saving"
	TranscodeMinVMAF           string = "metarr-transcode-min-vmaf"
	TranscodeMinAvgVMAF        string = "metarr-transcode-min-avg-vmaf"
)

// Downloading.
const (
	DownloadConcurrency       string = "download-concurrency"
	YtdlpOutputExt            string = "ytdlp-output-extension"
	MaxFilesize               string = "max-filesize"
	MaxResolution             string = "max-resolution"
	CookiesFromBrowser        string = "cookies-from-browser"
	DLRetries                 string = "dl-retries"
	FromDate                  string = "from-date"
	Pause                     string = "pause-toggle"
	IgnoreRun                 string = "ignore-run"
	ToDate                    string = "to-date"
	UseGlobalCookies          string = "use-global-cookies"
	AutoDownload              string = "auto-download"
	ExternalDownloader        string = "external-downloader"
	ExternalDownloaderArgs    string = "external-downloader-args"
	YTDLPPreferredVideoCodecs string = "ytdlp-preferred-video-codecs"
	YTDLPPreferredAudioCodecs string = "ytdlp-preferred-audio-codecs"
)

// Program inputs.
const (
	CrawlConcurrency          string = "crawl-concurrency"
	GlobalDownloadConcurrency string = "global-download-concurrency"
	PostProcessConcurrency    string = "post-process-concurrency"
	DomainDownloadLimits      string = "domain-download-limits"
	DomainCrawlLimits         string = "domain-crawl-limits"
	URLFile                   string = "url-file"
	URLs                      string = "urls"
	ChannelURL                string = "channel-url"
	URL                       string = "url"
	SendToAvailable           string = "send-to-available"
	VideoIDs                  string = "video-ids"
	AllVideos                 string = "all-videos"
	DeleteFiles               string = "delete-files"
	ClearAllSettings          string = "clear-all-settings"
	ClearSetting              string = "clear-setting"
	Benchmarking              string = "benchmark"
	SkipInitialWait           string = "skip-initial-wait"
	SkipAllWaits              string = "skip-all-waits"
)

// Settings.
const (
	FilterOpsInput string = "filter-ops"
	FilterOpsFile  string = "filter-ops-file"
	MoveOps        string = "move-ops"
	MoveOpsFile    string = "move-ops-file"
	CrawlFreq      string = "crawl-freq"
	CrawlN         string = "crawl-n"

	// Replace the profile's or channel's filters or move ops instead of adding to them.
	FilterOpsReplaceInherited string = "filter-ops-replace-inherited"
	MoveOpsReplaceInherited   string = "move-ops-replace-inherited"
)

// Metarr operations.
const (
	MMetaOps                 string = "metarr-meta-ops"
	MMetaOpsFile             string = "metarr-meta-ops-file"
	MFilenameOps             string = "metarr-filename-ops"
	MFilenameOpsFile         string = "metarr-filename-ops-file"
	MFilteredFilenameOps     string = "metarr-filtered-filename-ops"
	MFilteredFilenameOpsFile string = "metarr-filtered-filename-ops-file"
	MFilteredMetaOps         string = "metarr-filtered-meta-ops"
	MFilteredMetaOpsFile     string = "metarr-filtered-meta-ops-file"
	MMetaPurge               string = "metarr-purge-metafile"
	MPurgeOriginalVideo      string = "metarr-purge-original-video"
	MWriteNFO                string = "metarr-write-nfo"
	MAutoPostProcess         string = "metarr-auto-post-process"
	MRenameStyle             string = "metarr-rename-style"
	MMaxCPU                  string = "metarr-max-cpu"
	MMinFreeMem              string = "metarr-min-free-mem"
	MConcurrency             string = "metarr-concurrency"
	MOutputDir               string = "metarr-output-directory"
	MOutputExt               string = "metarr-output-ext"
	MExtraFFmpegArgs         string = "metarr-extra-ffmpeg-args"

	// Replace the profile's or channel's ops instead of adding to them.
	MMetaOpsReplaceInherited             string = "metarr-meta-ops-replace-inherited"
	MFilteredMetaOpsReplaceInherited     string = "metarr-filtered-meta-ops-replace-inherited"
	MFilenameOpsReplaceInherited         string = "metarr-filename-ops-replace-inherited"
	MFilteredFilenameOpsReplaceInherited string = "metarr-filtered-filename-ops-replace-inherited"
)

// Custom additional commands.
const (
	ExtraYTDLPVideoArgs = "extra-ytdlp-video-args" // applied only to video downloads.
	ExtraYTDLPMetaArgs  = "extra-ytdlp-meta-args"  // applies only to metadata downloads.
	ExtraYTDLPCrawlArgs = "extra-ytdlp-crawl-args" // applies only to crawling.
)

// Web interface or terminal.
const (
	RunWebInterface = "web"
	WebAddress      = "web-address"  // Address the web interface listens on.
	WebAuth         = "web-auth"     // "required", "local" or "none", overriding the Settings page.
	WebHTTPS        = "web-https"    // Serve over HTTPS, also a saved setting ("true" or "false", applied on restart).
	WebTLSCert      = "web-tls-cert" // PEM certificate path (or certificate and key combined), also a saved setting.
	WebTLSKey       = "web-tls-key"  // PEM key path, empty when combined with the certificate, also a saved setting.
)

// Web interface login settings (stored in the settings table).
const (
	WebUsername       = "web-username"
	WebPasswordHash   = "web-password-hash"
	WebAPIKey         = "web-api-key"              //nolint:gosec // A settings key, not a credential.
	WebAuthMode       = "web-auth-mode"            // "required", "local" or "none".
	WebSkipLocalhost  = "web-skip-login-localhost" // "true" or "false", replaced by WebAuthMode, which it sets once.
	WebSkipLogin      = "web-skip-login"           // JSON list of IPs and CIDR ranges.
	WebAllowedHosts   = "web-allowed-hosts"        // JSON list of extra hostnames the interface is reached by.
	WebTrustedProxies = "web-trusted-proxies"      // JSON list of proxy IPs and CIDR ranges trusted for X-Forwarded-For.
)

// Miscellaneous.
const (
	DebugLevel string = "debug"
)

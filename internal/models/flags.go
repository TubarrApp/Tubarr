package models

// ChannelFlagValues contains concrete value types for all flags.
type ChannelFlagValues struct {
	// Channel identifiers
	Name              string
	URLs              []string
	ChannelConfigFile string
	Profile           string

	// Directory paths
	VideoDir string
	JSONDir  string
	OutDir   string

	// Configuration files
	DLFilterFile            string
	MoveOpFile              string
	MetaOpsFile             string
	FilteredMetaOpsFile     string
	FilenameOpsFile         string
	FilteredFilenameOpsFile string

	// Authentication details
	Username    string
	Password    string
	LoginURL    string
	AuthDetails []string

	// Notification details
	Notification []string

	// Download settings
	CookiesFromBrowser        string
	ExternalDownloader        string
	ExternalDownloaderArgs    string
	MaxFilesize               string
	MaxResolution             string
	YTDLPOutputExt            string
	FromDate                  string
	ToDate                    string
	YTDLPPreferredVideoCodecs []string
	YTDLPPreferredAudioCodecs []string
	UseGlobalCookies          bool
	AutoDownload              bool

	// Filter and operation settings
	DLFilters           []string
	MoveOps             []string
	MetaOps             []string
	FilenameOps         []string
	FilteredMetaOps     []string
	FilteredFilenameOps []string

	// Replace inherited filters and operations
	FiltersReplaceInherited             bool
	MoveOpsReplaceInherited             bool
	MetaOpsReplaceInherited             bool
	FilteredMetaOpsReplaceInherited     bool
	FilenameOpsReplaceInherited         bool
	FilteredFilenameOpsReplaceInherited bool

	// Metarr settings
	MetarrExt          string
	RenameStyle        string
	MinFreeMem         string
	MetaPurge          string
	PurgeOriginalVideo bool
	WriteNFO           bool
	AutoPostProcess    bool

	// Transcoding settings
	TranscodeGPU        string
	TranscodeGPUNode    string
	TranscodeVideoArgs  []string
	TranscodeAudioArgs  []string
	TranscodeVideoCodec []string
	TranscodeAudioCodec []string
	TranscodeMinSaving  string
	TranscodeMinVMAF    string
	TranscodeMinAvgVMAF string

	// Extra arguments
	ExtraYTDLPVideoArgs string
	ExtraYTDLPMetaArgs  string
	ExtraYTDLPCrawlArgs string
	ExtraFFmpegArgs     string

	// Concurrency and performance settings
	CrawlFreq           int
	CrawlN              int
	DownloadConcurrency int
	MetarrConcurrency   int
	Retries             int
	MaxCPU              float64

	// Boolean flags
	Pause     bool
	IgnoreRun bool
}

// Package jsonkeys holds constants for JSON keys used in settings and metarr args.
package jsonkeys

// JSON profile keys.
const (
	ProfileID = "profile_id"
)

// JSON setting keys.
const (
	SettingsCookiesFromBrowser        = "cookies_from_browser"
	SettingsExternalDownloader        = "external_downloader"
	SettingsExternalDownloaderArgs    = "external_downloader_args"
	SettingsExtraYtdlpVideoArgs       = "extra_ytdlp_video_args"
	SettingsExtraYtdlpMetaArgs        = "extra_ytdlp_meta_args"
	SettingsExtraYtdlpCrawlArgs       = "extra_ytdlp_crawl_args"
	SettingsFilterFile                = "filter_file"
	SettingsMoveOpsFile               = "move_ops_file"
	SettingsJSONDirectory             = "json_directory"
	SettingsVideoDirectory            = "video_directory"
	SettingsMaxFilesize               = "max_filesize"
	SettingsMaxResolution             = "max_resolution"
	SettingsYtdlpOutputExt            = "ytdlp_output_ext"
	SettingsFromDate                  = "from_date"
	SettingsToDate                    = "to_date"
	SettingsMaxConcurrency            = "download_concurrency"
	SettingsCrawlFreq                 = "crawl_freq"
	SettingsCrawlN                    = "crawl_n"
	SettingsDownloadRetries           = "download_retries"
	SettingsUseGlobalCookies          = "use_global_cookies"
	SettingsPaused                    = "paused"
	SettingsAutoDownload              = "auto_download"
	SettingsFilters                   = "filters"
	SettingsMoveOps                   = "move_ops"
	SettingsYTDLPPreferredVideoCodecs = "ytdlp_preferred_video_codecs"
	SettingsYTDLPPreferredAudioCodecs = "ytdlp_preferred_audio_codecs"

	// Replace checkboxes.
	SettingsFiltersReplaceInherited = "filters_replace_inherited"
	SettingsMoveOpsReplaceInherited = "move_ops_replace_inherited"
)

// Metarr args keys.
const (
	MetarrOutputExt               = "metarr_output_ext"
	MetarrFilenameOpsFile         = "metarr_filename_ops_file"
	MetarrFilteredFilenameOpsFile = "metarr_filtered_filename_ops_file"
	MetarrMetaOpsFile             = "metarr_meta_ops_file"
	MetarrFilteredMetaOpsFile     = "metarr_filtered_meta_ops_file"
	MetarrExtraFFmpegArgs         = "metarr_extra_ffmpeg_args"
	MetarrRenameStyle             = "metarr_rename_style"
	MetarrMinFreeMem              = "metarr_min_free_mem"
	MetarrGPU                     = "metarr_gpu"
	MetarrGPUNode                 = "metarr_transcode_gpu_node"
	MetarrOutputDirectory         = "metarr_output_directory"
	MetarrMetaPurge               = "metarr_purge_metafile"
	MetarrPurgeOriginalVideo      = "metarr_purge_original_video"
	MetarrWriteNFO                = "metarr_write_nfo"
	MetarrAutoPostProcess         = "metarr_auto_post_process"
	MetarrVideoCodecs             = "metarr_transcode_video_transcode_codecs"
	MetarrAudioCodecs             = "metarr_transcode_audio_codecs"
	MetarrTranscodeVideoArgs      = "metarr_transcode_video_args"
	MetarrTranscodeAudioArgs      = "metarr_transcode_audio_args"
	MetarrTranscodeMinSaving      = "metarr_transcode_min_saving"
	MetarrTranscodeMinVMAF        = "metarr_transcode_min_vmaf"
	MetarrTranscodeMinAvgVMAF     = "metarr_transcode_min_avg_vmaf"
	MetarrConcurrency             = "metarr_concurrency"
	MetarrMaxCPU                  = "metarr_max_cpu_usage"
	MetarrFilenameOps             = "metarr_filename_ops"
	MetarrFilteredFilenameOps     = "metarr_filtered_filename_ops"
	MetarrFilteredMetaOps         = "metarr_filtered_meta_ops"
	MetarrMetaOps                 = "metarr_meta_ops"

	// Replace checkboxes.
	MetarrMetaOpsReplaceInherited             = "metarr_meta_ops_replace_inherited"
	MetarrFilteredMetaOpsReplaceInherited     = "metarr_filtered_meta_ops_replace_inherited"
	MetarrFilenameOpsReplaceInherited         = "metarr_filename_ops_replace_inherited"
	MetarrFilteredFilenameOpsReplaceInherited = "metarr_filtered_filename_ops_replace_inherited"
)

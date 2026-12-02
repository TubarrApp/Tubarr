package models

import (
	"cmp"
	"encoding/json"
	"slices"

	"github.com/TubarrApp/gocommon/sharedconsts"
	"github.com/TubarrApp/gocommon/sharedmodels"
)

// DomainLimit holds a domain's concurrent download and crawl limits (0 = unlimited).
type DomainLimit struct {
	Download int `json:"download"`
	Crawl    int `json:"crawl"`
}

// Settings are the primary settings for a channel, affecting videos belonging to it.
type Settings struct {
	// Configurations.
	DownloadConcurrency int `json:"download_concurrency"`

	// Download-related operations.
	CookiesFromBrowser        string   `json:"cookies_from_browser"`
	CrawlFreq                 int      `json:"crawl_freq"`
	CrawlN                    int      `json:"crawl_n"` // Newest videos a yt-dlp crawl checks per URL, or CrawlNAll for every one.
	ExternalDownloader        string   `json:"external_downloader"`
	ExternalDownloaderArgs    string   `json:"external_downloader_args"`
	MaxFilesize               string   `json:"max_filesize"`
	MaxResolution             string   `json:"max_resolution"`
	Retries                   int      `json:"download_retries"`
	UseGlobalCookies          *bool    `json:"use_global_cookies,omitempty"`
	YtdlpOutputExt            string   `json:"ytdlp_output_ext"`
	YTDLPPreferredVideoCodecs []string `json:"ytdlp_preferred_video_codecs"`
	YTDLPPreferredAudioCodecs []string `json:"ytdlp_preferred_audio_codecs"`

	// Custom args
	ExtraYTDLPVideoArgs string `json:"extra_ytdlp_video_args"`
	ExtraYTDLPMetaArgs  string `json:"extra_ytdlp_meta_args"`
	ExtraYTDLPCrawlArgs string `json:"extra_ytdlp_crawl_args"`

	// Metadata operations.
	Filters              []Filters           `json:"filters"`
	FilterFile           string              `json:"filter_file"`
	MetaFilterMoveOps    []MetaFilterMoveOps `json:"move_ops"`
	MetaFilterMoveOpFile string              `json:"move_ops_file"`
	FromDate             string              `json:"from_date"`
	ToDate               string              `json:"to_date"`

	// Replace the profile's (for a channel) or channel's (for a URL) filters or move ops instead of adding to them.
	FiltersReplaceInherited bool `json:"filters_replace_inherited"`
	MoveOpsReplaceInherited bool `json:"move_ops_replace_inherited"`

	// JSON and video directories.
	JSONDir  string `json:"json_directory"`
	VideoDir string `json:"video_directory"`

	// Channel toggles.
	Paused       bool  `json:"paused"`
	AutoDownload *bool `json:"auto_download,omitempty"` // Nil inherits (channel URLs) or means false (channels).
}

// CrawlNAll is CrawlN set to check every video, which unlike 0 (unset) wins over a parent's number.
const CrawlNAll = -1

// MetarrArgs are the arguments used when calling the Metarr external program.
type MetarrArgs struct {
	// Metarr file operations.
	OutputExt               string                `json:"metarr_output_ext"`
	PurgeOriginalVideo      *bool                 `json:"metarr_purge_original_video,omitempty"`
	FilenameOps             []FilenameOps         `json:"metarr_filename_ops"`
	FilenameOpsFile         string                `json:"metarr_filename_ops_file"`
	FilteredFilenameOps     []FilteredFilenameOps `json:"metarr_filtered_filename_ops"`
	FilteredFilenameOpsFile string                `json:"metarr_filtered_filename_ops_file"`
	RenameStyle             string                `json:"metarr_rename_style"`

	// Metarr metadata operations.
	MetaOps             []MetaOps         `json:"metarr_meta_ops"`
	MetaOpsFile         string            `json:"metarr_meta_ops_file"`
	FilteredMetaOps     []FilteredMetaOps `json:"metarr_filtered_meta_ops"`
	FilteredMetaOpsFile string            `json:"metarr_filtered_meta_ops_file"`
	WriteNFO            *bool             `json:"metarr_write_nfo,omitempty"`

	// Replace the profile's (for a channel) or channel's (for a URL) ops instead of adding to them.
	MetaOpsReplaceInherited             bool `json:"metarr_meta_ops_replace_inherited"`
	FilteredMetaOpsReplaceInherited     bool `json:"metarr_filtered_meta_ops_replace_inherited"`
	FilenameOpsReplaceInherited         bool `json:"metarr_filename_ops_replace_inherited"`
	FilteredFilenameOpsReplaceInherited bool `json:"metarr_filtered_filename_ops_replace_inherited"`

	// Metarr output directories, and metadata files to delete after processing (all, json or nfo).
	OutputDir string `json:"metarr_output_directory"`
	MetaPurge string `json:"metarr_purge_metafile"`

	// Program operations.
	AutoPostProcess   *bool   `json:"metarr_auto_post_process,omitempty"` // Nil inherits (channel URLs) or means true (channels).
	MetarrConcurrency int     `json:"metarr_concurrency"`
	MaxCPU            float64 `json:"metarr_max_cpu_usage"`
	MinFreeMem        string  `json:"metarr_min_free_mem"`

	// FFmpeg transcoding operations.
	TranscodeGPU         string   `json:"metarr_transcode_gpu"`
	TranscodeGPUNode     string   `json:"metarr_transcode_gpu_node"`
	TranscodeVideoCodecs []string `json:"metarr_transcode_video_codecs"`
	TranscodeAudioCodecs []string `json:"metarr_transcode_audio_codecs"`
	TranscodeVideoArgs   []string `json:"metarr_transcode_video_args"`
	TranscodeAudioArgs   []string `json:"metarr_transcode_audio_args"`
	ExtraFFmpegArgs      string   `json:"metarr_extra_ffmpeg_args"`

	// What samples of a codec line ending in '?' must reach for it to encode. Strings, so blank inherits and 0 is a choice.
	TranscodeMinSaving  string `json:"metarr_transcode_min_saving"`
	TranscodeMinVMAF    string `json:"metarr_transcode_min_vmaf"`
	TranscodeMinAvgVMAF string `json:"metarr_transcode_min_avg_vmaf"`
}

// FilteredMetaOps allows meta operation entry based on filter matching.
type FilteredMetaOps = sharedmodels.FilteredMetaOps

// FilteredFilenameOps allows file operation entry based on filter matching.
type FilteredFilenameOps = sharedmodels.FilteredFilenameOps

// Filters are used to filter in or out videos (download, or operations) by metafields.
type Filters = sharedmodels.Filters

// MetaFilterMoveOps are used to set an output directory in Metarr when all their filters match.
type MetaFilterMoveOps struct {
	Filters   []Filters `json:"move_op_filters"`
	OutputDir string    `json:"move_op_output_dir"`
}

// UnmarshalJSON reads a move op, including one saved with a single filter.
func (m *MetaFilterMoveOps) UnmarshalJSON(b []byte) error {
	type moveOp MetaFilterMoveOps
	var saved struct {
		moveOp
		Field      string `json:"move_op_field"`
		FilterType string `json:"move_op_filter_type"`
		Value      string `json:"move_op_value"`
	}
	if err := json.Unmarshal(b, &saved); err != nil {
		return err
	}
	*m = MetaFilterMoveOps(saved.moveOp)

	// Saved with a single filter, which was always contains before filter types.
	if len(m.Filters) == 0 && saved.Field != "" {
		m.Filters = []Filters{{
			Field:      saved.Field,
			FilterType: cmp.Or(saved.FilterType, sharedconsts.OpContains),
			Value:      saved.Value,
			MustAny:    sharedconsts.OpMust,
		}}
	}
	return nil
}

// FilenameOps are applied to fields by Metarr.
//
// Aliased to gocommon so Metarr and Tubarr share one grammar and one model.
type FilenameOps = sharedmodels.FilenameOps

// MetaOps are applied to fields by Metarr.
type MetaOps = sharedmodels.MetaOps

// NonConflictingMetaOps contains meta op types which do not conflict with other writes.
var NonConflictingMetaOps = map[string]struct{}{
	sharedconsts.OpCopyTo:       {},
	sharedconsts.OpPrefix:       {},
	sharedconsts.OpSuffix:       {},
	sharedconsts.OpReplace:      {},
	sharedconsts.OpRegexReplace: {},
	sharedconsts.OpKeepAfter:    {},
	sharedconsts.OpKeepBefore:   {},
}

// ConflictingFilenameOps contains filename op types Metarr runs only once.
var ConflictingFilenameOps = map[string]struct{}{
	sharedconsts.OpSet:           {},
	sharedconsts.OpDateTag:       {},
	sharedconsts.OpDeleteDateTag: {},
}

// MetaOpConflictKey returns the key meta ops share when only one of them should apply (field and op type, not value),
// or "" for an op that applies alongside any other.
func MetaOpConflictKey(op MetaOps) string {
	if _, ok := NonConflictingMetaOps[op.OpType]; ok {
		return ""
	}
	return op.Field + ":" + op.OpType
}

// FilenameOpConflictKey returns the key filename ops share when Metarr runs only one of them (the op type), or "" for an
// op that runs alongside any other.
func FilenameOpConflictKey(op FilenameOps) string {
	if _, ok := ConflictingFilenameOps[op.OpType]; !ok {
		return ""
	}
	return op.OpType
}

// FilterConflictingMetaOps removes base ops that conflict with override ops on the same field.
func FilterConflictingMetaOps(overrides, base []MetaOps) []MetaOps {
	overrideKeys := make(map[string]bool)
	for _, op := range overrides {
		if key := MetaOpConflictKey(op); key != "" {
			overrideKeys[key] = true
		}
	}

	result := make([]MetaOps, 0, len(base))
	for _, op := range base {
		if key := MetaOpConflictKey(op); key == "" || !overrideKeys[key] {
			result = append(result, op)
		}
	}
	return result
}

// FilterConflictingFilenameOps removes base ops of a type Metarr runs once, when override ops have that type.
func FilterConflictingFilenameOps(overrides, base []FilenameOps) []FilenameOps {
	overrideKeys := make(map[string]bool)
	for _, op := range overrides {
		if key := FilenameOpConflictKey(op); key != "" {
			overrideKeys[key] = true
		}
	}

	result := make([]FilenameOps, 0, len(base))
	for _, op := range base {
		if key := FilenameOpConflictKey(op); key == "" || !overrideKeys[key] {
			result = append(result, op)
		}
	}
	return result
}

// ChildSettingsMatchParent checks if the child Settings are empty/mismatch the parent on each entry.
func ChildSettingsMatchParent(parent *Settings, child *Settings) bool {
	if parent == nil || child == nil {
		return parent == child
	}

	// Numeric comparisons
	if child.DownloadConcurrency != 0 && child.DownloadConcurrency != parent.DownloadConcurrency {
		return false
	}
	if child.CrawlFreq != 0 && child.CrawlFreq != parent.CrawlFreq {
		return false
	}
	if child.CrawlN != 0 && child.CrawlN != parent.CrawlN {
		return false
	}
	if child.Retries != 0 && child.Retries != parent.Retries {
		return false
	}

	// String comparisons
	if child.CookiesFromBrowser != "" && child.CookiesFromBrowser != parent.CookiesFromBrowser {
		return false
	}
	if child.ExternalDownloader != "" && child.ExternalDownloader != parent.ExternalDownloader {
		return false
	}
	if child.ExternalDownloaderArgs != "" && child.ExternalDownloaderArgs != parent.ExternalDownloaderArgs {
		return false
	}
	if child.ExtraYTDLPMetaArgs != "" && child.ExtraYTDLPMetaArgs != parent.ExtraYTDLPMetaArgs {
		return false
	}
	if child.ExtraYTDLPVideoArgs != "" && child.ExtraYTDLPVideoArgs != parent.ExtraYTDLPVideoArgs {
		return false
	}
	if child.ExtraYTDLPCrawlArgs != "" && child.ExtraYTDLPCrawlArgs != parent.ExtraYTDLPCrawlArgs {
		return false
	}
	if child.FilterFile != "" && child.FilterFile != parent.FilterFile {
		return false
	}
	if child.FromDate != "" && child.FromDate != parent.FromDate {
		return false
	}
	if child.JSONDir != "" && child.JSONDir != parent.JSONDir {
		return false
	}
	if child.MaxFilesize != "" && child.MaxFilesize != parent.MaxFilesize {
		return false
	}
	if child.MaxResolution != "" && child.MaxResolution != parent.MaxResolution {
		return false
	}
	if child.MetaFilterMoveOpFile != "" && child.MetaFilterMoveOpFile != parent.MetaFilterMoveOpFile {
		return false
	}
	if child.ToDate != "" && child.ToDate != parent.ToDate {
		return false
	}
	if child.VideoDir != "" && child.VideoDir != parent.VideoDir {
		return false
	}
	if child.YtdlpOutputExt != "" && child.YtdlpOutputExt != parent.YtdlpOutputExt {
		return false
	}

	// Boolean comparisons (pausing is per URL, never inherited).
	if child.Paused {
		return false
	}
	if child.FiltersReplaceInherited || child.MoveOpsReplaceInherited {
		return false // A URL's own, never inherited.
	}
	if child.UseGlobalCookies != nil && (parent.UseGlobalCookies == nil || *parent.UseGlobalCookies != *child.UseGlobalCookies) {
		return false
	}
	if child.AutoDownload != nil && (parent.AutoDownload == nil || *parent.AutoDownload != *child.AutoDownload) {
		return false
	}

	// Slice comparisons
	if len(child.Filters) > 0 && !slices.Equal(parent.Filters, child.Filters) {
		return false
	}
	if len(child.MetaFilterMoveOps) > 0 && !slices.EqualFunc(parent.MetaFilterMoveOps, child.MetaFilterMoveOps, moveOpsEqual) {
		return false
	}
	if len(child.YTDLPPreferredVideoCodecs) > 0 && !slices.Equal(parent.YTDLPPreferredVideoCodecs, child.YTDLPPreferredVideoCodecs) {
		return false
	}
	if len(child.YTDLPPreferredAudioCodecs) > 0 && !slices.Equal(parent.YTDLPPreferredAudioCodecs, child.YTDLPPreferredAudioCodecs) {
		return false
	}
	return true
}

// moveOpsEqual reports whether two move ops have the same filters and output directory.
func moveOpsEqual(a, b MetaFilterMoveOps) bool {
	return a.OutputDir == b.OutputDir && slices.Equal(a.Filters, b.Filters)
}

// ChildMetarrArgsMatchParent checks if the child MetarrArgs are empty/mismatch the parent on each entry.
func ChildMetarrArgsMatchParent(parent *MetarrArgs, child *MetarrArgs) bool {
	if parent == nil || child == nil {
		return parent == child
	}

	// String comparisons
	if child.OutputExt != "" && child.OutputExt != parent.OutputExt {
		return false
	}
	if child.FilenameOpsFile != "" && child.FilenameOpsFile != parent.FilenameOpsFile {
		return false
	}
	if child.FilteredFilenameOpsFile != "" && child.FilteredFilenameOpsFile != parent.FilteredFilenameOpsFile {
		return false
	}
	if child.RenameStyle != "" && child.RenameStyle != parent.RenameStyle {
		return false
	}
	if child.MetaOpsFile != "" && child.MetaOpsFile != parent.MetaOpsFile {
		return false
	}
	if child.FilteredMetaOpsFile != "" && child.FilteredMetaOpsFile != parent.FilteredMetaOpsFile {
		return false
	}
	if child.OutputDir != "" && child.OutputDir != parent.OutputDir {
		return false
	}
	if child.MetaPurge != "" && child.MetaPurge != parent.MetaPurge {
		return false
	}
	if child.MinFreeMem != "" && child.MinFreeMem != parent.MinFreeMem {
		return false
	}
	if child.TranscodeGPU != "" && child.TranscodeGPU != parent.TranscodeGPU {
		return false
	}
	if child.TranscodeGPUNode != "" && child.TranscodeGPUNode != parent.TranscodeGPUNode {
		return false
	}
	if child.ExtraFFmpegArgs != "" && child.ExtraFFmpegArgs != parent.ExtraFFmpegArgs {
		return false
	}
	if child.TranscodeMinSaving != "" && child.TranscodeMinSaving != parent.TranscodeMinSaving {
		return false
	}
	if child.TranscodeMinVMAF != "" && child.TranscodeMinVMAF != parent.TranscodeMinVMAF {
		return false
	}
	if child.TranscodeMinAvgVMAF != "" && child.TranscodeMinAvgVMAF != parent.TranscodeMinAvgVMAF {
		return false
	}

	// Boolean comparisons
	if child.PurgeOriginalVideo != nil && (parent.PurgeOriginalVideo == nil || *parent.PurgeOriginalVideo != *child.PurgeOriginalVideo) {
		return false
	}
	if child.WriteNFO != nil && (parent.WriteNFO == nil || *parent.WriteNFO != *child.WriteNFO) {
		return false
	}
	if child.AutoPostProcess != nil && (parent.AutoPostProcess == nil || *parent.AutoPostProcess != *child.AutoPostProcess) {
		return false
	}
	if child.MetaOpsReplaceInherited || child.FilteredMetaOpsReplaceInherited || child.FilenameOpsReplaceInherited || child.FilteredFilenameOpsReplaceInherited {
		return false // A URL's own, never inherited.
	}

	// Numeric comparisons
	if child.MetarrConcurrency != 0 && child.MetarrConcurrency != parent.MetarrConcurrency {
		return false
	}
	if child.MaxCPU != 0 && child.MaxCPU != parent.MaxCPU {
		return false
	}

	// Slice comparisons
	if len(child.FilenameOps) > 0 && !slices.Equal(parent.FilenameOps, child.FilenameOps) {
		return false
	}
	if len(child.FilteredFilenameOps) > 0 && !slices.EqualFunc(parent.FilteredFilenameOps, child.FilteredFilenameOps, filteredFilenameOpsEqual) {
		return false
	}
	if len(child.MetaOps) > 0 && !slices.Equal(parent.MetaOps, child.MetaOps) {
		return false
	}
	if len(child.FilteredMetaOps) > 0 && !slices.EqualFunc(parent.FilteredMetaOps, child.FilteredMetaOps, filteredMetaOpsEqual) {
		return false
	}
	if len(child.TranscodeVideoCodecs) > 0 && !slices.Equal(parent.TranscodeVideoCodecs, child.TranscodeVideoCodecs) {
		return false
	}
	if len(child.TranscodeAudioCodecs) > 0 && !slices.Equal(parent.TranscodeAudioCodecs, child.TranscodeAudioCodecs) {
		return false
	}
	if len(child.TranscodeVideoArgs) > 0 && !slices.Equal(parent.TranscodeVideoArgs, child.TranscodeVideoArgs) {
		return false
	}
	if len(child.TranscodeAudioArgs) > 0 && !slices.Equal(parent.TranscodeAudioArgs, child.TranscodeAudioArgs) {
		return false
	}
	return true
}

// filteredFilenameOpsEqual reports whether two filtered filename ops have the same filters and ops.
func filteredFilenameOpsEqual(a, b FilteredFilenameOps) bool {
	return a.FiltersMatched == b.FiltersMatched &&
		slices.Equal(a.Filters, b.Filters) &&
		slices.Equal(a.FilenameOps, b.FilenameOps)
}

// filteredMetaOpsEqual reports whether two filtered meta ops have the same filters and ops.
func filteredMetaOpsEqual(a, b FilteredMetaOps) bool {
	return a.FiltersMatched == b.FiltersMatched &&
		slices.Equal(a.Filters, b.Filters) &&
		slices.Equal(a.MetaOps, b.MetaOps)
}

// MetarrArgsAllZero checks if every Metarr Args field is its zero value.
func MetarrArgsAllZero(m *MetarrArgs) bool {
	if m == nil {
		return true
	}

	// Metarr file operations.
	if m.OutputExt != "" {
		return false
	}
	if m.PurgeOriginalVideo != nil {
		return false
	}
	if len(m.FilenameOps) > 0 {
		return false
	}
	if m.FilenameOpsFile != "" {
		return false
	}
	if len(m.FilteredFilenameOps) > 0 {
		return false
	}
	if m.FilteredFilenameOpsFile != "" {
		return false
	}
	if m.RenameStyle != "" {
		return false
	}

	// Metarr metadata operations.
	if len(m.MetaOps) > 0 {
		return false
	}
	if m.MetaOpsFile != "" {
		return false
	}
	if len(m.FilteredMetaOps) > 0 {
		return false
	}
	if m.FilteredMetaOpsFile != "" {
		return false
	}
	if m.WriteNFO != nil {
		return false
	}
	if m.AutoPostProcess != nil {
		return false
	}
	if m.MetaOpsReplaceInherited || m.FilteredMetaOpsReplaceInherited || m.FilenameOpsReplaceInherited || m.FilteredFilenameOpsReplaceInherited {
		return false
	}

	// Metarr output directories, and metadata purge.
	if m.MetaPurge != "" {
		return false
	}
	if m.OutputDir != "" {
		return false
	}

	// Program operations.
	if m.MetarrConcurrency != 0 {
		return false
	}
	if m.MaxCPU != 0.0 {
		return false
	}
	if m.MinFreeMem != "" {
		return false
	}

	// FFmpeg transcoding operations.
	if m.TranscodeGPU != "" {
		return false
	}
	if m.TranscodeGPUNode != "" {
		return false
	}
	if len(m.TranscodeVideoCodecs) > 0 {
		return false
	}
	if len(m.TranscodeAudioCodecs) > 0 {
		return false
	}
	if len(m.TranscodeVideoArgs) > 0 {
		return false
	}
	if len(m.TranscodeAudioArgs) > 0 {
		return false
	}
	if m.ExtraFFmpegArgs != "" {
		return false
	}
	if m.TranscodeMinSaving != "" {
		return false
	}
	if m.TranscodeMinVMAF != "" {
		return false
	}
	if m.TranscodeMinAvgVMAF != "" {
		return false
	}

	return true
}

// SettingsAllZero checks if every Settings field is its zero value.
func SettingsAllZero(s *Settings) bool {
	if s == nil {
		return true
	}

	// Configurations.
	if s.DownloadConcurrency != 0 {
		return false
	}

	// Download-related operations.
	if s.CookiesFromBrowser != "" {
		return false
	}
	if s.CrawlFreq != 0 {
		return false
	}
	if s.CrawlN != 0 {
		return false
	}
	if s.ExternalDownloader != "" {
		return false
	}
	if s.ExternalDownloaderArgs != "" {
		return false
	}
	if s.MaxFilesize != "" {
		return false
	}
	if s.MaxResolution != "" {
		return false
	}
	if s.Retries != 0 {
		return false
	}
	if s.UseGlobalCookies != nil {
		return false
	}
	if s.YtdlpOutputExt != "" {
		return false
	}
	if len(s.YTDLPPreferredVideoCodecs) > 0 {
		return false
	}
	if len(s.YTDLPPreferredAudioCodecs) > 0 {
		return false
	}

	// Custom args.
	if s.ExtraYTDLPVideoArgs != "" {
		return false
	}
	if s.ExtraYTDLPMetaArgs != "" {
		return false
	}
	if s.ExtraYTDLPCrawlArgs != "" {
		return false
	}

	// Metadata operations.
	if len(s.Filters) > 0 {
		return false
	}
	if s.FilterFile != "" {
		return false
	}
	if len(s.MetaFilterMoveOps) > 0 {
		return false
	}
	if s.MetaFilterMoveOpFile != "" {
		return false
	}
	if s.FromDate != "" {
		return false
	}
	if s.ToDate != "" {
		return false
	}
	if s.FiltersReplaceInherited || s.MoveOpsReplaceInherited {
		return false
	}

	// JSON and video directories.
	if s.JSONDir != "" {
		return false
	}
	if s.VideoDir != "" {
		return false
	}

	// Channel toggles.
	if s.Paused {
		return false
	}
	if s.AutoDownload != nil {
		return false
	}

	return true
}

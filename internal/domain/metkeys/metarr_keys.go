// Package metkeys holds command flag constants for Metarr.
package metkeys

// Main program elements.
const (
	Debug       = "--debug"
	MaxCPU      = "--max-cpu"
	MinFreeMem  = "--min-free-mem"
	RenameStyle = "--rename-style"
)

// File operations.
const (
	Ext                = "--output-ext"
	FilenameOps        = "--filename-ops"
	PurgeOriginalVideo = "--purge-original-video"
	OutputDir          = "--output-directory"
)

// Metadata operations.
const (
	MetaOps  = "--meta-ops"
	MetaOW   = "--meta-overwrite"
	WriteNFO = "--write-nfo"
)

// JSON/Video files and directories.
const (
	MetaFile  = "--meta-file"
	VideoFile = "--video-file"
)

// FFmpeg related commands.
const (
	ExtraFFmpegArgs            = "--extra-ffmpeg-args"
	StripThumbnail             = "--strip-thumbnail"
	Thumbnail                  = "--thumbnail"
	TranscodeGPU               = "--transcode-gpu"
	TranscodeGPUNode           = "--transcode-gpu-node"
	TranscodeVideoCodecs       = "--transcode-video-codecs"
	TranscodeAudioCodecs       = "--transcode-audio-codecs"
	TranscodeVideoArgs         = "--transcode-video-args"
	TranscodeAudioArgs         = "--transcode-audio-args"
	VideoCompressionThresholds = "--video-compression-thresholds"
	AudioCompressionThresholds = "--audio-compression-thresholds"
	TranscodeMinSaving         = "--transcode-min-saving"
	TranscodeMinVMAF           = "--transcode-min-vmaf"
	TranscodeMinAvgVMAF        = "--transcode-min-avg-vmaf"
)

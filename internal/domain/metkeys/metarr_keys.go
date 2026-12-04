// Package metkeys holds command flag constants for Metarr.
package metkeys

import "github.com/TubarrApp/gocommon/sharedconsts"

// Main program elements.
const (
	Debug       = "--" + sharedconsts.MetarrFlagDebug
	MaxCPU      = "--" + sharedconsts.MetarrFlagMaxCPU
	MinFreeMem  = "--" + sharedconsts.MetarrFlagMinFreeMem
	RenameStyle = "--" + sharedconsts.MetarrFlagRenameStyle
)

// File operations.
const (
	Ext                = "--" + sharedconsts.MetarrFlagOutputExt
	FilenameOps        = "--" + sharedconsts.MetarrFlagFilenameOps
	PurgeOriginalVideo = "--" + sharedconsts.MetarrFlagPurgeOriginalVideo
	OutputDir          = "--" + sharedconsts.MetarrFlagOutputDirectory
)

// Metadata operations.
const (
	MetaOps  = "--" + sharedconsts.MetarrFlagMetaOps
	MetaOW   = "--" + sharedconsts.MetarrFlagMetaOverwrite
	WriteNFO = "--" + sharedconsts.MetarrFlagWriteNFO
)

// JSON/Video files and directories.
const (
	MetaFile  = "--" + sharedconsts.MetarrFlagMetaFile
	VideoFile = "--" + sharedconsts.MetarrFlagVideoFile
)

// FFmpeg related commands.
const (
	ExtraFFmpegArgs            = "--" + sharedconsts.MetarrFlagExtraFFmpegArgs
	StripThumbnail             = "--" + sharedconsts.MetarrFlagStripThumbnail
	Thumbnail                  = "--" + sharedconsts.MetarrFlagThumbnail
	TranscodeGPU               = "--" + sharedconsts.MetarrFlagTranscodeGPU
	TranscodeGPUNode           = "--" + sharedconsts.MetarrFlagTranscodeGPUNode
	TranscodeVideoCodecs       = "--" + sharedconsts.MetarrFlagTranscodeVideoCodecs
	TranscodeAudioCodecs       = "--" + sharedconsts.MetarrFlagTranscodeAudioCodecs
	TranscodeVideoArgs         = "--" + sharedconsts.MetarrFlagTranscodeVideoArgs
	TranscodeAudioArgs         = "--" + sharedconsts.MetarrFlagTranscodeAudioArgs
	VideoCompressionThresholds = "--" + sharedconsts.MetarrFlagVideoCompressionThresholds
	AudioCompressionThresholds = "--" + sharedconsts.MetarrFlagAudioCompressionThresholds
	TranscodeMinSaving         = "--" + sharedconsts.MetarrFlagTranscodeMinSaving
	TranscodeMinVMAF           = "--" + sharedconsts.MetarrFlagTranscodeMinVMAF
	TranscodeMinAvgVMAF        = "--" + sharedconsts.MetarrFlagTranscodeMinAvgVMAF
)

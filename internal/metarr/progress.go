package metarr

import (
	"sync"

	"github.com/TubarrApp/gocommon/sharedmodels"
)

// progressByVideo holds running videos' latest progress, by video ID.
var progressByVideo sync.Map

// VideoProgress returns a running video's latest transcode progress, or nil if it has none.
func VideoProgress(videoID int64) *sharedmodels.MetarrProgress {
	p, ok := progressByVideo.Load(videoID)
	if !ok {
		return nil
	}
	progress, _ := p.(sharedmodels.MetarrProgress)
	return &progress
}

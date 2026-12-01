package cmd

import (
	"tubarr/internal/domain/keys"

	"github.com/spf13/cobra"
)

// Program ----------------------------------------------------------------------------------------------------------

// InitProgramFlags initializes user flag settings related to the core program. E.g. logging level.
func InitProgramFlags(rootCmd *cobra.Command) {
	// Skip initial wait
	rootCmd.PersistentFlags().BoolP(keys.SkipInitialWait, "s", false, "Skip the wait period usually applied before a crawl (helps avoid bot detection)")

	// Skip wait
	rootCmd.PersistentFlags().Bool(keys.SkipAllWaits, false, "Skip all wait periods usually applied before a crawl (helps avoid bot detection)")

	// Output benchmarking files
	rootCmd.PersistentFlags().Bool(keys.Benchmarking, false, "Benchmarks the program")

	// Global Crawl Concurrency
	rootCmd.PersistentFlags().IntP(keys.CrawlConcurrency, "c", 0, "Maximum channels crawled at once (0 = unlimited)")

	// Global Download Concurrency
	rootCmd.PersistentFlags().Int(keys.GlobalDownloadConcurrency, 0, "Maximum concurrent video downloads across all channels (0 = unlimited)")

	// Global Post-processing Concurrency
	rootCmd.PersistentFlags().Int(keys.PostProcessConcurrency, 0, "Maximum concurrent Metarr post-processing runs across all channels (0 = unlimited)")

	// Custom scrape site config file (global, applies to all channels)
	rootCmd.PersistentFlags().String(keys.ScrapeConfigFile, "", "Path to a config file (yaml/toml/json) defining custom scraping selectors for additional sites")

	// FlareSolverr instance for scrape sites set to use it (global, applies to all channels)
	rootCmd.PersistentFlags().String(keys.FlareSolverrURL, "", "URL of a FlareSolverr instance (e.g. http://localhost:8191) for scrape sites set to use it")

	// Compression thresholds for Metarr (global, applies to all channels)
	rootCmd.PersistentFlags().StringArray(keys.VideoCompressionThresholds, nil, "Bitrates where a source video codec's compression levels change, one codec per flag, or one codec and resolution (e.g. 'h264:hc<2.5M,lc>5M', 'av1[2160]:lc>10M')")
	rootCmd.PersistentFlags().StringArray(keys.AudioCompressionThresholds, nil, "Bitrates where a source audio codec's compression levels change, one codec per flag (e.g. 'aac:hc<96k,lc>192k')")
	rootCmd.PersistentFlags().String(keys.TranscodeMinSaving, "", "Percent smaller the samples of a codec entry ending in '?' must come out for it to encode (0-99, Metarr's default if blank)")
	rootCmd.PersistentFlags().String(keys.TranscodeMinVMAF, "", "Lowest VMAF score every video sample of a codec entry ending in '?' must have for it to encode (0-100, no check if blank)")
	rootCmd.PersistentFlags().String(keys.TranscodeMinAvgVMAF, "", "Lowest VMAF score the video samples of a codec entry ending in '?' must average for it to encode (0-100, no check if blank)")

	// Debug level
	rootCmd.PersistentFlags().Int(keys.DebugLevel, -1, "Debugging level (0 - 5)")
}

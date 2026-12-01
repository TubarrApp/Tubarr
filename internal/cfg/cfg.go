// Package cfg provides configuration and command-line interface setup for Tubarr.
package cfg

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"tubarr/internal/cmd"
	"tubarr/internal/contracts"
	"tubarr/internal/domain/keys"
	"tubarr/internal/domain/logger"
	"tubarr/internal/domain/paths"
	"tubarr/internal/domain/vars"
	"tubarr/internal/limits"
	"tubarr/internal/parsing"
	"tubarr/internal/queue"
	"tubarr/internal/siterules"
	"tubarr/internal/validation"

	"github.com/TubarrApp/gocommon/benchmark"
	"github.com/TubarrApp/gocommon/sharedconsts"
	"github.com/TubarrApp/gocommon/sharedvalidation"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// settingsStore is set during InitCommands and used to load persisted settings.
var settingsStore contracts.TubarrSettingsStore

// rootCmd is the base command for Tubarr.
var rootCmd = &cobra.Command{
	Use:           "tubarr",
	Short:         "Tubarr is a video downloading and metatagging tool.",
	SilenceErrors: true, // main logs the returned error.
	PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
		cmd.SilenceUsage = true // Flags have parsed, so later errors aren't usage errors.

		// Load the saved log level, unless set by flag.
		if settingsStore != nil && !cmd.Flags().Changed(keys.DebugLevel) {
			if val, found, err := settingsStore.GetSetting(keys.DebugLevel); err != nil {
				logger.Pl.W("Failed to load setting %q from DB: %v", keys.DebugLevel, err)
			} else if n, err := strconv.Atoi(val); found && err == nil {
				viper.Set(keys.DebugLevel, n)
			}
		}

		validation.ValidateLoggingLevel()

		// Load persisted settings from DB, applying them only if the CLI flag was not explicitly set.
		if settingsStore != nil {
			intKeys := []string{keys.CrawlConcurrency, keys.GlobalDownloadConcurrency, keys.PostProcessConcurrency}
			for _, k := range intKeys {
				if !cmd.Flags().Changed(k) {
					if val, found, err := settingsStore.GetSetting(k); err != nil {
						logger.Pl.W("Failed to load setting %q from DB: %v", k, err)
					} else if found {
						if n, err := strconv.Atoi(val); err == nil {
							viper.Set(k, n)
						}
					}
				}
			}

			// Initialize domain download and crawl limits from DB.
			for k, limiter := range map[string]*limits.DomainLimiter{
				keys.DomainDownloadLimits: limits.DomainDownloads,
				keys.DomainCrawlLimits:    limits.DomainCrawls,
			} {
				if m, err := settingsStore.GetDomainLimitMap(k); err != nil {
					logger.Pl.W("Failed to load setting %q from DB: %v", k, err)
				} else {
					limiter.Init(m)
				}
			}

			// Scrape config file path and FlareSolverr URL, unless set by flag for this run.
			for _, k := range []string{keys.ScrapeConfigFile, keys.FlareSolverrURL} {
				if cmd.Flags().Changed(k) {
					continue
				}
				if val, found, err := settingsStore.GetSetting(k); err != nil {
					logger.Pl.W("Failed to load setting %q from DB: %v", k, err)
				} else if found {
					viper.Set(k, val)
				}
			}

			// Compression thresholds for Metarr, one per line, unless set by flag for this run.
			for _, k := range []string{keys.VideoCompressionThresholds, keys.AudioCompressionThresholds} {
				if cmd.Flags().Changed(k) {
					continue
				}
				if val, found, err := settingsStore.GetSetting(k); err != nil {
					logger.Pl.W("Failed to load setting %q from DB: %v", k, err)
				} else if found && val != "" {
					viper.Set(k, strings.Split(val, "\n"))
				}
			}

			// Minimum saving and VMAFs for Metarr's codec entries ending in "?", unless set by flag for this run.
			for _, k := range []string{keys.TranscodeMinSaving, keys.TranscodeMinVMAF, keys.TranscodeMinAvgVMAF} {
				if cmd.Flags().Changed(k) {
					continue
				}
				if val, found, err := settingsStore.GetSetting(k); err != nil {
					logger.Pl.W("Failed to load setting %q from DB: %v", k, err)
				} else if found {
					viper.Set(k, val)
				}
			}
		}

		// Compression thresholds set by flag are checked before any Metarr run.
		if cmd.Flags().Changed(keys.VideoCompressionThresholds) {
			if _, err := validation.ValidateVideoCompressionThresholds(viper.GetStringSlice(keys.VideoCompressionThresholds)); err != nil {
				return fmt.Errorf("invalid --%s: %w", keys.VideoCompressionThresholds, err)
			}
		}
		if cmd.Flags().Changed(keys.AudioCompressionThresholds) {
			if _, err := validation.ValidateAudioCompressionThresholds(viper.GetStringSlice(keys.AudioCompressionThresholds)); err != nil {
				return fmt.Errorf("invalid --%s: %w", keys.AudioCompressionThresholds, err)
			}
		}

		// The minimum saving set by flag is checked too, and passed on without a "%".
		if cmd.Flags().Changed(keys.TranscodeMinSaving) {
			minSaving, err := sharedvalidation.ValidateTranscodeMinSaving(viper.GetString(keys.TranscodeMinSaving))
			if err != nil {
				return fmt.Errorf("invalid --%s: %w", keys.TranscodeMinSaving, err)
			}
			viper.Set(keys.TranscodeMinSaving, minSaving)
		}
		if cmd.Flags().Changed(keys.TranscodeMinVMAF) {
			minVMAF, err := sharedvalidation.ValidateTranscodeMinVMAF(viper.GetString(keys.TranscodeMinVMAF))
			if err != nil {
				return fmt.Errorf("invalid --%s: %w", keys.TranscodeMinVMAF, err)
			}
			viper.Set(keys.TranscodeMinVMAF, minVMAF)
		}
		if cmd.Flags().Changed(keys.TranscodeMinAvgVMAF) {
			minAvgVMAF, err := sharedvalidation.ValidateTranscodeMinVMAF(viper.GetString(keys.TranscodeMinAvgVMAF))
			if err != nil {
				return fmt.Errorf("invalid --%s: %w", keys.TranscodeMinAvgVMAF, err)
			}
			viper.Set(keys.TranscodeMinAvgVMAF, minAvgVMAF)
		}

		// Initialize global concurrency limits (0 = unlimited).
		limits.SetGlobalDownloadLimit(viper.GetInt(keys.GlobalDownloadConcurrency))
		limits.SetGlobalCrawlLimit(viper.GetInt(keys.CrawlConcurrency))
		limits.SetGlobalPostProcessLimit(viper.GetInt(keys.PostProcessConcurrency))

		// Setup benchmarking if flag is set. A failure only skips benchmarking.
		if viper.GetBool(keys.Benchmarking) {
			if err := os.MkdirAll(paths.BenchmarkDir, sharedconsts.PermsGenericDir); err != nil {
				logger.Pl.W("Failed to make benchmark directory, not benchmarking: %v", err)
			} else if vars.BenchmarkFiles, err = benchmark.SetupBenchmarking(logger.Pl, paths.BenchmarkDir); err != nil {
				logger.Pl.W("Failed to set up benchmarking: %v", err)
			}
		}

		// Load custom scrape site selectors from a global config file, if provided.
		// Reset first so a cleared or changed path doesn't retain stale entries from a prior run.
		siterules.Reset()
		if scrapeConfigFile := viper.GetString(keys.ScrapeConfigFile); scrapeConfigFile != "" {
			if _, statErr := os.Stat(scrapeConfigFile); os.IsNotExist(statErr) {
				// File not found (e.g. on a drive not yet mounted). The setting is kept for when it's back.
				logger.Pl.W("Scrape config file %q doesn't exist, using built-in scrape rules", scrapeConfigFile)
			} else if sites, err := parsing.ParseScrapeSelectorsFile(scrapeConfigFile); err != nil {
				logger.Pl.E("Failed to load scrape config file, using built-in scrape rules until it's fixed: %v", err)
			} else {
				siterules.Register(sites)
			}
		}
		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		if cmd.Flags().Lookup("help").Changed {
			return nil
		}
		if len(args) == 0 {
			viper.Set(keys.TerminalRunDefaultBehavior, true)
		}
		return nil
	},
}

// InitCommands initializes all commands and their flags.
func InitCommands(ctx context.Context, s contracts.Store, dq *queue.DownloadQueue, pp *queue.PostProcessingQueue) error {
	settingsStore = s.TubarrSettingsStore()

	// Web interface flags (always registered, flags aren't parsed until Execute).
	rootCmd.PersistentFlags().Bool(keys.RunWebInterface, false, "Run Tubarr as a web interface")
	rootCmd.PersistentFlags().String(keys.WebAddress, "", "Address for the web interface to listen on (default 127.0.0.1:8827, or :8827 in Docker; env "+sharedconsts.EnvTubarrWebAddress+")")
	rootCmd.PersistentFlags().String(keys.WebAuth, "", "Web interface login, overriding the Settings page: 'required', 'local' (no login from localhost) or 'none', e.g. behind a reverse proxy with its own login (env "+sharedconsts.EnvTubarrWebAuth+")")
	rootCmd.PersistentFlags().Bool(keys.WebHTTPS, false, "Serve the web interface over HTTPS, overriding the Settings page (env "+sharedconsts.EnvTubarrWebHTTPS+")")
	rootCmd.PersistentFlags().String(keys.WebTLSCert, "", "HTTPS certificate path, PEM with or without the key, overriding the Settings page (env "+sharedconsts.EnvTubarrWebTLSCert+")")
	rootCmd.PersistentFlags().String(keys.WebTLSKey, "", "HTTPS private key path, if not in the --"+keys.WebTLSCert+" file (env "+sharedconsts.EnvTubarrWebTLSKey+")")

	// CLI flags, then bind every persistent flag to viper.
	cmd.InitProgramFlags(rootCmd)
	if err := viper.BindPFlags(rootCmd.PersistentFlags()); err != nil {
		return err
	}

	// Add channel, profile and auth commands.
	rootCmd.AddCommand(InitChannelCmds(ctx, s, dq, pp))
	rootCmd.AddCommand(InitProfileCmds(s.ChannelStore()))
	rootCmd.AddCommand(InitAuthCmds(s))

	return nil
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() error {
	return rootCmd.Execute()
}

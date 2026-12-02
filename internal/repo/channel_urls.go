package repo

import (
	"cmp"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"
	"tubarr/internal/contracts"
	"tubarr/internal/domain/consts"
	"tubarr/internal/domain/logger"
	"tubarr/internal/models"
	"tubarr/internal/parsing"
	"tubarr/internal/validation"
)

// AddChannelURL adds a new channel URL to the database.
func (cs *ChannelStore) AddChannelURL(channelID int64, cu *models.ChannelURL, isManual bool) (chanURLID int64, err error) {
	err = cs.inTx(func(tcs *ChannelStore) (err error) {
		chanURLID, err = tcs.addChannelURL(channelID, cu, isManual)
		return err
	})
	return chanURLID, err
}

// addChannelURL adds a new channel URL to the database.
func (cs *ChannelStore) addChannelURL(channelID int64, cu *models.ChannelURL, isManual bool) (chanURLID int64, err error) {
	// The channel must exist, and its name tags the URL's log lines.
	//nolint:gosec // SQL identifiers are trusted constants.
	nameQuery := fmt.Sprintf("SELECT %s FROM %s WHERE %s = ?", consts.QChanName, consts.DBChannels, consts.QChanID)
	if err := cs.q.QueryRow(nameQuery, channelID).Scan(&cu.ChannelName); errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("channel with ID %d does not exist", channelID)
	} else if err != nil {
		return 0, fmt.Errorf("failed to look up channel with ID %d: %w", channelID, err)
	}

	// Check the channel URL's settings and files, and that its profile exists. The channel's own settings are checked when it is saved.
	cs.touch(channelID)
	if !isManual {
		if err := validation.ValidateChannelURL(cu.URL); err != nil {
			return 0, err
		}
		if err := validateURLSettings(cu); err != nil {
			return 0, fmt.Errorf("%w: %w", contracts.ErrInvalidChannel, err)
		}
		if err := checkFiles(nil, settingsFiles(cu.ChanURLSettings, cu.ChanURLMetarrArgs)); err != nil {
			return 0, fmt.Errorf("%w: %w", contracts.ErrInvalidChannel, err)
		}
		if err := checkDownloadDirs(nil, cu.ChanURLSettings); err != nil {
			return 0, fmt.Errorf("%w: %w", contracts.ErrInvalidChannel, err)
		}
		if err := checkOutputDir(nil, cu.ChanURLMetarrArgs); err != nil {
			return 0, fmt.Errorf("%w: %w", contracts.ErrInvalidChannel, err)
		}
		if err := cs.checkProfile(cu.ProfileID); err != nil {
			return 0, err
		}
	}

	var settingsJSON, metarrJSON []byte
	if cu.ChanURLSettings != nil {
		settingsJSON, err = json.Marshal(cu.ChanURLSettings)
		if err != nil {
			return 0, fmt.Errorf("failed to marshal channel URL settings: %w", err)
		}
	}

	if cu.ChanURLMetarrArgs != nil {
		metarrJSON, err = json.Marshal(cu.ChanURLMetarrArgs)
		if err != nil {
			return 0, fmt.Errorf("failed to marshal channel URL metarr args: %w", err)
		}
	}

	if cu.Login.EncryptedPassword == "" && cu.Login.Password != "" {
		cu.Login.EncryptedPassword, err = cs.PasswordMgr.Encrypt(cu.Login.Password)
		if err != nil {
			return 0, err
		}
	}

	now := time.Now()
	//nolint:gosec // SQL identifiers are trusted constants.
	query := fmt.Sprintf(
		"INSERT INTO %s (%s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s) "+
			"VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
		consts.DBChannelURLs,
		consts.QChanURLChannelID,
		consts.QChanURLURL,
		consts.QChanURLUsername,
		consts.QChanURLPassword,
		consts.QChanURLLoginURL,
		consts.QChanURLIsManual,
		consts.QChanURLSettings,
		consts.QChanURLMetarr,
		consts.QChanURLLastScan,
		consts.QChanURLCreatedAt,
		consts.QChanURLUpdatedAt,
		consts.QChanURLProfileID,
		consts.QChanURLName,
	)

	result, err := cs.q.Exec(query,
		channelID,
		cu.URL,
		cu.Login.Username,
		cu.Login.EncryptedPassword,
		cu.Login.LoginURL,
		isManual,
		settingsJSON,
		metarrJSON,
		now,
		now,
		now,
		cu.ProfileID,
		cu.Name,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to insert channel URL: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get last insert ID: %w", err)
	}

	cu.Log().D(3, "Added channel URL %q (ID: %d, is_manual: %v) to channel ID %d", cu.URL, id, isManual, channelID)
	return id, nil
}

// RenameChannelURL changes a channel URL's address in place, keeping its videos linked.
func (cs *ChannelStore) RenameChannelURL(channelURLID int64, newURL string) error {
	return cs.inTx(func(tcs *ChannelStore) error {
		if _, err := tcs.q.Exec(
			//nolint:gosec // SQL identifiers are trusted constants.
			fmt.Sprintf("UPDATE %s SET %s = ?, %s = ? WHERE %s = ?", consts.DBChannelURLs, consts.QChanURLURL, consts.QChanURLUpdatedAt, consts.QChanURLID),
			newURL, time.Now(), channelURLID,
		); err != nil {
			return fmt.Errorf("failed to rename channel URL %d to %q: %w", channelURLID, newURL, err)
		}
		if _, err := tcs.q.Exec(
			//nolint:gosec // SQL identifiers are trusted constants.
			fmt.Sprintf("UPDATE %s SET %s = ? WHERE %s = ?", consts.DBVideos, consts.QVidChanURL, consts.QVidChanURLID),
			newURL, channelURLID,
		); err != nil {
			return fmt.Errorf("failed to update videos of renamed channel URL %q: %w", newURL, err)
		}
		return nil
	})
}

// UpdateChannelURLSettings updates the settings of a single ChannelURL model.
func (cs *ChannelStore) UpdateChannelURLSettings(cu *models.ChannelURL) error {
	return cs.inTx(func(tcs *ChannelStore) error { return tcs.updateChannelURLSettings(cu) })
}

// updateChannelURLSettings updates the settings of a single ChannelURL model.
func (cs *ChannelStore) updateChannelURLSettings(cu *models.ChannelURL) error {
	// Only files and folders this save adds are checked, so e.g. saving the channel works while an unchanged one's drive
	// is unmounted.
	var (
		old                    *models.Settings
		oldMetarr              *models.MetarrArgs
		oldJSON, oldMetarrJSON sql.NullString
		channelID              int64
		oldProfileID           int64
	)

	//nolint:gosec // SQL identifiers are trusted constants.
	oldQuery := fmt.Sprintf("SELECT %s, %s, %s, %s FROM %s WHERE %s = ?", consts.QChanURLChannelID, consts.QChanURLSettings,
		consts.QChanURLMetarr, consts.QChanURLProfileID, consts.DBChannelURLs, consts.QChanURLID)
	if err := cs.q.QueryRow(oldQuery, cu.ID).Scan(&channelID, &oldJSON, &oldMetarrJSON, &oldProfileID); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("failed to read settings of channel URL %q: %w", cu.URL, err)
	}
	cs.touch(channelID)
	if oldJSON.Valid && oldJSON.String != "" {
		if err := json.Unmarshal([]byte(oldJSON.String), &old); err != nil {
			return fmt.Errorf("failed to read settings of channel URL %q: %w", cu.URL, err)
		}
	}
	if oldMetarrJSON.Valid && oldMetarrJSON.String != "" {
		if err := json.Unmarshal([]byte(oldMetarrJSON.String), &oldMetarr); err != nil {
			return fmt.Errorf("failed to read Metarr settings of channel URL %q: %w", cu.URL, err)
		}
	}
	if err := validateURLSettings(cu); err != nil {
		return fmt.Errorf("%w: %w", contracts.ErrInvalidChannel, err)
	}
	if err := checkFiles(settingsFiles(old, oldMetarr), settingsFiles(cu.ChanURLSettings, cu.ChanURLMetarrArgs)); err != nil {
		return fmt.Errorf("%w: %w", contracts.ErrInvalidChannel, err)
	}
	if err := checkDownloadDirs(old, cu.ChanURLSettings); err != nil {
		return fmt.Errorf("%w: %w", contracts.ErrInvalidChannel, err)
	}
	if err := checkOutputDir(oldMetarr, cu.ChanURLMetarrArgs); err != nil {
		return fmt.Errorf("%w: %w", contracts.ErrInvalidChannel, err)
	}
	if cu.ProfileID != oldProfileID {
		if err := cs.checkProfile(cu.ProfileID); err != nil {
			return err
		}
	}
	metarrJSON, err := json.Marshal(cu.ChanURLMetarrArgs)
	if err != nil {
		return fmt.Errorf("failed to marshal metarr args: %w", err)
	}
	settingsJSON, err := json.Marshal(cu.ChanURLSettings)
	if err != nil {
		return fmt.Errorf("failed to marshal settings: %w", err)
	}

	if cu.Login.EncryptedPassword == "" && cu.Login.Password != "" {
		cu.Login.EncryptedPassword, err = cs.PasswordMgr.Encrypt(cu.Login.Password)
		if err != nil {
			return err
		}
	}

	//nolint:gosec // SQL identifiers are trusted constants.
	query := fmt.Sprintf(
		"UPDATE %s SET "+
			"%s = ?, "+
			"%s = ?, "+
			"%s = ?, "+
			"%s = ?, "+
			"%s = ?, "+
			"%s = ?, "+
			"%s = ? "+
			"WHERE %s = ?",
		consts.DBChannelURLs,
		consts.QChanURLUsername,
		consts.QChanURLPassword,
		consts.QChanURLLoginURL,
		consts.QChanURLMetarr,
		consts.QChanURLSettings,
		consts.QChanURLProfileID,
		consts.QChanURLName,
		consts.QChanURLID,
	)

	if _, err := cs.q.Exec(
		query,
		cu.Login.Username,
		cu.Login.EncryptedPassword,
		cu.Login.LoginURL,
		metarrJSON,
		settingsJSON,
		cu.ProfileID,
		cu.Name,
		cu.ID,
	); err != nil {
		return err
	}

	cu.Log().S("Updated channel URL %q", cu.URL)
	return nil
}

// UpdateChannelURLsLastScan records that channel URLs were just crawled, which starts their crawl frequency again.
func (cs *ChannelStore) UpdateChannelURLsLastScan(ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	args := make([]any, 0, len(ids)+1)
	args = append(args, time.Now())
	for _, id := range ids {
		args = append(args, id)
	}
	//nolint:gosec // SQL identifiers are trusted constants.
	query := fmt.Sprintf(
		"UPDATE %s SET %s = ? WHERE %s IN (%s)",
		consts.DBChannelURLs,
		consts.QChanURLLastScan,
		consts.QChanURLID,
		placeholders(len(ids)),
	)
	if _, err := cs.q.Exec(query, args...); err != nil {
		return fmt.Errorf("failed to update channel URL last scan times: %w", err)
	}
	return nil
}

// GetChannelURLModels fetches a filled list of ChannelURL models.
func (cs *ChannelStore) GetChannelURLModels(c *models.Channel, mergeWithParent bool) ([]*models.ChannelURL, error) {
	//nolint:gosec // SQL identifiers are trusted constants.
	query := fmt.Sprintf(
		"SELECT %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s "+
			"FROM %s "+
			"WHERE %s = ?",
		consts.QChanURLID,
		consts.QChanURLURL,
		consts.QChanURLUsername,
		consts.QChanURLPassword,
		consts.QChanURLLoginURL,
		consts.QChanURLIsManual,
		consts.QChanURLSettings,
		consts.QChanURLMetarr,
		consts.QChanURLLastScan,
		consts.QChanURLCreatedAt,
		consts.QChanURLUpdatedAt,
		consts.QChanURLProfileID,
		consts.QChanURLName,
		consts.DBChannelURLs,
		consts.QChanURLChannelID,
	)

	rows, err := cs.q.Query(query, c.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to query channel URLs: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			c.Log().E("Failed to close rows: %v", err)
		}
	}()

	var urlModels []*models.ChannelURL
	for rows.Next() {
		cu := &models.ChannelURL{ChannelID: c.ID, ChannelName: c.Name}
		var (
			username, password, loginURL sql.NullString
			settingsJSON, metarrJSON     []byte
		)

		if err := rows.Scan(
			&cu.ID,
			&cu.URL,
			&username,
			&password,
			&loginURL,
			&cu.IsManual,
			&settingsJSON,
			&metarrJSON,
			&cu.LastScan,
			&cu.CreatedAt,
			&cu.UpdatedAt,
			&cu.ProfileID,
			&cu.Name,
		); err != nil {
			return nil, fmt.Errorf("failed to scan channel URL: %w", err)
		}

		// Fill credentials.
		cu.Login.Username = username.String
		cu.Login.EncryptedPassword = password.String
		cu.Login.LoginURL = loginURL.String

		if cu.Login.Password == "" && cu.Login.EncryptedPassword != "" {
			if cu.Login.Password, err = cs.PasswordMgr.Decrypt(cu.Login.EncryptedPassword); err != nil {
				c.Log().W("Failed to decrypt password for channel URL %q: %v", cu.URL, err)
			}
		}

		// Unmarshal settings.
		if len(settingsJSON) > 0 {
			if err := json.Unmarshal(settingsJSON, &cu.ChanURLSettings); err != nil {
				return nil, fmt.Errorf("failed to unmarshal channel URL settings: %w", err)
			}
		}

		// Unmarshal metarr args.
		if len(metarrJSON) > 0 {
			if err := json.Unmarshal(metarrJSON, &cu.ChanURLMetarrArgs); err != nil {
				return nil, fmt.Errorf("failed to unmarshal channel URL metarr args: %w", err)
			}
		}

		urlModels = append(urlModels, cu)
	}
	if rows.Err() != nil {
		return nil, fmt.Errorf("error occurred getting channel URL models: %w", rows.Err())
	}

	for _, cu := range urlModels {
		if cu.Profile, err = cs.profileByID(cu.ProfileID); err != nil {
			return nil, err
		}
		if mergeWithParent {
			cu.Levels = channelURLLevels(cu, c) // Before merging changes its own.

			// Its profile fills in its unset settings before its channel.
			if cu.Profile != nil {
				cu.ChanURLSettings = cmp.Or(cu.ChanURLSettings, &models.Settings{})
				cu.ChanURLMetarrArgs = cmp.Or(cu.ChanURLMetarrArgs, &models.MetarrArgs{})
				mergeSettings(cu.ChanURLSettings, cu.Profile.ProfileSettings)
				mergeMetarrArgs(cu.ChanURLMetarrArgs, cu.Profile.ProfileMetarrArgs)
			}

			// With a video directory of its own and no JSON directory, its metadata is saved beside its videos.
			if s := cu.ChanURLSettings; s != nil && s.JSONDir == "" {
				s.JSONDir = s.VideoDir
			}
			inheritChannelSettings(cu, c)
		}
		if cu.ChanURLSettings == nil {
			cu.ChanURLSettings = &models.Settings{}
		}
		if cu.ChanURLMetarrArgs == nil {
			cu.ChanURLMetarrArgs = &models.MetarrArgs{}
		}
		if mergeWithParent {
			stackLists(cu.ChanURLSettings, cu.ChanURLMetarrArgs, cu.Levels)
			cu.ChanURLSettings.JSONDir = cmp.Or(cu.ChanURLSettings.JSONDir, cu.ChanURLSettings.VideoDir) // Without a JSON directory, metadata is saved with its videos.
			parsing.FillChannelURLOutputDirectory(cu, c)
		}
	}
	return urlModels, nil
}

// inheritChannelSettings fills a channel URL's unset settings from its channel's: a copy of them all if it has none of
// its own, else field by field, bar the lists it replaces. Pausing is per URL, so never inherited.
func inheritChannelSettings(cu *models.ChannelURL, c *models.Channel) {
	switch {
	case cu.ChanURLSettings != nil:
		mergeSettings(cu.ChanURLSettings, withoutReplacedSettings(cu.ChanURLSettings, c.ChanSettings))
	case c.ChanSettings != nil:
		s := *c.ChanSettings
		s.Paused = false
		cu.ChanURLSettings = &s
	}
	switch {
	case cu.ChanURLMetarrArgs != nil:
		mergeMetarrArgs(cu.ChanURLMetarrArgs, withoutReplacedMetarrArgs(cu.ChanURLMetarrArgs, c.ChanMetarrArgs))
	case c.ChanMetarrArgs != nil:
		m := *c.ChanMetarrArgs
		cu.ChanURLMetarrArgs = &m
	}
}

// GetChannelURLModel fetches a single ChannelURL model by channel ID and URL.
func (cs *ChannelStore) GetChannelURLModel(channelID int64, urlStr string, mergeWithParent bool) (chanURL *models.ChannelURL, hasRows bool, err error) {
	cID := strconv.FormatInt(channelID, 10)
	c, found, err := cs.GetChannelModel(consts.QChanID, cID, mergeWithParent)
	if err != nil || !found {
		return nil, found, err
	}
	if c == nil {
		return nil, false, fmt.Errorf("channel with ID %s retrieved nil", cID)
	}

	for _, cu := range c.URLModels {
		if cu.URL == urlStr {
			return cu, true, nil
		}
	}
	return nil, false, nil
}

// DeleteChannelURL deletes a channel URL from the database.
func (cs *ChannelStore) DeleteChannelURL(channelURLID int64) error {
	cuIDStr := strconv.FormatInt(channelURLID, 10)
	if !cs.channelURLExists(consts.QChanURLID, cuIDStr) {
		return fmt.Errorf("channel URL with ID %d does not exist in the database", channelURLID)
	}

	//nolint:gosec // SQL identifiers are trusted constants.
	query := fmt.Sprintf(
		"DELETE FROM %s WHERE %s = ?",
		consts.DBChannelURLs,
		consts.QChanURLID,
	)

	if _, err := cs.q.Exec(query, channelURLID); err != nil {
		return fmt.Errorf("failed to delete channel URL ID %d: %w", channelURLID, err)
	}

	logger.Pl.S("Deleted channel URL ID %d", channelURLID)
	return nil
}

// ******************************** Private ***************************************************************************************

// channelURLExists returns true if the channel URL exists in the database.
func (cs *ChannelStore) channelURLExists(key, val string) bool {
	if err := validKey(key, consts.ValidChannelURLKeys); err != nil {
		logger.Pl.E(err.Error())
		return false
	}

	var count int
	//nolint:gosec // Key value validated above.
	query := fmt.Sprintf(
		"SELECT COUNT(1) FROM %s WHERE %s = ?",
		consts.DBChannelURLs,
		key,
	)

	if err := cs.q.QueryRow(query, val).Scan(&count); err != nil {
		logger.Pl.E("failed to check if channel URL exists with key=%s val=%s: %v", key, val, err)
		return false
	}

	return count > 0
}

// mergeSettings fills u's unset settings from ch, its channel's or profile's. Pausing isn't inherited, and filters and
// move ops are stacked from every level by stackLists.
func mergeSettings(u, ch *models.Settings) {
	if ch == nil {
		return
	}
	u.DownloadConcurrency = cmp.Or(u.DownloadConcurrency, ch.DownloadConcurrency)
	u.CookiesFromBrowser = cmp.Or(u.CookiesFromBrowser, ch.CookiesFromBrowser)
	u.CrawlFreq = cmp.Or(u.CrawlFreq, ch.CrawlFreq) // A blank field saves as 0.
	u.CrawlN = cmp.Or(u.CrawlN, ch.CrawlN)
	u.ExternalDownloader = cmp.Or(u.ExternalDownloader, ch.ExternalDownloader)
	u.ExternalDownloaderArgs = cmp.Or(u.ExternalDownloaderArgs, ch.ExternalDownloaderArgs)
	u.MaxFilesize = cmp.Or(u.MaxFilesize, ch.MaxFilesize)
	u.MaxResolution = cmp.Or(u.MaxResolution, ch.MaxResolution)
	u.Retries = cmp.Or(u.Retries, ch.Retries)
	u.UseGlobalCookies = inheritBool(u.UseGlobalCookies, ch.UseGlobalCookies)
	u.YtdlpOutputExt = cmp.Or(u.YtdlpOutputExt, ch.YtdlpOutputExt)
	u.YTDLPPreferredVideoCodecs = inheritSlice(u.YTDLPPreferredVideoCodecs, ch.YTDLPPreferredVideoCodecs)
	u.YTDLPPreferredAudioCodecs = inheritSlice(u.YTDLPPreferredAudioCodecs, ch.YTDLPPreferredAudioCodecs)
	u.ExtraYTDLPVideoArgs = cmp.Or(u.ExtraYTDLPVideoArgs, ch.ExtraYTDLPVideoArgs)
	u.ExtraYTDLPMetaArgs = cmp.Or(u.ExtraYTDLPMetaArgs, ch.ExtraYTDLPMetaArgs)
	u.ExtraYTDLPCrawlArgs = cmp.Or(u.ExtraYTDLPCrawlArgs, ch.ExtraYTDLPCrawlArgs)
	u.FilterFile = cmp.Or(u.FilterFile, ch.FilterFile)
	u.MetaFilterMoveOpFile = cmp.Or(u.MetaFilterMoveOpFile, ch.MetaFilterMoveOpFile)
	u.FromDate = cmp.Or(u.FromDate, ch.FromDate)
	u.ToDate = cmp.Or(u.ToDate, ch.ToDate)
	u.JSONDir = cmp.Or(u.JSONDir, ch.JSONDir)
	u.VideoDir = cmp.Or(u.VideoDir, ch.VideoDir)
	u.AutoDownload = inheritBool(u.AutoDownload, ch.AutoDownload)
}

// mergeMetarrArgs fills u's unset Metarr args from ch, its channel's or profile's. Op lists are stacked from every
// level by stackLists.
func mergeMetarrArgs(u, ch *models.MetarrArgs) {
	if ch == nil {
		return
	}
	u.OutputExt = cmp.Or(u.OutputExt, ch.OutputExt)
	u.PurgeOriginalVideo = inheritBool(u.PurgeOriginalVideo, ch.PurgeOriginalVideo)
	u.FilenameOpsFile = cmp.Or(u.FilenameOpsFile, ch.FilenameOpsFile)
	u.FilteredFilenameOpsFile = cmp.Or(u.FilteredFilenameOpsFile, ch.FilteredFilenameOpsFile)
	u.RenameStyle = cmp.Or(u.RenameStyle, ch.RenameStyle)
	u.MetaOpsFile = cmp.Or(u.MetaOpsFile, ch.MetaOpsFile)
	u.FilteredMetaOpsFile = cmp.Or(u.FilteredMetaOpsFile, ch.FilteredMetaOpsFile)
	u.WriteNFO = inheritBool(u.WriteNFO, ch.WriteNFO)
	u.OutputDir = cmp.Or(u.OutputDir, ch.OutputDir)
	u.MetaPurge = cmp.Or(u.MetaPurge, ch.MetaPurge)
	u.AutoPostProcess = inheritBool(u.AutoPostProcess, ch.AutoPostProcess)
	u.MetarrConcurrency = cmp.Or(u.MetarrConcurrency, ch.MetarrConcurrency)
	u.MaxCPU = cmp.Or(u.MaxCPU, ch.MaxCPU)
	u.MinFreeMem = cmp.Or(u.MinFreeMem, ch.MinFreeMem)
	u.TranscodeGPU = cmp.Or(u.TranscodeGPU, ch.TranscodeGPU)
	u.TranscodeGPUNode = cmp.Or(u.TranscodeGPUNode, ch.TranscodeGPUNode)
	u.TranscodeVideoCodecs = inheritSlice(u.TranscodeVideoCodecs, ch.TranscodeVideoCodecs)
	u.TranscodeAudioCodecs = inheritSlice(u.TranscodeAudioCodecs, ch.TranscodeAudioCodecs)
	u.TranscodeVideoArgs = inheritSlice(u.TranscodeVideoArgs, ch.TranscodeVideoArgs)
	u.TranscodeAudioArgs = inheritSlice(u.TranscodeAudioArgs, ch.TranscodeAudioArgs)
	u.ExtraFFmpegArgs = cmp.Or(u.ExtraFFmpegArgs, ch.ExtraFFmpegArgs)
	u.TranscodeMinSaving = cmp.Or(u.TranscodeMinSaving, ch.TranscodeMinSaving)
	u.TranscodeMinVMAF = cmp.Or(u.TranscodeMinVMAF, ch.TranscodeMinVMAF)
	u.TranscodeMinAvgVMAF = cmp.Or(u.TranscodeMinAvgVMAF, ch.TranscodeMinAvgVMAF)
}

// channelURLLevels returns the levels a channel URL's filters and op lists come from, farthest first: its channel's (set
// when it's loaded merged), bar the lists the URL replaces, then its profile's and its own.
func channelURLLevels(cu *models.ChannelURL, c *models.Channel) []models.SettingsLevel {
	own := ownLevel(cu.ChanURLSettings, cu.ChanURLMetarrArgs)
	levels := make([]models.SettingsLevel, 0, len(c.Levels)+2)
	for _, l := range c.Levels {
		levels = append(levels, models.SettingsLevel{
			Settings:   withoutReplacedSettings(own.Settings, l.Settings),
			MetarrArgs: withoutReplacedMetarrArgs(own.MetarrArgs, l.MetarrArgs),
		})
	}
	if cu.Profile != nil {
		levels = append(levels, models.SettingsLevel{Settings: cu.Profile.ProfileSettings, MetarrArgs: cu.Profile.ProfileMetarrArgs})
	}
	return append(levels, own)
}

// stackLists sets merged settings' filters and op lists from their levels, without the levels' files, which are read
// when the lists are used.
func stackLists(s *models.Settings, m *models.MetarrArgs, levels []models.SettingsLevel) {
	s.Filters = models.StackFilters(levels, nil)
	s.MetaFilterMoveOps = models.StackMoveOps(levels, nil)
	m.MetaOps = models.StackMetaOps(levels, nil)
	m.FilenameOps = models.StackFilenameOps(levels, nil)
	m.FilteredMetaOps = slices.Concat(models.FilteredMetaOpsByLevel(levels, nil)...)
	m.FilteredFilenameOps = slices.Concat(models.FilteredFilenameOpsByLevel(levels, nil)...)
}

// ownLevel returns a copy of settings and Metarr args as saved, empty where unset, before they're merged with others.
func ownLevel(s *models.Settings, m *models.MetarrArgs) models.SettingsLevel {
	own := models.SettingsLevel{Settings: &models.Settings{}, MetarrArgs: &models.MetarrArgs{}}
	if s != nil {
		sCopy := *s
		own.Settings = &sCopy
	}
	if m != nil {
		mCopy := *m
		own.MetarrArgs = &mCopy
	}
	return own
}

// withoutReplacedSettings returns a copy of parent without the lists u replaces, for u to inherit the rest.
func withoutReplacedSettings(u, parent *models.Settings) *models.Settings {
	if parent == nil {
		return nil
	}
	p := *parent
	if u.FiltersReplaceInherited {
		p.Filters = nil
		p.FilterFile = ""
	}
	if u.MoveOpsReplaceInherited {
		p.MetaFilterMoveOps = nil
		p.MetaFilterMoveOpFile = ""
	}
	return &p
}

// withoutReplacedMetarrArgs returns a copy of parent without the op lists u replaces, for u to inherit the rest.
func withoutReplacedMetarrArgs(u, parent *models.MetarrArgs) *models.MetarrArgs {
	if parent == nil {
		return nil
	}
	p := *parent
	if u.MetaOpsReplaceInherited {
		p.MetaOps = nil
		p.MetaOpsFile = ""
	}
	if u.FilteredMetaOpsReplaceInherited {
		p.FilteredMetaOps = nil
		p.FilteredMetaOpsFile = ""
	}
	if u.FilenameOpsReplaceInherited {
		p.FilenameOps = nil
		p.FilenameOpsFile = ""
	}
	if u.FilteredFilenameOpsReplaceInherited {
		p.FilteredFilenameOps = nil
		p.FilteredFilenameOpsFile = ""
	}
	return &p
}

// inheritSlice returns s, or a copy of parent if s is empty.
func inheritSlice[T any](s, parent []T) []T {
	if len(s) == 0 && len(parent) > 0 {
		return slices.Clone(parent)
	}
	return s
}

// inheritBool returns b, or a copy of parent if b is unset.
func inheritBool(b, parent *bool) *bool {
	if b == nil && parent != nil {
		v := *parent
		return &v
	}
	return b
}

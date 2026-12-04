// Package parsing performs parsing operations such as parsing template directives, and URLs.
package parsing

import (
	"cmp"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"tubarr/internal/models"

	"github.com/TubarrApp/gocommon/sharedconsts"
	"github.com/TubarrApp/gocommon/sharedparsing"
	"github.com/TubarrApp/gocommon/sharedtemplates"
)

// DirectoryParser holds the channel and channel URL, used for filling channel template tags.
type DirectoryParser struct {
	C       *models.Channel
	CU      *models.ChannelURL
	Tagging TubarrOrMetarrTags
}

// TubarrOrMetarrTags determines the desired tag type.
type TubarrOrMetarrTags int

// TubarrOrMetarrTags enums.
const (
	TubarrTags TubarrOrMetarrTags = iota
	AllTags
)

// NewDirectoryParser returns a directory parser model.
func NewDirectoryParser(c *models.Channel, cu *models.ChannelURL, tagType TubarrOrMetarrTags) (parseDir *DirectoryParser) {
	return &DirectoryParser{
		C:       c,
		CU:      cu,
		Tagging: tagType,
	}
}

// ParseDirectory returns the absolute path with template replacements, logged under name (e.g. "move ops file").
func (dp *DirectoryParser) ParseDirectory(dir string, name string) (parsedDir string, err error) {
	if dir == "" {
		return "", errors.New("directory sent in empty")
	}

	parsed := dir
	if strings.Contains(dir, sharedtemplates.OpenTag) {
		var err error

		parsed, err = dp.parseTemplate(dir)
		if err != nil {
			return "", fmt.Errorf("template parsing error: %w", err)
		}
	}

	// Abs also cleans, collapsing a "//" left by {{channel_url_output_directory}}'s trailing slash.
	if parsed, err = filepath.Abs(parsed); err != nil {
		return parsed, err
	}

	dp.C.Log().D(3, "Parsed %s as %q", name, parsed)
	return parsed, nil
}

// parseTemplate parses template options inside the directory string.
//
// Returns error if the desired data isn't present, to prevent unexpected results for the user.
func (dp *DirectoryParser) parseTemplate(dir string) (string, error) {
	if dp == nil {
		return dir, fmt.Errorf("directory parser sent in nil, not parsing template for %q", dir)
	}

	parts, stray := sharedtemplates.Split(dir)
	if stray {
		return "", fmt.Errorf("%q has a %q or %q outside a template tag", dir, sharedtemplates.OpenTag, sharedtemplates.CloseTag)
	}

	var b strings.Builder
	for _, p := range parts {
		if !p.IsTag {
			b.WriteString(p.Text)
			continue
		}

		// Check tag is not invalid.
		if name, _ := sharedtemplates.ParseTag(p.Text); dp.Tagging == TubarrTags {
			if _, ok := sharedtemplates.MetarrTemplateTags[name]; ok {
				return "", fmt.Errorf("cannot use Metarr tags for %q. Please avoid %v", dir, sharedtemplates.DescribeTags(sharedtemplates.MetarrTemplateTags))
			}
		}

		// Replacement string
		replacement, err := dp.replaceTemplateTags(p.Text)
		if err != nil {
			return "", err
		}
		b.WriteString(replacement)
	}
	return b.String(), nil
}

// FillChannelOutputDirectory fills {{channel_output_directory}} in a merged channel's Metarr output directory from its video directory.
func FillChannelOutputDirectory(c *models.Channel) {
	s := c.ChanSettings
	m := c.ChanMetarrArgs
	if s == nil || m == nil {
		return
	}
	m.OutputDir, _ = replaceOutputDirectoryTags(m.OutputDir, s.VideoDir, "")
}

// FillChannelURLOutputDirectory fills the output directory tags in a merged channel URL's Metarr output directory.
func FillChannelURLOutputDirectory(cu *models.ChannelURL, c *models.Channel) {
	s := cu.ChanURLSettings
	m := cu.ChanURLMetarrArgs
	if s == nil || m == nil {
		return
	}
	m.OutputDir, _ = replaceOutputDirectoryTags(m.OutputDir, outputOrVideoDir(c.ChanMetarrArgs, c.ChanSettings), s.VideoDir)
}

// FillOutputDirectoryTags fills a move op or Download As directory, reporting whether every output directory tag in it had a directory to fill from.
func FillOutputDirectoryTags(dir string, cu *models.ChannelURL, c *models.Channel) (filled string, allFilled bool) {
	var channelDir, channelURLDir string
	if c != nil {
		channelDir = outputOrVideoDir(c.ChanMetarrArgs, c.ChanSettings)
	}
	if cu != nil {
		channelURLDir = outputOrVideoDir(cu.ChanURLMetarrArgs, cu.ChanURLSettings)
	}
	return replaceOutputDirectoryTags(dir, channelDir, channelURLDir)
}

// outputOrVideoDir returns the Metarr output directory if there is one, else the video directory.
func outputOrVideoDir(m *models.MetarrArgs, s *models.Settings) string {
	var outputDir, videoDir string
	if m != nil {
		outputDir = m.OutputDir
	}
	if s != nil {
		videoDir = s.VideoDir
	}
	return cmp.Or(outputDir, videoDir)
}

// replaceOutputDirectoryTags swaps each output directory tag in dir for its directory, reporting false if any had none and stayed in place.
func replaceOutputDirectoryTags(dir, channelDir, channelURLDir string) (filled string, allFilled bool) {
	var b strings.Builder
	allFilled = true

	parts, _ := sharedtemplates.Split(dir)
	for _, p := range parts {
		if !p.IsTag {
			b.WriteString(p.Text)
			continue
		}

		name, _ := sharedtemplates.ParseTag(p.Text)
		switch {
		case name == sharedtemplates.ChannelOutputDirectory && channelDir != "":
			b.WriteString(channelDir)

		case name == sharedtemplates.ChannelURLOutputDirectory && channelURLDir != "":
			b.WriteString(channelURLDir)

		default:
			if name == sharedtemplates.ChannelOutputDirectory || name == sharedtemplates.ChannelURLOutputDirectory {
				allFilled = false
			}
			b.WriteString(sharedtemplates.OpenTag + p.Text + sharedtemplates.CloseTag)
		}
	}

	return b.String(), allFilled
}

// replaceTemplateTags makes template replacements in the directory string.
func (dp *DirectoryParser) replaceTemplateTags(tag string) (string, error) {
	name, directive := sharedtemplates.ParseTag(tag)
	if directive != "" && !sharedtemplates.ValidTag(tag, sharedtemplates.AllTemplatesMap) {
		return "", fmt.Errorf("tag %q detected as invalid, supported tags: %v", tag, sharedtemplates.DescribeTags(sharedtemplates.AllTemplatesMap))
	}

	// Metarr tags are left for Metarr to fill.
	if _, ok := sharedtemplates.MetarrTemplateTags[name]; ok {
		if _, err := exec.LookPath(sharedconsts.ProgramMetarr); err != nil {
			return "", fmt.Errorf("templating: tag %q detected as Metarr tag but Metarr $PATH not valid: %w", tag, err)
		}
		if directive != "" {
			name += ":" + directive
		}
		return sharedtemplates.OpenTag + name + sharedtemplates.CloseTag, nil
	}

	value, err := channelTagValue(name, dp.C, dp.CU)
	if err != nil {
		return "", err
	}

	// One directory level, e.g. "AC/DC" can't nest and ".." can't climb out.
	if value = sharedparsing.SanitizePathComponent(value, sharedconsts.MaxNameBytes); value == "" {
		return "", fmt.Errorf("templating: %q is empty once made safe for a path", tag)
	}
	return value, nil
}

// channelTagValue returns the channel's value for a channel tag, e.g. its name for "channel_name".
func channelTagValue(name string, c *models.Channel, cu *models.ChannelURL) (string, error) {
	var value string
	switch name {
	case sharedtemplates.ChannelID:
		if c == nil { // Removed c.ID == 0 error. Unexpected, but 0 is a valid character for a rename.
			return "", errors.New("templating: channel sent in nil")
		}
		value = strconv.FormatInt(c.ID, 10)

	case sharedtemplates.ChannelName:
		if c == nil || c.Name == "" {
			return "", errors.New("templating: channel name empty")
		}
		value = c.Name

	case sharedtemplates.ChannelURL:
		if cu == nil || cu.URL == "" {
			return "", errors.New("templating: channel URL empty")
		}
		value = sharedparsing.StripURLScheme(cu.URL)

	// The URL's name, or the URL itself if it has none.
	case sharedtemplates.ChannelURLName:
		if cu == nil || cu.URL == "" {
			return "", errors.New("templating: channel URL empty")
		}
		value = cmp.Or(cu.Name, sharedparsing.StripURLScheme(cu.URL))

	// Only left in place when there's no directory to fill it from.
	case sharedtemplates.ChannelOutputDirectory, sharedtemplates.ChannelURLOutputDirectory:
		return "", fmt.Errorf("templating: no directory to fill %q from", name)

	default:
		return "", fmt.Errorf("tag %q detected as invalid", name)
	}
	return value, nil
}

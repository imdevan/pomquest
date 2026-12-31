package domain

import (
	"os"
	"path/filepath"
)

// Config describes the resolved configuration.
type Config struct {
	Editor               string `toml:"editor"`
	Primary              string `toml:"primary"`
	Secondary            string `toml:"secondary"`
	Headings             string `toml:"headings"`
	Text                 string `toml:"text"`
	TextHighlight        string `toml:"text_highlight"`
	DescriptionHighlight string `toml:"description_highlight"`
	Tags                 string `toml:"tags"`
	Flags                string `toml:"flags"`
	Muted                string `toml:"muted"`
	Accent               string `toml:"accent"`
	Border               string `toml:"border"`
	InteractiveDefault   bool   `toml:"interactive_default"`
	ListSpacing          string `toml:"list_spacing"`
	CharDelay            int    `toml:"char_delay"`
	UpdateTmuxWindow     bool   `toml:"update_tmux_window"`
	TmuxProgressBar      bool   `toml:"tmux_progress_bar"`
	TmuxInverted         bool   `toml:"tmux_inverted"`
	// Alarm turns the quest and rest alarms on or off.
	Alarm bool `toml:"alarm"`
	// QuestAlarm and RestAlarm are a sound file, or a folder to pick a random
	// sound from. Empty rings the terminal bell.
	QuestAlarm string `toml:"quest_alarm"`
	RestAlarm  string `toml:"rest_alarm"`
	// Timers come from the --time flag, never from the config file. The rest
	// lengths are for the rests offered at the end of a chapter.
	Timers Timers `toml:"-"`
}

// DefaultConfig returns the default configuration values.
func DefaultConfig() Config {
	return Config{
		Editor:               "nvim",
		Headings:             "15",
		Primary:              "02",
		Secondary:            "06",
		Text:                 "07",
		TextHighlight:        "06",
		DescriptionHighlight: "05",
		Tags:                 "13",
		Flags:                "12",
		Muted:                "08",
		Accent:               "13",
		Border:               "08",
		InteractiveDefault:   true,
		ListSpacing:          "space",
		CharDelay:            20,
		UpdateTmuxWindow:     true,
		TmuxProgressBar:      true,
		TmuxInverted:         false,
		Alarm:                true,
	}
}

func xdgHome(envKey, fallbackSuffix string) string {
	if value := os.Getenv(envKey); value != "" {
		return value
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, fallbackSuffix)
}

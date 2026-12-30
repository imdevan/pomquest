package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/pomquest/internal/utils"
)

func TestSetString(t *testing.T) {
	for name, tc := range map[string]struct{ in, want string }{
		"empty file":     {"", "quest_alarm = '/a b.mp3'\n"},
		"append":         {"# hi\neditor = \"vim\"", "# hi\neditor = \"vim\"\nquest_alarm = '/a b.mp3'\n"},
		"replace":        {"quest_alarm = \"x\"\n# keep\n", "quest_alarm = '/a b.mp3'\n# keep\n"},
		"below default":  {"# quest_alarm = \"\"\n# z\n", "# quest_alarm = \"\"\nquest_alarm = '/a b.mp3'\n# z\n"},
		"before a table": {"a = 1\n[t]\nquest_alarm = 'no'\n", "a = 1\nquest_alarm = '/a b.mp3'\n[t]\nquest_alarm = 'no'\n"},
	} {
		got, err := setString(tc.in, "quest_alarm", "/a b.mp3")
		if err != nil || got != tc.want {
			t.Errorf("%s: got %q (%v), want %q", name, got, err, tc.want)
		}
	}
	if _, err := setString("quest_alarm = \"\"\"a\nb\"\"\"\n", "quest_alarm", "x"); err == nil {
		t.Error("expected an error instead of corrupting a multi-line value")
	}
}

func TestSaveStringPicksTheFileInEffect(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "config"))
	m := NewManager(root)
	const odd = `/it's "odd" \ $x.mp3`

	// Nothing exists yet: creates the global config.
	if err := m.SaveString("", "quest_alarm", odd); err != nil {
		t.Fatal(err)
	}
	cfg, err := m.Load()
	if err != nil || cfg.QuestAlarm != odd {
		t.Fatalf("got %q (%v)", cfg.QuestAlarm, err)
	}

	// A local config that sets the key wins over the global one.
	local := utils.ConfigPathLocal(root)
	if err := os.MkdirAll(filepath.Dir(local), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(local, []byte("rest_alarm = 'old'\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := m.SaveString("", "rest_alarm", "/new"); err != nil {
		t.Fatal(err)
	}
	if cfg, err = m.Load(); err != nil || cfg.RestAlarm != "/new" || cfg.QuestAlarm != odd {
		t.Fatalf("got %q, %q (%v)", cfg.RestAlarm, cfg.QuestAlarm, err)
	}

	// --config writes to that file.
	override := filepath.Join(root, "other.toml")
	if err := m.SaveString(override, "quest_alarm", "/o"); err != nil {
		t.Fatal(err)
	}
	if cfg, err = m.LoadWithOverride(override); err != nil || cfg.QuestAlarm != "/o" {
		t.Fatalf("got %q (%v)", cfg.QuestAlarm, err)
	}
}

package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/pelletier/go-toml/v2"

	"github.com/pomquest/internal/utils"
)

// SaveString sets one top-level string option in the config file, leaving the
// rest of the file (comments included) as it is. It writes to override if
// given, else to the local config if that already sets the key, since it would
// win over the global one, else to the global config.
func (m *ManagerImpl) SaveString(override, key, value string) error {
	path := strings.TrimSpace(override)
	if path == "" {
		path = utils.ConfigPathGlobal()
		local := utils.ConfigPathLocal(m.cwd)
		if data, err := os.ReadFile(local); err == nil {
			var values map[string]any
			if toml.Unmarshal(data, &values) == nil && values[key] != nil {
				path = local
			}
		}
	}

	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	updated, err := setString(string(data), key, value)
	if err != nil {
		return fmt.Errorf("update %s: %w", path, err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(updated), 0o644)
}

var tableHeader = regexp.MustCompile(`^\s*\[`)

// setString returns the TOML content with a top-level string key set. An
// existing line is replaced; otherwise the key goes below its commented-out
// default, or at the end of the top-level section.
func setString(content, key, value string) (string, error) {
	encoded, err := toml.Marshal(map[string]string{key: value})
	if err != nil {
		return "", err
	}
	line := strings.TrimSuffix(string(encoded), "\n")
	assignment := regexp.MustCompile(`^\s*` + regexp.QuoteMeta(key) + `\s*=`)
	commented := regexp.MustCompile(`^\s*#\s*` + regexp.QuoteMeta(key) + `\s*=`)

	var lines []string
	if content != "" {
		lines = strings.Split(strings.TrimSuffix(content, "\n"), "\n")
	}
	insertAt, replaceAt, commentAt := len(lines), -1, -1
	for i, l := range lines {
		if tableHeader.MatchString(l) {
			insertAt = i
			break
		}
		if assignment.MatchString(l) {
			replaceAt = i
			break
		}
		if commented.MatchString(l) {
			commentAt = i
		}
	}
	switch {
	case replaceAt >= 0:
		lines[replaceAt] = line
	case commentAt >= 0:
		lines = append(lines[:commentAt+1], append([]string{line}, lines[commentAt+1:]...)...)
	default:
		lines = append(lines[:insertAt], append([]string{line}, lines[insertAt:]...)...)
	}
	updated := strings.Join(lines, "\n") + "\n"

	// Line editing can't handle every TOML layout (such as multi-line values),
	// so refuse to write anything that doesn't read back as intended.
	var check map[string]any
	if err := toml.Unmarshal([]byte(updated), &check); err != nil {
		return "", err
	}
	if check[key] != value {
		return "", fmt.Errorf("could not set %s", key)
	}
	return updated, nil
}

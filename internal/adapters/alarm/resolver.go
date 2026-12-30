// Package alarm resolves alarm sound settings and plays them.
package alarm

import (
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// audioExtensions lists the file types offered and picked as alarm sounds.
var audioExtensions = []string{".mp3", ".wav", ".ogg", ".oga", ".flac", ".aac", ".m4a", ".opus"}

// Extensions returns the supported audio file extensions, lowercase with a dot.
func Extensions() []string {
	return slices.Clone(audioExtensions)
}

// IsAudioFile reports whether name has a supported audio extension.
func IsAudioFile(name string) bool {
	return slices.Contains(audioExtensions, strings.ToLower(filepath.Ext(name)))
}

// Resolve turns an alarm setting into the sound file to play. The setting is
// a file, or a folder from which a random audio file is picked. It returns ""
// (ring the terminal bell) when the setting is empty, the path is missing, or
// the folder holds no audio.
func Resolve(setting string) string {
	path := ExpandPath(setting)
	if path == "" {
		return ""
	}
	info, err := os.Stat(path)
	if err != nil {
		return ""
	}
	if !info.IsDir() {
		return path
	}
	files := AudioFiles(path)
	if len(files) == 0 {
		return ""
	}
	return files[rand.IntN(len(files))]
}

// AudioFiles returns the audio files directly inside dir.
func AudioFiles(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() && IsAudioFile(e.Name()) {
			out = append(out, filepath.Join(dir, e.Name()))
		}
	}
	return out
}

// ExpandPath expands a leading ~ and environment variables, and makes the path
// absolute. A path that exists as written is not expanded, so names containing
// "$" keep working.
func ExpandPath(value string) string {
	path := strings.TrimSpace(value)
	if path == "" {
		return ""
	}
	if _, err := os.Stat(path); err != nil {
		path = os.ExpandEnv(path)
		if path == "~" || strings.HasPrefix(path, "~/") {
			if home, err := os.UserHomeDir(); err == nil {
				path = filepath.Join(home, path[1:])
			}
		}
	}
	if abs, err := filepath.Abs(path); err == nil {
		return abs
	}
	return path
}

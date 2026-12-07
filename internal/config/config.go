package config

import (
	"fmt"
	"path/filepath"
	"strings"
)

// Load reads APP_* values through lookup over defaults; the standard-library variant reads no files.
// APP_PRACTICE_DIR sets the practice workspace (default $HOME/katas; a leading ~/ expands to $HOME).
func Load(filename string, lookup func(string) (string, bool)) (Settings, error) {
	if filename != "" {
		return Settings{}, fmt.Errorf("configuration file %q is not supported; set APP_* environment variables instead", filename)
	}
	home, _ := lookup("HOME")
	var s Settings
	if home != "" {
		s.PracticeDir = filepath.Join(home, defaultPracticeDir)
	}
	if value, ok := lookup("APP_PRACTICE_DIR"); ok {
		s.PracticeDir = value
		if rest, ok := strings.CutPrefix(value, "~/"); ok && home != "" {
			s.PracticeDir = filepath.Join(home, rest)
		}
	}
	return s, s.validate()
}

package config

import "fmt"

// Load reads APP_* values through lookup over defaults; the standard-library variant reads no files.
// APP_PRACTICE_DIR sets the practice workspace (default "practice", relative to the working directory).
func Load(filename string, lookup func(string) (string, bool)) (Settings, error) {
	if filename != "" {
		return Settings{}, fmt.Errorf("configuration file %q is not supported; set APP_* environment variables instead", filename)
	}
	s := Settings{PracticeDir: defaultPracticeDir}
	if value, ok := lookup("APP_PRACTICE_DIR"); ok {
		s.PracticeDir = value
	}
	return s, s.validate()
}

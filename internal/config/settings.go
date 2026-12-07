// Package config loads the application's runtime settings.
package config

import "errors"

const defaultPracticeDir = "practice"

// Settings holds the application's runtime configuration.
type Settings struct {
	PracticeDir string
}

func (s Settings) validate() error {
	if s.PracticeDir == "" {
		return errors.New("APP_PRACTICE_DIR must not be empty")
	}
	return nil
}

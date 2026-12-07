package config

import "testing"

func env(values map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		value, ok := values[key]
		return value, ok
	}
}

func TestDefaults(t *testing.T) {
	got, err := Load("", env(map[string]string{"HOME": "/home/me"}))
	if err != nil {
		t.Fatal(err)
	}
	if got.PracticeDir != "/home/me/katas" {
		t.Fatalf("practice dir = %q", got.PracticeDir)
	}
	if _, err := Load("", env(nil)); err == nil {
		t.Fatal("no HOME and no APP_PRACTICE_DIR accepted")
	}
}

func TestTildeExpansion(t *testing.T) {
	got, err := Load("", env(map[string]string{"HOME": "/home/me", "APP_PRACTICE_DIR": "~/drills"}))
	if err != nil || got.PracticeDir != "/home/me/drills" {
		t.Fatalf("practice dir = %q, %v", got.PracticeDir, err)
	}
	got, err = Load("", env(map[string]string{"APP_PRACTICE_DIR": "~/drills"}))
	if err != nil || got.PracticeDir != "~/drills" {
		t.Fatalf("without HOME = %q, %v", got.PracticeDir, err)
	}
}

func TestEnvironmentOverridesDefaults(t *testing.T) {
	got, err := Load("", env(map[string]string{"APP_PRACTICE_DIR": "/tmp/katas"}))
	if err != nil {
		t.Fatal(err)
	}
	if got.PracticeDir != "/tmp/katas" {
		t.Fatalf("practice dir = %q", got.PracticeDir)
	}
}

func TestEmptyPracticeDir(t *testing.T) {
	if _, err := Load("", env(map[string]string{"APP_PRACTICE_DIR": ""})); err == nil {
		t.Fatal("empty practice dir accepted")
	}
}

func TestConfigFileUnsupported(t *testing.T) {
	if _, err := Load("app.yaml", env(nil)); err == nil {
		t.Fatal("standard-library settings accepted a file")
	}
}

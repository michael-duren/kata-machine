package practice

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/michael-duren/kata-machine/internal/katas"
)

func pick(t *testing.T, ids ...string) []katas.Kata {
	t.Helper()
	var out []katas.Kata
	for _, id := range ids {
		k, ok := katas.Find(id)
		if !ok {
			t.Fatalf("unknown kata %s", id)
		}
		out = append(out, k)
	}
	return out
}

func TestCreateAndLoad(t *testing.T) {
	root := filepath.Join(t.TempDir(), "practice")
	now := time.Date(2026, 12, 6, 9, 0, 0, 0, time.UTC)
	day, err := Create(root, pick(t, "graph-bfs", "union-find"), true, now)
	if err != nil {
		t.Fatal(err)
	}
	if day.Number != 1 || day.Dir != filepath.Join(root, "day1") {
		t.Fatalf("day = %+v", day)
	}
	for _, f := range []string{"go.mod", "day1/kata.json", "day1/graphbfs/graphbfs.go", "day1/graphbfs/graphbfs_test.go", "day1/unionfind/unionfind.go"} {
		if _, err := os.Stat(filepath.Join(root, f)); err != nil {
			t.Errorf("missing %s: %v", f, err)
		}
	}
	stub, err := os.ReadFile(filepath.Join(root, "day1/unionfind/unionfind.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(stub), "TODO: implement") || strings.Contains(string(stub), "parent []int") {
		t.Errorf("unionfind stub looks wrong:\n%s", stub)
	}

	second, err := Create(root, pick(t, "kmp"), false, now.Add(24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if second.Number != 2 {
		t.Fatalf("second day number = %d", second.Number)
	}
	latest, err := Latest(root)
	if err != nil {
		t.Fatal(err)
	}
	if latest.Number != 2 || !latest.Started.Equal(now.Add(24*time.Hour)) || !slices.Equal(latest.Katas, []string{"kmp"}) {
		t.Fatalf("latest = %+v", latest)
	}
	first, err := Load(root, 1)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(first.Katas, []string{"graph-bfs", "union-find"}) {
		t.Fatalf("first katas = %v", first.Katas)
	}
	if got := first.Pattern(); got != "./day1/..." {
		t.Errorf("Pattern = %q", got)
	}
	if got := first.Package(pick(t, "graph-bfs")[0]); got != "./day1/graphbfs" {
		t.Errorf("Package = %q", got)
	}
}

func TestExistingModuleKept(t *testing.T) {
	root := t.TempDir()
	custom := []byte("module mine\n\ngo 1.27\n")
	if err := os.WriteFile(filepath.Join(root, "go.mod"), custom, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "day7"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "dayX"), 0o755); err != nil {
		t.Fatal(err)
	}
	day, err := Create(root, pick(t, "bits"), true, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if day.Number != 8 {
		t.Fatalf("day number = %d; want 8", day.Number)
	}
	got, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil || string(got) != string(custom) {
		t.Fatalf("go.mod overwritten: %q, %v", got, err)
	}
}

func TestErrors(t *testing.T) {
	root := t.TempDir()
	if _, err := Latest(root); !errors.Is(err, ErrNoDays) {
		t.Fatalf("Latest on empty = %v", err)
	}
	if _, err := Latest(filepath.Join(root, "missing")); !errors.Is(err, ErrNoDays) {
		t.Fatalf("Latest on missing root = %v", err)
	}
	if _, err := Load(root, 3); err == nil || !strings.Contains(err.Error(), "day 3") {
		t.Fatalf("Load missing day = %v", err)
	}
	if _, err := Create(root, nil, true, time.Now()); err == nil {
		t.Fatal("Create with no katas succeeded")
	}
	if err := os.MkdirAll(filepath.Join(root, "day1"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "day1", "kata.json"), []byte("{bad"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(root, 1); err == nil {
		t.Fatal("Load accepted corrupt metadata")
	}
	file := filepath.Join(root, "file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Create(file, pick(t, "bits"), true, time.Now()); err == nil {
		t.Fatal("Create under a regular file succeeded")
	}
}

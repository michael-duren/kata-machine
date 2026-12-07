// Package practice manages the on-disk workspace: a standalone Go module holding numbered day directories of katas.
package practice

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"time"

	"github.com/michael-duren/kata-machine/internal/katas"
)

const (
	metaFile  = "kata.json"
	goModFile = "go.mod"
	goMod     = "module practice\n\ngo 1.26\n"
)

var dayPattern = regexp.MustCompile(`^day(\d+)$`)

// ErrNoDays reports a workspace without any day directories yet.
var ErrNoDays = errors.New("no practice days yet; run `kata-machine new` first")

// Day is one practice session directory.
type Day struct {
	Number  int       `json:"-"`
	Dir     string    `json:"-"`
	Started time.Time `json:"started"`
	Katas   []string  `json:"katas"`
}

// Create writes the next day directory under root with a stub and test per kata; hints keeps "Template:" notes.
// It also creates root and its go.mod when missing, so `go test` works there without touching the main module.
func Create(root string, ks []katas.Kata, hints bool, now time.Time) (Day, error) {
	if len(ks) == 0 {
		return Day{}, errors.New("no katas selected")
	}
	if err := ensureModule(root); err != nil {
		return Day{}, err
	}
	numbers, err := dayNumbers(root)
	if err != nil {
		return Day{}, err
	}
	n := 1
	if len(numbers) > 0 {
		n = numbers[len(numbers)-1] + 1
	}
	day := Day{Number: n, Dir: filepath.Join(root, dayName(n)), Started: now}
	for _, k := range ks {
		if err := writeKata(day.Dir, k, hints); err != nil {
			return Day{}, err
		}
		day.Katas = append(day.Katas, k.ID)
	}
	meta, err := json.MarshalIndent(day, "", "  ")
	if err != nil {
		return Day{}, err
	}
	if err := os.WriteFile(filepath.Join(day.Dir, metaFile), append(meta, '\n'), 0o644); err != nil {
		return Day{}, err
	}
	return day, nil
}

// Latest returns the highest-numbered day under root, or ErrNoDays.
func Latest(root string) (Day, error) {
	numbers, err := dayNumbers(root)
	if err != nil {
		return Day{}, err
	}
	if len(numbers) == 0 {
		return Day{}, ErrNoDays
	}
	return Load(root, numbers[len(numbers)-1])
}

// Load reads day n under root.
func Load(root string, n int) (Day, error) {
	day := Day{Number: n, Dir: filepath.Join(root, dayName(n))}
	b, err := os.ReadFile(filepath.Join(day.Dir, metaFile))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return Day{}, fmt.Errorf("day %d not found in %s", n, root)
		}
		return Day{}, err
	}
	if err := json.Unmarshal(b, &day); err != nil {
		return Day{}, fmt.Errorf("read %s: %w", filepath.Join(day.Dir, metaFile), err)
	}
	return day, nil
}

// Package returns the relative package pattern for kata id inside the day, for use with `go test` from root.
func (d Day) Package(k katas.Kata) string {
	return "./" + dayName(d.Number) + "/" + k.Pkg
}

// Pattern returns the relative package pattern for every kata in the day.
func (d Day) Pattern() string {
	return "./" + dayName(d.Number) + "/..."
}

func dayName(n int) string {
	return "day" + strconv.Itoa(n)
}

func ensureModule(root string) error {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return err
	}
	path := filepath.Join(root, goModFile)
	if _, err := os.Stat(path); err == nil {
		return nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return os.WriteFile(path, []byte(goMod), 0o644)
}

func dayNumbers(root string) ([]int, error) {
	entries, err := os.ReadDir(root)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []int
	for _, e := range entries {
		m := dayPattern.FindStringSubmatch(e.Name())
		if !e.IsDir() || m == nil {
			continue
		}
		n, err := strconv.Atoi(m[1])
		if err == nil {
			out = append(out, n)
		}
	}
	slices.Sort(out)
	return out, nil
}

func writeKata(dayDir string, k katas.Kata, hints bool) error {
	stub, err := k.Stub(hints)
	if err != nil {
		return err
	}
	test, err := k.Test()
	if err != nil {
		return err
	}
	dir := filepath.Join(dayDir, k.Pkg)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, k.Pkg+".go"), stub, 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, k.Pkg+"_test.go"), test, 0o644)
}

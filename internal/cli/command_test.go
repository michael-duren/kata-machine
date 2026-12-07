package cli

import (
	"bytes"
	"context"
	"errors"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/michael-duren/kata-machine/internal/katas"
	"github.com/michael-duren/kata-machine/internal/practice"
)

type call struct {
	dir  string
	name string
	args []string
}

type harness struct {
	out   bytes.Buffer
	root  string
	now   time.Time
	calls []call
	fail  error
}

func newHarness(t *testing.T) *harness {
	return &harness{root: filepath.Join(t.TempDir(), "practice"), now: time.Date(2026, 12, 6, 9, 0, 0, 0, time.UTC)}
}

func (h *harness) env() Env {
	return Env{
		Out:  &h.out,
		Root: h.root,
		Now:  func() time.Time { return h.now },
		Rand: rand.New(rand.NewPCG(1, 2)),
		Exec: func(_ context.Context, dir string, out io.Writer, name string, args ...string) error {
			h.calls = append(h.calls, call{dir, name, args})
			_, _ = io.WriteString(out, "fake go test output\n")
			return h.fail
		},
	}
}

func (h *harness) run(t *testing.T, args ...string) error {
	t.Helper()
	h.out.Reset()
	return Run(t.Context(), args, h.env())
}

func TestList(t *testing.T) {
	h := newHarness(t)
	if err := h.run(t, "list"); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"graphs", "union-find", "dynamic-programming", "edit-distance"} {
		if !strings.Contains(h.out.String(), want) {
			t.Errorf("list output missing %q", want)
		}
	}
	if err := h.run(t, "list", "-c", "heap"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(h.out.String(), "median-stream") || strings.Contains(h.out.String(), "dijkstra") {
		t.Errorf("filtered list = %s", h.out.String())
	}
	if err := h.run(t, "list", "-c", "bogus"); err == nil {
		t.Fatal("unknown category accepted")
	}
}

func TestNewAll(t *testing.T) {
	h := newHarness(t)
	if err := h.run(t, "new"); err != nil {
		t.Fatal(err)
	}
	day, err := practice.Latest(h.root)
	if err != nil {
		t.Fatal(err)
	}
	if len(day.Katas) != len(katas.All()) {
		t.Fatalf("day has %d katas; want all %d", len(day.Katas), len(katas.All()))
	}
	if !strings.Contains(h.out.String(), "Created day 1") {
		t.Errorf("output = %s", h.out.String())
	}
}

func TestNewSelection(t *testing.T) {
	h := newHarness(t)
	if err := h.run(t, "new", "-c", "heap", "dijkstra", "minheap"); err != nil {
		t.Fatal(err)
	}
	day, err := practice.Latest(h.root)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"min-heap", "top-k", "merge-k-sorted", "median-stream", "dijkstra"}
	if !slices.Equal(day.Katas, want) {
		t.Fatalf("katas = %v; want %v", day.Katas, want)
	}
}

func TestNewRandomNoHints(t *testing.T) {
	h := newHarness(t)
	if err := h.run(t, "new", "-n", "3", "--no-hints", "-c", "graphs"); err != nil {
		t.Fatal(err)
	}
	day, err := practice.Latest(h.root)
	if err != nil {
		t.Fatal(err)
	}
	if len(day.Katas) != 3 {
		t.Fatalf("random pick gave %v", day.Katas)
	}
	for _, id := range day.Katas {
		k, _ := katas.Find(id)
		if k.Category != "graphs" {
			t.Errorf("random pick %s outside category", id)
		}
		stub, err := os.ReadFile(filepath.Join(day.Dir, k.Pkg, k.Pkg+".go"))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(stub), "Template:") {
			t.Errorf("%s stub kept hints", id)
		}
	}
}

func TestNewErrors(t *testing.T) {
	h := newHarness(t)
	for _, args := range [][]string{{"new", "nope"}, {"new", "-c", "nope"}, {"new", "-n", "-1"}} {
		if err := h.run(t, args...); err == nil {
			t.Errorf("%v accepted", args)
		}
	}
	if _, err := practice.Latest(h.root); !errors.Is(err, practice.ErrNoDays) {
		t.Fatalf("failed commands created a day: %v", err)
	}
}

func TestTest(t *testing.T) {
	h := newHarness(t)
	if err := h.run(t, "test"); !errors.Is(err, practice.ErrNoDays) {
		t.Fatalf("test before new = %v", err)
	}
	if err := h.run(t, "new", "kmp", "trie"); err != nil {
		t.Fatal(err)
	}
	h.now = h.now.Add(90 * time.Second)
	if err := h.run(t, "test"); err != nil {
		t.Fatal(err)
	}
	last := h.calls[len(h.calls)-1]
	if last.dir != h.root || last.name != "go" || !slices.Equal(last.args, []string{"test", "-count=1", "./day1/..."}) {
		t.Fatalf("exec = %+v", last)
	}
	if !strings.Contains(h.out.String(), "fake go test output") || !strings.Contains(h.out.String(), "1m30s since start") {
		t.Errorf("output = %s", h.out.String())
	}
	if err := h.run(t, "test", "-v", "-d", "1", "trie"); err != nil {
		t.Fatal(err)
	}
	last = h.calls[len(h.calls)-1]
	if !slices.Equal(last.args, []string{"test", "-count=1", "-v", "./day1/trie"}) {
		t.Fatalf("exec args = %v", last.args)
	}
}

func TestTestErrors(t *testing.T) {
	h := newHarness(t)
	if err := h.run(t, "new", "kmp"); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"test", "trie"}, {"test", "nope"}, {"test", "-d", "9"}, {"test", "-d", "-1"}} {
		if err := h.run(t, args...); err == nil {
			t.Errorf("%v accepted", args)
		}
	}
	h.fail = errors.New("exit status 1")
	err := h.run(t, "test")
	if err == nil || !errors.Is(err, h.fail) || !strings.Contains(err.Error(), "tests failed") {
		t.Fatalf("failing tests = %v", err)
	}
	if !strings.Contains(h.out.String(), "since start") {
		t.Errorf("elapsed not reported on failure: %s", h.out.String())
	}
}

func TestSolution(t *testing.T) {
	h := newHarness(t)
	if err := h.run(t, "solution", "union-find"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(h.out.String(), "func (uf *UnionFind) Find(x int) int") {
		t.Errorf("solution output = %s", h.out.String())
	}
	if err := h.run(t, "solution", "nope"); err == nil {
		t.Fatal("unknown kata accepted")
	}
	if err := h.run(t, "solution"); err == nil {
		t.Fatal("missing argument accepted")
	}
}

func TestHelpAndUnknown(t *testing.T) {
	h := newHarness(t)
	for _, args := range [][]string{{"--help"}, {"help"}, {}} {
		if err := h.run(t, args...); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		for _, want := range []string{"new", "test", "list", "solution"} {
			if !strings.Contains(h.out.String(), want) {
				t.Fatalf("%v: help missing %q", args, want)
			}
		}
	}
	for _, args := range [][]string{{"bogus"}, {"--bogus"}, {"list", "extra"}} {
		if err := h.run(t, args...); err == nil {
			t.Errorf("%v accepted", args)
		}
	}
}

func TestCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var out bytes.Buffer
	err := Exec(ctx, t.TempDir(), &out, "go", "version")
	if err == nil {
		t.Fatal("Exec ran with a cancelled context")
	}
}

func TestExec(t *testing.T) {
	var out bytes.Buffer
	if err := Exec(t.Context(), t.TempDir(), &out, "go", "env", "GOVERSION"); err != nil {
		t.Skipf("go tool unavailable: %v", err)
	}
	if !strings.HasPrefix(out.String(), "go") {
		t.Fatalf("output = %q", out.String())
	}
	if err := Exec(t.Context(), t.TempDir(), &out, "go", "definitely-not-a-command"); err == nil {
		t.Fatal("failing command reported success")
	}
}

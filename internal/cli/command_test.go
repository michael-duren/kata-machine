package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/michael-duren/kata-machine/internal/katas"
	"github.com/michael-duren/kata-machine/internal/practice"
)

type harness struct {
	out  bytes.Buffer
	root string
	now  time.Time
	pass map[string]bool
	err  error
}

func newHarness(t *testing.T) *harness {
	return &harness{
		root: filepath.Join(t.TempDir(), "practice"),
		now:  time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC),
		pass: map[string]bool{},
	}
}

func (h *harness) env() Env {
	return Env{
		Out:  &h.out,
		Root: h.root,
		Now:  func() time.Time { return h.now },
		Intn: func(int) int { return 0 },
		Run: func(_ context.Context, _ string, out io.Writer, _ string, args ...string) error {
			if h.err != nil {
				return h.err
			}
			failed := false
			for _, a := range args {
				if pkg, ok := strings.CutPrefix(a, "./"); ok {
					if h.pass[pkg] {
						_, _ = fmt.Fprintf(out, "ok  \tpractice/%s\t0.001s\n", pkg)
					} else {
						_, _ = fmt.Fprintf(out, "FAIL\tpractice/%s\t0.001s\n", pkg)
						failed = true
					}
				}
			}
			if failed {
				return &exec.ExitError{}
			}
			return nil
		},
	}
}

func (h *harness) run(t *testing.T, args ...string) error {
	t.Helper()
	h.out.Reset()
	return Run(t.Context(), args, h.env())
}

func (h *harness) must(t *testing.T, args ...string) string {
	t.Helper()
	if err := h.run(t, args...); err != nil {
		t.Fatalf("%v: %v\n%s", args, err, h.out.String())
	}
	return h.out.String()
}

func contains(t *testing.T, got string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(got, w) {
			t.Errorf("output missing %q:\n%s", w, got)
		}
	}
}

func lacks(t *testing.T, got string, banned ...string) {
	t.Helper()
	for _, b := range banned {
		if strings.Contains(got, b) {
			t.Errorf("output has %q:\n%s", b, got)
		}
	}
}

func TestList(t *testing.T) {
	h := newHarness(t)
	contains(t, h.must(t, "list"), "graphs", "union-find", "nearest", "48 templates")
	out := h.must(t, "list", "-s", "binary-search", "-p")
	contains(t, out, "nearest", "Time Based Key Value Store", "Koko Eating Bananas")
	lacks(t, out, "dijkstra")
	if err := h.run(t, "list", "-s", "bogus"); err == nil {
		t.Fatal("unknown section accepted")
	}
}

func TestLookup(t *testing.T) {
	h := newHarness(t)
	contains(t, h.must(t, "lookup", "daily", "temperatures"), "monotonic-stack")
	contains(t, h.must(t, "lookup", "course schedule"), "topo-sort", "cycle-detection")
	if err := h.run(t, "lookup", "zzz"); err == nil {
		t.Fatal("unknown problem accepted")
	}
	if err := h.run(t, "lookup"); err == nil {
		t.Fatal("missing argument accepted")
	}
}

func TestFocus(t *testing.T) {
	h := newHarness(t)
	contains(t, h.must(t, "focus"), "No focus", "graphs")
	contains(t, h.must(t, "focus", "graphs", "trees"), "Focus: graphs, trees")
	contains(t, h.must(t, "focus"), "Focus: graphs, trees")
	contains(t, h.must(t, "list", "-s", "graphs"), "graphs  (focus)")
	if err := h.run(t, "focus", "nope"); err == nil {
		t.Fatal("unknown section accepted")
	}
	contains(t, h.must(t, "focus", "--clear"), "No focus")
}

func TestWarmupAndTest(t *testing.T) {
	h := newHarness(t)
	if err := h.run(t, "warmup"); !errors.Is(err, practice.ErrNoFocus) {
		t.Fatalf("warmup without focus = %v", err)
	}
	h.must(t, "focus", "graphs")
	graphs := katas.InSection("graphs")
	contains(t, h.must(t, "warmup", "-r", "daily temperatures"), "Drill: 2 templates", graphs[0].ID, "monotonic-stack")
	out := h.must(t, "warmup", "-n", "3", "-r", "daily temperatures")
	contains(t, out, "Drill: 4 templates", graphs[1].ID, graphs[3].ID, "monotonic-stack", "kata-machine start", "GUIDE.md",
		"just NextGreater")
	lacks(t, out, graphs[0].ID)
	if err := h.run(t, "test"); !errors.Is(err, practice.ErrNotStarted) {
		t.Fatalf("test before start = %v", err)
	}
	contains(t, h.must(t, "status"), "· monotonic-stack", "clock not started")
	contains(t, h.must(t, "status", "--json"), `"started": null`, `"passed": false`, `"variant": "NextGreater"`)
	contains(t, h.must(t, "status"), "· monotonic-stack:NextGreater")
	h.now = h.now.Add(time.Hour)
	contains(t, h.must(t, "start"), "Clock started", filepath.Join(h.root, "nextgreater", "nextgreater.go"), "kata-machine test")
	h.now = h.now.Add(10 * time.Second)
	contains(t, h.must(t, "start"), "Clock already running for 10s")
	h.now = h.now.Add(-10 * time.Second)
	if err := h.run(t, "resume"); !errors.Is(err, practice.ErrNotPaused) {
		t.Fatalf("resume while running = %v", err)
	}
	h.now = h.now.Add(time.Minute)
	contains(t, h.must(t, "pause"), "Clock paused at 1m0s", "kata-machine resume")
	h.now = h.now.Add(30 * time.Minute)
	contains(t, h.must(t, "pause"), "Clock already paused at 1m0s")
	contains(t, h.must(t, "start"), "Clock paused at 1m0s", "kata-machine resume")
	contains(t, h.must(t, "status"), "paused, 1m0s total")
	contains(t, h.must(t, "status", "--json"), `"paused": true`)
	contains(t, h.must(t, "resume"), "Clock resumed at 1m0s after a 30m0s pause")
	contains(t, h.must(t, "status", "--json"), `"paused": false`)
	h.now = h.now.Add(-time.Minute)
	if _, err := os.Stat(filepath.Join(h.root, "nextgreater", "nextgreater.go")); err != nil {
		t.Fatal("review stub not written")
	}

	h.now = h.now.Add(4 * time.Minute)
	h.pass[graphs[1].Pkg] = true
	err := h.run(t, "test")
	if !errors.Is(err, ErrTestsFailed) {
		t.Fatalf("partial test = %v", err)
	}
	contains(t, h.out.String(), "✓ "+graphs[1].ID, "4m0s  new best", "✗ monotonic-stack", "in progress, 4m0s total")
	lacks(t, h.out.String(), "FAIL\tpractice")

	for _, id := range []string{graphs[2].ID, graphs[3].ID, "monotonic-stack"} {
		k, _ := katas.Find(id)
		h.pass[k.Pkg] = true
	}
	h.now = h.now.Add(6 * time.Minute)
	contains(t, h.must(t, "test", "-v"), "ok  \tpractice/", "(passed earlier)", "2m0s  new best", "all templates passed, 10m0s total")
	vs, err := graphs[1].Variants()
	if err != nil {
		t.Fatal(err)
	}
	contains(t, h.must(t, "list", "-s", "graphs"), "(best 4m0s, "+vs[0].Name+")")
	contains(t, h.must(t, "status"), "✓ "+graphs[1].ID, "all templates passed, 10m0s total")
	var st statusJSON
	if err := json.Unmarshal([]byte(h.must(t, "status", "--json")), &st); err != nil {
		t.Fatal(err)
	}
	if !st.Done || st.ElapsedSeconds != 600 || st.Started == nil || len(st.Templates) != 4 || st.Templates[0].SplitSeconds != 240 ||
		st.Templates[0].BestSeconds != 240 || !st.Templates[0].NewBest || st.Templates[0].PassedAt == nil || st.Templates[0].Title == "" {
		t.Fatalf("status json = %+v", st)
	}

	out = h.must(t, "warmup", "-n", "2")
	contains(t, out, "Drill: 2 templates", graphs[4].ID, graphs[5].ID)
	if err := h.run(t, "warmup", "-n", "-1"); err == nil {
		t.Fatal("negative count accepted")
	}
	contains(t, h.must(t, "warmup", "-n", "1", "-r", "zzz"), `no template for "zzz", skipped`, "Drill: 1 templates")
	h.must(t, "focus", "--clear")
	out = h.must(t, "warmup", "-t", "redundant connection", "-r", "partition equal subset sum")
	contains(t, out, "Drill: 2 templates", "knapsack-01", "Run `kata-machine start`")
	out = h.must(t, "warmup", "-t", "word ladder", "-t", "redundant connection", "-r", "daily temperatures", "-r", "koko")
	contains(t, out, "Drill: 4 templates", "implicit-bfs", "monotonic-stack", "search-answer")
	if err := h.run(t, "warmup", "-t", "zzz"); err == nil {
		t.Fatal("warmup with nothing matched accepted")
	}
}

func TestDrill(t *testing.T) {
	h := newHarness(t)
	if err := h.run(t, "test"); !errors.Is(err, practice.ErrNoDrill) {
		t.Fatalf("test before drill = %v", err)
	}
	if err := h.run(t, "status"); !errors.Is(err, practice.ErrNoDrill) {
		t.Fatalf("status before drill = %v", err)
	}
	if err := h.run(t, "start"); !errors.Is(err, practice.ErrNoDrill) {
		t.Fatalf("start before drill = %v", err)
	}
	contains(t, h.must(t, "drill", "advanced-graphs", "nearest", "dijkstra"), "Drill: 4 templates", "dijkstra", "mst", "bellman-ford", "nearest")
	contains(t, h.must(t, "drill"), "Drill: 48 templates")
	lacks(t, h.must(t, "drill", "dp-grid"), "just ")
	contains(t, h.must(t, "drill", "--one", "dp-grid"), "just UniquePaths")
	stub, err := os.ReadFile(filepath.Join(h.root, "gridpaths", "gridpaths.go"))
	if err != nil || !strings.Contains(string(stub), "func UniquePaths(") || strings.Contains(string(stub), "MinPathSum") {
		t.Fatalf("one-variant stub = %s, %v", stub, err)
	}
	test, err := os.ReadFile(filepath.Join(h.root, "gridpaths", "gridpaths_test.go"))
	if err != nil || strings.Contains(string(test), "TestMinPathSum") {
		t.Fatalf("one-variant test = %s, %v", test, err)
	}
	contains(t, h.must(t, "warmup", "--full", "-r", "dp-grid"), "dp-grid")
	lacks(t, h.out.String(), "just ")
	if err := h.run(t, "drill", "nope"); err == nil {
		t.Fatal("unknown template accepted")
	}
	contains(t, h.must(t, "drill"), "Drill: 48 templates")
	stub, err = os.ReadFile(filepath.Join(h.root, "trie", "trie.go"))
	if err != nil || !strings.Contains(string(stub), "Template:") {
		t.Fatalf("hinted stub: %v", err)
	}
	if err := os.WriteFile(filepath.Join(h.root, "trie", "trie.go"), []byte("package trie // halfway\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := h.run(t, "drill", "bits"); !errors.Is(err, practice.ErrUnfinished) || !strings.Contains(err.Error(), "--force") {
		t.Fatalf("replacing unfinished work = %v", err)
	}
	if err := h.run(t, "warmup", "-r", "bits"); !errors.Is(err, practice.ErrUnfinished) {
		t.Fatalf("warmup over unfinished work = %v", err)
	}
	h.must(t, "drill", "trie", "--no-hints", "--force")
	stub, _ = os.ReadFile(filepath.Join(h.root, "trie", "trie.go"))
	if strings.Contains(string(stub), "Template:") {
		t.Fatal("--no-hints kept hints")
	}
	contains(t, h.must(t, "drill", "trie", "bits", "--start"), "Drill: 2 templates", "Clock started")
	if err := h.run(t, "test", "union-find"); err == nil {
		t.Fatal("testing a template outside the drill accepted")
	}
	h.err = errors.New("go: not found")
	if err := h.run(t, "test"); err == nil || errors.Is(err, ErrTestsFailed) {
		t.Fatalf("runner error = %v", err)
	}
}

func TestExplain(t *testing.T) {
	h := newHarness(t)
	contains(t, h.must(t, "explain", "implicit-bfs"), "## What it is for", "`LadderLength(")
	if err := h.run(t, "explain", "nope"); err == nil {
		t.Fatal("unknown template accepted")
	}
	if err := h.run(t, "explain"); err == nil {
		t.Fatal("missing argument accepted")
	}
}

func TestSolution(t *testing.T) {
	h := newHarness(t)
	contains(t, h.must(t, "solution", "nearest"), "func Closest(nums []int, x int) int")
	if err := h.run(t, "solution", "nope"); err == nil {
		t.Fatal("unknown template accepted")
	}
}

func TestHelpAndErrors(t *testing.T) {
	h := newHarness(t)
	for _, args := range [][]string{{"--help"}, {"help"}, {}} {
		contains(t, h.must(t, args...), "warmup", "focus", "drill", "start", "test", "lookup", "explain", "solution")
	}
	for _, args := range [][]string{{"bogus"}, {"--bogus"}, {"list", "extra"}, {"warmup", "extra"}} {
		if err := h.run(t, args...); err == nil {
			t.Errorf("%v accepted", args)
		}
	}
	if err := os.MkdirAll(h.root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(h.root, "state.json"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"list"}, {"focus"}, {"warmup"}, {"drill"}, {"start"}, {"status"}, {"test"}, {"lookup", "koko"}} {
		if err := h.run(t, args...); err == nil {
			t.Errorf("%v accepted corrupt state", args)
		}
	}
}

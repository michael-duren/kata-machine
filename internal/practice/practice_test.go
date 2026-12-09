package practice

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/michael-duren/kata-machine/internal/katas"
)

var t0 = time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC)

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

func ids(ks []katas.Kata) []string {
	var out []string
	for _, k := range ks {
		out = append(out, k.ID)
	}
	return out
}

func open(t *testing.T) *Workspace {
	t.Helper()
	w, err := Open(filepath.Join(t.TempDir(), "practice"))
	if err != nil {
		t.Fatal(err)
	}
	return w
}

type fakeGo struct {
	pass  map[string]bool
	err   error
	calls [][]string
}

func (f *fakeGo) run(_ context.Context, _ string, out io.Writer, name string, args ...string) error {
	f.calls = append(f.calls, append([]string{name}, args...))
	failed := false
	for _, a := range args {
		if !strings.HasPrefix(a, "./") {
			continue
		}
		pkg := strings.TrimPrefix(a, "./")
		if f.pass[pkg] {
			_, _ = fmt.Fprintf(out, "ok  \tpractice/%s\t0.002s\n", pkg)
		} else {
			_, _ = fmt.Fprintf(out, "--- FAIL: TestX (0.00s)\nFAIL\npractice/%s\t0.002s\n", pkg)
			_, _ = fmt.Fprintf(out, "FAIL\tpractice/%s\t0.002s\n", pkg)
			failed = true
		}
	}
	if f.err != nil {
		return f.err
	}
	if failed {
		return &exec.ExitError{}
	}
	return nil
}

func TestDrillWritesFreshStubs(t *testing.T) {
	w := open(t)
	if err := w.Drill(pick(t, "union-find", "dijkstra"), nil, true, t0); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"go.mod", "state.json", "unionfind/unionfind.go", "unionfind/unionfind_test.go", "unionfind/GUIDE.md", "dijkstra/dijkstra.go"} {
		if _, err := os.Stat(filepath.Join(w.Root, f)); err != nil {
			t.Errorf("missing %s", f)
		}
	}
	if err := w.Drill(pick(t, "trie"), nil, false, t0.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(w.Root, "unionfind")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("previous drill's stubs were not removed")
	}
	stub, err := os.ReadFile(filepath.Join(w.Dir(pick(t, "trie")[0]), "trie.go"))
	if err != nil || strings.Contains(string(stub), "Template:") {
		t.Fatalf("trie stub: %v hints kept=%v", err, strings.Contains(string(stub), "Template:"))
	}
	if _, err := os.Stat(filepath.Join(w.Root, "trie", "GUIDE.md")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("--no-hints drill wrote a guide")
	}
	back, err := Open(w.Root)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(back.State.Drill.Templates, []string{"trie"}) || !back.State.History["union-find"].Drilled.Equal(t0) {
		t.Fatalf("state after reopen = %+v", back.State.Drill)
	}
	if err := w.Drill(nil, nil, true, t0); err == nil {
		t.Fatal("empty drill accepted")
	}
}

func warm(t *testing.T, w *Workspace, req WarmupRequest) []string {
	t.Helper()
	plan, err := w.Warmup(req)
	if err != nil {
		t.Fatalf("Warmup(%+v) = %v", req, err)
	}
	return ids(plan.Katas)
}

func TestUnfinished(t *testing.T) {
	w := open(t)
	if got, err := w.Unfinished(); got != nil || err != nil {
		t.Fatalf("no drill = %v, %v", got, err)
	}
	if err := w.Drill(pick(t, "union-find", "trie", "bits"), nil, true, t0); err != nil {
		t.Fatal(err)
	}
	if got, err := w.Unfinished(); got != nil || err != nil {
		t.Fatalf("fresh drill = %v, %v", got, err)
	}
	for _, f := range []string{"unionfind/unionfind.go", "trie/trie.go"} {
		if err := os.WriteFile(filepath.Join(w.Root, f), []byte("package x // my work\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Remove(filepath.Join(w.Root, "bits", "bits.go")); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Start(t0); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Record(map[string]bool{"union-find": true}, t0.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	got, err := w.Unfinished()
	if !errors.Is(err, ErrUnfinished) || len(got) != 1 || !strings.HasSuffix(got[0], filepath.Join("trie", "trie.go")) {
		t.Fatalf("unfinished = %v, %v", got, err)
	}
	if err := os.MkdirAll(filepath.Join(w.Root, "wordladder"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(w.Root, "wordladder", "wordladder.go"), []byte("package wordladder\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := w.Drill(pick(t, "nearest"), nil, false, t0); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(w.Root, "wordladder", "wordladder.go")); err != nil {
		t.Fatal("a folder outside the old and new drill was deleted")
	}
	if _, err := os.Stat(filepath.Join(w.Root, "trie")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("old drill folder kept")
	}
	if err := os.WriteFile(filepath.Join(w.Root, "nearest", "nearest.go"), []byte("package nearest\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Unfinished(); !errors.Is(err, ErrUnfinished) {
		t.Fatalf("no-hints drill edit = %v", err)
	}
}

func TestStart(t *testing.T) {
	w := open(t)
	if _, err := w.Start(t0); !errors.Is(err, ErrNoDrill) {
		t.Fatalf("start without drill = %v", err)
	}
	if err := w.Drill(pick(t, "bits"), nil, true, t0); err != nil {
		t.Fatal(err)
	}
	if !w.State.Drill.Started.IsZero() {
		t.Fatal("drill started the clock")
	}
	running, err := w.Start(t0.Add(time.Hour))
	if err != nil || running {
		t.Fatalf("first start = %v, %v", running, err)
	}
	running, err = w.Start(t0.Add(2 * time.Hour))
	if err != nil || !running || !w.State.Drill.Started.Equal(t0.Add(time.Hour)) {
		t.Fatalf("second start = %v, %v, %v", running, err, w.State.Drill.Started)
	}
	back, err := Open(w.Root)
	if err != nil || !back.State.Drill.Started.Equal(t0.Add(time.Hour)) {
		t.Fatalf("started after reopen = %v, %v", back.State.Drill.Started, err)
	}
}

func TestFocusAndWarmup(t *testing.T) {
	w := open(t)
	if _, err := w.Warmup(WarmupRequest{Count: 3}); !errors.Is(err, ErrNoFocus) {
		t.Fatalf("warmup without focus = %v", err)
	}
	if err := w.SetFocus([]string{"nope"}); err == nil {
		t.Fatal("unknown section accepted")
	}
	if err := w.SetFocus([]string{"graphs"}); err != nil {
		t.Fatal(err)
	}
	graphs := ids(katas.InSection("graphs"))
	got := warm(t, w, WarmupRequest{Count: 3})
	if !slices.Equal(got, graphs[:3]) {
		t.Fatalf("first warmup = %v; want %v", got, graphs[:3])
	}
	if err := w.Drill(pick(t, got...), nil, true, t0); err != nil {
		t.Fatal(err)
	}
	want := append(slices.Clone(graphs[3:6]), "monotonic-stack")
	if got := warm(t, w, WarmupRequest{Count: 3, Reviews: []string{"daily temperatures"}}); !slices.Equal(got, want) {
		t.Fatalf("rotated warmup = %v; want %v", got, want)
	}
	if got := warm(t, w, WarmupRequest{Count: 1, Reviews: []string{"trees"}}); len(got) != 2 || pick(t, got[1])[0].Section != "trees" {
		t.Fatalf("section review = %v", got)
	}
	if got := warm(t, w, WarmupRequest{Count: 1, Reviews: []string{"union-find"}}); got[1] != "union-find" {
		t.Fatalf("template review = %v", got)
	}
	if got := warm(t, w, WarmupRequest{Count: len(graphs), Reviews: []string{"union-find"}}); len(got) != len(graphs) {
		t.Fatalf("review already picked should not duplicate: %v", got)
	}
	plan, err := w.Warmup(WarmupRequest{Count: 2, Reviews: []string{"no such thing"}})
	if err != nil || len(plan.Katas) != 2 || !slices.Equal(plan.Unmatched, []string{"no such thing"}) {
		t.Fatalf("unknown review = %+v, %v", plan, err)
	}
	solo := open(t)
	if got := warm(t, solo, WarmupRequest{Count: 3, Reviews: []string{"koko"}}); !slices.Equal(got, []string{"search-answer"}) {
		t.Fatalf("review-only warmup = %v", got)
	}
	if _, err := solo.Warmup(WarmupRequest{Count: 3, Reviews: []string{"zzz"}}); err == nil || !strings.Contains(err.Error(), "zzz") {
		t.Fatalf("nothing matched = %v", err)
	}
	back, err := Open(w.Root)
	if err != nil || !slices.Equal(back.State.Focus, []string{"graphs"}) {
		t.Fatalf("focus after reopen = %v, %v", back.State.Focus, err)
	}
}

func TestWarmupTargets(t *testing.T) {
	w := open(t)
	if err := w.SetFocus([]string{"graphs"}); err != nil {
		t.Fatal(err)
	}
	req := WarmupRequest{Count: 3, Targets: []string{"Redundant Connection", "Word Ladder", "Alien Dictionary Of Doom"},
		Reviews: []string{"Partition Equal Subset Sum"}}
	plan, err := w.Warmup(req)
	if err != nil {
		t.Fatal(err)
	}
	graphs := ids(katas.InSection("graphs"))
	if got, want := ids(plan.Katas), []string{"union-find", "implicit-bfs", graphs[0], "knapsack-01"}; !slices.Equal(got, want) {
		t.Fatalf("targets = %v; want %v", got, want)
	}
	if !slices.Equal(plan.Unmatched, []string{"Alien Dictionary Of Doom"}) {
		t.Fatalf("unmatched = %v", plan.Unmatched)
	}
	if err := w.Drill(plan.Katas, nil, true, t0); err != nil {
		t.Fatal(err)
	}
	if err := w.Drill(pick(t, "topo-sort"), nil, true, t0.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if got := warm(t, w, WarmupRequest{Count: 1, Targets: []string{"Course Schedule II"}, Reviews: []string{"daily temperatures"}}); !slices.Equal(got, []string{"cycle-detection", "monotonic-stack"}) {
		t.Fatalf("one per problem, rotating to the less recent template = %v", got)
	}
	if got := warm(t, open(t), WarmupRequest{Count: 1, Targets: []string{"word ladder", "course schedule"}}); !slices.Equal(got, []string{"implicit-bfs", "topo-sort"}) {
		t.Fatalf("every target gets one template even past Count: %v", got)
	}
	if got := warm(t, open(t), WarmupRequest{Count: 1, Targets: []string{"word ladder"}, Reviews: []string{"word ladder", "koko"}}); !slices.Equal(got, []string{"implicit-bfs", "search-answer"}) {
		t.Fatalf("a review already covered adds nothing: %v", got)
	}
	if got := warm(t, open(t), WarmupRequest{Count: 0, Reviews: []string{"koko"}}); !slices.Equal(got, []string{"search-answer"}) {
		t.Fatalf("count 0 = %v", got)
	}
}

func TestStatus(t *testing.T) {
	w := open(t)
	if _, err := w.Status(t0); !errors.Is(err, ErrNoDrill) {
		t.Fatalf("status without drill = %v", err)
	}
	if err := w.Drill(pick(t, "union-find", "trie", "bits"), nil, true, t0); err != nil {
		t.Fatal(err)
	}
	rep, err := w.Status(t0)
	if err != nil || !rep.Started.IsZero() || rep.Elapsed != 0 || !rep.Results[0].Pending {
		t.Fatalf("status before start = %+v, %v", rep, err)
	}
	if got := rep.Summary(); !strings.Contains(got, "· union-find") || !strings.Contains(got, "clock not started") {
		t.Fatalf("summary before start = %s", got)
	}
	if _, err := w.Start(t0); err != nil {
		t.Fatal(err)
	}
	g := &fakeGo{pass: map[string]bool{"unionfind": true}}
	if _, err := w.Check(t.Context(), g.run, io.Discard, nil, false, func() time.Time { return t0.Add(3 * time.Minute) }); err != nil {
		t.Fatal(err)
	}
	rep, err = w.Status(t0.Add(5 * time.Minute))
	if err != nil || rep.Elapsed != 5*time.Minute || rep.Done {
		t.Fatalf("mid status = %+v, %v", rep, err)
	}
	if r := rep.Results[0]; !r.Passed || r.Split != 3*time.Minute || !r.NewBest || !r.Solved.Equal(t0.Add(3*time.Minute)) {
		t.Fatalf("passed result = %+v", r)
	}
	if !rep.Results[1].Pending || !strings.Contains(rep.Summary(), "· trie") {
		t.Fatalf("pending result = %+v", rep.Results[1])
	}
	g.pass["trie"], g.pass["bits"] = true, true
	if _, err := w.Check(t.Context(), g.run, io.Discard, nil, false, func() time.Time { return t0.Add(9 * time.Minute) }); err != nil {
		t.Fatal(err)
	}
	rep, err = w.Status(t0.Add(time.Hour))
	if err != nil || !rep.Done || rep.Elapsed != 9*time.Minute || rep.Results[1].Split != 3*time.Minute || rep.Results[2].Split != 3*time.Minute {
		t.Fatalf("done status = %+v, %v", rep, err)
	}
}

func TestCheckFailuresAndErrors(t *testing.T) {
	w := open(t)
	if err := w.Drill(pick(t, "trie"), nil, true, t0); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Check(t.Context(), (&fakeGo{}).run, io.Discard, nil, false, time.Now); !errors.Is(err, ErrNotStarted) {
		t.Fatalf("check before start = %v", err)
	}
	if _, err := w.Record(map[string]bool{"trie": true}, t0); !errors.Is(err, ErrNotStarted) {
		t.Fatalf("record before start = %v", err)
	}
	if _, err := w.Start(t0); err != nil {
		t.Fatal(err)
	}
	rep, err := w.Check(t.Context(), (&fakeGo{}).run, io.Discard, nil, false, func() time.Time { return t0 })
	if err != nil || rep.Results[0].Passed || !strings.Contains(rep.Summary(), "✗ trie") {
		t.Fatalf("failing run = %+v, %v", rep, err)
	}
	if _, err := w.Check(t.Context(), (&fakeGo{err: errors.New("go: not found")}).run, io.Discard, nil, false, time.Now); err == nil {
		t.Fatal("runner error swallowed")
	}
	if _, err := w.Check(t.Context(), (&fakeGo{}).run, io.Discard, []string{"bits"}, false, time.Now); err == nil {
		t.Fatal("template outside the drill accepted")
	}
	empty := open(t)
	if _, err := empty.Record(map[string]bool{}, t0); !errors.Is(err, ErrNoDrill) {
		t.Fatalf("record without drill = %v", err)
	}
}

func TestOpenErrors(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "state.json"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(dir); err == nil {
		t.Fatal("corrupt state accepted")
	}
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	w := &Workspace{Root: file, State: &State{History: map[string]*Record{}}}
	if err := w.Drill(pick(t, "bits"), nil, true, t0); err == nil {
		t.Fatal("drill under a regular file accepted")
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
	var exitErr *exec.ExitError
	if err := Exec(t.Context(), t.TempDir(), io.Discard, "go", "definitely-not-a-command"); !errors.As(err, &exitErr) {
		t.Fatalf("failing command = %v", err)
	}
}

func TestRealGoTest(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the go tool")
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go tool not on PATH")
	}
	w := open(t)
	ks := pick(t, "bits", "dijkstra")
	if err := w.Drill(ks, nil, true, t0); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Start(t0); err != nil {
		t.Fatal(err)
	}
	sol, err := ks[0].Solution()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(w.Dir(ks[0]), "bits.go"), sol, 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	passed, err := w.RunTests(t.Context(), Exec, &out, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if !passed["bits"] || passed["dijkstra"] {
		t.Fatalf("passed = %v\n%s", passed, out.String())
	}
}

func TestPauseResume(t *testing.T) {
	w := open(t)
	if _, err := w.Pause(t0); !errors.Is(err, ErrNoDrill) {
		t.Fatalf("pause without drill = %v", err)
	}
	if _, err := w.Resume(t0); !errors.Is(err, ErrNoDrill) {
		t.Fatalf("resume without drill = %v", err)
	}
	if err := w.Drill(pick(t, "union-find", "trie"), nil, true, t0); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Pause(t0); !errors.Is(err, ErrNotStarted) {
		t.Fatalf("pause before start = %v", err)
	}
	if _, err := w.Resume(t0); !errors.Is(err, ErrNotPaused) {
		t.Fatalf("resume while not paused = %v", err)
	}
	if _, err := w.Start(t0); err != nil {
		t.Fatal(err)
	}
	g := &fakeGo{pass: map[string]bool{"unionfind": true}}
	if _, err := w.Check(t.Context(), g.run, io.Discard, nil, false, func() time.Time { return t0.Add(2 * time.Minute) }); err != nil {
		t.Fatal(err)
	}
	already, err := w.Pause(t0.Add(5 * time.Minute))
	if err != nil || already {
		t.Fatalf("pause = %v, %v", already, err)
	}
	already, err = w.Pause(t0.Add(6 * time.Minute))
	if err != nil || !already || !w.State.Drill.Paused.Equal(t0.Add(5*time.Minute)) {
		t.Fatalf("second pause = %v, %v, %v", already, err, w.State.Drill.Paused)
	}
	if running, err := w.Start(t0.Add(7 * time.Minute)); err != nil || !running {
		t.Fatalf("start while paused = %v, %v", running, err)
	}
	rep, err := w.Status(t0.Add(time.Hour))
	if err != nil || !rep.Paused || rep.Elapsed != 5*time.Minute || !strings.Contains(rep.Summary(), "paused, 5m0s total") {
		t.Fatalf("paused status = %+v, %v", rep, err)
	}
	back, err := Open(w.Root)
	if err != nil || !back.State.Drill.Paused.Equal(t0.Add(5*time.Minute)) {
		t.Fatalf("paused after reopen = %v, %v", back.State.Drill.Paused, err)
	}
	gap, err := w.Resume(t0.Add(25 * time.Minute))
	if err != nil || gap != 20*time.Minute || !w.State.Drill.Paused.IsZero() {
		t.Fatalf("resume = %v, %v, %v", gap, err, w.State.Drill.Paused)
	}
	if d := w.State.Drill.Elapsed(t0.Add(26 * time.Minute)); d != 6*time.Minute {
		t.Fatalf("elapsed after resume = %v", d)
	}
	g.pass["trie"] = true
	rep, err = w.Check(t.Context(), g.run, io.Discard, nil, false, func() time.Time { return t0.Add(28 * time.Minute) })
	if err != nil || !rep.Done || rep.Elapsed != 8*time.Minute || rep.Results[1].Split != 6*time.Minute {
		t.Fatalf("check after resume = %+v, %v", rep, err)
	}
	rep, err = w.Status(t0.Add(time.Hour))
	if err != nil || rep.Elapsed != 8*time.Minute || rep.Results[0].Split != 2*time.Minute || rep.Results[1].Split != 6*time.Minute {
		t.Fatalf("status after resume = %+v, %v", rep, err)
	}
}

func TestRecordWhilePaused(t *testing.T) {
	w := open(t)
	if err := w.Drill(pick(t, "bits"), nil, true, t0); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Start(t0); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Pause(t0.Add(3 * time.Minute)); err != nil {
		t.Fatal(err)
	}
	rep, err := w.Record(map[string]bool{"bits": true}, t0.Add(time.Hour))
	if err != nil || rep.Elapsed != 3*time.Minute || rep.Results[0].Split != 3*time.Minute || !rep.Paused {
		t.Fatalf("record while paused = %+v, %v", rep, err)
	}
}

func TestVariantDrill(t *testing.T) {
	ks := pick(t, "dp-grid", "trie")
	variants, err := RandomVariants(ks, func(n int) int { return n - 1 })
	if err != nil || len(variants) != 1 || variants["dp-grid"] != "MaximalSquare" {
		t.Fatalf("RandomVariants = %v, %v", variants, err)
	}
	w := open(t)
	if err := w.Drill(ks, variants, true, t0); err != nil {
		t.Fatal(err)
	}
	d := w.State.Drill
	if d.Variant("dp-grid") != "MaximalSquare" || d.Variant("trie") != "" || d.Label("dp-grid") != "dp-grid:MaximalSquare" || d.Label("trie") != "trie" {
		t.Fatalf("drill variants = %v", d.Variants)
	}
	stub, err := os.ReadFile(filepath.Join(w.Root, "gridpaths", "gridpaths.go"))
	if err != nil || !strings.Contains(string(stub), "func MaximalSquare(") || strings.Contains(string(stub), "UniquePaths") {
		t.Fatalf("variant stub = %s, %v", stub, err)
	}
	if edited, err := w.Unfinished(); err != nil || edited != nil {
		t.Fatalf("fresh variant stub counted as edited: %v, %v", edited, err)
	}
	if err := w.Drill(pick(t, "dp-grid"), map[string]string{"dp-grid": "nope"}, true, t0); err == nil {
		t.Fatal("unknown variant accepted")
	}
	if err := w.Drill(ks, variants, true, t0); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Start(t0); err != nil {
		t.Fatal(err)
	}
	rep, err := w.Record(map[string]bool{"dp-grid": true, "trie": false}, t0.Add(4*time.Minute))
	if err != nil || rep.Results[0].Variant != "MaximalSquare" || !rep.Results[0].NewBest {
		t.Fatalf("variant record = %+v, %v", rep, err)
	}
	if r := w.State.History["dp-grid:MaximalSquare"]; r == nil || r.Best != 4*time.Minute || r.Solves != 1 {
		t.Fatalf("variant history = %+v", r)
	}
	if r := w.State.History["dp-grid"]; r.Best != 0 || r.Drilled.IsZero() {
		t.Fatalf("whole-template history = %+v", r)
	}
	if got := rep.Summary(); !strings.Contains(got, "dp-grid:MaximalSquare") || !strings.Contains(got, "✗ trie") {
		t.Fatalf("variant summary = %s", got)
	}
	rep, err = w.Status(t0.Add(5 * time.Minute))
	if err != nil || rep.Results[0].Variant != "MaximalSquare" || rep.Results[0].Best != 4*time.Minute || !rep.Results[0].NewBest || rep.Results[1].Variant != "" {
		t.Fatalf("variant status = %+v, %v", rep, err)
	}
	if best, v := w.Best("dp-grid"); best != 4*time.Minute || v != "MaximalSquare" {
		t.Fatalf("Best = %v, %q", best, v)
	}
	w.State.History["dp-grid:MinPathSum"] = &Record{Best: 2 * time.Minute}
	if best, v := w.Best("dp-grid"); best != 2*time.Minute || v != "MinPathSum" {
		t.Fatalf("Best with two variants = %v, %q", best, v)
	}
	w.State.History["dp-grid"].Best = 10 * time.Minute
	if best, v := w.Best("dp-grid"); best != 10*time.Minute || v != "" {
		t.Fatalf("Best with a whole-template best = %v, %q", best, v)
	}
	if best, v := w.Best("trie"); best != 0 || v != "" {
		t.Fatalf("Best without one = %v, %q", best, v)
	}
}

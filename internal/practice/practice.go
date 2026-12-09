// Package practice manages the on-disk workspace: a standalone Go module holding the current drill's template stubs,
// plus state.json with the focus sections, the current drill, and per-template history.
package practice

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/michael-duren/kata-machine/internal/katas"
)

const (
	stateFile = "state.json"
	goModFile = "go.mod"
	module    = "practice"
	goMod     = "module " + module + "\n\ngo 1.26\n"
)

var (
	// ErrNoDrill reports that no drill has been created yet.
	ErrNoDrill = errors.New("no drill yet; run `kata-machine warmup` or `kata-machine drill`")
	// ErrNotStarted reports a test run before the drill's clock was started.
	ErrNotStarted = errors.New("clock not started; run `kata-machine start` when you begin")
	// ErrNotPaused reports a resume while the drill's clock is running.
	ErrNotPaused = errors.New("clock not paused; run `kata-machine pause` to stop it")
	// ErrUnfinished reports that replacing the drill would delete edited stubs that have not passed yet.
	ErrUnfinished = errors.New("the current drill has unfinished work")
	// ErrNoFocus reports a warm-up request without focus sections or a review.
	ErrNoFocus = errors.New("no focus set; run `kata-machine focus <section>` or pass --target / --review")

	resultLine = regexp.MustCompile(`^(ok|FAIL)\s+` + module + `/(\S+)`)
)

// Runner runs name with args in dir, streaming output to out; a non-zero exit is an *exec.ExitError.
type Runner func(ctx context.Context, dir string, out io.Writer, name string, args ...string) error

// Exec is the Runner that starts real processes.
func Exec(ctx context.Context, dir string, out io.Writer, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Stdout, cmd.Stderr = out, out
	return cmd.Run()
}

// State is everything persisted between runs.
type State struct {
	Focus   []string           `json:"focus,omitempty"`
	Drill   *Drill             `json:"drill,omitempty"`
	History map[string]*Record `json:"history"`
}

// Drill is the current set of template stubs (each whole, or one variant), when its clock started (zero until Start),
// when it was paused (zero while running), and when each first passed. Resume shifts Started and Solved by the pause.
type Drill struct {
	Hints     bool                 `json:"hints,omitempty"`
	Variants  map[string]string    `json:"variants,omitempty"`
	Started   time.Time            `json:"started,omitzero"`
	Paused    time.Time            `json:"paused,omitzero"`
	Templates []string             `json:"templates"`
	Solved    map[string]time.Time `json:"solved"`
}

// Record is a template's history across drills; a variant's solves and best are kept under "<id>:<variant>".
type Record struct {
	Drilled time.Time     `json:"drilled"`
	Solves  int           `json:"solves"`
	Best    time.Duration `json:"best,omitempty"`
}

// Result is one template's outcome. Pending means not passed yet in a status view; Solved is its first pass.
type Result struct {
	ID      string
	Variant string
	Passed  bool
	Pending bool
	Solved  time.Time
	Split   time.Duration
	Best    time.Duration
	NewBest bool
	Earlier bool
}

// Report is the outcome of one test run over the drill, or the drill's status; Started is zero before Start.
type Report struct {
	Results []Result
	Started time.Time
	Elapsed time.Duration
	Done    bool
	Paused  bool
}

// Workspace is an opened practice root and its state.
type Workspace struct {
	Root  string
	State *State
}

// Open loads root's state; a root without state.json opens with empty state.
func Open(root string) (*Workspace, error) {
	w := &Workspace{Root: root, State: &State{History: map[string]*Record{}}}
	b, err := os.ReadFile(filepath.Join(root, stateFile))
	if errors.Is(err, fs.ErrNotExist) {
		return w, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b, w.State); err != nil {
		return nil, fmt.Errorf("read %s: %w", filepath.Join(root, stateFile), err)
	}
	if w.State.History == nil {
		w.State.History = map[string]*Record{}
	}
	return w, nil
}

// Save writes state.json atomically, creating root if needed.
func (w *Workspace) Save() error {
	if err := os.MkdirAll(w.Root, 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(w.State, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(w.Root, stateFile+".tmp")
	if err := os.WriteFile(tmp, append(b, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(w.Root, stateFile))
}

// SetFocus replaces the focus sections after checking that each one exists.
func (w *Workspace) SetFocus(sections []string) error {
	if err := CheckSections(sections); err != nil {
		return err
	}
	w.State.Focus = slices.Clone(sections)
	return w.Save()
}

// CheckSections reports the first name that is not a catalog section.
func CheckSections(sections []string) error {
	known := katas.Sections()
	for _, s := range sections {
		if !slices.Contains(known, s) {
			return fmt.Errorf("unknown section %q; sections: %s", s, strings.Join(known, ", "))
		}
	}
	return nil
}

// WarmupRequest says what a warm-up should cover. Each target and review may be a template ID, a section, or (part of)
// a problem name such as "daily temperatures".
type WarmupRequest struct {
	Count   int
	Targets []string
	Reviews []string
}

// WarmupPlan is the chosen templates plus any targets or reviews that no template matched.
type WarmupPlan struct {
	Katas     []katas.Kata
	Unmatched []string
}

// Warmup picks one template per target and per review (least recently drilled first), then tops up to Count
// non-review templates from the focus sections. Unmatched names are reported in the plan, not as an error.
func (w *Workspace) Warmup(req WarmupRequest) (WarmupPlan, error) {
	if len(w.State.Focus) == 0 && len(req.Targets) == 0 && len(req.Reviews) == 0 {
		return WarmupPlan{}, ErrNoFocus
	}
	var plan WarmupPlan
	picked := func(k katas.Kata) bool {
		return slices.ContainsFunc(plan.Katas, func(p katas.Kata) bool { return p.ID == k.ID })
	}
	pickOne := func(name string) {
		ks := matches(name)
		if len(ks) == 0 {
			plan.Unmatched = append(plan.Unmatched, name)
			return
		}
		plan.Katas = append(plan.Katas, w.leastRecent(slices.DeleteFunc(ks, picked), 1)...)
	}
	for _, t := range req.Targets {
		pickOne(t)
	}
	var pool []katas.Kata
	for _, s := range w.State.Focus {
		pool = append(pool, katas.InSection(s)...)
	}
	plan.Katas = append(plan.Katas, w.leastRecent(slices.DeleteFunc(pool, picked), req.Count-len(plan.Katas))...)
	for _, r := range req.Reviews {
		pickOne(r)
	}
	if len(plan.Katas) == 0 {
		return plan, fmt.Errorf("no templates match %q; try `kata-machine lookup`", strings.Join(plan.Unmatched, `", "`))
	}
	return plan, nil
}

func matches(q string) []katas.Kata {
	if k, ok := katas.Find(q); ok {
		return []katas.Kata{k}
	}
	if ks := katas.InSection(q); len(ks) > 0 {
		return ks
	}
	return katas.ForProblem(q)
}

func (w *Workspace) leastRecent(pool []katas.Kata, n int) []katas.Kata {
	if n <= 0 {
		return nil
	}
	sorted := slices.Clone(pool)
	sort.SliceStable(sorted, func(i, j int) bool {
		return w.drilled(sorted[i].ID).Before(w.drilled(sorted[j].ID))
	})
	return sorted[:min(n, len(sorted))]
}

func (w *Workspace) drilled(id string) time.Time {
	if r, ok := w.State.History[id]; ok {
		return r.Drilled
	}
	return time.Time{}
}

// Drill replaces the practice files with fresh stubs for ks without starting the clock; variants maps a template ID to
// the variant to drill instead of the whole template, and hints keeps "Template:" notes.
func (w *Workspace) Drill(ks []katas.Kata, variants map[string]string, hints bool, now time.Time) error {
	if len(ks) == 0 {
		return errors.New("no templates selected")
	}
	if err := ensureModule(w.Root); err != nil {
		return err
	}
	var stale []string
	if w.State.Drill != nil {
		stale = w.State.Drill.Templates
	}
	for _, k := range ks {
		stale = append(stale, k.ID)
	}
	for _, id := range stale {
		if k, ok := katas.Find(id); ok {
			if err := os.RemoveAll(w.Dir(k)); err != nil {
				return err
			}
		}
	}
	d := &Drill{Hints: hints, Solved: map[string]time.Time{}}
	for _, k := range ks {
		v := variants[k.ID]
		if err := writeStub(w.Root, k, v, hints); err != nil {
			return err
		}
		if v != "" {
			if d.Variants == nil {
				d.Variants = map[string]string{}
			}
			d.Variants[k.ID] = v
		}
		d.Templates = append(d.Templates, k.ID)
		w.record(k.ID).Drilled = now
	}
	w.State.Drill = d
	return w.Save()
}

// Unfinished returns the stub files of the current drill that were edited but have not passed yet: the work a new
// drill would delete. It returns ErrUnfinished alongside a non-empty list.
func (w *Workspace) Unfinished() ([]string, error) {
	d := w.State.Drill
	if d == nil {
		return nil, nil
	}
	var edited []string
	for _, id := range d.Templates {
		k, ok := katas.Find(id)
		if _, solved := d.Solved[id]; !ok || solved {
			continue
		}
		path := filepath.Join(w.Dir(k), k.Pkg+".go")
		got, err := os.ReadFile(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		fresh, err := k.Stub(d.Variants[id], d.Hints)
		if err != nil {
			return nil, err
		}
		if !bytes.Equal(got, fresh) {
			edited = append(edited, path)
		}
	}
	if len(edited) > 0 {
		return edited, ErrUnfinished
	}
	return nil, nil
}

// Start starts the drill's clock and reports whether it was already running (in which case nothing changes).
func (w *Workspace) Start(now time.Time) (bool, error) {
	d := w.State.Drill
	if d == nil {
		return false, ErrNoDrill
	}
	if !d.Started.IsZero() {
		return true, nil
	}
	d.Started = now
	return false, w.Save()
}

// Pause stops the drill's clock and reports whether it was already paused (in which case nothing changes).
func (w *Workspace) Pause(now time.Time) (bool, error) {
	d := w.State.Drill
	if d == nil {
		return false, ErrNoDrill
	}
	if d.Started.IsZero() {
		return false, ErrNotStarted
	}
	if !d.Paused.IsZero() {
		return true, nil
	}
	d.Paused = now
	return false, w.Save()
}

// Resume restarts a paused clock, moving the start and every pass time forward by the pause so splits ignore it.
// It returns how long the clock was paused.
func (w *Workspace) Resume(now time.Time) (time.Duration, error) {
	d := w.State.Drill
	if d == nil {
		return 0, ErrNoDrill
	}
	if d.Paused.IsZero() {
		return 0, ErrNotPaused
	}
	gap := max(now.Sub(d.Paused), 0)
	d.Started = d.Started.Add(gap)
	for id, t := range d.Solved {
		d.Solved[id] = t.Add(gap)
	}
	d.Paused = time.Time{}
	return gap, w.Save()
}

// Elapsed is the clock's running time at now, frozen while paused; it is zero before Start.
func (d *Drill) Elapsed(now time.Time) time.Duration {
	if d.Started.IsZero() {
		return 0
	}
	return d.clock(now).Sub(d.Started)
}

func (d *Drill) clock(now time.Time) time.Time {
	if !d.Paused.IsZero() {
		return d.Paused
	}
	return now
}

// RandomVariants picks one variant per kata that has any, using intn(n) to choose an index below n.
func RandomVariants(ks []katas.Kata, intn func(int) int) (map[string]string, error) {
	out := map[string]string{}
	for _, k := range ks {
		vs, err := k.Variants()
		if err != nil {
			return nil, err
		}
		if len(vs) > 0 {
			out[k.ID] = vs[intn(len(vs))].Name
		}
	}
	return out, nil
}

// Variant returns the variant drilled for id, or "" when the drill has id whole.
func (d *Drill) Variant(id string) string {
	return d.Variants[id]
}

// Best returns id's best split: the whole template's, or else its fastest variant's along with that variant's name.
func (w *Workspace) Best(id string) (time.Duration, string) {
	if r, ok := w.State.History[id]; ok && r.Best > 0 {
		return r.Best, ""
	}
	var best time.Duration
	var name string
	for key, r := range w.State.History {
		v, ok := strings.CutPrefix(key, id+":")
		if ok && r.Best > 0 && (best == 0 || r.Best < best || (r.Best == best && v < name)) {
			best, name = r.Best, v
		}
	}
	return best, name
}

// Label is how id shows in the drill: "<id>:<variant>" for a variant, else the ID.
func (d *Drill) Label(id string) string {
	if v := d.Variant(id); v != "" {
		return id + ":" + v
	}
	return id
}

func (w *Workspace) record(id string) *Record {
	r, ok := w.State.History[id]
	if !ok {
		r = &Record{}
		w.State.History[id] = r
	}
	return r
}

// RunTests runs go test for ids (default: the whole drill) and returns each template's pass/fail from the output.
// It reads no state beyond the template list, so it is safe to call off the UI goroutine with a copy of ids.
func (w *Workspace) RunTests(ctx context.Context, run Runner, out io.Writer, ids []string, verbose bool) (map[string]bool, error) {
	if w.State.Drill == nil {
		return nil, ErrNoDrill
	}
	if w.State.Drill.Started.IsZero() {
		return nil, ErrNotStarted
	}
	if len(ids) == 0 {
		ids = w.State.Drill.Templates
	}
	args := []string{"test", "-count=1"}
	if verbose {
		args = append(args, "-v")
	}
	byPkg := map[string]string{}
	for _, id := range ids {
		k, ok := katas.Find(id)
		if !ok || !slices.Contains(w.State.Drill.Templates, k.ID) {
			return nil, fmt.Errorf("template %q is not in the current drill", id)
		}
		byPkg[k.Pkg] = k.ID
		args = append(args, "./"+k.Pkg)
	}
	var buf bytes.Buffer
	err := run(ctx, w.Root, io.MultiWriter(out, &buf), "go", args...)
	var exitErr *exec.ExitError
	if err != nil && !errors.As(err, &exitErr) {
		return nil, fmt.Errorf("run go test: %w", err)
	}
	passed := map[string]bool{}
	for _, id := range byPkg {
		passed[id] = false
	}
	sc := bufio.NewScanner(&buf)
	for sc.Scan() {
		if m := resultLine.FindStringSubmatch(sc.Text()); m != nil {
			if id, ok := byPkg[m[2]]; ok {
				passed[id] = m[1] == "ok"
			}
		}
	}
	return passed, nil
}

// Record stores a test run: each template's first pass gets a split (time since the previous first pass or the start,
// shared by templates passing in the same run) and may set a new best.
func (w *Workspace) Record(passed map[string]bool, now time.Time) (Report, error) {
	d := w.State.Drill
	if d == nil {
		return Report{}, ErrNoDrill
	}
	if d.Started.IsZero() {
		return Report{}, ErrNotStarted
	}
	now = d.clock(now)
	prev := d.Started
	for _, t := range d.Solved {
		if t.After(prev) {
			prev = t
		}
	}
	var newly []string
	for _, id := range d.Templates {
		if _, done := d.Solved[id]; passed[id] && !done {
			newly = append(newly, id)
		}
	}
	var split time.Duration
	if len(newly) > 0 {
		split = now.Sub(prev) / time.Duration(len(newly))
	}
	rep := Report{Started: d.Started, Elapsed: now.Sub(d.Started), Paused: !d.Paused.IsZero()}
	for _, id := range d.Templates {
		ran, ok := passed[id]
		if !ok {
			continue
		}
		res := Result{ID: id, Variant: d.Variant(id), Passed: ran}
		r := w.record(d.Label(id))
		if slices.Contains(newly, id) {
			d.Solved[id] = now
			res.Solved = now
			r.Solves++
			res.Split = split
			if split > 0 && (r.Best == 0 || split < r.Best) {
				r.Best, res.NewBest = split, true
			}
		} else if ran {
			res.Earlier = true
			res.Solved = d.Solved[id]
		}
		res.Best = r.Best
		rep.Results = append(rep.Results, res)
	}
	rep.Done = len(d.Solved) == len(d.Templates)
	return rep, w.Save()
}

// Status reports the drill without running tests: each passed template's split, recomputed from its first-pass time.
// Elapsed runs to the last pass once every template has passed, else to now (or the pause); it is zero before Start.
func (w *Workspace) Status(now time.Time) (Report, error) {
	d := w.State.Drill
	if d == nil {
		return Report{}, ErrNoDrill
	}
	rep := Report{Started: d.Started, Done: len(d.Solved) == len(d.Templates), Paused: !d.Paused.IsZero()}
	group := map[time.Time]int{}
	var times []time.Time
	for _, t := range d.Solved {
		if group[t] == 0 {
			times = append(times, t)
		}
		group[t]++
	}
	slices.SortFunc(times, func(a, b time.Time) int { return a.Compare(b) })
	split := map[time.Time]time.Duration{}
	prev := d.Started
	for _, t := range times {
		split[t] = t.Sub(prev) / time.Duration(group[t])
		prev = t
	}
	switch {
	case d.Started.IsZero():
	case rep.Done && len(times) > 0:
		rep.Elapsed = times[len(times)-1].Sub(d.Started)
	default:
		rep.Elapsed = d.Elapsed(now)
	}
	for _, id := range d.Templates {
		res := Result{ID: id, Variant: d.Variant(id), Pending: true}
		if t, ok := d.Solved[id]; ok {
			res = Result{ID: id, Variant: d.Variant(id), Passed: true, Solved: t, Split: split[t]}
		}
		if r, ok := w.State.History[d.Label(id)]; ok {
			res.Best = r.Best
			res.NewBest = res.Passed && r.Best == res.Split
		}
		rep.Results = append(rep.Results, res)
	}
	return rep, nil
}

// Check runs the tests and records the outcome.
func (w *Workspace) Check(ctx context.Context, run Runner, out io.Writer, ids []string, verbose bool, now func() time.Time) (Report, error) {
	passed, err := w.RunTests(ctx, run, out, ids, verbose)
	if err != nil {
		return Report{}, err
	}
	return w.Record(passed, now())
}

// Summary renders a report as one line per template plus a total.
func (r Report) Summary() string {
	var b strings.Builder
	for _, res := range r.Results {
		label := res.ID
		if res.Variant != "" {
			label += ":" + res.Variant
		}
		switch {
		case res.Pending:
			fmt.Fprintf(&b, "· %s\n", label)
		case !res.Passed:
			fmt.Fprintf(&b, "✗ %s\n", label)
		case res.Earlier:
			fmt.Fprintf(&b, "✓ %s (passed earlier)\n", label)
		case res.NewBest:
			fmt.Fprintf(&b, "✓ %-20s %s  new best\n", label, res.Split.Round(time.Second))
		default:
			fmt.Fprintf(&b, "✓ %-20s %s  best %s\n", label, res.Split.Round(time.Second), res.Best.Round(time.Second))
		}
	}
	state := "in progress"
	switch {
	case r.Done:
		state = "all templates passed"
	case r.Paused:
		state = "paused"
	}
	if r.Started.IsZero() {
		b.WriteString("clock not started\n")
		return b.String()
	}
	fmt.Fprintf(&b, "%s, %s total\n", state, r.Elapsed.Round(time.Second))
	return b.String()
}

// Dir returns the directory holding k's stub.
func (w *Workspace) Dir(k katas.Kata) string {
	return filepath.Join(w.Root, k.Pkg)
}

func writeStub(root string, k katas.Kata, variant string, hints bool) error {
	stub, err := k.Stub(variant, hints)
	if err != nil {
		return err
	}
	test, err := k.Test(variant)
	if err != nil {
		return err
	}
	dir := filepath.Join(root, k.Pkg)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, k.Pkg+".go"), stub, 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, k.Pkg+"_test.go"), test, 0o644); err != nil {
		return err
	}
	if !hints {
		return nil
	}
	guide, err := k.Guide()
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "GUIDE.md"), guide, 0o644)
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

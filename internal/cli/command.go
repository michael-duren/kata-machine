// Package cli implements the application's command-line commands.
package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/michael-duren/kata-machine/internal/katas"
	"github.com/michael-duren/kata-machine/internal/practice"
)

const program = "kata-machine"

// ErrTestsFailed reports that at least one template's tests did not pass.
var ErrTestsFailed = errors.New("tests failed")

// Env carries the outside world a command touches: output, the practice root, the clock, process execution, and
// randomness (Intn(n) picks an index below n).
type Env struct {
	Out  io.Writer
	Root string
	Now  func() time.Time
	Run  practice.Runner
	Intn func(int) int
}

// Run executes the command named in args against env.
func Run(ctx context.Context, args []string, env Env) error {
	if env.Now == nil {
		env.Now = time.Now
	}
	if env.Run == nil {
		env.Run = practice.Exec
	}
	if env.Intn == nil {
		env.Intn = rand.IntN
	}
	root := &cobra.Command{
		Use:   program,
		Short: "Drill the algorithm templates behind NeetCode-style problems until they are automatic",
		Long: "kata-machine writes fresh template stubs into the practice folder and times you filling them in.\n\n" +
			"  kata-machine focus graphs                    what you are working through now\n" +
			"  kata-machine warmup -t \"word ladder\" -r \"daily temperatures\"   one template per problem today\n" +
			"  kata-machine start                           start the clock when you sit down\n" +
			"  kata-machine pause / resume                  stop the clock for a break\n" +
			"  kata-machine test                            per-template splits and bests",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.SetArgs(args)
	root.SetOut(env.Out)
	root.SetErr(env.Out)
	root.CompletionOptions.DisableDefaultCmd = true
	root.AddCommand(listCmd(env), lookupCmd(env), focusCmd(env), warmupCmd(env), drillCmd(env), startCmd(env), pauseCmd(env),
		resumeCmd(env), statusCmd(env),
		testCmd(env), explainCmd(env), solutionCmd(env))
	return root.ExecuteContext(ctx)
}

func listCmd(env Env) *cobra.Command {
	var sections []string
	var problems bool
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List templates by section (with -p, the problems each one covers)",
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			if err := practice.CheckSections(sections); err != nil {
				return err
			}
			if len(sections) == 0 {
				sections = katas.Sections()
			}
			w, err := practice.Open(env.Root)
			if err != nil {
				return err
			}
			var b strings.Builder
			for i, s := range sections {
				if i > 0 {
					b.WriteString("\n")
				}
				b.WriteString(s)
				if slices.Contains(w.State.Focus, s) {
					b.WriteString("  (focus)")
				}
				b.WriteString("\n")
				for _, k := range katas.InSection(s) {
					b.WriteString(line(w, k))
					if problems {
						b.WriteString("      " + strings.Join(k.Problems, ", ") + "\n")
					}
				}
			}
			fmt.Fprintf(&b, "\n%d templates\n", len(katas.All()))
			return write(env, b.String())
		},
	}
	cmd.Flags().StringSliceVarP(&sections, "section", "s", nil, "only these sections")
	cmd.Flags().BoolVarP(&problems, "problems", "p", false, "show the problems each template covers")
	return cmd
}

func lookupCmd(env Env) *cobra.Command {
	return &cobra.Command{
		Use:   "lookup <problem>",
		Short: "Find the templates behind a problem, e.g. lookup daily temperatures",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			q := strings.Join(args, " ")
			ks := katas.ForProblem(q)
			if len(ks) == 0 {
				return fmt.Errorf("no template lists a problem matching %q", q)
			}
			w, err := practice.Open(env.Root)
			if err != nil {
				return err
			}
			var b strings.Builder
			for _, k := range ks {
				b.WriteString(line(w, k))
			}
			return write(env, b.String())
		},
	}
}

func focusCmd(env Env) *cobra.Command {
	var reset bool
	cmd := &cobra.Command{
		Use:   "focus [section...]",
		Short: "Show or set the sections you are working through (used by warmup)",
		RunE: func(_ *cobra.Command, args []string) error {
			w, err := practice.Open(env.Root)
			if err != nil {
				return err
			}
			if len(args) > 0 || reset {
				if err := w.SetFocus(args); err != nil {
					return err
				}
			}
			if len(w.State.Focus) == 0 {
				return write(env, "No focus. Sections: "+strings.Join(katas.Sections(), ", ")+"\n")
			}
			return write(env, "Focus: "+strings.Join(w.State.Focus, ", ")+"\n")
		},
	}
	cmd.Flags().BoolVar(&reset, "clear", false, "clear the focus")
	return cmd
}

func warmupCmd(env Env) *cobra.Command {
	var req practice.WarmupRequest
	var opts drillOptions
	cmd := &cobra.Command{
		Use:   "warmup",
		Short: "Fresh drill: one template per --target and per --review, topped up from focus to -n; one random variant each",
		Example: "  kata-machine warmup\n" +
			"  kata-machine warmup -r \"daily temperatures\"\n" +
			"  kata-machine warmup -t \"redundant connection\" -t \"word ladder\" -r \"partition equal subset sum\"",
		Args: cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			if req.Count < 0 {
				return errors.New("-n must not be negative")
			}
			w, err := practice.Open(env.Root)
			if err != nil {
				return err
			}
			plan, err := w.Warmup(req)
			if err != nil {
				return err
			}
			var b strings.Builder
			for _, u := range plan.Unmatched {
				fmt.Fprintf(&b, "no template for %q, skipped\n", u)
			}
			if err := write(env, b.String()); err != nil {
				return err
			}
			return drill(env, w, plan.Katas, opts)
		},
	}
	opts.flags(cmd)
	cmd.Flags().BoolVar(&opts.full, "full", false, "drill every function of each template instead of one random variant")
	cmd.Flags().IntVarP(&req.Count, "count", "n", 1, "minimum templates besides reviews; focus fills what targets leave")
	cmd.Flags().StringArrayVarP(&req.Targets, "target", "t", nil, "a problem you will solve today (repeatable): one template each")
	cmd.Flags().StringArrayVarP(&req.Reviews, "review", "r", nil, "a review problem, template, or section (repeatable): one template each")
	return cmd
}

func drillCmd(env Env) *cobra.Command {
	var opts drillOptions
	var one bool
	cmd := &cobra.Command{
		Use:   "drill [template|section...]",
		Short: "Fresh drill of specific templates or whole sections (everything if none)",
		Example: "  kata-machine drill graphs\n" +
			"  kata-machine drill union-find dijkstra nearest\n" +
			"  kata-machine drill --one dp-grid",
		RunE: func(_ *cobra.Command, args []string) error {
			ks, err := selectKatas(args)
			if err != nil {
				return err
			}
			w, err := practice.Open(env.Root)
			if err != nil {
				return err
			}
			opts.full = !one
			return drill(env, w, ks, opts)
		},
	}
	opts.flags(cmd)
	cmd.Flags().BoolVar(&one, "one", false, "drill one random variant of each template instead of every function")
	return cmd
}

func startCmd(env Env) *cobra.Command {
	return &cobra.Command{
		Use:   "start",
		Short: "Start the drill's clock (warmup and drill only write the stubs)",
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			w, err := practice.Open(env.Root)
			if err != nil {
				return err
			}
			return start(env, w)
		},
	}
}

func start(env Env, w *practice.Workspace) error {
	running, err := w.Start(env.Now())
	if err != nil {
		return err
	}
	var b strings.Builder
	d := w.State.Drill
	switch {
	case running && !d.Paused.IsZero():
		fmt.Fprintf(&b, "Clock paused at %s; run `%s resume` to continue.\n", d.Elapsed(env.Now()).Round(time.Second), program)
	case running:
		fmt.Fprintf(&b, "Clock already running for %s.\n", d.Elapsed(env.Now()).Round(time.Second))
	default:
		b.WriteString("Clock started. Files:\n")
	}
	for _, id := range w.State.Drill.Templates {
		k, _ := katas.Find(id)
		fmt.Fprintf(&b, "  %s\n", filepath.Join(w.Dir(k), k.Pkg+".go"))
	}
	fmt.Fprintf(&b, "Run `%s test` as you finish each one.\n", program)
	return write(env, b.String())
}

func pauseCmd(env Env) *cobra.Command {
	return &cobra.Command{
		Use:   "pause",
		Short: "Pause the drill's clock; time until resume does not count",
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			w, err := practice.Open(env.Root)
			if err != nil {
				return err
			}
			paused, err := w.Pause(env.Now())
			if err != nil {
				return err
			}
			elapsed := w.State.Drill.Elapsed(env.Now()).Round(time.Second)
			if paused {
				return write(env, fmt.Sprintf("Clock already paused at %s.\n", elapsed))
			}
			return write(env, fmt.Sprintf("Clock paused at %s. Run `%s resume` to continue.\n", elapsed, program))
		},
	}
}

func resumeCmd(env Env) *cobra.Command {
	return &cobra.Command{
		Use:   "resume",
		Short: "Resume a paused clock",
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			w, err := practice.Open(env.Root)
			if err != nil {
				return err
			}
			gap, err := w.Resume(env.Now())
			if err != nil {
				return err
			}
			return write(env, fmt.Sprintf("Clock resumed at %s after a %s pause.\n",
				w.State.Drill.Elapsed(env.Now()).Round(time.Second), gap.Round(time.Second)))
		},
	}
}

type statusJSON struct {
	Started        *time.Time       `json:"started"`
	ElapsedSeconds int              `json:"elapsedSeconds"`
	Done           bool             `json:"done"`
	Paused         bool             `json:"paused"`
	Templates      []templateStatus `json:"templates"`
}

type templateStatus struct {
	ID           string     `json:"id"`
	Variant      string     `json:"variant,omitempty"`
	Title        string     `json:"title"`
	Passed       bool       `json:"passed"`
	PassedAt     *time.Time `json:"passedAt,omitempty"`
	SplitSeconds int        `json:"splitSeconds,omitempty"`
	BestSeconds  int        `json:"bestSeconds,omitempty"`
	NewBest      bool       `json:"newBest,omitempty"`
}

func statusCmd(env Env) *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show the drill: which templates passed, their splits, and the clock",
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			w, err := practice.Open(env.Root)
			if err != nil {
				return err
			}
			rep, err := w.Status(env.Now())
			if err != nil {
				return err
			}
			if !asJSON {
				return write(env, rep.Summary())
			}
			b, err := json.MarshalIndent(toJSON(rep), "", "  ")
			if err != nil {
				return err
			}
			return write(env, string(b)+"\n")
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "machine-readable output")
	return cmd
}

func toJSON(rep practice.Report) statusJSON {
	out := statusJSON{ElapsedSeconds: int(rep.Elapsed.Seconds()), Done: rep.Done, Paused: rep.Paused, Templates: []templateStatus{}}
	if !rep.Started.IsZero() {
		out.Started = &rep.Started
	}
	for _, r := range rep.Results {
		k, _ := katas.Find(r.ID)
		ts := templateStatus{ID: r.ID, Variant: r.Variant, Title: k.Title, Passed: r.Passed, SplitSeconds: int(r.Split.Seconds()),
			BestSeconds: int(r.Best.Seconds()), NewBest: r.NewBest}
		if r.Passed {
			ts.PassedAt = &r.Solved
		}
		out.Templates = append(out.Templates, ts)
	}
	return out
}

func testCmd(env Env) *cobra.Command {
	var verbose bool
	cmd := &cobra.Command{
		Use:   "test [template...]",
		Short: "Test the drill; each template's first pass records a split and maybe a new best",
		RunE: func(cmd *cobra.Command, args []string) error {
			w, err := practice.Open(env.Root)
			if err != nil {
				return err
			}
			out := io.Discard
			if verbose {
				out = env.Out
			}
			rep, err := w.Check(cmd.Context(), env.Run, out, args, verbose, env.Now)
			if err != nil {
				return err
			}
			if err := write(env, rep.Summary()); err != nil {
				return err
			}
			for _, r := range rep.Results {
				if !r.Passed {
					return fmt.Errorf("%w (run `%s test -v` for details)", ErrTestsFailed, program)
				}
			}
			return nil
		},
	}
	cmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "show go test output")
	return cmd
}

func explainCmd(env Env) *cobra.Command {
	return &cobra.Command{
		Use:   "explain <template>",
		Short: "Explain a template: what it is for, how to spot it, the steps, an example, and pitfalls",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			k, ok := katas.Find(args[0])
			if !ok {
				return unknown(args[0])
			}
			guide, err := k.Guide()
			if err != nil {
				return err
			}
			_, err = env.Out.Write(guide)
			return err
		},
	}
}

func solutionCmd(env Env) *cobra.Command {
	return &cobra.Command{
		Use:   "solution <template>",
		Short: "Print the reference implementation of a template",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			k, ok := katas.Find(args[0])
			if !ok {
				return unknown(args[0])
			}
			src, err := k.Solution()
			if err != nil {
				return err
			}
			_, err = env.Out.Write(src)
			return err
		},
	}
}

type drillOptions struct {
	noHints bool
	start   bool
	force   bool
	full    bool
}

func (o *drillOptions) flags(cmd *cobra.Command) {
	cmd.Flags().BoolVar(&o.noHints, "no-hints", false, "strip the \"Template:\" hints from stub docs")
	cmd.Flags().BoolVar(&o.start, "start", false, "start the clock right away")
	cmd.Flags().BoolVar(&o.force, "force", false, "replace the current drill even if it has unfinished, edited stubs")
}

func drill(env Env, w *practice.Workspace, ks []katas.Kata, opts drillOptions) error {
	edited, err := w.Unfinished()
	switch {
	case errors.Is(err, practice.ErrUnfinished) && !opts.force:
		return fmt.Errorf("%w: %s; finish it, or pass --force to replace it", err, strings.Join(edited, ", "))
	case err != nil && !errors.Is(err, practice.ErrUnfinished):
		return err
	}
	var variants map[string]string
	if !opts.full {
		if variants, err = practice.RandomVariants(ks, env.Intn); err != nil {
			return err
		}
	}
	if err := w.Drill(ks, variants, !opts.noHints, env.Now()); err != nil {
		return err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Drill: %d templates in %s\n", len(ks), w.Root)
	for _, k := range ks {
		b.WriteString(line(w, k))
		if v := variants[k.ID]; v != "" {
			fmt.Fprintf(&b, "      just %s\n", v)
		}
	}
	if err := write(env, b.String()); err != nil {
		return err
	}
	if opts.start {
		return start(env, w)
	}
	guides := ""
	if !opts.noHints {
		guides = fmt.Sprintf("Each folder has a GUIDE.md (or `%s explain <template>`). ", program)
	}
	return write(env, fmt.Sprintf("\n%sRun `%s start` when you sit down to start the clock.\n", guides, program))
}

func line(w *practice.Workspace, k katas.Kata) string {
	s := fmt.Sprintf("  %-18s %s", k.ID, k.Title)
	switch best, v := w.Best(k.ID); {
	case best > 0 && v != "":
		s += fmt.Sprintf("  (best %s, %s)", best.Round(time.Second), v)
	case best > 0:
		s += fmt.Sprintf("  (best %s)", best.Round(time.Second))
	}
	return s + "\n"
}

func selectKatas(args []string) ([]katas.Kata, error) {
	if len(args) == 0 {
		return katas.All(), nil
	}
	var out []katas.Kata
	seen := map[string]bool{}
	add := func(k katas.Kata) {
		if !seen[k.ID] {
			seen[k.ID] = true
			out = append(out, k)
		}
	}
	for _, a := range args {
		if ks := katas.InSection(a); len(ks) > 0 {
			for _, k := range ks {
				add(k)
			}
			continue
		}
		k, ok := katas.Find(a)
		if !ok {
			return nil, unknown(a)
		}
		add(k)
	}
	return out, nil
}

func write(env Env, s string) error {
	_, err := io.WriteString(env.Out, s)
	return err
}

func unknown(name string) error {
	return fmt.Errorf("unknown template or section %q; run `%s list`", name, program)
}

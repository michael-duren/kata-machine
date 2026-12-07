// Package cli implements the application's command-line commands.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os/exec"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/michael-duren/kata-machine/internal/katas"
	"github.com/michael-duren/kata-machine/internal/practice"
)

const program = "kata-machine"

// Env carries the outside world a command touches: output, the practice root, the clock, and process execution.
type Env struct {
	Out  io.Writer
	Root string
	Now  func() time.Time
	Exec func(ctx context.Context, dir string, out io.Writer, name string, args ...string) error
	Rand *rand.Rand
}

// Exec runs name with args in dir, streaming combined output to out.
func Exec(ctx context.Context, dir string, out io.Writer, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Stdout, cmd.Stderr = out, out
	return cmd.Run()
}

// Run executes the command named in args against env.
func Run(ctx context.Context, args []string, env Env) error {
	if env.Now == nil {
		env.Now = time.Now
	}
	if env.Exec == nil {
		env.Exec = Exec
	}
	root := &cobra.Command{
		Use:   program,
		Short: "Drill algorithm templates until they are muscle memory",
		Long: "kata-machine generates daily practice folders of algorithm stubs with tests.\n" +
			"Implement the stubs, run `kata-machine test`, repeat tomorrow.",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.SetArgs(args)
	root.SetOut(env.Out)
	root.SetErr(env.Out)
	root.CompletionOptions.DisableDefaultCmd = true
	root.AddCommand(listCmd(env), newCmd(env), testCmd(env), solutionCmd(env))
	return root.ExecuteContext(ctx)
}

func listCmd(env Env) *cobra.Command {
	var categories []string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List katas grouped by category",
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			cats := katas.Categories()
			if len(categories) > 0 {
				if err := checkCategories(categories); err != nil {
					return err
				}
				cats = categories
			}
			width := 0
			for _, k := range katas.All() {
				width = max(width, len(k.ID))
			}
			var b strings.Builder
			for i, c := range cats {
				if i > 0 {
					b.WriteString("\n")
				}
				b.WriteString(c + "\n")
				for _, k := range katas.InCategory(c) {
					fmt.Fprintf(&b, "  %-*s  %s\n", width, k.ID, k.Title)
				}
			}
			fmt.Fprintf(&b, "\n%d katas\n", len(katas.All()))
			_, err := io.WriteString(env.Out, b.String())
			return err
		},
	}
	cmd.Flags().StringSliceVarP(&categories, "category", "c", nil, "only show these categories")
	return cmd
}

func newCmd(env Env) *cobra.Command {
	var categories []string
	var count int
	var noHints bool
	cmd := &cobra.Command{
		Use:   "new [kata...]",
		Short: "Create the next practice day (all katas unless filtered)",
		Example: "  kata-machine new\n" +
			"  kata-machine new -c graphs -c trees\n" +
			"  kata-machine new -n 5 --no-hints\n" +
			"  kata-machine new dijkstra union-find",
		RunE: func(_ *cobra.Command, names []string) error {
			selected, err := selectKatas(names, categories)
			if err != nil {
				return err
			}
			if count < 0 {
				return errors.New("--random must be positive")
			}
			if count > 0 && count < len(selected) {
				r := env.Rand
				if r == nil {
					r = rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
				}
				r.Shuffle(len(selected), func(i, j int) { selected[i], selected[j] = selected[j], selected[i] })
				selected = selected[:count]
			}
			day, err := practice.Create(env.Root, selected, !noHints, env.Now())
			if err != nil {
				return err
			}
			var b strings.Builder
			fmt.Fprintf(&b, "Created day %d with %d katas in %s\n", day.Number, len(day.Katas), day.Dir)
			for _, id := range day.Katas {
				b.WriteString("  " + id + "\n")
			}
			fmt.Fprintf(&b, "\nImplement the stubs, then run: %s test\n", program)
			_, err = io.WriteString(env.Out, b.String())
			return err
		},
	}
	cmd.Flags().StringSliceVarP(&categories, "category", "c", nil, "include every kata in these categories")
	cmd.Flags().IntVarP(&count, "random", "n", 0, "pick this many katas at random from the selection")
	cmd.Flags().BoolVar(&noHints, "no-hints", false, "strip the \"Template:\" hints from stub docs")
	return cmd
}

func testCmd(env Env) *cobra.Command {
	var dayNum int
	var verbose bool
	cmd := &cobra.Command{
		Use:   "test [kata...]",
		Short: "Run the tests for the latest (or a given) practice day",
		RunE: func(cmd *cobra.Command, names []string) error {
			day, err := loadDay(env.Root, dayNum)
			if err != nil {
				return err
			}
			pkgs, err := dayPackages(day, names)
			if err != nil {
				return err
			}
			goArgs := []string{"test", "-count=1"}
			if verbose {
				goArgs = append(goArgs, "-v")
			}
			goArgs = append(goArgs, pkgs...)
			runErr := env.Exec(cmd.Context(), env.Root, env.Out, "go", goArgs...)
			elapsed := env.Now().Sub(day.Started).Round(time.Second)
			_, err = fmt.Fprintf(env.Out, "\nday %d: %s since start\n", day.Number, elapsed)
			if runErr != nil {
				return fmt.Errorf("tests failed: %w", runErr)
			}
			return err
		},
	}
	cmd.Flags().IntVarP(&dayNum, "day", "d", 0, "day number (default: latest)")
	cmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "pass -v to go test")
	return cmd
}

func solutionCmd(env Env) *cobra.Command {
	return &cobra.Command{
		Use:   "solution <kata>",
		Short: "Print the reference solution for a kata",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			k, ok := katas.Find(args[0])
			if !ok {
				return unknownKata(args[0])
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

func selectKatas(names, categories []string) ([]katas.Kata, error) {
	if err := checkCategories(categories); err != nil {
		return nil, err
	}
	if len(names) == 0 && len(categories) == 0 {
		return katas.All(), nil
	}
	var out []katas.Kata
	for _, k := range katas.All() {
		if slices.Contains(categories, k.Category) {
			out = append(out, k)
		}
	}
	for _, name := range names {
		k, ok := katas.Find(name)
		if !ok {
			return nil, unknownKata(name)
		}
		if !slices.Contains(out, k) {
			out = append(out, k)
		}
	}
	return out, nil
}

func checkCategories(categories []string) error {
	known := katas.Categories()
	for _, c := range categories {
		if !slices.Contains(known, c) {
			return fmt.Errorf("unknown category %q; categories: %s", c, strings.Join(known, ", "))
		}
	}
	return nil
}

func unknownKata(name string) error {
	return fmt.Errorf("unknown kata %q; run `%s list` to see them", name, program)
}

func loadDay(root string, n int) (practice.Day, error) {
	if n < 0 {
		return practice.Day{}, errors.New("--day must be positive")
	}
	if n == 0 {
		return practice.Latest(root)
	}
	return practice.Load(root, n)
}

func dayPackages(day practice.Day, names []string) ([]string, error) {
	if len(names) == 0 {
		return []string{day.Pattern()}, nil
	}
	var pkgs []string
	for _, name := range names {
		k, ok := katas.Find(name)
		if !ok {
			return nil, unknownKata(name)
		}
		if !slices.Contains(day.Katas, k.ID) {
			return nil, fmt.Errorf("kata %q is not in day %d", k.ID, day.Number)
		}
		pkgs = append(pkgs, day.Package(k))
	}
	return pkgs, nil
}

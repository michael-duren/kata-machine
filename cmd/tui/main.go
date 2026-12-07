// Command tui runs the terminal interface.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/michael-duren/kata-machine/internal/config"
	"github.com/michael-duren/kata-machine/internal/practice"
	"github.com/michael-duren/kata-machine/internal/tui"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	err := run(ctx)
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	settings, err := config.Load(os.Getenv("APP_CONFIG_FILE"), os.LookupEnv)
	if err != nil {
		return err
	}
	editor := strings.Fields(os.Getenv("EDITOR"))
	if len(editor) == 0 {
		editor = []string{"nvim"}
	}
	deps := tui.Deps{
		Root:   settings.PracticeDir,
		Run:    practice.Exec,
		Now:    time.Now,
		Editor: func(path string) *exec.Cmd { return exec.Command(editor[0], append(editor[1:], path)...) },
	}
	_, err = tea.NewProgram(tui.New(ctx, deps), tea.WithContext(ctx)).Run()
	if errors.Is(err, tea.ErrProgramKilled) || errors.Is(err, tea.ErrInterrupted) {
		return nil
	}
	return err
}

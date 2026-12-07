// Command tui runs the terminal interface.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/michael-duren/kata-machine/internal/config"
	"github.com/michael-duren/kata-machine/internal/katas"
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
	create := func(ks []katas.Kata, hints bool) (practice.Day, error) {
		return practice.Create(settings.PracticeDir, ks, hints, time.Now())
	}
	_, err = tea.NewProgram(tui.New(create), tea.WithContext(ctx)).Run()
	if errors.Is(err, tea.ErrProgramKilled) || errors.Is(err, tea.ErrInterrupted) {
		return nil
	}
	return err
}

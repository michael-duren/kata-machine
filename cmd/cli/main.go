// Command cli runs the command-line interface.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"time"

	"github.com/michael-duren/kata-machine/internal/cli"
	"github.com/michael-duren/kata-machine/internal/config"
	"github.com/michael-duren/kata-machine/internal/practice"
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
	return cli.Run(ctx, os.Args[1:], cli.Env{
		Out:  os.Stdout,
		Root: settings.PracticeDir,
		Now:  time.Now,
		Run:  practice.Exec,
	})
}

package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/mahdi-lnx/lvs/internal/cli"
)

func main() {
	appConfig := cli.Config{
		Addr:        "localhost",
		Port:        5173,
		Verbose:     false,
		Watch:       filepath.Join("."),
		Recursive:   true,
		ReloadDelay: 170 * time.Millisecond,
		Ignore: []string{
			// common files/dirs paths to ignore in the js community
			filepath.Join(".git"),
			filepath.Join("node_modules"),
			filepath.Join(".env"),
			filepath.Join(".env.*"),
			filepath.Join("build"),
			filepath.Join("dist"),
			filepath.Join(".next"),

			// temp files that nvim creates when editing and saving a file
			filepath.Join("*.swp"),
			filepath.Join("*~"),
		},
	}

	err := appConfig.Parse(os.Args[1:])

	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Println(err)
			os.Exit(0)
		}
		fmt.Fprintln(os.Stderr, fmt.Errorf("%w\n", err))
		os.Exit(1)
	}

	logger := newAppLogger(appConfig.Verbose)

	ctx, cancelCtx := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT, syscall.SIGTERM,
	)

	defer cancelCtx()

	err = run(ctx, appConfig, logger)

	if err != nil {
		fmt.Fprintln(os.Stderr, fmt.Errorf("%w\n", err))
		os.Exit(1)
	}
}

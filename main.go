package main

import (
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/mahdi-lnx/lvs/internal/cli"
)

func run(config cli.Config, logger *slog.Logger) error {
	//TODO: completet this function

	return nil
}

func main() {
	appConfig := cli.Config{
		Addr:    "localhost",
		Port:    5173,
		Verbose: true,
		Watch:   filepath.Join("."),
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

	run(appConfig, logger)
}

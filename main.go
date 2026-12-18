package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/mahdi-lnx/lvs/internal/cli"
)

func main() {
	appConfig := cli.Config{
		Addr:      "localhost",
		Port:      5173,
		Verbose:   true,
		Watch:     filepath.Join("."),
		Recursive: true,
		Ignore: []string{
			// common files/dirs paths to ignore in the js community
			filepath.Join(".git"),
			filepath.Join("node_modules"),
			filepath.Join(".env"),
			filepath.Join(".env.*"),
			filepath.Join("build"),
			filepath.Join("dist"),
			filepath.Join(".next"),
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

	ctx := context.TODO() //TODO: finish this ctx setup

	err = run(ctx, appConfig, logger)

	if err != nil {
		fmt.Fprintln(os.Stderr, fmt.Errorf("%w\n", err))
		os.Exit(1)
	}
}

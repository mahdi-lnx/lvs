package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/mahdi-lnx/lv/internal/cli"
)

func run(config cli.Config, logger *log.Logger) error {
	//TODO: completet this function

	return nil
}

func main() {

	logger := log.New(os.Stderr, "", log.LUTC) // TODO: set the correct flag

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
		logger.Fatalln(fmt.Errorf("%w\n", err))
	}

	fmt.Println(appConfig)

	run(appConfig, logger)
}

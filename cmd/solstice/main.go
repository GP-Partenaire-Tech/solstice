package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/GP-Partenaire-Tech/solstice/internal/config"
)

var version = "dev"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("solstice", flag.ContinueOnError)
	flags.SetOutput(stderr)

	showVersion := flags.Bool("version", false, "print Solstice version and exit")
	configPath := flags.String("config", "", "path to configuration file (.json, .yaml, .yml)")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	if *showVersion {
		fmt.Fprintf(stdout, "solstice %s\n", version)
		return 0
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(stderr, "error loading configuration: %v\n", err)
		return 1
	}

	fmt.Fprintf(stdout, "solstice %s ready (listen=%s:%d, data_dir=%s, log_level=%s)\n",
		version, cfg.Host, cfg.Port, cfg.DataDir, cfg.LogLevel)
	return 0
}

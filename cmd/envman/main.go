package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"envman/internal/ci"
	"envman/internal/envfile"
	"envman/internal/manifest"
)

var version = "dev"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("envman", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	var (
		manifestPath string
		outputPath   string
		doGenerate   bool
		doSync       bool
		doCheck      bool
		doCI         bool
		showVersion  bool
	)

	fs.StringVar(&manifestPath, "m", "env-manifest.yml", "Path to the manifest file")
	fs.StringVar(&manifestPath, "manifest", "env-manifest.yml", "Path to the manifest file")
	fs.StringVar(&outputPath, "o", ".env", "Target .env file path")
	fs.StringVar(&outputPath, "output", ".env", "Target .env file path")

	fs.BoolVar(&doGenerate, "generate", false, "Generate a new .env template from the manifest")
	fs.BoolVar(&doSync, "sync", false, "Reorder and sync an existing .env file with the manifest")
	fs.BoolVar(&doCheck, "check-manifest", false, "Validate the manifest file syntax")
	fs.BoolVar(&doCI, "ci", false, "Validate CI secrets and variables against the manifest")
	fs.BoolVar(&showVersion, "version", false, "Print envman version and exit")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if showVersion {
		fmt.Printf("envman %s\n", version)
		return nil
	}

	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected positional arguments: %s", strings.Join(fs.Args(), " "))
	}

	actions := 0
	for _, active := range []bool{doGenerate, doSync, doCheck, doCI} {
		if active {
			actions++
		}
	}
	if actions == 0 {
		return errors.New("an action flag is required: --generate, --sync, --check-manifest, or --ci")
	}
	if actions > 1 {
		return errors.New("actions --generate, --sync, --check-manifest, and --ci are mutually exclusive")
	}

	m, err := manifest.Parse(manifestPath)
	if err != nil {
		return err
	}

	switch {
	case doGenerate:
		return envfile.Generate(m, outputPath)
	case doSync:
		return envfile.Sync(m, outputPath)
	case doCheck:
		fmt.Printf("Manifest %q is valid (%d section(s), %d secrets, %d variables).\n",
			manifestPath, len(m.Sections), m.SecretCount, m.VariableCount)
		return nil
	case doCI:
		return ci.Validate(m)
	default:
		return nil
	}
}

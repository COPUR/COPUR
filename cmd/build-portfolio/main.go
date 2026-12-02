package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/COPUR/COPUR/portfolio/internal/portfolio"
)

const (
	exitOK         = 0
	exitValidation = 1
	exitDrift      = 2
	exitGitHub     = 3
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	fs := flag.NewFlagSet("build-portfolio", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	build := fs.Bool("build", false, "Validate SSOT and write deterministic outputs")
	check := fs.Bool("check", false, "Validate SSOT and verify byte-exact parity on disk")
	verify := fs.Bool("verify-github", false, "Verify live GitHub repo visibilities")
	offline := fs.Bool("offline", false, "Skip live GitHub visibility checks")
	strictVerify := fs.Bool("strict-verification", false, "Fail if any repo is unverified or pending")
	strictHygiene := fs.Bool("strict-hygiene", false, "Treat hygiene warnings as errors")
	catalogPath := fs.String("catalog", "catalog/portfolio-catalog.json", "Path to portfolio-catalog.json")
	schemaPath := fs.String("schema", "catalog/portfolio-catalog.schema.json", "Path to portfolio-catalog.schema.json")
	if err := fs.Parse(args); err != nil {
		return exitValidation
	}
	if *build == *check {
		fmt.Fprintln(os.Stderr, "ERROR: choose exactly one of --build or --check")
		return exitValidation
	}
	if *verify && *offline {
		fmt.Fprintln(os.Stderr, "ERROR: --verify-github and --offline are mutually exclusive")
		return exitValidation
	}
	root, err := findRoot()
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR loading catalog: %v\n", err)
		return exitValidation
	}
	catFile := resolve(root, *catalogPath)
	schemaFile := resolve(root, *schemaPath)
	raw, err := portfolio.LoadRaw(catFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR loading catalog: %v\n", err)
		return exitValidation
	}
	schemaErrors := portfolio.ValidateSchema(raw, schemaFile)
	catalog, parseErrors := portfolio.Parse(raw)
	all := append(schemaErrors, parseErrors...)
	if catalog == nil || len(all) > 0 {
		for _, err := range all {
			fmt.Fprintf(os.Stderr, "ERROR: %s\n", err)
		}
		return exitValidation
	}
	valErrors := portfolio.ValidateInvariants(catalog, *strictVerify)
	if len(valErrors) > 0 {
		for _, err := range valErrors {
			fmt.Fprintf(os.Stderr, "ERROR: %s\n", err)
		}
		return exitValidation
	}
	artifacts := portfolio.RenderAll(catalog)
	scan := map[string]string{}
	relCatalog := catFile
	if rel, err := filepath.Rel(root, catFile); err == nil {
		relCatalog = filepath.ToSlash(rel)
	}
	text, err := os.ReadFile(catFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR loading catalog: %v\n", err)
		return exitValidation
	}
	scan[relCatalog] = string(text)
	for key, value := range artifacts {
		scan[key] = value
	}
	findings := portfolio.ScanHygiene(catalog, scan, *strictHygiene)
	blocking := false
	for _, finding := range findings {
		fmt.Fprintf(os.Stderr, "[%s] %s (%s): %s\n", finding.Severity, finding.RuleID, finding.Location, finding.Detail)
		if finding.Severity == "CRITICAL" || (*strictHygiene && finding.Severity == "WARNING") {
			blocking = true
		}
	}
	if blocking {
		return exitValidation
	}
	if *verify {
		result, err := portfolio.VerifyVisibility(catalog, portfolio.GhVisibilityGateway{}, *strictVerify)
		if err != nil {
			fmt.Fprintf(os.Stderr, "ERROR verifying GitHub visibilities: %v\n", err)
			return exitGitHub
		}
		for _, warn := range result.Warnings {
			fmt.Fprintf(os.Stderr, "WARNING: %s\n", warn)
		}
		if !result.OK {
			for _, err := range result.Errors {
				fmt.Fprintf(os.Stderr, "ERROR: %s\n", err)
			}
			return exitGitHub
		}
		fmt.Printf("GitHub visibility verified for %d repositories.\n", result.Checked)
	}
	if *build {
		written, unchanged, err := portfolio.WriteAll(root, artifacts)
		if err != nil {
			fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
			return exitValidation
		}
		fmt.Printf("Built SSOT outputs: written=%d, unchanged=%d\n", written, unchanged)
		return exitOK
	}
	diffs := portfolio.CheckAll(root, artifacts)
	if len(diffs) > 0 {
		for _, diff := range diffs {
			fmt.Fprintln(os.Stderr, diff)
		}
		return exitDrift
	}
	fmt.Printf("Check passed: all %d deterministic files match SSOT byte-for-byte.\n", len(artifacts))
	return exitOK
}

func findRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("go.mod not found from %s", dir)
		}
		dir = parent
	}
}

func resolve(root, path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(root, filepath.FromSlash(path))
}

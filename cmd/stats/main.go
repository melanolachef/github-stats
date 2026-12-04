package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/melanolachef/github-stats/internal/github"
	"github.com/melanolachef/github-stats/internal/stats"
	"github.com/melanolachef/github-stats/internal/svg"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("github-stats", flag.ContinueOnError)

	defaultUser := os.Getenv("GITHUB_USER")
	if defaultUser == "" {
		defaultUser = os.Getenv("GITHUB_REPOSITORY_OWNER")
	}

	user := fs.String("user", defaultUser, "GitHub username")
	outDir := fs.String("out", "dist", "Output directory for generated SVGs")
	themeName := fs.String("theme", "shinji", "Color theme (shinji, dark, light, tokyonight, catppuccin)")
	topN := fs.Int("top", 6, "Maximum number of top languages to display")
	exclude := fs.String("exclude", "", "Comma-separated list of languages to exclude")
	includeForks := fs.Bool("include-forks", false, "Include forked repositories in stats")
	timeout := fs.Duration("timeout", 20*time.Second, "Request timeout")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if *user == "" {
		return errors.New("missing -user flag (or GITHUB_USER / GITHUB_REPOSITORY_OWNER env)")
	}

	token := strings.TrimSpace(os.Getenv("GITHUB_TOKEN"))
	if token == "" {
		return errors.New("missing GITHUB_TOKEN environment variable")
	}
	if strings.ContainsAny(token, "\r\n") {
		return errors.New("invalid GITHUB_TOKEN: contains newline characters")
	}

	theme, err := svg.ThemeByName(*themeName)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	client := github.NewClient(token)
	profile, err := client.FetchProfile(ctx, *user, *includeForks)
	if err != nil {
		return err
	}

	summary := stats.Build(profile, stats.Options{
		TopN:    *topN,
		Exclude: stats.ParseExclude(*exclude),
	})

	statsSVG, err := svg.RenderStats(summary, theme)
	if err != nil {
		return err
	}

	langsSVG, err := svg.RenderLanguages(summary, theme)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	if err := writeAtomic(filepath.Join(*outDir, "stats.svg"), statsSVG); err != nil {
		return err
	}
	if err := writeAtomic(filepath.Join(*outDir, "langs.svg"), langsSVG); err != nil {
		return err
	}

	fmt.Printf("generated %s/stats.svg and %s/langs.svg for @%s\n", *outDir, *outDir, summary.Login)
	return nil
}

func writeAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".tmp-*.svg")
	if err != nil {
		return fmt.Errorf("create temp file for %s: %w", path, err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("write %s: %w", path, err)
	}
	if err := tmp.Chmod(0o644); err != nil {
		tmp.Close()
		return fmt.Errorf("chmod %s: %w", path, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close %s: %w", path, err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("rename %s: %w", path, err)
	}
	return nil
}

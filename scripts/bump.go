//go:build ignore

// Bump updates EnvLock's version across the repository and promotes
// CHANGELOG.md's [Unreleased] section for a new release.
//
// Usage:
//
//	go run scripts/bump.go [--dry-run] [--date YYYY-MM-DD] [--allow-empty] <version>
//	make bump VERSION=0.12.0
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var (
	semverRe         = regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	dateRe           = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	releaseVersionRe = regexp.MustCompile(`(?m)^RELEASE_VERSION\s*:=\s*(\d+\.\d+\.\d+)\s*$`)
)

type fileEdit struct {
	path    string
	summary string
	apply   func(content, oldVer, newVer string) (string, int, error)
}

type plannedWrite struct {
	path    string
	summary string
	count   int
	data    []byte
	perm    os.FileMode
}

func main() {
	dryRun := flag.Bool("dry-run", false, "preview changes without writing files")
	dateStr := flag.String("date", time.Now().Format("2006-01-02"), "release date (YYYY-MM-DD) for CHANGELOG.md")
	allowEmpty := flag.Bool("allow-empty", false, "allow an empty [Unreleased] section in CHANGELOG.md")
	flag.Parse()

	if flag.NArg() != 1 {
		fatalf("usage: go run scripts/bump.go [--dry-run] [--date YYYY-MM-DD] [--allow-empty] <version>")
	}

	newVer := strings.TrimPrefix(strings.TrimSpace(flag.Arg(0)), "v")
	if !semverRe.MatchString(newVer) {
		fatalf("invalid version %q: expected X.Y.Z (for example 0.12.0)", flag.Arg(0))
	}
	if !dateRe.MatchString(*dateStr) {
		fatalf("invalid date %q: expected YYYY-MM-DD", *dateStr)
	}

	oldVer, err := readCurrentVersion("Makefile")
	if err != nil {
		fatalf("%v", err)
	}
	if newVer == oldVer {
		fatalf("version is already %s", newVer)
	}

	edits := buildEdits(*dateStr, *allowEmpty)

	// Compute and validate every edit before touching disk.
	var writes []plannedWrite
	for _, e := range edits {
		info, err := os.Stat(e.path)
		if err != nil {
			fatalf("stat %s: %v", e.path, err)
		}
		raw, err := os.ReadFile(e.path)
		if err != nil {
			fatalf("read %s: %v", e.path, err)
		}

		content := string(raw)
		usesCRLF := strings.Contains(content, "\r\n")
		normalized := strings.ReplaceAll(content, "\r\n", "\n")

		updated, count, err := e.apply(normalized, oldVer, newVer)
		if err != nil {
			fatalf("%s: %v", e.path, err)
		}
		if count == 0 {
			fatalf("%s: no matching %s reference found", e.path, oldVer)
		}

		if usesCRLF {
			updated = strings.ReplaceAll(updated, "\n", "\r\n")
		}
		writes = append(writes, plannedWrite{
			path:    e.path,
			summary: e.summary,
			count:   count,
			data:    []byte(updated),
			perm:    info.Mode().Perm(),
		})
	}

	action := "Updated"
	if *dryRun {
		action = "Would update"
	}
	fmt.Printf("Bumping EnvLock %s -> %s (%s)\n\n", oldVer, newVer, *dateStr)
	for _, w := range writes {
		if !*dryRun {
			if err := os.WriteFile(w.path, w.data, w.perm); err != nil {
				fatalf("write %s: %v", w.path, err)
			}
		}
		fmt.Printf("  %s %s (%d %s: %s)\n", action, filepath.ToSlash(w.path), w.count, plural(w.count, "change", "changes"), w.summary)
	}

	fmt.Println()
	if *dryRun {
		fmt.Println("Dry run complete; no files were modified.")
		return
	}

	fmt.Println("Next steps (if run without `make bump`, run `make winres` first):")
	fmt.Println("  git add -A")
	fmt.Printf("  git commit -m \"release v%s\"\n", newVer)
	fmt.Printf("  git tag v%s\n", newVer)
	fmt.Printf("  git push origin main v%s\n", newVer)
}

func readCurrentVersion(makefilePath string) (string, error) {
	raw, err := os.ReadFile(makefilePath)
	if err != nil {
		return "", fmt.Errorf("read %s: %w", makefilePath, err)
	}
	normalized := strings.ReplaceAll(string(raw), "\r\n", "\n")
	m := releaseVersionRe.FindStringSubmatch(normalized)
	if m == nil {
		return "", fmt.Errorf("could not find RELEASE_VERSION in %s", makefilePath)
	}
	return m[1], nil
}

func buildEdits(releaseDate string, allowEmpty bool) []fileEdit {
	return []fileEdit{
		{
			path:    "Makefile",
			summary: "RELEASE_VERSION",
			apply: replaceExact(func(oldVer, newVer string) []stringPair {
				return []stringPair{{"RELEASE_VERSION := " + oldVer, "RELEASE_VERSION := " + newVer}}
			}),
		},
		{
			path:    filepath.FromSlash("cmd/version.go"),
			summary: "fallback Version",
			apply: replaceExact(func(oldVer, newVer string) []stringPair {
				return []stringPair{{`Version = "` + oldVer + `"`, `Version = "` + newVer + `"`}}
			}),
		},
		{
			path:    filepath.FromSlash("website/lib/shared.ts"),
			summary: "appVersion",
			apply: replaceExact(func(oldVer, newVer string) []stringPair {
				return []stringPair{{`export const appVersion = "v` + oldVer + `";`, `export const appVersion = "v` + newVer + `";`}}
			}),
		},
		{
			path:    "README.md",
			summary: "ENVLOCK_VERSION examples",
			apply:   replaceEnvlockVersionExamples(),
		},
		{
			path:    filepath.FromSlash("scripts/install.sh"),
			summary: "ENVLOCK_VERSION error hint",
			apply:   replaceExact(func(oldVer, newVer string) []stringPair { return []stringPair{{"e.g. v" + oldVer, "e.g. v" + newVer}} }),
		},
		{
			path:    filepath.FromSlash("scripts/install.ps1"),
			summary: "ENVLOCK_VERSION error hint",
			apply:   replaceExact(func(oldVer, newVer string) []stringPair { return []stringPair{{"e.g. v" + oldVer, "e.g. v" + newVer}} }),
		},
		{
			path:    filepath.FromSlash("website/content/docs/(getting-started)/installation.mdx"),
			summary: "ENVLOCK_VERSION examples",
			apply:   replaceEnvlockVersionExamples(),
		},
		{
			path:    filepath.FromSlash("website/content/docs/(guides)/ci-cd.mdx"),
			summary: "ENVLOCK_VERSION example",
			apply: replaceExact(func(oldVer, newVer string) []stringPair {
				return []stringPair{{"ENVLOCK_VERSION=v" + oldVer, "ENVLOCK_VERSION=v" + newVer}}
			}),
		},
		{
			path:    filepath.FromSlash("website/content/docs/(reference)/commands/version.mdx"),
			summary: "version output example",
			apply: replaceExact(func(oldVer, newVer string) []stringPair {
				return []stringPair{{"envlock version " + oldVer, "envlock version " + newVer}}
			}),
		},
		{
			path:    filepath.FromSlash("website/content/docs/(reference)/configuration.mdx"),
			summary: "ENVLOCK_VERSION example",
			apply: replaceExact(func(oldVer, newVer string) []stringPair {
				return []stringPair{{"`v" + oldVer + "`", "`v" + newVer + "`"}}
			}),
		},
		{
			path:    "CHANGELOG.md",
			summary: "promote [Unreleased] and update compare links",
			apply: func(content, oldVer, newVer string) (string, int, error) {
				return updateChangelog(content, oldVer, newVer, releaseDate, allowEmpty)
			},
		},
	}
}

type stringPair struct {
	old string
	new string
}

func replaceEnvlockVersionExamples() func(content, oldVer, newVer string) (string, int, error) {
	return replaceExact(func(oldVer, newVer string) []stringPair {
		return []stringPair{
			{"`v" + oldVer + "`", "`v" + newVer + "`"},
			{"ENVLOCK_VERSION=v" + oldVer, "ENVLOCK_VERSION=v" + newVer},
			{`ENVLOCK_VERSION = "v` + oldVer + `"`, `ENVLOCK_VERSION = "v` + newVer + `"`},
		}
	})
}

func replaceExact(pairsFn func(oldVer, newVer string) []stringPair) func(content, oldVer, newVer string) (string, int, error) {
	return func(content, oldVer, newVer string) (string, int, error) {
		total := 0
		for _, p := range pairsFn(oldVer, newVer) {
			n := strings.Count(content, p.old)
			if n == 0 {
				return "", 0, fmt.Errorf("expected pattern %q not found", p.old)
			}
			content = strings.ReplaceAll(content, p.old, p.new)
			total += n
		}
		return content, total, nil
	}
}

func updateChangelog(content, oldVer, newVer, releaseDate string, allowEmpty bool) (string, int, error) {
	if strings.Contains(content, "## ["+newVer+"]") {
		return "", 0, fmt.Errorf("section ## [%s] already exists", newVer)
	}

	const unreleasedHeading = "## [Unreleased]"
	idx := strings.Index(content, unreleasedHeading)
	if idx == -1 {
		return "", 0, fmt.Errorf("missing %q heading", unreleasedHeading)
	}

	afterHeading := idx + len(unreleasedHeading)
	rest := content[afterHeading:]
	nextIdx := strings.Index(rest, "\n## [")
	if nextIdx == -1 {
		return "", 0, fmt.Errorf("could not find a release heading after %q", unreleasedHeading)
	}

	body := strings.TrimSpace(rest[:nextIdx])
	if body == "" && !allowEmpty {
		return "", 0, fmt.Errorf("[Unreleased] section is empty (add entries or pass --allow-empty)")
	}

	var promoted string
	if body == "" {
		promoted = fmt.Sprintf("\n\n## [%s] - %s\n", newVer, releaseDate)
	} else {
		promoted = fmt.Sprintf("\n\n## [%s] - %s\n\n%s\n", newVer, releaseDate, body)
	}

	updated := content[:afterHeading] + promoted + rest[nextIdx:]

	oldRef := fmt.Sprintf("[Unreleased]: https://github.com/itskdhere/envlock/compare/v%s...HEAD", oldVer)
	if !strings.Contains(updated, oldRef) {
		return "", 0, fmt.Errorf("expected reference link %q not found", oldRef)
	}
	newRefs := fmt.Sprintf(
		"[Unreleased]: https://github.com/itskdhere/envlock/compare/v%s...HEAD\n[%s]: https://github.com/itskdhere/envlock/compare/v%s...v%s",
		newVer, newVer, oldVer, newVer,
	)
	updated = strings.Replace(updated, oldRef, newRefs, 1)

	return updated, 2, nil
}

func plural(n int, singular, plural string) string {
	if n == 1 {
		return singular
	}
	return plural
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "error: "+format+"\n", args...)
	os.Exit(1)
}

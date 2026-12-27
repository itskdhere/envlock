package cmd

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"slices"
	"strings"

	"github.com/itskdhere/envlock/pkg/ui"
	"github.com/itskdhere/envlock/pkg/vault"
	"github.com/mattn/go-isatty"
	"github.com/spf13/cobra"
)

var flagWhoamiAll bool

type vaultAuthStatus struct {
	lockFile string
	exists   bool
	pubKeys  []string
	names    map[string]string
	err      error
}

var whoamiCmd = &cobra.Command{
	Use:     "whoami",
	Aliases: []string{"id"},
	Short:   "Print your active public identity key",
	Long: `Derives and prints the public key (el_pub_...) for your active private key.
Never prints your private key, and works even if the .pub file is missing or the
key comes from ENVLOCK_KEY, ENVLOCK_KEY_PATH, or --key-file.

In a terminal, shows the key source, vault authorization status (if env.lock exists),
and any shadowed keys. When piped, prints only the bare public key (or one per line
with --all).`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		paths, err := resolvePaths()
		if err != nil {
			return err
		}
		piped := !isatty.IsTerminal(os.Stdout.Fd()) && !isatty.IsCygwinTerminal(os.Stdout.Fd())

		if flagWhoamiAll {
			entries, err := discoverAllKeySources(flagKeyFile)
			if err != nil {
				return err
			}
			if piped {
				return printWhoamiAllPiped(os.Stdout, os.Stderr, entries)
			}
			printWhoamiAll(os.Stdout, entries, inspectVault(paths.LockFile))
			return nil
		}

		rk, err := loadResolvedKey()
		if err != nil {
			return err
		}
		if piped {
			fmt.Println(rk.pubStr)
			return nil
		}
		printWhoamiDetails(os.Stdout, rk, inspectVault(paths.LockFile), otherDiscoveredKeys(rk.pubStr, rk.source))
		return nil
	},
}

func inspectVault(lockFile string) vaultAuthStatus {
	envelope, err := vault.ReadVault(lockFile)
	if errors.Is(err, fs.ErrNotExist) {
		return vaultAuthStatus{lockFile: lockFile}
	}
	if err != nil {
		return vaultAuthStatus{lockFile: lockFile, exists: true, err: err}
	}
	return vaultAuthStatus{
		lockFile: lockFile,
		exists:   true,
		pubKeys:  envelope.PubKeys(),
		names:    envelope.RecipientNames(),
	}
}

func printWhoamiDetails(w io.Writer, rk *resolvedKey, vs vaultAuthStatus, shadowed []keyCandidate) {
	fmt.Fprintf(w, "%s %s\n", ui.Bold("Public key"), ui.Subtle("(safe to share):"))
	fmt.Fprintf(w, "  %s\n\n", ui.Highlight(rk.pubStr))
	fmt.Fprintf(w, "%s  %s\n", ui.Bold("Source:"), rk.source)

	needsAccess := false
	switch {
	case !vs.exists && (flagEnv != "" || flagFile != ""):
		fmt.Fprintf(w, "%s   %s — %s\n", ui.Bold("Vault:"), vs.lockFile, ui.Subtle("not found"))
	case vs.exists && vs.err != nil:
		fmt.Fprintf(w, "%s   %s — unreadable: %v\n", ui.Bold("Vault:"), vs.lockFile, vs.err)
	case vs.exists && slices.Contains(vs.pubKeys, rk.pubStr):
		label := "recipients"
		if len(vs.pubKeys) == 1 {
			label = "recipient"
		}
		status := ui.Good("authorized")
		if name := vs.names[rk.pubStr]; name != "" {
			status = fmt.Sprintf("%s as %s", status, ui.Bold(sanitizeRecipientName(name)))
		}
		fmt.Fprintf(w, "%s   %s — %s (%d %s)\n", ui.Bold("Vault:"), vs.lockFile, status, len(vs.pubKeys), label)
	case vs.exists:
		fmt.Fprintf(w, "%s   %s — not authorized\n", ui.Bold("Vault:"), vs.lockFile)
		needsAccess = true
	}

	if n := len(shadowed); n > 0 {
		noun := "keys"
		if n == 1 {
			noun = "key"
		}
		fmt.Fprintf(w, "%s  %s\n", ui.Bold("Others:"), ui.Subtle(fmt.Sprintf("%d unused %s found — run 'el whoami --all' to view", n, noun)))
	}

	if needsAccess {
		fmt.Fprintln(w)
		fmt.Fprintln(w, ui.Subtle("To get access, ask a teammate to run:"))
		fmt.Fprintf(w, "  %s\n", ui.Highlight(fmt.Sprintf("el recipient add%s %s", targetFlagForLock(vs.lockFile), rk.pubStr)))
	}
}

func otherDiscoveredKeys(activePubKey, activeSource string) []keyCandidate {
	entries, err := discoverAllKeySources("")
	if err != nil {
		return nil
	}
	var others []keyCandidate
	for _, e := range entries {
		if e.source == activeSource || (e.err == nil && e.pubStr == activePubKey) {
			continue
		}
		others = append(others, keyCandidate{pubStr: e.pubStr, source: e.source, path: e.path})
	}
	return others
}

func printWhoamiAll(w io.Writer, entries []discoveredKey, vs vaultAuthStatus) {
	if len(entries) == 1 {
		fmt.Fprintf(w, "%s\n", ui.Bold("Found 1 key:"))
	} else {
		fmt.Fprintf(w, "%s %s\n", ui.Bold(fmt.Sprintf("Found %d keys", len(entries))), ui.Subtle("(first one is used):"))
	}
	switch {
	case !vs.exists && (flagEnv != "" || flagFile != ""):
		fmt.Fprintf(w, "%s %s — %s\n", ui.Bold("Vault:"), vs.lockFile, ui.Subtle("not found"))
	case vs.exists && vs.err != nil:
		fmt.Fprintf(w, "%s %s — unreadable: %v\n", ui.Bold("Vault:"), vs.lockFile, vs.err)
	}

	for i, e := range entries {
		fmt.Fprintln(w)
		var tags []string
		if i == 0 {
			tags = append(tags, ui.Good("active"))
		}
		if e.err != nil {
			tags = append(tags, fmt.Sprintf("invalid: %v", e.err))
			fmt.Fprintf(w, "  %d. %s — %s\n", i+1, ui.Bold(e.source), strings.Join(tags, ", "))
			continue
		}
		if vs.exists && vs.err == nil {
			if slices.Contains(vs.pubKeys, e.pubStr) {
				status := ui.Good("authorized")
				if name := vs.names[e.pubStr]; name != "" {
					status = fmt.Sprintf("%s as %s", status, ui.Bold(sanitizeRecipientName(name)))
				}
				tags = append(tags, status)
			} else {
				tags = append(tags, "not authorized")
			}
		}

		header := ui.Bold(e.source)
		if len(tags) > 0 {
			header += " — " + strings.Join(tags, ", ")
		}
		fmt.Fprintf(w, "  %d. %s\n", i+1, header)

		indent := strings.Repeat(" ", len(fmt.Sprintf("%d", i+1))+4)
		if i == 0 {
			fmt.Fprintf(w, "%s%s\n", indent, ui.Highlight(e.pubStr))
		} else {
			fmt.Fprintf(w, "%s%s\n", indent, ui.Subtle(e.pubStr))
		}
	}
}

func printWhoamiAllPiped(w, errW io.Writer, entries []discoveredKey) error {
	seen := make(map[string]bool)
	var warnings []string
	count := 0
	for i, e := range entries {
		if e.err != nil {
			if i == 0 {
				warnings = append(warnings, ui.Warning("Active key %s is invalid: %v", e.source, e.err))
			} else {
				warnings = append(warnings, ui.Warning("Skipping invalid key %s: %v", e.source, e.err))
			}
			continue
		}
		if e.pubStr == "" || seen[e.pubStr] {
			continue
		}
		seen[e.pubStr] = true
		fmt.Fprintln(w, e.pubStr)
		count++
	}
	if count == 0 {
		for _, e := range entries {
			if e.err != nil {
				return fmt.Errorf("failed to parse private key from %s: %w", e.source, e.err)
			}
		}
		return errors.New("no valid private key found")
	}
	for _, msg := range warnings {
		fmt.Fprintln(errW, msg)
	}
	return nil
}

func init() {
	whoamiCmd.Flags().BoolVarP(&flagWhoamiAll, "all", "a", false, "List all private key sources found on this machine")
	rootCmd.AddCommand(whoamiCmd)
}

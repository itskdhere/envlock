package cmd

import (
	"errors"
	"fmt"
	"os"
	osexec "os/exec"
	"path/filepath"
	"slices"

	"github.com/itskdhere/envlock/pkg/crypto"
	"github.com/itskdhere/envlock/pkg/env"
	"github.com/itskdhere/envlock/pkg/ui"
	"github.com/itskdhere/envlock/pkg/vault"
	"github.com/spf13/cobra"
)

var (
	flagKeygenGlobal bool
	flagKeygenLocal  bool
	flagKeygenOut    string
	flagKeygenStdout bool
	flagKeygenForce  bool
)

var keygenCmd = &cobra.Command{
	Use:   "keygen",
	Short: "Generate a Curve25519 (X25519) identity keypair",
	Long: `Generates a cryptographic X25519 keypair for envelope encryption.
The private key (el_sec_...) is saved readable only by you (0600 on Unix, an owner-only ACL on Windows).
The public key (el_pub_...) can be safely shared with teammates.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if flagKeygenGlobal && flagKeygenLocal {
			return errors.New("cannot specify both --global and --local")
		}
		if flagKeygenGlobal && flagKeygenOut != "" {
			return errors.New("cannot specify both --global and --out")
		}

		priv, pub, err := crypto.GenerateKeyPair()
		if err != nil {
			return fmt.Errorf("failed to generate keypair: %w", err)
		}

		privFormatted := crypto.FormatPrivateKey(priv)
		pubFormatted := crypto.FormatPublicKey(pub)

		if flagKeygenStdout {
			fmt.Printf("PRIVATE_KEY=%s\n", privFormatted)
			fmt.Printf("PUBLIC_KEY=%s\n", pubFormatted)
			return nil
		}

		isGlobal := flagKeygenGlobal
		if !flagKeygenGlobal && !flagKeygenLocal && flagKeygenOut == "" {
			var err error
			isGlobal, err = promptKeygenLocation()
			if err != nil {
				return err
			}
		}

		var privPath, pubPath string
		if isGlobal {
			var err error
			privPath, pubPath, err = GlobalKeyPaths()
			if err != nil {
				return err
			}
		} else if flagKeygenOut != "" {
			privPath = filepath.Join(flagKeygenOut, "envlock.key")
			pubPath = filepath.Join(flagKeygenOut, "envlock.pub")
		} else {
			privPath = "envlock.key"
			pubPath = "envlock.pub"
		}

		if !flagKeygenForce {
			if _, err := os.Stat(privPath); err == nil {
				return fmt.Errorf("key file %q already exists. Use --force / -y to overwrite", privPath)
			}
			if _, err := os.Stat(pubPath); err == nil {
				return fmt.Errorf("public key file %q already exists. Use --force / -y to overwrite", pubPath)
			}
		}

		if dir := filepath.Dir(privPath); dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0700); err != nil {
				return fmt.Errorf("failed to create directory %q: %w", dir, err)
			}
		}

		if err := env.WriteEnvFile(privPath, []byte(privFormatted+"\n")); err != nil {
			return fmt.Errorf("failed to write private key to %q: %w", privPath, err)
		}

		if err := os.WriteFile(pubPath, []byte(pubFormatted+"\n"), 0644); err != nil {
			return fmt.Errorf("failed to write public key to %q: %w", pubPath, err)
		}

		copied := ui.CopyToClipboardOSC52(pubFormatted)

		shareHint := "(share with your team)"
		if copied {
			shareHint = "(copied to clipboard, share with your team)"
		}

		lines := []string{
			fmt.Sprintf("🔒 %s %s", ui.Bold("Private:"), privPath),
			fmt.Sprintf("🌐 %s  %s", ui.Bold("Public:"), pubPath),
			"   " + ui.Subtle("Owner-only ACL — NEVER share or commit private key"),
			"",
			ui.Bold("Public Identity Key:") + " " + ui.Subtle(shareHint),
			fmt.Sprintf("  %s", ui.Highlight(pubFormatted)),
		}

		fmt.Println(ui.Banner("Keypair Generated Successfully", lines))
		if !isGlobal && notGitIgnored(privPath) {
			fmt.Println(ui.Warning("%s is not gitignored. Run 'envlock init' before committing, or use --global", privPath))
		}
		warnKeygenConflicts(isGlobal, flagKeygenOut, privPath, pubFormatted)
		return nil
	},
}

func warnKeygenConflicts(isGlobal bool, outDir, privPath, pubFormatted string) {
	if isGlobal {
		if _, _, localPath, ok := findLocalKey(); ok {
			if localPath == "envlock.key" {
				localPath = "./envlock.key"
			}
			fmt.Println(ui.Warning("Local %s exists and takes precedence over your global key", localPath))
		}
	} else if outDir == "" {
		if privGlobal, _, err := GlobalKeyPaths(); err == nil {
			if _, err := os.Stat(privGlobal); err == nil {
				fmt.Println(ui.Warning("Global key already exists at %s; ./envlock.key takes precedence in this directory", privGlobal))
			}
		}
	}

	paths, err := resolvePaths()
	if err != nil {
		return
	}
	lockFile := paths.LockFile
	envelope, err := vault.ReadVault(lockFile)
	if err != nil || slices.Contains(envelope.PubKeys(), pubFormatted) {
		return
	}

	altKeys := findAuthorizedCandidates(envelope.PubKeys(), pubFormatted, privPath)
	targetFlags := targetFlagForLock(lockFile)
	if len(altKeys) > 0 && altKeys[0].path != "" {
		fmt.Println(ui.Warning("Existing %s is not encrypted for this new key.\n  Authorize it using %s:\n    %s",
			lockFile, altKeys[0].source,
			ui.Highlight(fmt.Sprintf(`el recipient add%s %s --key-file "%s"`, targetFlags, pubFormatted, altKeys[0].path))))
	} else {
		fmt.Println(ui.Warning("Existing %s is not encrypted for this key yet.\n  Ask an authorized teammate to run:\n    %s",
			lockFile, ui.Highlight(fmt.Sprintf("el recipient add%s %s", targetFlags, pubFormatted))))
	}
}

func promptKeygenLocation() (bool, error) {
	globalDesc := "(user config directory)"
	if p, _, err := GlobalKeyPaths(); err == nil {
		globalDesc = fmt.Sprintf("(%s)", p)
	}

	options := []ui.SelectOption{
		{
			Label:       "Local project",
			Description: "(./envlock.key, ./envlock.pub)",
			Value:       "local",
		},
		{
			Label:       "Global user config",
			Description: globalDesc,
			Value:       "global",
		},
	}

	idx, err := ui.Select("Where would you like to save your keypair?", options, 0)
	if err != nil {
		return false, err
	}
	return idx == 1, nil
}

// notGitIgnored reports whether path is inside a git work tree and not ignored by it.
func notGitIgnored(path string) bool {
	cmd := osexec.Command("git", "check-ignore", "-q", filepath.Base(path))
	cmd.Dir = filepath.Dir(path)
	err := cmd.Run()
	var exitErr *osexec.ExitError
	return errors.As(err, &exitErr) && exitErr.ExitCode() == 1
}

func init() {
	keygenCmd.Flags().BoolVarP(&flagKeygenGlobal, "global", "g", false, "Save keys to global user config directory")
	keygenCmd.Flags().BoolVarP(&flagKeygenLocal, "local", "l", false, "Save keys to current directory (local project)")
	keygenCmd.Flags().StringVarP(&flagKeygenOut, "out", "o", "", "Directory to write key files to")
	keygenCmd.Flags().BoolVar(&flagKeygenStdout, "stdout", false, "Print keys directly to stdout without writing files")
	keygenCmd.Flags().BoolVarP(&flagKeygenForce, "force", "y", false, "Overwrite existing key files if present")

	rootCmd.AddCommand(keygenCmd)
}

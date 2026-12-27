package cmd

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/itskdhere/envlock/pkg/crypto"
	"github.com/itskdhere/envlock/pkg/env"
	"github.com/itskdhere/envlock/pkg/ui"
	"github.com/itskdhere/envlock/pkg/vault"
	"github.com/mattn/go-isatty"
	"github.com/spf13/cobra"
)

var (
	flagRecipientForce    bool
	errRecipientUnchanged = errors.New("recipient unchanged")
)

var recipientCmd = &cobra.Command{
	Use:     "recipient",
	Aliases: []string{"rec"},
	Short:   "List, add, or remove the public keys that can decrypt env.lock",
	// Without RunE, cobra prints help and exits 0 on a mistyped subcommand.
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

var recipientListCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List the public keys env.lock is encrypted for",
	Long: `Prints the public keys env.lock is encrypted for. In a terminal, your own key is
marked (you) and the active key source is shown; when piped, one key per line.
No private key is needed. A hand-edited list is only caught when the vault is decrypted.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		seen := make(map[string]bool)
		return forEachTarget(lockFileOf, func(paths env.Paths) error {
			return listRecipients(paths, seen)
		})
	},
}

func listRecipients(paths env.Paths, seen map[string]bool) error {
	lockFile := paths.LockFile
	envelope, err := vault.ReadVault(lockFile)
	if err != nil {
		return fmt.Errorf("failed to read vault %s: %w", lockFile, err)
	}
	pubKeys := envelope.PubKeys()

	if !isatty.IsTerminal(os.Stdout.Fd()) && !isatty.IsCygwinTerminal(os.Stdout.Fd()) {
		for _, key := range pubKeys {
			if flagRecursive && seen != nil {
				if seen[key] {
					continue
				}
				seen[key] = true
			}
			fmt.Println(key)
		}
		return nil
	}

	var activeKey *resolvedKey
	if rk, err := loadResolvedKey(); err == nil {
		activeKey = rk
	}
	printRecipientDetails(os.Stdout, lockFile, pubKeys, activeKey)
	return nil
}

func printRecipientDetails(w io.Writer, lockFile string, pubKeys []string, activeKey *resolvedKey) {
	callerPubStr := ""
	if activeKey != nil {
		callerPubStr = activeKey.pubStr
	}

	fmt.Fprintf(w, "Authorized recipients for %s (%d total):\n", ui.Bold(lockFile), len(pubKeys))
	for _, key := range pubKeys {
		if key == callerPubStr {
			fmt.Fprintf(w, "  • %s %s\n", key, ui.Highlight("(you)"))
		} else {
			fmt.Fprintf(w, "  • %s\n", key)
		}
	}

	if activeKey == nil {
		return
	}

	fmt.Fprintln(w, ui.Subtle("  Active "+formatKeySummary(activeKey)))
	if !slices.Contains(pubKeys, activeKey.pubStr) {
		fmt.Fprintln(w, ui.Warning("Active key %s is not authorized in %s", activeKey.source, lockFile))
		fmt.Fprintln(w, ui.Subtle("  Public key: "+activeKey.pubStr))
		if altKeys := findAuthorizedCandidates(pubKeys, activeKey.pubStr, activeKey.source); len(altKeys) > 0 {
			alt := altKeys[0]
			if alt.path != "" {
				fmt.Fprintln(w, ui.Subtle(fmt.Sprintf("  Authorized key available at %s; authorize active key with:", alt.source)))
				fmt.Fprintln(w, ui.Subtle(fmt.Sprintf(`    el recipient add%s %s --key-file "%s"`, targetFlagForLock(lockFile), activeKey.pubStr, alt.path)))
			} else {
				fmt.Fprintln(w, ui.Subtle(fmt.Sprintf("  Authorized key available via %s", alt.source)))
			}
		}
	} else if shadowed := listOtherKeyCandidates(activeKey.pubStr, activeKey.source); len(shadowed) > 0 {
		var sources []string
		for _, s := range shadowed {
			sources = append(sources, s.source)
		}
		fmt.Fprintln(w, ui.Subtle("  Shadowed key(s): "+strings.Join(sources, ", ")+" (override with --key-file)"))
	}
}

var recipientAddCmd = &cobra.Command{
	Use:   "add <pubkey>",
	Short: "Authorize a public key to decrypt env.lock",
	Long: `Decrypts env.lock with your private key and re-encrypts it under a fresh DEK
for the existing recipients plus <pubkey> (an el_pub_... key from 'envlock keygen').`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		key, err := parseRecipient(args[0])
		if err != nil {
			return err
		}
		return forEachTarget(lockFileOf, func(paths env.Paths) error {
			err := editRecipients(paths.LockFile, key, func(keys []string, _ string) ([]string, error) {
				if slices.Contains(keys, key) {
					return nil, errRecipientUnchanged
				}
				return append(keys, key), nil
			})
			if errors.Is(err, errRecipientUnchanged) {
				if flagRecursive {
					fmt.Println(ui.Info("%s is already a recipient of %s; skipping", shortPubKey(key), paths.LockFile))
					return nil
				}
				return fmt.Errorf("%s is already a recipient", key)
			}
			if err == nil {
				fmt.Println(commitHint(paths.LockFile))
			}
			return err
		})
	},
}

var recipientRemoveCmd = &cobra.Command{
	Use:     "remove <pubkey>",
	Aliases: []string{"rm"},
	Short:   "Revoke a public key's access to env.lock",
	Long: `Decrypts env.lock with your private key and re-encrypts it under a brand-new DEK
for the remaining recipients, so the removed key can't decrypt it.
The removed key still decrypts older env.lock versions in Git history and already
had the plaintext, so rotate the secrets it could read.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		key, err := parseRecipient(args[0])
		if err != nil {
			return err
		}
		return forEachTarget(lockFileOf, func(paths env.Paths) error {
			lockFile := paths.LockFile
			err := editRecipients(lockFile, "", func(keys []string, self string) ([]string, error) {
				i := slices.Index(keys, key)
				if i < 0 {
					return nil, errRecipientUnchanged
				}
				if len(keys) == 1 {
					return nil, errors.New("refusing to remove the last recipient: nobody could decrypt the vault")
				}
				if key == self && !flagRecipientForce && !confirm("Remove your own key? You won't be able to decrypt the vault anymore") {
					return nil, errors.New("aborted: your key was not removed")
				}
				return slices.Delete(keys, i, i+1), nil
			})
			if errors.Is(err, errRecipientUnchanged) {
				if flagRecursive {
					fmt.Println(ui.Info("%s is not a recipient of %s; skipping", shortPubKey(key), lockFile))
					return nil
				}
				return fmt.Errorf("%s is not a recipient", key)
			}
			if err != nil {
				return err
			}
			fmt.Println(ui.Warning("%s can still decrypt older %s versions in Git history. Rotate the secrets it could read", key, lockFile))
			fmt.Println(commitHint(lockFile))
			return nil
		})
	},
}

func parseRecipient(arg string) (string, error) {
	pub, err := crypto.ParsePublicKey(arg)
	if err != nil {
		return "", fmt.Errorf("invalid public key %q: %w", arg, err)
	}
	return crypto.FormatPublicKey(pub), nil
}

func uniqueRecipients(envelope *vault.VaultEnvelope) ([]string, error) {
	var keys []string
	for _, k := range envelope.PubKeys() {
		key, err := parseRecipient(k)
		if err != nil {
			return nil, err
		}
		if !slices.Contains(keys, key) {
			keys = append(keys, key)
		}
	}
	return keys, nil
}

func unknownRecipients(lockFile string, keys []string) ([]string, error) {
	file := knownRecipientsFile(lockFile)
	if file == "" {
		return nil, nil
	}
	data, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read the recipients you last encrypted %s for: %w", lockFile, err)
	}

	known := strings.Fields(string(data))
	var unknown []string
	for _, k := range keys {
		if !slices.Contains(known, k) {
			unknown = append(unknown, k)
		}
	}
	return unknown, nil
}

func unknownRecipientsWarning(lockFile string, unknown []string) string {
	return ui.Warning("%s is also encrypted for key(s) you haven't encrypted it for before:\n  %s", lockFile, strings.Join(unknown, "\n  "))
}

func confirmNewRecipients(lockFile string, keys []string, force bool) error {
	unknown, err := unknownRecipients(lockFile, keys)
	if err != nil || len(unknown) == 0 {
		return err
	}
	fmt.Println(unknownRecipientsWarning(lockFile, unknown))
	if !force && !confirm("Encrypt for them too?") {
		return errors.New("aborted: check these keys with your team, then rerun with --force / -y")
	}
	return nil
}

func rememberRecipients(lockFile string, keys []string) error {
	file := knownRecipientsFile(lockFile)
	if file == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
		return err
	}
	return os.WriteFile(file, []byte(strings.Join(keys, "\n")+"\n"), 0600)
}

func knownRecipientsFile(lockFile string) string {
	return lockStateFile("known", lockFile)
}

func lockStateFile(bucket, lockFile string) string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	lockFile, err = filepath.Abs(lockFile)
	if err != nil {
		return ""
	}
	// Terminals disagree on drive letter case.
	if runtime.GOOS == "windows" {
		lockFile = strings.ToLower(lockFile)
	}
	sum := sha256.Sum256([]byte(lockFile))
	return filepath.Join(dir, "envlock", bucket, hex.EncodeToString(sum[:]))
}

func rememberSignedVault(lockFile string) error {
	file := lockStateFile("signed", lockFile)
	if file == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
		return err
	}
	return os.WriteFile(file, []byte("1\n"), 0600)
}

func isVaultSignedBaseline(lockFile string) bool {
	file := lockStateFile("signed", lockFile)
	if file == "" {
		return false
	}
	_, err := os.Stat(file)
	return err == nil
}

func editRecipients(lockFile, allowedKey string, edit func(keys []string, self string) ([]string, error)) error {
	envelope, preEditDigest, err := vault.ReadVaultWithDigest(lockFile)
	if err != nil {
		return fmt.Errorf("failed to read vault %s: %w", lockFile, err)
	}
	rk, err := loadResolvedKey()
	if err != nil {
		return err
	}
	plaintext, err := openVault(envelope, lockFile, rk)
	if err != nil {
		return err
	}
	defer crypto.WipeBytes(plaintext)

	keys, err := uniqueRecipients(envelope)
	if err != nil {
		return err
	}
	keys, err = edit(keys, rk.pubStr)
	if err != nil {
		return err
	}
	toCheck := keys
	if allowedKey != "" {
		toCheck = slices.DeleteFunc(slices.Clone(keys), func(k string) bool { return k == allowedKey })
	}
	if err := confirmNewRecipients(lockFile, toCheck, flagRecipientForce); err != nil {
		return err
	}
	wasSynced := isVaultSynced(lockFile, preEditDigest)
	newDigest, err := sealVaultWithSigner(lockFile, plaintext, keys, rk)
	if err != nil {
		return err
	}
	if wasSynced {
		if err := rememberSyncedVault(lockFile, newDigest); err != nil {
			fmt.Println(ui.Warning("Failed to record sync state for %s: %v", lockFile, err))
		}
	}

	fmt.Println(ui.Success("Re-encrypted %s for %d recipient(s)", lockFile, len(keys)))
	return nil
}

func init() {
	for _, c := range []*cobra.Command{recipientAddCmd, recipientRemoveCmd} {
		c.Flags().BoolVarP(&flagRecipientForce, "force", "y", false, "Skip confirmations for unfamiliar recipients and removing your own key")
	}
	for _, c := range []*cobra.Command{recipientListCmd, recipientAddCmd, recipientRemoveCmd} {
		c.Flags().BoolVarP(&flagRecursive, "recursive", "r", false, "Act on every env.lock in this directory and its subdirectories")
	}
	recipientCmd.AddCommand(recipientListCmd, recipientAddCmd, recipientRemoveCmd)
	rootCmd.AddCommand(recipientCmd)
}

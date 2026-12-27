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
	"unicode"
	"unicode/utf8"

	"github.com/itskdhere/envlock/pkg/crypto"
	"github.com/itskdhere/envlock/pkg/env"
	"github.com/itskdhere/envlock/pkg/ui"
	"github.com/itskdhere/envlock/pkg/vault"
	"github.com/mattn/go-isatty"
	"github.com/spf13/cobra"
)

var (
	flagRecipientForce     bool
	flagRecipientName      string
	flagRecipientClearName bool
	errRecipientUnchanged  = errors.New("recipient unchanged")
)

var recipientCmd = &cobra.Command{
	Use:     "recipient",
	Aliases: []string{"rec"},
	Short:   "List, name, add, or remove the public keys that can decrypt env.lock",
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
	printRecipientDetails(os.Stdout, lockFile, pubKeys, envelope.RecipientNames(), activeKey)
	return nil
}

func printRecipientDetails(w io.Writer, lockFile string, pubKeys []string, names map[string]string, activeKey *resolvedKey) {
	callerPubStr := ""
	if activeKey != nil {
		callerPubStr = activeKey.pubStr
	}

	fmt.Fprintf(w, "Authorized recipients for %s (%d total):\n", ui.Bold(lockFile), len(pubKeys))
	for _, key := range pubKeys {
		line := key
		if name := names[key]; name != "" {
			line = fmt.Sprintf("%s  %s", ui.Bold(sanitizeRecipientName(name)), key)
		}
		if key == callerPubStr {
			fmt.Fprintf(w, "  • %s %s\n", line, ui.Highlight("(you)"))
		} else {
			fmt.Fprintf(w, "  • %s\n", line)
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
for the existing recipients plus <pubkey> (an el_pub_... key from 'envlock keygen').
Pass --name (-n) to attach an optional unique name to the new recipient.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		key, err := parseRecipient(args[0])
		if err != nil {
			return err
		}
		nameSet := flagRecipientName != "" || cmd.Flags().Changed("name")
		if nameSet {
			if err := validateRecipientName(flagRecipientName); err != nil {
				return err
			}
		}
		return forEachTarget(lockFileOf, func(paths env.Paths) error {
			err := editRecipients(paths.LockFile, key, func(keys []string, names map[string]string, _ string) ([]string, error) {
				if slices.Contains(keys, key) {
					return nil, errRecipientUnchanged
				}
				if nameSet {
					if conflictPub, ok := findNameConflict(names, key, flagRecipientName); ok {
						return nil, fmt.Errorf("name %q is already used by %s", flagRecipientName, conflictPub)
					}
					names[key] = flagRecipientName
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
				if nameSet {
					fmt.Println(ui.Success("Named %s as %q in %s", key, flagRecipientName, paths.LockFile))
				}
				fmt.Println(commitHint(paths.LockFile))
			}
			return err
		})
	},
}

var recipientNameCmd = &cobra.Command{
	Use:   "name <pubkey|name> [new-name]",
	Short: "Set, change, or clear a recipient's name in env.lock",
	Long: `Assigns an optional, unique name to an authorized recipient in env.lock.
Names are authenticated as part of env.lock and preserved across pushes.
Pass --clear with a single argument to remove a recipient's name.`,
	Args: cobra.RangeArgs(1, 2),
	RunE: func(cmd *cobra.Command, args []string) error {
		if flagRecipientClearName {
			if len(args) != 1 {
				return errors.New("expected <pubkey|name> when using --clear")
			}
		} else {
			if len(args) != 2 {
				return errors.New("expected <pubkey|name> <new-name> (or pass --clear)")
			}
			if err := validateRecipientName(args[1]); err != nil {
				return err
			}
		}
		matched := false
		err := forEachTarget(lockFileOf, func(paths env.Paths) error {
			lockFile := paths.LockFile
			var targetPub, oldName string
			err := editRecipients(lockFile, "", func(keys []string, names map[string]string, _ string) ([]string, error) {
				var err error
				targetPub, _, err = resolveRecipientArg(args[0], keys, names)
				if err != nil {
					var notFound recipientNotFoundError
					if flagRecursive && errors.As(err, &notFound) {
						return nil, errRecipientUnchanged
					}
					return nil, err
				}
				matched = true
				if !slices.Contains(keys, targetPub) {
					if flagRecursive {
						return nil, errRecipientUnchanged
					}
					return nil, fmt.Errorf("%s is not a recipient", targetPub)
				}
				oldName = names[targetPub]
				if flagRecipientClearName {
					if oldName == "" {
						return nil, errRecipientUnchanged
					}
					delete(names, targetPub)
					return keys, nil
				}
				newName := args[1]
				if oldName == newName {
					return nil, errRecipientUnchanged
				}
				if conflictPub, ok := findNameConflict(names, targetPub, newName); ok {
					return nil, fmt.Errorf("name %q is already used by %s", newName, conflictPub)
				}
				names[targetPub] = newName
				return keys, nil
			})
			if errors.Is(err, errRecipientUnchanged) {
				if flagRecursive {
					fmt.Println(ui.Info("no change for %q in %s; skipping", args[0], lockFile))
					return nil
				}
				if flagRecipientClearName {
					return fmt.Errorf("no name set for %s", targetPub)
				}
				return fmt.Errorf("%s is already named %q", targetPub, args[1])
			}
			if err != nil {
				return err
			}
			if flagRecipientClearName {
				fmt.Println(ui.Success("Cleared name %q from %s in %s", oldName, targetPub, lockFile))
			} else {
				fmt.Println(ui.Success("Named %s as %q in %s", targetPub, args[1], lockFile))
			}
			fmt.Println(commitHint(lockFile))
			return nil
		})
		if err != nil {
			return err
		}
		if flagRecursive && !strings.HasPrefix(args[0], "el_pub_") && !matched {
			return fmt.Errorf("no recipient named %q found in any lock file", args[0])
		}
		return nil
	},
}

var recipientRemoveCmd = &cobra.Command{
	Use:     "remove <pubkey|name>",
	Aliases: []string{"rm"},
	Short:   "Revoke a recipient's access to env.lock",
	Long: `Decrypts env.lock with your private key and re-encrypts it under a brand-new DEK
for the remaining recipients, so the removed key can't decrypt it.
The removed key still decrypts older env.lock versions in Git history and already
had the plaintext, so rotate the secrets it could read.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		matched := false
		err := forEachTarget(lockFileOf, func(paths env.Paths) error {
			lockFile := paths.LockFile
			var removedPub, removedName string
			err := editRecipients(lockFile, "", func(keys []string, names map[string]string, self string) ([]string, error) {
				target, byName, err := resolveRecipientArg(args[0], keys, names)
				if err != nil {
					var notFound recipientNotFoundError
					if flagRecursive && errors.As(err, &notFound) {
						return nil, errRecipientUnchanged
					}
					return nil, err
				}
				matched = true
				i := slices.Index(keys, target)
				if i < 0 {
					removedPub = target
					return nil, errRecipientUnchanged
				}
				if len(keys) == 1 {
					return nil, errors.New("refusing to remove the last recipient: nobody could decrypt the vault")
				}
				removedPub = target
				removedName = names[target]
				display := formatRecipient(target, removedName)
				if target == self && !flagRecipientForce && !confirm(fmt.Sprintf("Remove your own key (%s)? You won't be able to decrypt the vault anymore", display)) {
					return nil, errors.New("aborted: your key was not removed")
				}
				if target != self && byName && !flagRecipientForce && !confirm(fmt.Sprintf("Remove %s from %s?", display, lockFile)) {
					return nil, errors.New("aborted: recipient was not removed")
				}
				delete(names, target)
				return slices.Delete(keys, i, i+1), nil
			})
			if errors.Is(err, errRecipientUnchanged) {
				if flagRecursive {
					label := args[0]
					if removedPub != "" {
						label = shortPubKey(removedPub)
					}
					fmt.Println(ui.Info("%s is not a recipient of %s; skipping", label, lockFile))
					return nil
				}
				return fmt.Errorf("%s is not a recipient", args[0])
			}
			if err != nil {
				return err
			}
			fmt.Println(ui.Warning("%s can still decrypt older %s versions in Git history. Rotate the secrets it could read", formatRecipient(removedPub, removedName), lockFile))
			fmt.Println(commitHint(lockFile))
			return nil
		})
		if err != nil {
			return err
		}
		if flagRecursive && !strings.HasPrefix(args[0], "el_pub_") && !matched {
			return fmt.Errorf("no recipient named %q found in any lock file", args[0])
		}
		return nil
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

func validateRecipientName(name string) error {
	if name == "" {
		return errors.New("recipient name cannot be empty")
	}
	if !utf8.ValidString(name) {
		return errors.New("recipient name must be valid UTF-8")
	}
	if utf8.RuneCountInString(name) > 64 {
		return errors.New("recipient name must be at most 64 characters")
	}
	if strings.HasPrefix(name, "el_pub_") {
		return errors.New("recipient name cannot start with 'el_pub_'")
	}
	if strings.HasPrefix(name, "-") {
		return errors.New("recipient name cannot start with '-'")
	}
	for _, r := range name {
		if unicode.IsSpace(r) {
			return errors.New("recipient name cannot contain whitespace")
		}
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return errors.New("recipient name cannot contain control or invisible formatting characters")
		}
	}
	return nil
}

func isUnsafeDisplayRune(r rune) bool {
	return unicode.IsControl(r) || unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp)
}

func sanitizeRecipientName(name string) string {
	if utf8.ValidString(name) && !strings.ContainsFunc(name, isUnsafeDisplayRune) {
		return name
	}
	var b strings.Builder
	b.Grow(len(name))
	for i := 0; i < len(name); {
		r, size := utf8.DecodeRuneInString(name[i:])
		if r == utf8.RuneError && size == 1 {
			fmt.Fprintf(&b, `\x%02x`, name[i])
			i++
			continue
		}
		if isUnsafeDisplayRune(r) {
			if r <= 0xff {
				fmt.Fprintf(&b, `\x%02x`, r)
			} else if r <= 0xffff {
				fmt.Fprintf(&b, `\u%04x`, r)
			} else {
				fmt.Fprintf(&b, `\U%08x`, r)
			}
			i += size
			continue
		}
		b.WriteRune(r)
		i += size
	}
	return b.String()
}

func findNameConflict(names map[string]string, targetPub, name string) (string, bool) {
	for pub, existing := range names {
		if pub != targetPub && strings.EqualFold(existing, name) {
			return pub, true
		}
	}
	return "", false
}

type recipientNotFoundError struct {
	name string
}

func (e recipientNotFoundError) Error() string {
	return fmt.Sprintf("no recipient named %q (pass a valid el_pub_... key or existing name)", e.name)
}

func resolveRecipientArg(arg string, keys []string, names map[string]string) (string, bool, error) {
	if strings.HasPrefix(arg, "el_pub_") {
		key, err := parseRecipient(arg)
		return key, false, err
	}
	var matches []string
	for _, k := range keys {
		if name := names[k]; name != "" && strings.EqualFold(name, arg) {
			matches = append(matches, k)
		}
	}
	if len(matches) == 0 {
		return "", false, recipientNotFoundError{name: arg}
	}
	if len(matches) > 1 {
		return "", false, fmt.Errorf("multiple recipients share the name %q (%s); pass an explicit el_pub_... key instead", arg, strings.Join(matches, ", "))
	}
	return matches[0], true, nil
}

func formatRecipient(pubKey, name string) string {
	if name == "" {
		return pubKey
	}
	return fmt.Sprintf("%s (%s)", sanitizeRecipientName(name), pubKey)
}

func formatRecipientShort(pubKey, name string) string {
	if name == "" {
		return shortPubKey(pubKey)
	}
	return fmt.Sprintf("%s (%s)", sanitizeRecipientName(name), shortPubKey(pubKey))
}

func unknownRecipientsWarning(lockFile string, unknown []string, names map[string]string) string {
	lines := make([]string, len(unknown))
	for i, k := range unknown {
		lines[i] = formatRecipient(k, names[k])
	}
	return ui.Warning("%s is also encrypted for key(s) you haven't encrypted it for before:\n  %s", lockFile, strings.Join(lines, "\n  "))
}

func confirmNewRecipients(lockFile string, keys []string, names map[string]string, force bool) error {
	unknown, err := unknownRecipients(lockFile, keys)
	if err != nil || len(unknown) == 0 {
		return err
	}
	fmt.Println(unknownRecipientsWarning(lockFile, unknown, names))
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

func editRecipients(lockFile, allowedKey string, edit func(keys []string, names map[string]string, self string) ([]string, error)) error {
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
	names := envelope.RecipientNames()
	keys, err = edit(keys, names, rk.pubStr)
	if err != nil {
		return err
	}
	toCheck := keys
	if allowedKey != "" {
		toCheck = slices.DeleteFunc(slices.Clone(keys), func(k string) bool { return k == allowedKey })
	}
	if err := confirmNewRecipients(lockFile, toCheck, names, flagRecipientForce); err != nil {
		return err
	}
	wasSynced := isVaultSynced(lockFile, preEditDigest)
	newDigest, err := sealVaultNamedWithSigner(lockFile, plaintext, keys, names, rk)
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
	recipientAddCmd.Flags().StringVarP(&flagRecipientName, "name", "n", "", "Optional unique name for this recipient")
	recipientNameCmd.Flags().BoolVar(&flagRecipientClearName, "clear", false, "Remove the recipient's name")
	for _, c := range []*cobra.Command{recipientAddCmd, recipientNameCmd, recipientRemoveCmd} {
		c.Flags().BoolVarP(&flagRecipientForce, "force", "y", false, "Skip confirmations for unfamiliar recipients and removing keys")
	}
	for _, c := range []*cobra.Command{recipientListCmd, recipientAddCmd, recipientNameCmd, recipientRemoveCmd} {
		c.Flags().BoolVarP(&flagRecursive, "recursive", "r", false, "Act on every env.lock in this directory and its subdirectories")
	}
	recipientCmd.AddCommand(recipientListCmd, recipientNameCmd, recipientAddCmd, recipientRemoveCmd)
	rootCmd.AddCommand(recipientCmd)
}

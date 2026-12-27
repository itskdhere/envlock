package cmd

import (
	"bytes"
	"crypto/ecdh"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/itskdhere/envlock/pkg/crypto"
	"github.com/itskdhere/envlock/pkg/env"
	"github.com/itskdhere/envlock/pkg/ui"
	"github.com/itskdhere/envlock/pkg/vault"
	"github.com/spf13/cobra"
)

var flagPushForce bool

var pushCmd = &cobra.Command{
	Use:     "push",
	Aliases: []string{"enc", "encrypt"},
	Short:   "Encrypt local .env into tamper-evident env.lock",
	Long: `Encrypts raw .env bytes into env.lock using Curve25519 asymmetric envelope encryption.
Preserves 100% of formatting, comments, blank lines, and custom quotes.
Re-encrypts for the recipients of the existing env.lock, which your key must be able to
decrypt, or encrypts for your own key on the initial push.
Includes overwrite protection: if env.lock changed since your last pull or push, you
will be prompted before modifying or deleting vault variables unless --force / -y is supplied.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return forEachTarget(func(p env.Paths) string { return p.EnvFile }, push)
	},
}

func push(paths env.Paths) error {
	rawEnv, err := env.ReadEnvFile(paths.EnvFile)
	if err != nil {
		return fmt.Errorf("failed to read %s: %w", paths.EnvFile, err)
	}
	defer crypto.WipeBytes(rawEnv)

	rk, err := loadResolvedKey()
	if err != nil {
		return err
	}

	var recipientPubKeys []string
	var recipientNames map[string]string
	existingVault, vaultDigest, err := vault.ReadVaultWithDigest(paths.LockFile)
	switch {
	case err == nil:
		// Decrypting rejects a hand-edited recipient list, not a whole vault forged for extra keys.
		decrypted, err := openVault(existingVault, paths.LockFile, rk)
		if err != nil {
			return fmt.Errorf("refusing to overwrite %s: %w", paths.LockFile, err)
		}
		defer crypto.WipeBytes(decrypted)

		recipientPubKeys, err = uniqueRecipients(existingVault)
		if err != nil {
			return err
		}
		recipientNames = existingVault.RecipientNames()
		if err := confirmNewRecipients(paths.LockFile, recipientPubKeys, recipientNames, flagPushForce); err != nil {
			return err
		}
		if err := confirmStaleVaultOverwrite(paths, vaultDigest, decrypted, rawEnv, flagPushForce); err != nil {
			return err
		}
		crypto.WipeBytes(decrypted)
	case errors.Is(err, fs.ErrNotExist):
		recipientPubKeys = []string{rk.pubStr}
	default:
		return fmt.Errorf("refusing to overwrite %s: %w", paths.LockFile, err)
	}

	newDigest, err := sealVaultNamedWithSigner(paths.LockFile, rawEnv, recipientPubKeys, recipientNames, rk)
	if err != nil {
		return err
	}
	if err := rememberSyncedVault(paths.LockFile, newDigest); err != nil {
		fmt.Println(ui.Warning("Failed to record sync state for %s: %v", paths.LockFile, err))
	}

	parsedVars, _ := env.Parse(rawEnv)
	if len(parsedVars) > 0 {
		fmt.Println(ui.Success("Encrypted %d variable(s) from %s -> %s (%d recipient(s))", len(parsedVars), paths.EnvFile, paths.LockFile, len(recipientPubKeys)))
	} else {
		fmt.Println(ui.Success("Encrypted %s -> %s (%d recipient(s))", paths.EnvFile, paths.LockFile, len(recipientPubKeys)))
	}
	fmt.Println(ui.Subtle("  " + formatKeySummary(rk)))
	fmt.Println(commitHint(paths.LockFile))
	return nil
}

func confirmStaleVaultOverwrite(paths env.Paths, onDiskDigest string, decrypted, rawEnv []byte, force bool) error {
	file := lockStateFile("synced", paths.LockFile)
	if file == "" {
		return nil
	}
	data, err := os.ReadFile(file)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("failed to read sync state for %s: %w", paths.LockFile, err)
	}
	lastSynced := strings.TrimSpace(string(data))
	if lastSynced == onDiskDigest || bytes.Equal(decrypted, rawEnv) {
		return nil
	}

	modified, deleted, parseErr := diffVaultOverwrite(decrypted, rawEnv)
	if parseErr == nil && len(modified) == 0 && len(deleted) == 0 {
		return nil
	}

	if lastSynced == "" {
		fmt.Println(ui.Warning("%s has not been synced on this machine; pushing %s would overwrite vault contents:", paths.LockFile, paths.EnvFile))
	} else {
		fmt.Println(ui.Warning("%s changed since your last pull/push; pushing %s would overwrite vault changes:", paths.LockFile, paths.EnvFile))
	}
	if parseErr != nil {
		fmt.Printf("  %s\n", ui.Subtle("(Unable to list changed variable names due to .env syntax error)"))
	} else {
		printPushOverwriteSummary(modified, deleted)
	}

	if !force && !confirm(fmt.Sprintf("Overwrite %s?", paths.LockFile)) {
		return fmt.Errorf("push aborted: vault changes preserved (run 'el pull%s' first or rerun with --force / -y)", targetFlagForLock(paths.LockFile))
	}
	return nil
}

func diffVaultOverwrite(vaultBytes, localBytes []byte) (modified, deleted []string, err error) {
	vaultVars, err := env.Parse(vaultBytes)
	if err != nil {
		return nil, nil, err
	}
	localVars, err := env.Parse(localBytes)
	if err != nil {
		return nil, nil, err
	}
	for k, vVault := range vaultVars {
		if vLocal, ok := localVars[k]; !ok {
			deleted = append(deleted, k)
		} else if vLocal != vVault {
			modified = append(modified, k)
		}
	}
	slices.Sort(modified)
	slices.Sort(deleted)
	return modified, deleted, nil
}

func printPushOverwriteSummary(modified, deleted []string) {
	tilde, minus := "~", "-"
	if !ui.IsColorDisabled() {
		tilde = lipgloss.NewStyle().Foreground(ui.WarningColor).Render(tilde)
		minus = lipgloss.NewStyle().Foreground(ui.ErrorColor).Render(minus)
	}
	for _, k := range modified {
		fmt.Printf("  %s %s %s\n", tilde, ui.Bold(k), ui.Subtle("(would be modified)"))
	}
	for _, k := range deleted {
		fmt.Printf("  %s %s %s\n", minus, ui.Bold(k), ui.Subtle("(would be deleted)"))
	}
}

func rememberSyncedVault(lockFile, digest string) error {
	file := lockStateFile("synced", lockFile)
	if file == "" || digest == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
		return err
	}
	return os.WriteFile(file, []byte(digest+"\n"), 0600)
}

func isVaultSynced(lockFile, digest string) bool {
	file := lockStateFile("synced", lockFile)
	if file == "" || digest == "" {
		return false
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(data)) == digest
}

func sealVault(lockFile string, plaintext []byte, pubKeys []string) error {
	_, err := sealVaultNamedWithSigner(lockFile, plaintext, pubKeys, nil, nil)
	return err
}

func sealVaultWithSigner(lockFile string, plaintext []byte, pubKeys []string, signer *resolvedKey) (string, error) {
	return sealVaultNamedWithSigner(lockFile, plaintext, pubKeys, nil, signer)
}

func sealVaultNamedWithSigner(lockFile string, plaintext []byte, pubKeys []string, names map[string]string, signer *resolvedKey) (string, error) {
	dek, err := crypto.GenerateDEK()
	if err != nil {
		return "", fmt.Errorf("failed to generate DEK: %w", err)
	}
	defer crypto.WipeBytes(dek)

	recipientEntries := make([]vault.RecipientEntry, 0, len(pubKeys))
	parsedPubs := make([]*ecdh.PublicKey, 0, len(pubKeys))
	for _, pubKeyStr := range pubKeys {
		pubKey, err := crypto.ParsePublicKey(pubKeyStr)
		if err != nil {
			return "", fmt.Errorf("invalid recipient public key %q: %w", pubKeyStr, err)
		}

		ephPub, wrappedDEKHex, err := crypto.WrapDEK(dek, pubKey)
		if err != nil {
			return "", fmt.Errorf("failed to wrap DEK for recipient %s: %w", pubKeyStr, err)
		}

		recipientEntries = append(recipientEntries, vault.RecipientEntry{
			PubKey:          pubKeyStr,
			Name:            names[pubKeyStr],
			EphemeralPubKey: crypto.FormatPublicKey(ephPub),
			WrappedDEK:      wrappedDEKHex,
		})
		parsedPubs = append(parsedPubs, pubKey)
	}

	envelope := &vault.VaultEnvelope{
		Version:    vault.VaultVersion,
		Cipher:     vault.CipherAES256GCM,
		Recipients: recipientEntries,
	}
	iv, ciphertext, err := crypto.EncryptPayload(plaintext, dek, envelope.PayloadAAD())
	if err != nil {
		return "", fmt.Errorf("failed to encrypt payload: %w", err)
	}
	envelope.IV = hex.EncodeToString(iv)
	envelope.Ciphertext = hex.EncodeToString(ciphertext)

	if signer != nil {
		envelope.Pusher = signer.pubStr
		authPayload := envelope.AuthPayload()
		for i, pubKey := range parsedPubs {
			authHex, err := crypto.ComputePusherAuth(authPayload, signer.key, pubKey)
			if err != nil {
				return "", fmt.Errorf("failed to authenticate vault for recipient %s: %w", pubKeys[i], err)
			}
			envelope.Recipients[i].PusherAuth = authHex
		}
	}

	digest, err := vault.WriteVaultWithDigest(lockFile, envelope)
	if err != nil {
		return "", fmt.Errorf("failed to write vault file %s: %w", lockFile, err)
	}
	if err := rememberRecipients(lockFile, pubKeys); err != nil {
		fmt.Println(ui.Warning("Failed to record the recipients of %s, so keys added elsewhere won't be flagged: %v", lockFile, err))
	}
	if signer != nil {
		if err := rememberSignedVault(lockFile); err != nil {
			fmt.Println(ui.Warning("Failed to record signature baseline for %s: %v", lockFile, err))
		}
	}
	return digest, nil
}

func init() {
	pushCmd.Flags().BoolVarP(&flagPushForce, "force", "y", false, "Skip confirmations for overwriting vault changes and unfamiliar recipients")
	pushCmd.Flags().BoolVarP(&flagRecursive, "recursive", "r", false, "Encrypt every .env in this directory and its subdirectories")
	rootCmd.AddCommand(pushCmd)
}

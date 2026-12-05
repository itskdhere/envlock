package cmd

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"slices"

	"github.com/charmbracelet/lipgloss"
	"github.com/itskdhere/envlock/pkg/crypto"
	"github.com/itskdhere/envlock/pkg/env"
	"github.com/itskdhere/envlock/pkg/ui"
	"github.com/itskdhere/envlock/pkg/vault"
	"github.com/spf13/cobra"
)

var (
	flagPullForce bool
)

var pullCmd = &cobra.Command{
	Use:     "pull",
	Aliases: []string{"dec", "decrypt"},
	Short:   "Decrypt env.lock into local .env with byte-for-byte fidelity",
	Long: `Decrypts env.lock using your private key and writes the plaintext .env file.
Includes overwrite protection: if local .env has uncommitted changes, you will be prompted
before overwriting unless --force / -y is supplied.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return forEachTarget(lockFileOf, pull)
	},
}

func pull(paths env.Paths) error {
	decrypted, rk, vaultDigest, err := decryptVaultWithKeyAndDigest(paths.LockFile)
	if err != nil {
		return err
	}
	defer crypto.WipeBytes(decrypted)

	if existing, err := env.ReadEnvFile(paths.EnvFile); err == nil {
		defer crypto.WipeBytes(existing)
		if !bytes.Equal(existing, decrypted) && !flagPullForce {
			fmt.Println(ui.Warning("Local %s has changes differing from %s", paths.EnvFile, paths.LockFile))
			printEnvDiffSummary(existing, decrypted)
			if !confirm("Overwrite local .env?") {
				return errors.New("pull aborted: local changes preserved")
			}
		}
	}

	if err := env.WriteEnvFile(paths.EnvFile, decrypted); err != nil {
		return fmt.Errorf("failed to write %s: %w", paths.EnvFile, err)
	}
	if err := rememberSyncedVault(paths.LockFile, vaultDigest); err != nil {
		fmt.Println(ui.Warning("Failed to record sync state for %s: %v", paths.LockFile, err))
	}

	fmt.Println(ui.Success("Decrypted %s -> %s (byte-for-byte fidelity preserved)", paths.LockFile, paths.EnvFile))
	fmt.Println(ui.Subtle("  " + formatKeySummary(rk)))
	return nil
}

func printEnvDiffSummary(local, remote []byte) {
	localVars, errLocal := env.Parse(local)
	remoteVars, errRemote := env.Parse(remote)
	if errLocal != nil || errRemote != nil {
		return
	}

	var added, removed, modified []string
	for k, vLocal := range localVars {
		if vRemote, ok := remoteVars[k]; !ok {
			added = append(added, k)
		} else if vLocal != vRemote {
			modified = append(modified, k)
		}
	}
	for k := range remoteVars {
		if _, ok := localVars[k]; !ok {
			removed = append(removed, k)
		}
	}

	slices.Sort(added)
	slices.Sort(removed)
	slices.Sort(modified)

	if len(added) == 0 && len(removed) == 0 && len(modified) == 0 {
		fmt.Println(ui.Subtle("  (Differences are in comments, whitespace, or formatting)"))
		return
	}

	for _, k := range added {
		fmt.Printf("  %s %s %s\n", lipgloss.NewStyle().Foreground(ui.SuccessColor).Render("+"), ui.Bold(k), ui.Subtle("(added locally)"))
	}
	for _, k := range modified {
		fmt.Printf("  %s %s %s\n", lipgloss.NewStyle().Foreground(ui.WarningColor).Render("~"), ui.Bold(k), ui.Subtle("(modified locally)"))
	}
	for _, k := range removed {
		fmt.Printf("  %s %s %s\n", lipgloss.NewStyle().Foreground(ui.ErrorColor).Render("-"), ui.Bold(k), ui.Subtle("(missing locally / in vault)"))
	}
}

// decryptVault decrypts lockFile in memory; the caller must wipe the result.
func decryptVault(lockFile string) ([]byte, error) {
	plaintext, _, err := decryptVaultWithKey(lockFile)
	return plaintext, err
}

func decryptVaultWithKey(lockFile string) ([]byte, *resolvedKey, error) {
	plaintext, rk, _, err := decryptVaultWithKeyAndDigest(lockFile)
	return plaintext, rk, err
}

func decryptVaultWithKeyAndDigest(lockFile string) ([]byte, *resolvedKey, string, error) {
	envelope, digest, err := vault.ReadVaultWithDigest(lockFile)
	if err != nil {
		return nil, nil, "", fmt.Errorf("failed to read vault %s: %w", lockFile, err)
	}
	rk, err := loadResolvedKey()
	if err != nil {
		return nil, nil, "", err
	}
	plaintext, err := openVault(envelope, lockFile, rk)
	if err != nil {
		return nil, nil, "", err
	}
	if keys, err := uniqueRecipients(envelope); err == nil {
		if unknown, _ := unknownRecipients(lockFile, keys); len(unknown) > 0 {
			fmt.Fprintln(os.Stderr, unknownRecipientsWarning(lockFile, unknown))
		}
	}
	return plaintext, rk, digest, nil
}

func openVault(envelope *vault.VaultEnvelope, lockFile string, rk *resolvedKey) ([]byte, error) {
	var matched *vault.RecipientEntry
	for i := range envelope.Recipients {
		if envelope.Recipients[i].PubKey == rk.pubStr {
			matched = &envelope.Recipients[i]
			break
		}
	}

	if matched == nil {
		return nil, &unauthorizedError{
			lockFile:  lockFile,
			pubKey:    rk.pubStr,
			keySource: rk.source,
		}
	}

	ephPub, err := crypto.ParsePublicKey(matched.EphemeralPubKey)
	if err != nil {
		return nil, fmt.Errorf("corrupt ephemeral public key in vault: %w", err)
	}

	dek, err := crypto.UnwrapDEK(matched.WrappedDEK, ephPub, rk.key)
	if err != nil {
		return nil, fmt.Errorf("failed to unwrap DEK: %w", err)
	}
	defer crypto.WipeBytes(dek)

	ivBytes, err := hex.DecodeString(envelope.IV)
	if err != nil {
		return nil, fmt.Errorf("corrupt IV in vault: %w", err)
	}

	ciphertextBytes, err := hex.DecodeString(envelope.Ciphertext)
	if err != nil {
		return nil, fmt.Errorf("corrupt ciphertext in vault: %w", err)
	}

	decrypted, err := crypto.DecryptPayload(ciphertextBytes, ivBytes, dek, envelope.PayloadAAD())
	if err != nil {
		return nil, fmt.Errorf("%s was modified or corrupted after it was written: %w", lockFile, err)
	}
	return decrypted, nil
}

func init() {
	pullCmd.Flags().BoolVarP(&flagPullForce, "force", "y", false, "Force overwrite local .env without confirmation prompt")
	pullCmd.Flags().BoolVarP(&flagRecursive, "recursive", "r", false, "Decrypt every env.lock in this directory and its subdirectories")
	rootCmd.AddCommand(pullCmd)
}

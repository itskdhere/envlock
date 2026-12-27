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
Includes overwrite protection: if your local .env differs from env.lock, you will be prompted
before overwriting unless --force / -y is supplied.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return forEachTarget(lockFileOf, pull)
	},
}

func pull(paths env.Paths) error {
	decrypted, rk, vaultDigest, err := decryptVaultWithKeyAndDigest(paths.LockFile, true)
	if err != nil {
		return err
	}
	defer crypto.WipeBytes(decrypted)

	if existing, err := env.ReadEnvFile(paths.EnvFile); err == nil {
		defer crypto.WipeBytes(existing)
		if !bytes.Equal(existing, decrypted) && !flagPullForce {
			fmt.Println(ui.Warning("Local %s differs from %s — pulling will apply:", paths.EnvFile, paths.LockFile))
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
	for k, vRemote := range remoteVars {
		if vLocal, ok := localVars[k]; !ok {
			added = append(added, k)
		} else if vLocal != vRemote {
			modified = append(modified, k)
		}
	}
	for k := range localVars {
		if _, ok := remoteVars[k]; !ok {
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
		fmt.Printf("  %s %s %s\n", lipgloss.NewStyle().Foreground(ui.SuccessColor).Render("+"), ui.Bold(k), ui.Subtle("(add from vault)"))
	}
	for _, k := range modified {
		fmt.Printf("  %s %s %s\n", lipgloss.NewStyle().Foreground(ui.WarningColor).Render("~"), ui.Bold(k), ui.Subtle("(overwrite from vault)"))
	}
	for _, k := range removed {
		fmt.Printf("  %s %s %s\n", lipgloss.NewStyle().Foreground(ui.ErrorColor).Render("-"), ui.Bold(k), ui.Subtle("(remove, local only)"))
	}
}

// decryptVault decrypts lockFile in memory; the caller must wipe the result.
func decryptVault(lockFile string) ([]byte, error) {
	plaintext, _, err := decryptVaultWithKey(lockFile)
	return plaintext, err
}

func decryptVaultWithKey(lockFile string) ([]byte, *resolvedKey, error) {
	plaintext, rk, _, err := decryptVaultWithKeyAndDigest(lockFile, false)
	return plaintext, rk, err
}

func decryptVaultWithKeyAndDigest(lockFile string, askTrust bool) ([]byte, *resolvedKey, string, error) {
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
		names := envelope.RecipientNames()
		unknown, unknownErr := unknownRecipients(lockFile, keys)
		trusted := len(unknown) == 0
		if !trusted {
			fmt.Fprintln(os.Stderr, unknownRecipientsWarning(lockFile, unknown, names))
			// The signature only proves the pusher is listed in the file itself; the pusher must also be in this machine's baseline.
			if pusher, err := parseRecipient(envelope.Pusher); err == nil && slices.Contains(unknown, pusher) {
				signerShort := shortPubKey(pusher)
				signerFull := pusher
				if name := names[pusher]; name != "" {
					safe := sanitizeRecipientName(name)
					signerShort = fmt.Sprintf("%s (self-named %s)", signerShort, safe)
					signerFull = fmt.Sprintf("%s (self-named %s)", signerFull, safe)
				}
				if !askTrust || !confirm(fmt.Sprintf("%s was signed by %s, a key you haven't verified. Trust it?", lockFile, signerShort)) {
					return nil, nil, "", fmt.Errorf("%s was signed by a key you haven't verified (%s); check it with your team, then run 'el pull' to trust it or 'el recipient rm' to remove it", lockFile, signerFull)
				}
				trusted = true
			}
		}
		if trusted && unknownErr == nil {
			if err := rememberRecipients(lockFile, keys); err != nil {
				fmt.Fprintln(os.Stderr, ui.Warning("Failed to record the recipients of %s: %v", lockFile, err))
			}
			if envelope.Pusher != "" {
				if err := rememberSignedVault(lockFile); err != nil {
					fmt.Fprintln(os.Stderr, ui.Warning("Failed to record signature baseline for %s: %v", lockFile, err))
				}
			}
		}
	}
	if envelope.Pusher == "" {
		fmt.Fprintln(os.Stderr, ui.Warning("%s is unsigned (legacy format); run 'el push' to sign it", lockFile))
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

	if err := verifyVaultPusher(envelope, matched, lockFile, rk); err != nil {
		return nil, err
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

func verifyVaultPusher(envelope *vault.VaultEnvelope, matched *vault.RecipientEntry, lockFile string, rk *resolvedKey) error {
	hasAnyAuth := envelope.Pusher != "" || matched.PusherAuth != ""
	if !hasAnyAuth {
		for _, r := range envelope.Recipients {
			if r.PusherAuth != "" {
				hasAnyAuth = true
				break
			}
		}
	}
	if !hasAnyAuth {
		if isVaultSignedBaseline(lockFile) {
			return fmt.Errorf("%s has no pusher signature (a signed vault was previously verified; possible downgrade or tampering)", lockFile)
		}
		return nil
	}

	if envelope.Pusher == "" {
		return fmt.Errorf("%s has pusher_auth without a pusher public key", lockFile)
	}
	pusherPub, err := crypto.ParsePublicKey(envelope.Pusher)
	if err != nil {
		return fmt.Errorf("invalid pusher public key in %s: %w", lockFile, err)
	}
	pusherStr := crypto.FormatPublicKey(pusherPub)

	pubKeys, err := uniqueRecipients(envelope)
	if err != nil {
		return fmt.Errorf("invalid recipient public key in %s: %w", lockFile, err)
	}
	if !slices.Contains(pubKeys, pusherStr) {
		return fmt.Errorf("%s pusher (%s) is not an authorized recipient", lockFile, shortPubKey(pusherStr))
	}

	if err := crypto.VerifyPusherAuth(matched.PusherAuth, envelope.AuthPayload(), pusherPub, rk.key); err != nil {
		return fmt.Errorf("%s failed pusher signature verification (may have been forged or tampered with): %w", lockFile, err)
	}
	return nil
}

func init() {
	pullCmd.Flags().BoolVarP(&flagPullForce, "force", "y", false, "Force overwrite local .env without confirmation prompt")
	pullCmd.Flags().BoolVarP(&flagRecursive, "recursive", "r", false, "Decrypt every env.lock in this directory and its subdirectories")
	rootCmd.AddCommand(pullCmd)
}

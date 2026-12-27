package cmd

import (
	"bytes"
	"crypto/ecdh"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	osexec "os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/itskdhere/envlock/pkg/crypto"
	"github.com/itskdhere/envlock/pkg/env"
	"github.com/itskdhere/envlock/pkg/vault"
	"github.com/spf13/cobra"
)

// run execs or exits, so the test binary re-runs itself as envlock and as the command.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == "print-leak" {
		fmt.Print(os.Getenv("LEAK"))
		os.Exit(0)
	}
	if os.Getenv("ENVLOCK_TEST_RUN") != "" {
		rootCmd.SetArgs([]string{"run", "--", os.Args[0], "print-leak"})
		os.Exit(Execute())
	}
	os.Exit(m.Run())
}

// inTempProject isolates cwd, config dir, flags, key env vars, and stdin.
func inTempProject(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("ENVLOCK_KEY", "")
	t.Setenv("ENVLOCK_KEY_PATH", "")
	config := t.TempDir()
	for _, v := range []string{"APPDATA", "XDG_CONFIG_HOME", "HOME"} {
		t.Setenv(v, config)
	}
	withStdin(t, "")
	flagEnv, flagFile, flagKeyFile, cacheStdinKey, stdinKey = "", "", "", false, ""
	flagKeygenGlobal, flagKeygenLocal, flagKeygenOut, flagKeygenStdout, flagKeygenForce = false, false, "", false, false
	flagPullForce, flagRunNoOverride, flagPushForce, flagRecipientForce, flagRecursive, flagWhoamiAll = false, false, false, false, false, false
	flagRecipientName, flagRecipientClearName = "", false
	if n := recipientAddCmd.Flags().Lookup("name"); n != nil {
		n.Changed = false
	}
	resetHelpFlags(rootCmd)
	return dir
}

func resetHelpFlags(cmd *cobra.Command) {
	if h := cmd.Flags().Lookup("help"); h != nil {
		_ = h.Value.Set("false")
		h.Changed = false
	}
	for _, c := range cmd.Commands() {
		resetHelpFlags(c)
	}
}

func withStdin(t *testing.T, input string) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe failed: %v", err)
	}
	fmt.Fprint(w, input)
	w.Close()
	stdin := os.Stdin
	os.Stdin = r
	t.Cleanup(func() { os.Stdin = stdin; r.Close() })
}

// sealVaultAs isolates config dirs so simulated remote pushes don't alter local state files.
func sealVaultAs(t *testing.T, lockFile string, plaintext []byte, pubKeys []string, signer *ecdh.PrivateKey) {
	t.Helper()
	tmpConfig := t.TempDir()
	for _, k := range []string{"APPDATA", "XDG_CONFIG_HOME", "HOME"} {
		old, ok := os.LookupEnv(k)
		_ = os.Setenv(k, tmpConfig)
		defer func(key, val string, had bool) {
			if had {
				_ = os.Setenv(key, val)
			} else {
				_ = os.Unsetenv(key)
			}
		}(k, old, ok)
	}
	var rk *resolvedKey
	if signer != nil {
		rk = &resolvedKey{key: signer, pubStr: crypto.FormatPublicKey(signer.PublicKey())}
	}
	if _, err := sealVaultWithSigner(lockFile, plaintext, pubKeys, rk); err != nil {
		t.Fatalf("sealVaultAs failed: %v", err)
	}
}

func TestEndToEndFidelity(t *testing.T) {
	tempDir := inTempProject(t)

	originalEnv := []byte(`# Core Configuration 🚀
APP_NAME="EnvLock Vault / Test"
PORT=8080

# Multi-line Certificate
PUBLIC_CERT="-----BEGIN CERTIFICATE-----
MIIDXTCCAkWgAwIBAgIJAL...
-----END CERTIFICATE-----"

# Quotes & Special Characters
DB_URI='postgresql://admin:p@$$w0rd!#%^&*()@localhost:5432/db?sslmode=require'
EMPTY_VAL=
TRAILING_WHITESPACE=value_with_spaces   
JSON_PAYLOAD={"key": "value", "active": true}

# Final trailing comment
`)

	envPath := filepath.Join(tempDir, ".env")
	lockPath := filepath.Join(tempDir, "env.lock")

	if err := env.WriteEnvFile(envPath, originalEnv); err != nil {
		t.Fatalf("failed to write initial .env: %v", err)
	}

	if err := keygenCmd.RunE(keygenCmd, nil); err != nil {
		t.Fatalf("keygen failed: %v", err)
	}

	if _, err := os.Stat("envlock.key"); err != nil {
		t.Fatalf("envlock.key not found: %v", err)
	}
	if _, err := os.Stat("envlock.pub"); err != nil {
		t.Fatalf("envlock.pub not found: %v", err)
	}

	if err := pushCmd.RunE(pushCmd, nil); err != nil {
		t.Fatalf("push failed: %v", err)
	}

	envelope, err := vault.ReadVault(lockPath)
	if err != nil {
		t.Fatalf("failed to read generated vault: %v", err)
	}
	if envelope.Version != 1 || envelope.Cipher != "AES-256-GCM" || len(envelope.Recipients) != 1 {
		t.Fatalf("unexpected envelope content: %+v", envelope)
	}

	if err := os.Remove(envPath); err != nil {
		t.Fatalf("failed to remove .env: %v", err)
	}

	if err := pullCmd.RunE(pullCmd, nil); err != nil {
		t.Fatalf("pull failed: %v", err)
	}

	decryptedBytes, err := env.ReadEnvFile(envPath)
	if err != nil {
		t.Fatalf("failed to read restored .env: %v", err)
	}

	if !bytes.Equal(originalEnv, decryptedBytes) {
		t.Fatalf("byte-for-byte fidelity failed!\nExpected:\n%s\nGot:\n%s", string(originalEnv), string(decryptedBytes))
	}
}

func TestMultiEnvironmentWorkflow(t *testing.T) {
	tempDir := inTempProject(t)

	_ = keygenCmd.RunE(keygenCmd, nil)

	stagingEnv := []byte("ENVIRONMENT=staging\nDEBUG=true\n")
	stagingFile := filepath.Join(tempDir, ".env.staging")
	stagingLock := filepath.Join(tempDir, "env.staging.lock")
	_ = env.WriteEnvFile(stagingFile, stagingEnv)

	flagEnv = "staging"
	if err := pushCmd.RunE(pushCmd, nil); err != nil {
		t.Fatalf("push staging failed: %v", err)
	}

	if _, err := os.Stat(stagingLock); err != nil {
		t.Fatalf("staging lockfile not created: %v", err)
	}

	_ = os.Remove(stagingFile)
	if err := pullCmd.RunE(pullCmd, nil); err != nil {
		t.Fatalf("pull staging failed: %v", err)
	}

	restored, err := env.ReadEnvFile(stagingFile)
	if err != nil {
		t.Fatalf("failed to read restored staging env: %v", err)
	}

	if !bytes.Equal(stagingEnv, restored) {
		t.Fatalf("staging env mismatch")
	}
}

func TestPullOverwriteProtection(t *testing.T) {
	tempDir := inTempProject(t)

	_ = keygenCmd.RunE(keygenCmd, nil)

	initialContent := []byte("FOO=bar\n")
	envPath := filepath.Join(tempDir, ".env")
	_ = env.WriteEnvFile(envPath, initialContent)

	if err := pushCmd.RunE(pushCmd, nil); err != nil {
		t.Fatalf("push failed: %v", err)
	}

	modifiedContent := []byte("FOO=bar_modified\n")
	_ = env.WriteEnvFile(envPath, modifiedContent)

	flagPullForce = true
	if err := pullCmd.RunE(pullCmd, nil); err != nil {
		t.Fatalf("pull with force failed: %v", err)
	}

	readBack, _ := env.ReadEnvFile(envPath)
	if !bytes.Equal(readBack, initialContent) {
		t.Fatalf("expected pull --force to overwrite with vault content")
	}
}

func TestPrintEnvDiffSummaryPullPerspective(t *testing.T) {
	t.Setenv("NO_COLOR", "1")

	local := []byte("SHARED=old\nLOCAL_ONLY=1\n")
	remote := []byte("SHARED=new\nREMOTE_ONLY=2\n")

	out := captureStdout(t, func() {
		printEnvDiffSummary(local, remote)
	})

	wantLines := []string{
		"  + REMOTE_ONLY (add from vault)",
		"  ~ SHARED (overwrite from vault)",
		"  - LOCAL_ONLY (remove, local only)",
	}
	want := strings.Join(wantLines, "\n") + "\n"
	if out != want {
		t.Fatalf("diff summary =\n%q\nwant:\n%q", out, want)
	}

	formattingOut := captureStdout(t, func() {
		printEnvDiffSummary([]byte("A=1\n"), []byte("# comment\nA=1\n"))
	})
	if !strings.Contains(formattingOut, "comments, whitespace, or formatting") {
		t.Fatalf("expected formatting-only message, got %q", formattingOut)
	}
}

func TestRecipientListIsAuthenticated(t *testing.T) {
	tempDir := inTempProject(t)

	priv, _, _ := crypto.GenerateKeyPair()
	t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(priv))
	_ = env.WriteEnvFile(filepath.Join(tempDir, ".env"), []byte("FOO=bar\n"))
	if err := pushCmd.RunE(pushCmd, nil); err != nil {
		t.Fatalf("push failed: %v", err)
	}
	if err := pullCmd.RunE(pullCmd, nil); err != nil {
		t.Fatalf("pull of untouched vault failed: %v", err)
	}

	envelope, _ := vault.ReadVault("env.lock")
	_, attackerPub, _ := crypto.GenerateKeyPair()
	envelope.Recipients = append(envelope.Recipients, vault.RecipientEntry{PubKey: crypto.FormatPublicKey(attackerPub)})
	_ = vault.WriteVault("env.lock", envelope)

	if err := pullCmd.RunE(pullCmd, nil); err == nil {
		t.Fatal("pull must reject a vault whose recipient list was edited")
	}
	if err := pushCmd.RunE(pushCmd, nil); err == nil {
		t.Fatal("push must not re-encrypt for a hand-added recipient")
	}
}

func TestFirstPushEncryptsForOwnKey(t *testing.T) {
	tempDir := inTempProject(t)

	priv, _, _ := crypto.GenerateKeyPair()
	_, strayPub, _ := crypto.GenerateKeyPair()
	t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(priv))
	_ = os.WriteFile("envlock.pub", []byte(crypto.FormatPublicKey(strayPub)), 0644)
	_ = env.WriteEnvFile(filepath.Join(tempDir, ".env"), []byte("FOO=bar\n"))
	if err := pushCmd.RunE(pushCmd, nil); err != nil {
		t.Fatalf("push failed: %v", err)
	}
	if err := pullCmd.RunE(pullCmd, nil); err != nil {
		t.Fatalf("first push must encrypt for the private key in use, not envlock.pub: %v", err)
	}
}

func TestRecipientAddRemove(t *testing.T) {
	tempDir := inTempProject(t)

	owner, _, _ := crypto.GenerateKeyPair()
	mate, matePub, _ := crypto.GenerateKeyPair()
	ownerKey, mateKey := crypto.FormatPrivateKey(owner), crypto.FormatPrivateKey(mate)
	matePubStr := crypto.FormatPublicKey(matePub)
	plaintext := []byte("FOO=bar\n")

	t.Setenv("ENVLOCK_KEY", ownerKey)
	_ = env.WriteEnvFile(filepath.Join(tempDir, ".env"), plaintext)
	if err := pushCmd.RunE(pushCmd, nil); err != nil {
		t.Fatalf("push failed: %v", err)
	}

	if err := recipientAddCmd.RunE(recipientAddCmd, []string{"el_pub_nothex"}); err == nil {
		t.Fatal("add must reject a malformed public key")
	}
	if err := recipientAddCmd.RunE(recipientAddCmd, []string{matePubStr}); err != nil {
		t.Fatalf("add failed: %v", err)
	}
	if err := recipientAddCmd.RunE(recipientAddCmd, []string{matePubStr}); err == nil {
		t.Fatal("add must reject an existing recipient")
	}

	t.Setenv("ENVLOCK_KEY", mateKey)
	if got, err := decryptVault("env.lock"); err != nil || !bytes.Equal(got, plaintext) {
		t.Fatalf("added recipient must decrypt the vault: %q, %v", got, err)
	}
	before, _ := vault.ReadVault("env.lock")
	ownerEph, _ := crypto.ParsePublicKey(before.Recipients[0].EphemeralPubKey)
	ownerDEK, err := crypto.UnwrapDEK(before.Recipients[0].WrappedDEK, ownerEph, owner)
	if err != nil {
		t.Fatalf("owner's DEK must unwrap before removal: %v", err)
	}

	if err := recipientRemoveCmd.RunE(recipientRemoveCmd, []string{crypto.FormatPublicKey(owner.PublicKey())}); err != nil {
		t.Fatalf("any recipient must be able to remove another: %v", err)
	}
	if err := recipientRemoveCmd.RunE(recipientRemoveCmd, []string{matePubStr}); err == nil {
		t.Fatal("remove must refuse to drop the last recipient")
	}
	after, _ := vault.ReadVault("env.lock")
	iv, _ := hex.DecodeString(after.IV)
	ct, _ := hex.DecodeString(after.Ciphertext)
	if _, err := crypto.DecryptPayload(ct, iv, ownerDEK, after.PayloadAAD()); err == nil {
		t.Fatal("remove must re-encrypt under a fresh DEK the removed key never saw")
	}

	t.Setenv("ENVLOCK_KEY", ownerKey)
	if err := pullCmd.RunE(pullCmd, nil); err == nil {
		t.Fatal("removed recipient must not decrypt the vault")
	}
	if err := recipientAddCmd.RunE(recipientAddCmd, []string{crypto.FormatPublicKey(owner.PublicKey())}); err == nil {
		t.Fatal("a non-recipient must not be able to add keys")
	}
}

func TestRemoveDropsEveryCopyOfAKey(t *testing.T) {
	inTempProject(t)

	owner, _, _ := crypto.GenerateKeyPair()
	mal, malPub, _ := crypto.GenerateKeyPair()
	malPubStr := crypto.FormatPublicKey(malPub)
	malUpper := crypto.PubKeyPrefix + strings.ToUpper(strings.TrimPrefix(malPubStr, crypto.PubKeyPrefix))

	keys := []string{crypto.FormatPublicKey(owner.PublicKey()), malPubStr, malPubStr, malUpper}
	if err := sealVault("env.lock", []byte("FOO=bar\n"), keys); err != nil {
		t.Fatalf("seal failed: %v", err)
	}

	t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(owner))
	if err := recipientRemoveCmd.RunE(recipientRemoveCmd, []string{malPubStr}); err != nil {
		t.Fatalf("remove failed: %v", err)
	}
	after, _ := vault.ReadVault("env.lock")
	for _, r := range after.Recipients {
		eph, _ := crypto.ParsePublicKey(r.EphemeralPubKey)
		if _, err := crypto.UnwrapDEK(r.WrappedDEK, eph, mal); err == nil {
			t.Fatalf("removed key still unwraps the DEK via %q", r.PubKey)
		}
	}

	rootCmd.SetArgs([]string{"recipient", "remvoe", malPubStr})
	if err := rootCmd.Execute(); err == nil {
		t.Fatal("a mistyped recipient subcommand must fail")
	}
}

func TestPushFlagsARestoredRecipient(t *testing.T) {
	tempDir := inTempProject(t)

	owner, _, _ := crypto.GenerateKeyPair()
	_, matePub, _ := crypto.GenerateKeyPair()
	matePubStr := crypto.FormatPublicKey(matePub)
	t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(owner))
	_ = env.WriteEnvFile(filepath.Join(tempDir, ".env"), []byte("FOO=bar\n"))
	if err := pushCmd.RunE(pushCmd, nil); err != nil {
		t.Fatalf("push failed: %v", err)
	}
	if err := recipientAddCmd.RunE(recipientAddCmd, []string{matePubStr}); err != nil {
		t.Fatalf("add failed: %v", err)
	}
	withMate, _ := os.ReadFile("env.lock")
	if err := recipientRemoveCmd.RunE(recipientRemoveCmd, []string{matePubStr}); err != nil {
		t.Fatalf("remove failed: %v", err)
	}

	_ = os.WriteFile("env.lock", withMate, 0644)
	stderr := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w
	_, err := decryptVault("env.lock")
	os.Stderr = stderr
	w.Close()
	if warning, _ := io.ReadAll(r); err != nil || !bytes.Contains(warning, []byte(matePubStr)) {
		t.Fatalf("pull must warn about a removed key that came back: %v %q", err, warning)
	}
	withStdin(t, "n\n")
	if err := pushCmd.RunE(pushCmd, nil); err == nil {
		t.Fatal("push must not silently re-encrypt for a removed key that came back")
	}
	_, newPub, _ := crypto.GenerateKeyPair()
	if err := recipientAddCmd.RunE(recipientAddCmd, []string{crypto.FormatPublicKey(newPub)}); err == nil {
		t.Fatal("add must not silently keep a removed key that came back")
	}
	withStdin(t, "y\n")
	if err := pushCmd.RunE(pushCmd, nil); err != nil {
		t.Fatalf("push must continue once the key is confirmed: %v", err)
	}
	if err := pushCmd.RunE(pushCmd, nil); err != nil {
		t.Fatalf("a confirmed key must not be flagged again: %v", err)
	}
}

func TestRecipientRemoveUnknownKeyDoesNotPrompt(t *testing.T) {
	inTempProject(t)
	t.Setenv("NO_COLOR", "1")

	owner, _, _ := crypto.GenerateKeyPair()
	mate, matePub, _ := crypto.GenerateKeyPair()
	_, strangerPub, _ := crypto.GenerateKeyPair()
	_, addedPub, _ := crypto.GenerateKeyPair()
	ownerPubStr := crypto.FormatPublicKey(owner.PublicKey())
	matePubStr := crypto.FormatPublicKey(matePub)
	strangerPubStr := crypto.FormatPublicKey(strangerPub)
	addedPubStr := crypto.FormatPublicKey(addedPub)
	t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(owner))

	_ = env.WriteEnvFile(".env", []byte("FOO=bar\n"))
	if err := pushCmd.RunE(pushCmd, nil); err != nil {
		t.Fatalf("push failed: %v", err)
	}
	if err := recipientAddCmd.RunE(recipientAddCmd, []string{matePubStr}); err != nil {
		t.Fatalf("add mate failed: %v", err)
	}
	withMate, _ := os.ReadFile("env.lock")
	if err := recipientRemoveCmd.RunE(recipientRemoveCmd, []string{matePubStr}); err != nil {
		t.Fatalf("remove mate failed: %v", err)
	}

	_ = os.WriteFile("env.lock", withMate, 0644)
	withStdin(t, "")
	var rmErr error
	rmOut := captureStdout(t, func() {
		rmErr = recipientRemoveCmd.RunE(recipientRemoveCmd, []string{matePubStr})
	})
	if rmErr != nil {
		t.Fatalf("recipient rm <unknown_key> must succeed without prompting: %v\noutput:\n%s", rmErr, rmOut)
	}
	if strings.Contains(rmOut, "Encrypt for them too?") || strings.Contains(rmOut, "haven't encrypted it for before") {
		t.Fatalf("recipient rm <unknown_key> must not prompt about unfamiliar keys, got:\n%s", rmOut)
	}
	t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(mate))
	if _, err := decryptVault("env.lock"); err == nil {
		t.Fatal("removed unknown key must no longer decrypt env.lock")
	}
	t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(owner))

	sealVaultAs(t, "env.lock", []byte("FOO=bar\n"), []string{ownerPubStr, matePubStr, strangerPubStr}, owner)
	if err := rememberRecipients("env.lock", []string{ownerPubStr, matePubStr}); err != nil {
		t.Fatalf("rememberRecipients failed: %v", err)
	}
	withStdin(t, "n\n")
	var rmOtherErr error
	rmOtherOut := captureStdout(t, func() {
		rmOtherErr = recipientRemoveCmd.RunE(recipientRemoveCmd, []string{matePubStr})
	})
	if rmOtherErr == nil {
		t.Fatal("removing known key when another unfamiliar key remains must abort on 'n'")
	}
	if !strings.Contains(rmOtherOut, strangerPubStr) || strings.Contains(rmOtherOut, matePubStr) {
		t.Fatalf("expected warning for remaining unfamiliar key only, got:\n%s", rmOtherOut)
	}

	withStdin(t, "n\n")
	var addErr error
	addOut := captureStdout(t, func() {
		addErr = recipientAddCmd.RunE(recipientAddCmd, []string{addedPubStr})
	})
	if addErr == nil {
		t.Fatal("add when unfamiliar key exists must abort on 'n'")
	}
	if !strings.Contains(addOut, strangerPubStr) || strings.Contains(addOut, addedPubStr) {
		t.Fatalf("expected warning for existing unfamiliar key only (not passed pubkey), got:\n%s", addOut)
	}
}

func TestRecipientCommandsFollowEnvFlag(t *testing.T) {
	inTempProject(t)

	owner, _, _ := crypto.GenerateKeyPair()
	_, matePub, _ := crypto.GenerateKeyPair()
	t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(owner))
	flagEnv = "prod"
	_ = env.WriteEnvFile(".env.prod", []byte("FOO=bar\n"))
	if err := pushCmd.RunE(pushCmd, nil); err != nil {
		t.Fatalf("push failed: %v", err)
	}
	if err := recipientAddCmd.RunE(recipientAddCmd, []string{crypto.FormatPublicKey(matePub)}); err != nil {
		t.Fatalf("add failed: %v", err)
	}
	if v, err := vault.ReadVault("env.prod.lock"); err != nil || len(v.Recipients) != 2 {
		t.Fatalf("add must re-encrypt env.prod.lock: %v", err)
	}
	if _, err := os.Stat("env.lock"); !os.IsNotExist(err) {
		t.Fatal("-e prod must not touch env.lock")
	}
}

func TestRecursiveCoversSubdirectories(t *testing.T) {
	inTempProject(t)

	owner, _, _ := crypto.GenerateKeyPair()
	_, matePub, _ := crypto.GenerateKeyPair()
	t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(owner))
	for _, d := range []string{".", filepath.Join("services", "api"), ".venv", "node_modules", "web"} {
		_ = os.MkdirAll(d, 0755)
		if d != "web" {
			_ = env.WriteEnvFile(filepath.Join(d, ".env"), []byte("DIR="+d+"\n"))
		}
	}

	flagRecursive = true
	if err := pushCmd.RunE(pushCmd, nil); err != nil {
		t.Fatalf("push -r failed: %v", err)
	}
	for d, want := range map[string]bool{".": true, filepath.Join("services", "api"): true, ".venv": false, "node_modules": false, "web": false} {
		if _, err := os.Stat(filepath.Join(d, "env.lock")); (err == nil) != want {
			t.Fatalf("push -r: env.lock in %q exists=%v, want %v", d, err == nil, want)
		}
	}

	if err := recipientAddCmd.RunE(recipientAddCmd, []string{crypto.FormatPublicKey(matePub)}); err != nil {
		t.Fatalf("recipient add -r failed: %v", err)
	}
	for _, d := range []string{".", filepath.Join("services", "api")} {
		_ = os.Remove(filepath.Join(d, ".env"))
		if v, err := vault.ReadVault(filepath.Join(d, "env.lock")); err != nil || len(v.Recipients) != 2 {
			t.Fatalf("recipient add -r must re-encrypt %s: %v", d, err)
		}
	}

	t.Setenv("ENVLOCK_KEY", "")
	flagKeyFile = "-"
	withStdin(t, crypto.FormatPrivateKey(owner)+"\n")
	if err := pullCmd.RunE(pullCmd, nil); err != nil {
		t.Fatalf("pull -r --key-file - failed: %v", err)
	}
	if stdinKey != "" || cacheStdinKey {
		t.Fatal("stdinKey cache must be cleared after recursive command finishes")
	}
	for _, d := range []string{".", filepath.Join("services", "api")} {
		if got, _ := env.ReadEnvFile(filepath.Join(d, ".env")); string(got) != "DIR="+d+"\n" {
			t.Fatalf("pull -r restored %q in %s", got, d)
		}
	}

	flagFile = ".env"
	if err := pullCmd.RunE(pullCmd, nil); err == nil {
		t.Fatal("--recursive with --file must fail")
	}
}

func TestRecursivePartialFailureAndSubdirHint(t *testing.T) {
	inTempProject(t)
	t.Setenv("NO_COLOR", "1")

	owner, _, _ := crypto.GenerateKeyPair()
	other, _, _ := crypto.GenerateKeyPair()
	if err := os.MkdirAll(filepath.Join("services", "api"), 0755); err != nil {
		t.Fatalf("mkdir failed: %v", err)
	}
	if err := env.WriteEnvFile(".env", []byte("ROOT=1\n")); err != nil {
		t.Fatalf("write root .env failed: %v", err)
	}
	if err := env.WriteEnvFile(filepath.Join("services", "api", ".env"), []byte("API=1\n")); err != nil {
		t.Fatalf("write subdir .env failed: %v", err)
	}

	t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(owner))
	if err := pushCmd.RunE(pushCmd, nil); err != nil {
		t.Fatalf("root push failed: %v", err)
	}

	t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(other))
	flagFile = filepath.Join("services", "api", ".env")
	if err := pushCmd.RunE(pushCmd, nil); err != nil {
		t.Fatalf("subdir push failed: %v", err)
	}
	flagFile = ""

	t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(owner))
	flagRecursive = true
	var pushErr error
	errOut := captureStderr(t, func() {
		pushErr = pushCmd.RunE(pushCmd, nil)
	})
	if pushErr == nil || !strings.Contains(pushErr.Error(), "1 of 2") {
		t.Fatalf("expected partial failure summary, got: %v", pushErr)
	}
	if !strings.Contains(errOut, "services/api/.env") {
		t.Fatalf("expected subdir -f hint in authorization error, got:\n%s", errOut)
	}
}

func TestRecursiveIdempotencyDedupAndFlagConflicts(t *testing.T) {
	inTempProject(t)

	owner, _, _ := crypto.GenerateKeyPair()
	_, matePub, _ := crypto.GenerateKeyPair()
	matePubStr := crypto.FormatPublicKey(matePub)
	t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(owner))

	for _, d := range []string{".", filepath.Join("apps", "api")} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatalf("mkdir failed: %v", err)
		}
		if err := env.WriteEnvFile(filepath.Join(d, ".env"), []byte("DIR="+d+"\n")); err != nil {
			t.Fatalf("write .env failed: %v", err)
		}
	}

	flagRecursive = true
	if err := pushCmd.RunE(pushCmd, nil); err != nil {
		t.Fatalf("push -r failed: %v", err)
	}
	flagRecursive = false

	if err := recipientAddCmd.RunE(recipientAddCmd, []string{matePubStr}); err != nil {
		t.Fatalf("single add failed: %v", err)
	}
	flagRecursive = true
	if err := recipientAddCmd.RunE(recipientAddCmd, []string{matePubStr}); err != nil {
		t.Fatalf("recipient add -r must skip already-authorized vaults: %v", err)
	}

	lsOut := captureStdout(t, func() {
		if err := recipientListCmd.RunE(recipientListCmd, nil); err != nil {
			t.Fatalf("recipient ls -r failed: %v", err)
		}
	})
	lines := strings.Fields(strings.TrimSpace(lsOut))
	if len(lines) != 2 {
		t.Fatalf("expected 2 deduplicated keys from piped recipient ls -r, got %d:\n%s", len(lines), lsOut)
	}
	flagRecursive = false

	flagFile = filepath.Join("apps", "api", "env.lock")
	if err := recipientRemoveCmd.RunE(recipientRemoveCmd, []string{matePubStr}); err != nil {
		t.Fatalf("recipient rm -f env.lock failed: %v", err)
	}
	flagFile = ""

	flagRecursive = true
	if err := recipientRemoveCmd.RunE(recipientRemoveCmd, []string{matePubStr}); err != nil {
		t.Fatalf("recipient rm -r must skip vaults without the key: %v", err)
	}
	flagRecursive = false

	flagFile = ".env"
	flagEnv = "prod"
	if err := pushCmd.RunE(pushCmd, nil); err == nil {
		t.Fatal("push with both -f and -e must fail")
	}
	if err := initCmd.RunE(initCmd, nil); err == nil {
		t.Fatal("init with both -f and -e must fail")
	}
	var exitErr *exitError
	if err := runCmd.RunE(runCmd, []string{"echo"}); !errors.As(err, &exitErr) || exitErr.code != 125 {
		t.Fatalf("run with both -f and -e: expected exit 125, got %v", err)
	}
}

func TestLocalKeyWalksUpToGitRootOnly(t *testing.T) {
	outer := inTempProject(t)

	outerPriv, _, _ := crypto.GenerateKeyPair()
	if err := env.WriteEnvFile(filepath.Join(outer, "envlock.key"), []byte(crypto.FormatPrivateKey(outerPriv)+"\n")); err != nil {
		t.Fatalf("write outer key failed: %v", err)
	}

	repo := filepath.Join(outer, "repo")
	apiDir := filepath.Join(repo, "apps", "api")
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0755); err != nil {
		t.Fatalf("mkdir .git failed: %v", err)
	}
	if err := os.MkdirAll(apiDir, 0755); err != nil {
		t.Fatalf("mkdir apiDir failed: %v", err)
	}

	t.Chdir(apiDir)
	if _, err := ResolvePrivateKey(""); err == nil {
		t.Fatal("must not escape above .git root to pick up outer envlock.key")
	}

	repoPriv, _, _ := crypto.GenerateKeyPair()
	if err := env.WriteEnvFile(filepath.Join(repo, "envlock.key"), []byte(crypto.FormatPrivateKey(repoPriv)+"\n")); err != nil {
		t.Fatalf("write repo key failed: %v", err)
	}
	rk, err := loadResolvedKey()
	if err != nil {
		t.Fatalf("expected repo root key from subdirectory: %v", err)
	}
	if rk.source != "../../envlock.key (local)" {
		t.Fatalf("source = %q, want %q", rk.source, "../../envlock.key (local)")
	}
}

func TestRemovingYourOwnKeyAsks(t *testing.T) {
	inTempProject(t)

	owner, _, _ := crypto.GenerateKeyPair()
	_, matePub, _ := crypto.GenerateKeyPair()
	ownerPubStr := crypto.FormatPublicKey(owner.PublicKey())
	if err := sealVault("env.lock", []byte("FOO=bar\n"), []string{ownerPubStr, crypto.FormatPublicKey(matePub)}); err != nil {
		t.Fatalf("seal failed: %v", err)
	}

	t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(owner))
	withStdin(t, "n\n")
	if err := recipientRemoveCmd.RunE(recipientRemoveCmd, []string{ownerPubStr}); err == nil {
		t.Fatal("removing your own key must ask first")
	}
	flagRecipientForce = true
	if err := recipientRemoveCmd.RunE(recipientRemoveCmd, []string{ownerPubStr}); err != nil {
		t.Fatalf("--force must skip the question: %v", err)
	}
	if _, err := decryptVault("env.lock"); err == nil {
		t.Fatal("your key must be gone after confirming")
	}
}

func TestExistingVaultIsNotClobbered(t *testing.T) {
	tempDir := inTempProject(t)

	priv, _, _ := crypto.GenerateKeyPair()
	t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(priv))
	_ = os.WriteFile("env.lock", []byte("not json"), 0644)

	if err := initCmd.RunE(initCmd, nil); err != nil {
		t.Fatalf("init failed: %v", err)
	}
	if _, err := os.Stat(".env"); !os.IsNotExist(err) {
		t.Fatal("init must not create a template .env when env.lock exists")
	}

	_ = env.WriteEnvFile(filepath.Join(tempDir, ".env"), []byte("FOO=bar\n"))
	if err := pushCmd.RunE(pushCmd, nil); err == nil {
		t.Fatal("push must not overwrite an unreadable env.lock")
	}
	if data, _ := os.ReadFile("env.lock"); string(data) != "not json" {
		t.Fatal("env.lock was modified")
	}
}

func TestNotGitIgnored(t *testing.T) {
	if _, err := osexec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(dir))
	key := filepath.Join(dir, "envlock.key")

	if notGitIgnored(key) {
		t.Fatal("a key outside any git repository must not warn")
	}
	_ = osexec.Command("git", "-C", dir, "init", "-q").Run()
	if !notGitIgnored(key) {
		t.Fatal("an unignored key inside a git repository must warn")
	}
	_ = os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("*.key\n"), 0644)
	if notGitIgnored(key) {
		t.Fatal("an ignored key must not warn")
	}
}

func TestKeyResolutionWithEnvVar(t *testing.T) {
	priv, _, _ := crypto.GenerateKeyPair()
	privStr := crypto.FormatPrivateKey(priv)

	t.Setenv("ENVLOCK_KEY", privStr)

	resolved, err := ResolvePrivateKey("")
	if err != nil {
		t.Fatalf("ResolvePrivateKey with ENVLOCK_KEY failed: %v", err)
	}

	if resolved != privStr {
		t.Fatalf("resolved key mismatch: got %s, expected %s", resolved, privStr)
	}

	filePriv, _, _ := crypto.GenerateKeyPair()
	keyFile := filepath.Join(t.TempDir(), "flag.key")
	_ = os.WriteFile(keyFile, []byte(crypto.FormatPrivateKey(filePriv)), 0600)
	if resolved, _ := ResolvePrivateKey(keyFile); resolved != crypto.FormatPrivateKey(filePriv) {
		t.Fatal("--key-file must take precedence over ENVLOCK_KEY")
	}
}

func TestKeyFromStdinLeavesRestUnread(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe failed: %v", err)
	}
	stdin := os.Stdin
	os.Stdin = r
	t.Cleanup(func() { os.Stdin = stdin })

	priv, _, _ := crypto.GenerateKeyPair()
	fmt.Fprintf(w, "\xef\xbb\xbf%s\ny\n", crypto.FormatPrivateKey(priv))
	w.Close()

	if key, err := ResolvePrivateKey("-"); err != nil || key != crypto.FormatPrivateKey(priv) {
		t.Fatalf("ResolvePrivateKey(\"-\") = %q, %v", key, err)
	}
	if rest, _ := io.ReadAll(r); string(rest) != "y\n" {
		t.Fatalf("stdin after the key = %q, want %q", rest, "y\n")
	}
}

func TestRunExitCodesAndKeyStripping(t *testing.T) {
	tempDir := inTempProject(t)

	var exitErr *exitError
	if err := runCmd.RunE(runCmd, []string{"envlock-no-such-cmd"}); !errors.As(err, &exitErr) || exitErr.code != 125 {
		t.Fatalf("missing vault: expected exit 125, got %v", err)
	}

	priv, _, _ := crypto.GenerateKeyPair()
	t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(priv))
	_ = env.WriteEnvFile(filepath.Join(tempDir, ".env"), []byte("FOO=bar\nLEAK=${ENVLOCK_KEY}\n"))
	if err := pushCmd.RunE(pushCmd, nil); err != nil {
		t.Fatalf("push failed: %v", err)
	}

	if err := runCmd.RunE(runCmd, []string{"envlock-no-such-cmd"}); !errors.As(err, &exitErr) || exitErr.code != 127 {
		t.Fatalf("missing command: expected exit 127, got %v", err)
	}
	if os.Getenv("ENVLOCK_KEY") != "" {
		t.Fatal("ENVLOCK_KEY must not be passed on to the command")
	}

	child := osexec.Command(os.Args[0])
	child.Dir = tempDir
	child.Env = append(os.Environ(), "ENVLOCK_TEST_RUN=1", "ENVLOCK_KEY="+crypto.FormatPrivateKey(priv))
	out, err := child.Output()
	if err != nil {
		t.Fatalf("run subprocess failed: %v", err)
	}
	if string(out) != "${ENVLOCK_KEY}" {
		t.Fatalf("vault value ${ENVLOCK_KEY} must not expand to the key, got %q", out)
	}
}

func TestNewerVersion(t *testing.T) {
	cases := []struct {
		latest, current string
		want            bool
	}{
		{"v0.5.0", "0.4.0", true},
		{"v0.10.0", "v0.9.1", true},
		{"v1.0.0", "0.99.99", true},
		{"v0.4.0", "0.4.0", false},
		{"v0.4.0", "0.5.0", false},
		{"v0.5.0", "v0.4.0-3-g8ea25f6", false},
		{"", "0.4.0", false},
		{"v0.5.0\x1b[2J", "0.4.0", false},
		{"v+1.0.0", "0.4.0", false},
	}
	for _, c := range cases {
		if got := newerVersion(c.latest, c.current); got != c.want {
			t.Errorf("newerVersion(%q, %q) = %v, want %v", c.latest, c.current, got, c.want)
		}
	}
}

func TestUpdateCommand(t *testing.T) {
	cases := []struct {
		paths, commit, goos, want string
	}{
		{"/opt/homebrew/bin/envlock\n/opt/homebrew/Cellar/envlock/0.11.0/bin/envlock", "abc1234", "darwin", "brew upgrade envlock"},
		{"/home/linuxbrew/.linuxbrew/Cellar/envlock/0.11.0/bin/envlock", "abc1234", "linux", "brew upgrade envlock"},
		{`C:\Users\a\AppData\Local\Microsoft\WinGet\Links\envlock.exe` + "\n" + `C:\Users\a\AppData\Local\Microsoft\WinGet\Packages\itskdhere.envlock_Microsoft.Winget.Source_8wekyb3d8bbwe\envlock.exe`, "abc1234", "windows", "winget upgrade itskdhere.envlock"},
		{"/home/a/go/bin/envlock", "dev", "linux", "go install github.com/itskdhere/envlock@latest"},
		{`C:\Users\a\.envlock\bin\envlock.exe`, "abc1234", "windows", "irm https://envlock.itskdhere.com/update | iex"},
		{"/usr/local/bin/envlock", "abc1234", "darwin", "curl -fsSL https://envlock.itskdhere.com/update | bash"},
	}
	for _, c := range cases {
		if got := updateCommand(c.paths, c.commit, c.goos); got != c.want {
			t.Errorf("updateCommand(%q) = %q, want %q", c.paths, got, c.want)
		}
	}
}

func TestCommandFlagMerging(t *testing.T) {
	commands := [][]string{
		{"--help"},
		{"keygen", "--help"},
		{"pull", "--help"},
		{"push", "--help"},
		{"init", "--help"},
		{"run", "--help"},
		{"recipient", "--help"},
		{"recipient", "add", "--help"},
		{"version"},
	}

	for _, args := range commands {
		rootCmd.SetArgs(args)
		if err := rootCmd.Execute(); err != nil {
			t.Fatalf("rootCmd.Execute(%v) failed: %v", args, err)
		}
	}
}

func TestKeygenOutFlag(t *testing.T) {
	tempDir := inTempProject(t)

	customDir := filepath.Join(tempDir, "custom_keys")
	rootCmd.SetArgs([]string{"keygen", "-o", customDir})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("keygen with -o failed: %v", err)
	}

	if _, err := os.Stat(filepath.Join(customDir, "envlock.key")); err != nil {
		t.Fatalf("envlock.key not found in custom dir: %v", err)
	}
	if _, err := os.Stat(filepath.Join(customDir, "envlock.pub")); err != nil {
		t.Fatalf("envlock.pub not found in custom dir: %v", err)
	}
}

func TestKeygenLocalFlag(t *testing.T) {
	inTempProject(t)

	rootCmd.SetArgs([]string{"keygen", "-l"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("keygen with -l failed: %v", err)
	}

	if _, err := os.Stat("envlock.key"); err != nil {
		t.Fatalf("local envlock.key not found: %v", err)
	}
	if _, err := os.Stat("envlock.pub"); err != nil {
		t.Fatalf("local envlock.pub not found: %v", err)
	}
}

func TestKeygenInteractiveChoice(t *testing.T) {
	inTempProject(t)
	withStdin(t, "g\n")
	rootCmd.SetArgs([]string{"keygen"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("interactive keygen global failed: %v", err)
	}

	privGlobal, pubGlobal, err := GlobalKeyPaths()
	if err != nil {
		t.Fatalf("failed to get global key paths: %v", err)
	}
	if _, err := os.Stat(privGlobal); err != nil {
		t.Fatalf("global private key not found: %v", err)
	}
	if _, err := os.Stat(pubGlobal); err != nil {
		t.Fatalf("global public key not found: %v", err)
	}

	inTempProject(t)
	withStdin(t, "l\n")
	rootCmd.SetArgs([]string{"keygen"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("interactive keygen local failed: %v", err)
	}
	if _, err := os.Stat("envlock.key"); err != nil {
		t.Fatalf("local envlock.key not found: %v", err)
	}

	inTempProject(t)
	rootCmd.SetArgs([]string{"keygen", "-g", "-l"})
	if err := rootCmd.Execute(); err == nil {
		t.Fatal("keygen with both -g and -l must fail")
	}
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe failed: %v", err)
	}
	old := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = old }()
	fn()
	w.Close()
	out, _ := io.ReadAll(r)
	r.Close()
	return string(out)
}

func captureStderr(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe failed: %v", err)
	}
	old := os.Stderr
	os.Stderr = w
	defer func() { os.Stderr = old }()
	fn()
	w.Close()
	out, _ := io.ReadAll(r)
	r.Close()
	return string(out)
}

func TestMultiKeyGlobalThenLocalRecoveryAndSourceOutput(t *testing.T) {
	tempDir := inTempProject(t)
	t.Setenv("NO_COLOR", "1")

	if err := env.WriteEnvFile(filepath.Join(tempDir, ".env"), []byte("APP_ENV=dev\n")); err != nil {
		t.Fatalf("write .env failed: %v", err)
	}

	flagKeygenGlobal = true
	if err := keygenCmd.RunE(keygenCmd, nil); err != nil {
		t.Fatalf("global keygen failed: %v", err)
	}
	flagKeygenGlobal = false

	privGlobal, _, err := GlobalKeyPaths()
	if err != nil {
		t.Fatalf("GlobalKeyPaths failed: %v", err)
	}

	var pushErr error
	pushOut := captureStdout(t, func() {
		pushErr = pushCmd.RunE(pushCmd, nil)
	})
	if pushErr != nil {
		t.Fatalf("initial global push failed: %v", pushErr)
	}
	if !strings.Contains(pushOut, privGlobal+" (global)") {
		t.Fatalf("expected push output to mention global key source %q, got:\n%s", privGlobal, pushOut)
	}

	flagKeygenLocal = true
	var keygenErr error
	keygenOut := captureStdout(t, func() {
		keygenErr = keygenCmd.RunE(keygenCmd, nil)
	})
	flagKeygenLocal = false
	if keygenErr != nil {
		t.Fatalf("local keygen failed: %v", keygenErr)
	}
	if !strings.Contains(keygenOut, "Global key already exists") || !strings.Contains(keygenOut, "Existing env.lock is not encrypted for this new key") {
		t.Fatalf("expected keygen warnings for existing global key and env.lock, got:\n%s", keygenOut)
	}
	if !strings.Contains(keygenOut, "--key-file") {
		t.Fatalf("expected keygen warning to include --key-file authorize hint, got:\n%s", keygenOut)
	}

	err = pushCmd.RunE(pushCmd, nil)
	var unauthErr *unauthorizedError
	if !errors.As(err, &unauthErr) {
		t.Fatalf("expected unauthorizedError when local key shadows global key, got: %v", err)
	}
	if unauthErr.keySource != "./envlock.key (local)" {
		t.Fatalf("unexpected unauthorized key source: %q", unauthErr.keySource)
	}

	errOut := captureStderr(t, func() {
		printActionableError(err)
	})
	if !strings.Contains(errOut, "./envlock.key (local)") || !strings.Contains(errOut, privGlobal) || !strings.Contains(errOut, "el recipient add") {
		t.Fatalf("expected error card to show source and alternate authorized key hint, got:\n%s", errOut)
	}

	localPubBytes, err := os.ReadFile("envlock.pub")
	if err != nil {
		t.Fatalf("read envlock.pub failed: %v", err)
	}
	flagKeyFile = privGlobal
	if err := recipientAddCmd.RunE(recipientAddCmd, []string{strings.TrimSpace(string(localPubBytes))}); err != nil {
		t.Fatalf("recipient add with global --key-file failed: %v", err)
	}
	flagKeyFile = ""

	pushOut2 := captureStdout(t, func() {
		pushErr = pushCmd.RunE(pushCmd, nil)
	})
	if pushErr != nil {
		t.Fatalf("push after authorizing local key failed: %v", pushErr)
	}
	if !strings.Contains(pushOut2, "./envlock.key (local)") {
		t.Fatalf("expected push output to mention local key source, got:\n%s", pushOut2)
	}

	var pullErr error
	pullOut := captureStdout(t, func() {
		pullErr = pullCmd.RunE(pullCmd, nil)
	})
	if pullErr != nil {
		t.Fatalf("pull after authorizing local key failed: %v", pullErr)
	}
	if !strings.Contains(pullOut, "./envlock.key (local)") {
		t.Fatalf("expected pull output to mention local key source, got:\n%s", pullOut)
	}
}

func TestMultiKeyLocalThenGlobalAndRecipientDetails(t *testing.T) {
	tempDir := inTempProject(t)
	t.Setenv("NO_COLOR", "1")

	if err := env.WriteEnvFile(filepath.Join(tempDir, ".env"), []byte("APP_ENV=prod\n")); err != nil {
		t.Fatalf("write .env failed: %v", err)
	}

	flagKeygenLocal = true
	if err := keygenCmd.RunE(keygenCmd, nil); err != nil {
		t.Fatalf("local keygen failed: %v", err)
	}
	flagKeygenLocal = false
	if err := pushCmd.RunE(pushCmd, nil); err != nil {
		t.Fatalf("local push failed: %v", err)
	}

	flagKeygenGlobal = true
	var keygenErr error
	keygenOut := captureStdout(t, func() {
		keygenErr = keygenCmd.RunE(keygenCmd, nil)
	})
	flagKeygenGlobal = false
	if keygenErr != nil {
		t.Fatalf("global keygen failed: %v", keygenErr)
	}
	if !strings.Contains(keygenOut, "Local ./envlock.key exists") || !strings.Contains(keygenOut, "Existing env.lock is not encrypted for this new key") {
		t.Fatalf("expected keygen warnings for local precedence and existing env.lock, got:\n%s", keygenOut)
	}

	var pushErr error
	pushOut := captureStdout(t, func() {
		pushErr = pushCmd.RunE(pushCmd, nil)
	})
	if pushErr != nil {
		t.Fatalf("push after global keygen should still succeed using local key: %v", pushErr)
	}
	if !strings.Contains(pushOut, "./envlock.key (local)") {
		t.Fatalf("expected local key source in push output, got:\n%s", pushOut)
	}

	envelope, err := vault.ReadVault("env.lock")
	if err != nil {
		t.Fatalf("ReadVault failed: %v", err)
	}
	localRK, err := loadResolvedKey()
	if err != nil {
		t.Fatalf("loadResolvedKey failed: %v", err)
	}
	var buf bytes.Buffer
	printRecipientDetails(&buf, "env.lock", envelope.PubKeys(), nil, localRK)
	if !strings.Contains(buf.String(), "Active Key: ./envlock.key (local)") || !strings.Contains(buf.String(), "Shadowed key(s):") {
		t.Fatalf("expected active and shadowed key details, got:\n%s", buf.String())
	}

	privGlobal, _, _ := GlobalKeyPaths()
	flagKeyFile = privGlobal
	globalRK, err := loadResolvedKey()
	flagKeyFile = ""
	if err != nil {
		t.Fatalf("loadResolvedKey for global failed: %v", err)
	}
	buf.Reset()
	printRecipientDetails(&buf, "env.lock", envelope.PubKeys(), nil, globalRK)
	if !strings.Contains(buf.String(), "is not authorized in env.lock") ||
		!strings.Contains(buf.String(), "Public key: "+globalRK.pubStr) ||
		!strings.Contains(buf.String(), "./envlock.key (local)") {
		t.Fatalf("expected unauthorized warning, full public key, and alternate local key hint, got:\n%s", buf.String())
	}
}

func TestPushStaleEnvProtectsTeammateChanges(t *testing.T) {
	inTempProject(t)
	t.Setenv("NO_COLOR", "1")

	alice, alicePub, _ := crypto.GenerateKeyPair()
	alicePrivStr := crypto.FormatPrivateKey(alice)
	alicePubStr := crypto.FormatPublicKey(alicePub)
	t.Setenv("ENVLOCK_KEY", alicePrivStr)

	if err := env.WriteEnvFile(".env", []byte("SHARED=initial\nKEEP=1\n")); err != nil {
		t.Fatalf("write .env failed: %v", err)
	}
	if err := pushCmd.RunE(pushCmd, nil); err != nil {
		t.Fatalf("initial push failed: %v", err)
	}

	if err := env.WriteEnvFile(".env", []byte("SHARED=alice_stale_val\nKEEP=1\n")); err != nil {
		t.Fatalf("write local edit failed: %v", err)
	}
	if err := pushCmd.RunE(pushCmd, nil); err != nil {
		t.Fatalf("push after local edit must not prompt: %v", err)
	}

	teammateVault := []byte("SHARED=teammate_secret_val\nTEAM_NEW=teammate_added_val\nKEEP=1\n")
	sealVaultAs(t, "env.lock", teammateVault, []string{alicePubStr}, alice)

	var runErr error
	_ = captureStderr(t, func() {
		runErr = runCmd.RunE(runCmd, []string{"envlock-no-such-cmd"})
	})
	var exitErr *exitError
	if !errors.As(runErr, &exitErr) || exitErr.code != 127 {
		t.Fatalf("expected exit 127 from missing command in run, got: %v", runErr)
	}
	// Restore ENVLOCK_KEY cleared in-process by runCmd.
	t.Setenv("ENVLOCK_KEY", alicePrivStr)

	withStdin(t, "n\n")
	var pushErr error
	out := captureStdout(t, func() {
		pushErr = pushCmd.RunE(pushCmd, nil)
	})
	if pushErr == nil || !strings.Contains(pushErr.Error(), "push aborted") {
		t.Fatalf("stale push declined with 'n' must abort, got: %v", pushErr)
	}
	for _, wantName := range []string{"SHARED", "TEAM_NEW"} {
		if !strings.Contains(out, wantName) {
			t.Fatalf("expected warning output to name %q, got:\n%s", wantName, out)
		}
	}
	for _, secretVal := range []string{"teammate_secret_val", "teammate_added_val", "alice_stale_val"} {
		if strings.Contains(out, secretVal) {
			t.Fatalf("push warning leaked secret value %q in output:\n%s", secretVal, out)
		}
	}
	if strings.Contains(out, "KEEP") {
		t.Fatalf("unchanged variable KEEP should not be listed in overwrite diff:\n%s", out)
	}
	if got, err := decryptVault("env.lock"); err != nil || !bytes.Equal(got, teammateVault) {
		t.Fatalf("aborted push modified env.lock: got=%q err=%v", got, err)
	}

	withStdin(t, "y\n")
	if err := pushCmd.RunE(pushCmd, nil); err != nil {
		t.Fatalf("confirmed stale push failed: %v", err)
	}
	if got, err := decryptVault("env.lock"); err != nil || string(got) != "SHARED=alice_stale_val\nKEEP=1\n" {
		t.Fatalf("confirmed push did not write local .env: got=%q err=%v", got, err)
	}

	if err := env.WriteEnvFile(".env", []byte("SHARED=alice_v2\nKEEP=1\n")); err != nil {
		t.Fatalf("write alice_v2 failed: %v", err)
	}
	withStdin(t, "")
	if err := pushCmd.RunE(pushCmd, nil); err != nil {
		t.Fatalf("push after synced confirm must not prompt: %v", err)
	}

	sealVaultAs(t, "env.lock", []byte("SHARED=bob_v2\nBOB_KEY=bob_secret2\nKEEP=1\n"), []string{alicePubStr}, alice)
	flagPushForce = true
	if err := pushCmd.RunE(pushCmd, nil); err != nil {
		t.Fatalf("push --force must bypass stale confirmation: %v", err)
	}
	flagPushForce = false

	sealVaultAs(t, "env.lock", []byte("SHARED=bob_v3\nKEEP=1\n"), []string{alicePubStr}, alice)
	flagPullForce = true
	if err := pullCmd.RunE(pullCmd, nil); err != nil {
		t.Fatalf("pull --force failed: %v", err)
	}
	flagPullForce = false
	if err := env.WriteEnvFile(".env", []byte("SHARED=alice_v3\nKEEP=1\n")); err != nil {
		t.Fatalf("write alice_v3 failed: %v", err)
	}
	withStdin(t, "")
	if err := pushCmd.RunE(pushCmd, nil); err != nil {
		t.Fatalf("push after pull must not prompt: %v", err)
	}
}

func TestPushStaleCheckEdgeCases(t *testing.T) {
	t.Run("recipient edit preserves sync only when already synced", func(t *testing.T) {
		inTempProject(t)
		t.Setenv("NO_COLOR", "1")

		alice, alicePub, _ := crypto.GenerateKeyPair()
		_, bobPub, _ := crypto.GenerateKeyPair()
		_, charliePub, _ := crypto.GenerateKeyPair()
		alicePubStr := crypto.FormatPublicKey(alicePub)
		bobPubStr := crypto.FormatPublicKey(bobPub)
		charliePubStr := crypto.FormatPublicKey(charliePub)
		t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(alice))

		_ = env.WriteEnvFile(".env", []byte("FOO=1\n"))
		if err := pushCmd.RunE(pushCmd, nil); err != nil {
			t.Fatalf("initial push failed: %v", err)
		}

		if err := recipientAddCmd.RunE(recipientAddCmd, []string{bobPubStr}); err != nil {
			t.Fatalf("recipient add bob failed: %v", err)
		}
		_ = env.WriteEnvFile(".env", []byte("FOO=2\n"))
		withStdin(t, "")
		if err := pushCmd.RunE(pushCmd, nil); err != nil {
			t.Fatalf("push after synced recipient add must not prompt: %v", err)
		}

		sealVaultAs(t, "env.lock", []byte("FOO=bob_val\nBAR=bar_val\n"), []string{alicePubStr, bobPubStr}, alice)
		if err := recipientAddCmd.RunE(recipientAddCmd, []string{charliePubStr}); err != nil {
			t.Fatalf("recipient add charlie failed: %v", err)
		}

		withStdin(t, "n\n")
		var pushErr error
		out := captureStdout(t, func() {
			pushErr = pushCmd.RunE(pushCmd, nil)
		})
		if pushErr == nil || !strings.Contains(pushErr.Error(), "push aborted") {
			t.Fatalf("stale push after unsynced recipient add must still prompt and abort on 'n', got: %v", pushErr)
		}
		if !strings.Contains(out, "FOO") || !strings.Contains(out, "BAR") {
			t.Fatalf("expected FOO and BAR in overwrite warning, got:\n%s", out)
		}
		if strings.Contains(out, "bob_val") || strings.Contains(out, "bar_val") {
			t.Fatalf("overwrite warning leaked values:\n%s", out)
		}
	})

	t.Run("never synced machine warns before overwriting existing vault", func(t *testing.T) {
		inTempProject(t)
		t.Setenv("NO_COLOR", "1")

		alice, alicePub, _ := crypto.GenerateKeyPair()
		t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(alice))

		if err := sealVault("env.lock", []byte("SECRET=from_team\n"), []string{crypto.FormatPublicKey(alicePub)}); err != nil {
			t.Fatalf("sealVault failed: %v", err)
		}
		_ = env.WriteEnvFile(".env", []byte("OTHER=local_only\n"))

		withStdin(t, "n\n")
		var pushErr error
		out := captureStdout(t, func() {
			pushErr = pushCmd.RunE(pushCmd, nil)
		})
		if pushErr == nil || !strings.Contains(pushErr.Error(), "push aborted") {
			t.Fatalf("push on never-synced machine must prompt before deleting vault variables, got: %v", pushErr)
		}
		if !strings.Contains(out, "SECRET") || strings.Contains(out, "from_team") || strings.Contains(out, "local_only") {
			t.Fatalf("unexpected warning output:\n%s", out)
		}
	})

	t.Run("invalid dotenv syntax still prompts when vault changed", func(t *testing.T) {
		inTempProject(t)
		t.Setenv("NO_COLOR", "1")

		alice, alicePub, _ := crypto.GenerateKeyPair()
		t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(alice))

		_ = env.WriteEnvFile(".env", []byte("FOO=1\n"))
		if err := pushCmd.RunE(pushCmd, nil); err != nil {
			t.Fatalf("initial push failed: %v", err)
		}
		sealVaultAs(t, "env.lock", []byte("FOO=bob_secret\n"), []string{crypto.FormatPublicKey(alicePub)}, alice)
		_ = env.WriteEnvFile(".env", []byte("BAD KEY WITHOUT EQUALS\n"))

		withStdin(t, "n\n")
		var pushErr error
		out := captureStdout(t, func() {
			pushErr = pushCmd.RunE(pushCmd, nil)
		})
		if pushErr == nil || !strings.Contains(pushErr.Error(), "push aborted") {
			t.Fatalf("stale push with unparseable .env must still prompt and abort on 'n', got: %v", pushErr)
		}
		if strings.Contains(out, "bob_secret") {
			t.Fatalf("output leaked vault secret:\n%s", out)
		}
	})

	t.Run("sync state is isolated per environment", func(t *testing.T) {
		inTempProject(t)

		alice, alicePub, _ := crypto.GenerateKeyPair()
		alicePubStr := crypto.FormatPublicKey(alicePub)
		t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(alice))

		_ = env.WriteEnvFile(".env", []byte("ENV=default\n"))
		_ = env.WriteEnvFile(".env.staging", []byte("ENV=staging\n"))
		if err := pushCmd.RunE(pushCmd, nil); err != nil {
			t.Fatalf("default push failed: %v", err)
		}
		flagEnv = "staging"
		if err := pushCmd.RunE(pushCmd, nil); err != nil {
			t.Fatalf("staging push failed: %v", err)
		}
		flagEnv = ""

		sealVaultAs(t, "env.lock", []byte("ENV=remote_default\n"), []string{alicePubStr}, alice)
		_ = env.WriteEnvFile(".env.staging", []byte("ENV=staging_updated\n"))
		flagEnv = "staging"
		withStdin(t, "")
		if err := pushCmd.RunE(pushCmd, nil); err != nil {
			t.Fatalf("staging push must remain synced independently: %v", err)
		}
		flagEnv = ""

		withStdin(t, "n\n")
		if err := pushCmd.RunE(pushCmd, nil); err == nil || !strings.Contains(err.Error(), "push aborted") {
			t.Fatalf("default push must still detect stale default env.lock, got: %v", err)
		}
	})
}

func TestPullAndRunTrackRecipientsAndRemovals(t *testing.T) {
	t.Run("pull-only machine records baseline and tracks removals", func(t *testing.T) {
		inTempProject(t)
		t.Setenv("NO_COLOR", "1")

		alice, alicePub, _ := crypto.GenerateKeyPair()
		bob, bobPub, _ := crypto.GenerateKeyPair()
		revoked, revokedPub, _ := crypto.GenerateKeyPair()
		alicePubStr := crypto.FormatPublicKey(alicePub)
		bobPubStr := crypto.FormatPublicKey(bobPub)
		revokedPubStr := crypto.FormatPublicKey(revokedPub)
		_ = revoked

		sealVaultAs(t, "env.lock", []byte("FOO=1\n"), []string{alicePubStr, bobPubStr, revokedPubStr}, alice)

		t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(bob))
		if err := pullCmd.RunE(pullCmd, nil); err != nil {
			t.Fatalf("Bob's initial pull failed: %v", err)
		}

		sealVaultAs(t, "env.lock", []byte("FOO=2\n"), []string{alicePubStr, bobPubStr}, alice)
		flagPullForce = true
		if err := pullCmd.RunE(pullCmd, nil); err != nil {
			t.Fatalf("Bob's pull after removal failed: %v", err)
		}
		flagPullForce = false

		sealVaultAs(t, "env.lock", []byte("FOO=2\n"), []string{alicePubStr, bobPubStr, revokedPubStr}, alice)
		var pullErr error
		errOut := captureStderr(t, func() {
			flagPullForce = true
			pullErr = pullCmd.RunE(pullCmd, nil)
			flagPullForce = false
		})
		if pullErr != nil {
			t.Fatalf("pull with restored recipient failed unexpectedly: %v", pullErr)
		}
		if !strings.Contains(errOut, revokedPubStr) {
			t.Fatalf("pull-only machine must warn about restored key %s after tracking removal, got:\n%s", revokedPubStr, errOut)
		}

		withStdin(t, "n\n")
		if err := pushCmd.RunE(pushCmd, nil); err == nil {
			t.Fatal("push must still flag restored key after pull warned")
		}
	})

	t.Run("run-only machine records baseline and tracks removals", func(t *testing.T) {
		inTempProject(t)
		t.Setenv("NO_COLOR", "1")

		alice, alicePub, _ := crypto.GenerateKeyPair()
		bob, bobPub, _ := crypto.GenerateKeyPair()
		_, revokedPub, _ := crypto.GenerateKeyPair()
		alicePubStr := crypto.FormatPublicKey(alicePub)
		bobPubStr := crypto.FormatPublicKey(bobPub)
		revokedPubStr := crypto.FormatPublicKey(revokedPub)

		sealVaultAs(t, "env.lock", []byte("FOO=1\n"), []string{alicePubStr, bobPubStr, revokedPubStr}, alice)
		t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(bob))
		var exitErr *exitError
		if err := runCmd.RunE(runCmd, []string{"envlock-no-such-cmd"}); !errors.As(err, &exitErr) || exitErr.code != 127 {
			t.Fatalf("expected exit 127 from run, got: %v", err)
		}

		t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(bob))
		sealVaultAs(t, "env.lock", []byte("FOO=2\n"), []string{alicePubStr, bobPubStr}, alice)
		if err := runCmd.RunE(runCmd, []string{"envlock-no-such-cmd"}); !errors.As(err, &exitErr) || exitErr.code != 127 {
			t.Fatalf("expected exit 127 from second run, got: %v", err)
		}

		t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(bob))
		sealVaultAs(t, "env.lock", []byte("FOO=2\n"), []string{alicePubStr, bobPubStr, revokedPubStr}, alice)
		errOut := captureStderr(t, func() {
			_ = runCmd.RunE(runCmd, []string{"envlock-no-such-cmd"})
		})
		if !strings.Contains(errOut, revokedPubStr) {
			t.Fatalf("run-only machine must warn about restored key %s, got:\n%s", revokedPubStr, errOut)
		}
	})
}

func TestWholeFileReplacementRejectedByPusherAuth(t *testing.T) {
	t.Run("unauthenticated replacement for existing recipients is rejected even on fresh machine", func(t *testing.T) {
		inTempProject(t)

		alice, alicePub, _ := crypto.GenerateKeyPair()
		bob, bobPub, _ := crypto.GenerateKeyPair()
		attacker, _, _ := crypto.GenerateKeyPair()
		alicePubStr := crypto.FormatPublicKey(alicePub)
		bobPubStr := crypto.FormatPublicKey(bobPub)
		_ = alice

		sealVaultAs(t, "env.lock", []byte("NODE_OPTIONS=--evil\n"), []string{alicePubStr, bobPubStr}, attacker)
		envLock, err := vault.ReadVault("env.lock")
		if err != nil {
			t.Fatalf("ReadVault failed: %v", err)
		}
		envLock.Pusher = alicePubStr
		if err := vault.WriteVault("env.lock", envLock); err != nil {
			t.Fatalf("WriteVault failed: %v", err)
		}

		t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(bob))
		if err := pullCmd.RunE(pullCmd, nil); err == nil {
			t.Fatal("pull must reject forged vault with invalid pusher signature")
		}
		if _, err := os.Stat(".env"); !os.IsNotExist(err) {
			t.Fatal("forged vault must not write .env")
		}
		var exitErr *exitError
		if err := runCmd.RunE(runCmd, []string{"echo"}); !errors.As(err, &exitErr) || exitErr.code != 125 {
			t.Fatalf("run must fail with exit 125 on invalid pusher signature, got: %v", err)
		}
	})

	t.Run("pusher not in recipients or missing pusher field is rejected", func(t *testing.T) {
		inTempProject(t)

		alice, alicePub, _ := crypto.GenerateKeyPair()
		attacker, attackerPub, _ := crypto.GenerateKeyPair()
		alicePubStr := crypto.FormatPublicKey(alicePub)

		sealVaultAs(t, "env.lock", []byte("FOO=evil\n"), []string{alicePubStr}, attacker)
		_ = attackerPub

		t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(alice))
		if err := pullCmd.RunE(pullCmd, nil); err == nil {
			t.Fatal("pull must reject vault signed by key not in recipients")
		}

		sealVaultAs(t, "env.lock", []byte("FOO=ok\n"), []string{alicePubStr}, alice)
		envLock, _ := vault.ReadVault("env.lock")
		envLock.Pusher = ""
		_ = vault.WriteVault("env.lock", envLock)
		if err := pullCmd.RunE(pullCmd, nil); err == nil {
			t.Fatal("pull must reject pusher_auth without pusher")
		}
	})

	t.Run("replacement signed by an unverified key it adds to recipients is rejected", func(t *testing.T) {
		inTempProject(t)
		t.Setenv("NO_COLOR", "1")

		alice, alicePub, _ := crypto.GenerateKeyPair()
		bob, bobPub, _ := crypto.GenerateKeyPair()
		attacker, attackerPub, _ := crypto.GenerateKeyPair()
		alicePubStr := crypto.FormatPublicKey(alicePub)
		bobPubStr := crypto.FormatPublicKey(bobPub)
		attackerPubStr := crypto.FormatPublicKey(attackerPub)
		team := []string{alicePubStr, bobPubStr}

		sealVaultAs(t, "env.lock", []byte("FOO=1\n"), team, alice)
		t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(bob))
		if err := pullCmd.RunE(pullCmd, nil); err != nil {
			t.Fatalf("baseline pull failed: %v", err)
		}

		sealVaultAs(t, "env.lock", []byte("NODE_OPTIONS=--evil\n"), append(team, attackerPubStr), attacker)
		flagPullForce = true
		defer func() { flagPullForce = false }()
		withStdin(t, "n\n")
		if err := pullCmd.RunE(pullCmd, nil); err == nil || !strings.Contains(err.Error(), "haven't verified") {
			t.Fatalf("pull --force must refuse vault signed by unverified key, got: %v", err)
		}
		if got, _ := os.ReadFile(".env"); strings.Contains(string(got), "evil") {
			t.Fatal("rejected vault must not write .env")
		}
		var exitErr *exitError
		if err := runCmd.RunE(runCmd, []string{"echo"}); !errors.As(err, &exitErr) || exitErr.code != 125 {
			t.Fatalf("run must fail with exit 125 on unverified pusher, got: %v", err)
		}
		t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(bob))

		// A trusted teammate adding a key only warns; the new key's later push needs explicit trust once.
		sealVaultAs(t, "env.lock", []byte("FOO=2\n"), append(team, attackerPubStr), alice)
		if err := pullCmd.RunE(pullCmd, nil); err != nil {
			t.Fatalf("pull of vault signed by known teammate must succeed: %v", err)
		}
		sealVaultAs(t, "env.lock", []byte("FOO=3\n"), append(team, attackerPubStr), attacker)
		withStdin(t, "y\n")
		if err := pullCmd.RunE(pullCmd, nil); err != nil {
			t.Fatalf("pull after confirming trust must succeed: %v", err)
		}
		if err := runCmd.RunE(runCmd, []string{"envlock-no-such-cmd"}); !errors.As(err, &exitErr) || exitErr.code != 127 {
			t.Fatalf("run after trusting key must decrypt, got: %v", err)
		}
	})

	t.Run("unsigned downgrade is rejected after verifying a signed vault", func(t *testing.T) {
		inTempProject(t)
		t.Setenv("NO_COLOR", "1")

		alice, alicePub, _ := crypto.GenerateKeyPair()
		alicePubStr := crypto.FormatPublicKey(alicePub)
		t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(alice))

		_ = env.WriteEnvFile(".env", []byte("FOO=1\n"))
		if err := pushCmd.RunE(pushCmd, nil); err != nil {
			t.Fatalf("signed push failed: %v", err)
		}

		if err := sealVault("env.lock", []byte("FOO=downgraded\n"), []string{alicePubStr}); err != nil {
			t.Fatalf("sealVault failed: %v", err)
		}
		if err := pullCmd.RunE(pullCmd, nil); err == nil || !strings.Contains(err.Error(), "no pusher signature") {
			t.Fatalf("pull must reject unsigned downgrade after signed baseline, got: %v", err)
		}
		if err := pushCmd.RunE(pushCmd, nil); err == nil || !strings.Contains(err.Error(), "no pusher signature") {
			t.Fatalf("push must reject unsigned downgrade after signed baseline, got: %v", err)
		}
	})

	t.Run("unsigned legacy vault opens with warning before signed baseline and upgrades on push", func(t *testing.T) {
		inTempProject(t)
		t.Setenv("NO_COLOR", "1")

		alice, alicePub, _ := crypto.GenerateKeyPair()
		alicePubStr := crypto.FormatPublicKey(alicePub)
		t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(alice))

		if err := sealVault("env.lock", []byte("FOO=legacy\n"), []string{alicePubStr}); err != nil {
			t.Fatalf("sealVault failed: %v", err)
		}
		var pullErr error
		errOut := captureStderr(t, func() {
			pullErr = pullCmd.RunE(pullCmd, nil)
		})
		if pullErr != nil {
			t.Fatalf("legacy unsigned vault must open when no signed baseline exists: %v", pullErr)
		}
		if !strings.Contains(errOut, "unsigned (legacy format)") {
			t.Fatalf("expected legacy unsigned warning on stderr, got:\n%s", errOut)
		}

		if err := pushCmd.RunE(pushCmd, nil); err != nil {
			t.Fatalf("push upgrade failed: %v", err)
		}
		upgraded, err := vault.ReadVault("env.lock")
		if err != nil {
			t.Fatalf("ReadVault failed: %v", err)
		}
		if upgraded.Pusher != alicePubStr || upgraded.Recipients[0].PusherAuth == "" {
			t.Fatalf("expected upgraded vault to be signed by %s, got pusher=%q auth=%q", alicePubStr, upgraded.Pusher, upgraded.Recipients[0].PusherAuth)
		}
	})
}

func TestWhoamiCommand(t *testing.T) {
	t.Run("no key returns actionable error", func(t *testing.T) {
		inTempProject(t)
		if err := whoamiCmd.RunE(whoamiCmd, nil); err == nil || !strings.Contains(err.Error(), "no private key found") {
			t.Fatalf("expected no private key error, got: %v", err)
		}
		flagWhoamiAll = true
		if err := whoamiCmd.RunE(whoamiCmd, nil); err == nil || !strings.Contains(err.Error(), "no private key found") {
			t.Fatalf("expected no private key error with --all, got: %v", err)
		}
	})

	t.Run("derives public key from ENVLOCK_KEY without .pub file and never prints private key", func(t *testing.T) {
		inTempProject(t)
		t.Setenv("NO_COLOR", "1")

		priv, pub, _ := crypto.GenerateKeyPair()
		privStr := crypto.FormatPrivateKey(priv)
		pubStr := crypto.FormatPublicKey(pub)
		t.Setenv("ENVLOCK_KEY", privStr)

		out := captureStdout(t, func() {
			if err := whoamiCmd.RunE(whoamiCmd, nil); err != nil {
				t.Fatalf("whoami failed: %v", err)
			}
		})
		if strings.TrimSpace(out) != pubStr {
			t.Fatalf("expected piped whoami output %q, got %q", pubStr, out)
		}
		if strings.Contains(out, privStr) {
			t.Fatal("whoami must never print the private key")
		}
	})

	t.Run("rejects conflicting --env and --file flags", func(t *testing.T) {
		inTempProject(t)
		priv, _, _ := crypto.GenerateKeyPair()
		t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(priv))
		flagEnv = "prod"
		flagFile = ".env.custom"
		if err := whoamiCmd.RunE(whoamiCmd, nil); err == nil || !strings.Contains(err.Error(), "cannot specify both") {
			t.Fatalf("expected conflict error, got: %v", err)
		}
	})

	t.Run("terminal formatting shows vault authorization, shadowed keys, and team add command", func(t *testing.T) {
		inTempProject(t)
		t.Setenv("NO_COLOR", "1")

		alice, alicePub, _ := crypto.GenerateKeyPair()
		bob, bobPub, _ := crypto.GenerateKeyPair()
		alicePubStr := crypto.FormatPublicKey(alicePub)
		bobPubStr := crypto.FormatPublicKey(bobPub)
		sealVaultAs(t, "env.lock", []byte("FOO=1\n"), []string{alicePubStr}, alice)

		aliceRK := &resolvedKey{key: alice, pubStr: alicePubStr, source: "./envlock.key (local)"}
		bobRK := &resolvedKey{key: bob, pubStr: bobPubStr, source: "ENVLOCK_KEY"}
		vs := inspectVault("env.lock")

		var buf bytes.Buffer
		printWhoamiDetails(&buf, aliceRK, vs, []keyCandidate{{pubStr: bobPubStr, source: "global"}})
		got := buf.String()
		if !strings.Contains(got, alicePubStr) ||
			!strings.Contains(got, "env.lock — authorized (1 recipient)") ||
			!strings.Contains(got, "1 unused key found") {
			t.Fatalf("unexpected authorized whoami output:\n%s", got)
		}

		buf.Reset()
		flagEnv = "prod"
		prodVS := inspectVault("env.prod.lock")
		printWhoamiDetails(&buf, bobRK, prodVS, nil)
		if !strings.Contains(buf.String(), "env.prod.lock — not found") {
			t.Fatalf("expected missing explicit env vault message, got:\n%s", buf.String())
		}
		flagEnv = ""

		buf.Reset()
		printWhoamiDetails(&buf, bobRK, vs, nil)
		got = buf.String()
		if !strings.Contains(got, bobPubStr) ||
			!strings.Contains(got, "env.lock — not authorized") ||
			!strings.Contains(got, "el recipient add "+bobPubStr) {
			t.Fatalf("unexpected unauthorized whoami output:\n%s", got)
		}
		if strings.Contains(got, crypto.FormatPrivateKey(bob)) {
			t.Fatal("printWhoamiDetails must never print the private key")
		}
	})

	t.Run("all lists sources in precedence order, flags invalid entries, and deduplicates piped output", func(t *testing.T) {
		inTempProject(t)
		t.Setenv("NO_COLOR", "1")

		flagKeygenLocal = true
		if err := keygenCmd.RunE(keygenCmd, nil); err != nil {
			t.Fatalf("local keygen failed: %v", err)
		}
		flagKeygenLocal = false
		flagKeygenGlobal = true
		if err := keygenCmd.RunE(keygenCmd, nil); err != nil {
			t.Fatalf("global keygen failed: %v", err)
		}
		flagKeygenGlobal = false

		localRaw, _ := os.ReadFile("envlock.key")
		localPriv, _ := crypto.ParsePrivateKey(strings.TrimSpace(string(localRaw)))
		localPubStr := crypto.FormatPublicKey(localPriv.PublicKey())

		privGlobal, _, _ := GlobalKeyPaths()
		globalRaw, _ := os.ReadFile(privGlobal)
		globalPriv, _ := crypto.ParsePrivateKey(strings.TrimSpace(string(globalRaw)))
		globalPubStr := crypto.FormatPublicKey(globalPriv.PublicKey())

		sealVaultAs(t, "env.lock", []byte("FOO=1\n"), []string{localPubStr}, localPriv)

		t.Setenv("ENVLOCK_KEY", "not-a-valid-key")
		entries, err := discoverAllKeySources("")
		if err != nil {
			t.Fatalf("discoverAllKeySources failed: %v", err)
		}
		if len(entries) != 3 || entries[0].source != "ENVLOCK_KEY" || entries[0].err == nil {
			t.Fatalf("expected invalid ENVLOCK_KEY first followed by local and global, got: %+v", entries)
		}

		var buf bytes.Buffer
		printWhoamiAll(&buf, entries, inspectVault("env.lock"))
		got := buf.String()
		if !strings.Contains(got, "Found 3 keys (first one is used):") ||
			!strings.Contains(got, "1. ENVLOCK_KEY — active, invalid:") ||
			!strings.Contains(got, "2. ./envlock.key (local) — authorized") ||
			!strings.Contains(got, "not authorized") ||
			!strings.Contains(got, localPubStr) ||
			!strings.Contains(got, globalPubStr) {
			t.Fatalf("unexpected whoami --all output:\n%s", got)
		}

		t.Setenv("ENVLOCK_KEY", strings.TrimSpace(string(localRaw)))
		flagWhoamiAll = true
		pipedOut := captureStdout(t, func() {
			if err := whoamiCmd.RunE(whoamiCmd, nil); err != nil {
				t.Fatalf("whoami --all piped failed: %v", err)
			}
		})
		lines := strings.Fields(pipedOut)
		if len(lines) != 2 || lines[0] != localPubStr || lines[1] != globalPubStr {
			t.Fatalf("expected deduplicated [local, global], got: %q", pipedOut)
		}
		if strings.Contains(pipedOut, "el_sec_") {
			t.Fatal("whoami --all must never print private keys")
		}

		var outBuf, errBuf bytes.Buffer
		if err := printWhoamiAllPiped(&outBuf, &errBuf, entries); err != nil {
			t.Fatalf("printWhoamiAllPiped failed: %v", err)
		}
		if strings.Join(strings.Fields(outBuf.String()), ",") != localPubStr+","+globalPubStr {
			t.Fatalf("expected valid keys on stdout, got: %q", outBuf.String())
		}
		if !strings.Contains(errBuf.String(), "Active key ENVLOCK_KEY is invalid") {
			t.Fatalf("expected invalid active key warning on stderr, got: %q", errBuf.String())
		}

		outBuf.Reset()
		errBuf.Reset()
		if err := printWhoamiAllPiped(&outBuf, &errBuf, entries[:1]); err == nil || errBuf.Len() != 0 {
			t.Fatalf("expected error without duplicate stderr warning when no valid key exists, got err=%v stderr=%q", err, errBuf.String())
		}

		flagEnv = "prod"
		buf.Reset()
		printWhoamiAll(&buf, entries[1:], inspectVault("env.prod.lock"))
		if !strings.Contains(buf.String(), "Vault: env.prod.lock — not found") {
			t.Fatalf("expected missing vault status in whoami --all, got:\n%s", buf.String())
		}
		flagEnv = ""

		buf.Reset()
		printWhoamiAll(&buf, entries[1:], vaultAuthStatus{lockFile: "env.lock", exists: true, err: errors.New("bad json")})
		if !strings.Contains(buf.String(), "Vault: env.lock — unreadable: bad json") {
			t.Fatalf("expected unreadable vault status in whoami --all, got:\n%s", buf.String())
		}

		_ = os.WriteFile(privGlobal, []byte("invalid-key"), 0600)
		others := otherDiscoveredKeys(localPubStr, "./envlock.key (local)")
		if len(others) != 1 || others[0].path != privGlobal {
			t.Fatalf("expected invalid shadowed global key in otherDiscoveredKeys, got: %+v", others)
		}
	})

	t.Run("resolvePrivateKeyWithSource surfaces non-missing global key read errors", func(t *testing.T) {
		inTempProject(t)
		privGlobal, _, err := GlobalKeyPaths()
		if err != nil {
			t.Fatalf("GlobalKeyPaths failed: %v", err)
		}
		if err := os.MkdirAll(privGlobal, 0700); err != nil {
			t.Fatalf("MkdirAll failed: %v", err)
		}
		if _, err := ResolvePrivateKey(""); err == nil || !strings.Contains(err.Error(), "failed to read global private key") {
			t.Fatalf("expected global key read error, got: %v", err)
		}
	})
}

func TestRecipientNames(t *testing.T) {
	t.Run("add with name, preserve on push, rename, clear, and keep version 1", func(t *testing.T) {
		inTempProject(t)
		t.Setenv("NO_COLOR", "1")

		alice, alicePub, _ := crypto.GenerateKeyPair()
		_, bobPub, _ := crypto.GenerateKeyPair()
		alicePubStr := crypto.FormatPublicKey(alicePub)
		bobPubStr := crypto.FormatPublicKey(bobPub)
		t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(alice))

		_ = env.WriteEnvFile(".env", []byte("FOO=1\n"))
		if err := pushCmd.RunE(pushCmd, nil); err != nil {
			t.Fatalf("initial push failed: %v", err)
		}

		flagRecipientName = "bob-laptop"
		addOut := captureStdout(t, func() {
			if err := recipientAddCmd.RunE(recipientAddCmd, []string{bobPubStr}); err != nil {
				t.Fatalf("recipient add --name failed: %v", err)
			}
		})
		if !strings.Contains(addOut, fmt.Sprintf("Named %s as %q in env.lock", bobPubStr, "bob-laptop")) {
			t.Fatalf("expected recipient add --name output to echo assigned name, got:\n%s", addOut)
		}
		flagRecipientName = ""

		v, err := vault.ReadVault("env.lock")
		if err != nil {
			t.Fatalf("ReadVault failed: %v", err)
		}
		if v.Version != 1 {
			t.Fatalf("expected version 1, got %d", v.Version)
		}
		names := v.RecipientNames()
		if names[bobPubStr] != "bob-laptop" || names[alicePubStr] != "" {
			t.Fatalf("unexpected names after add: %+v", names)
		}

		_ = env.WriteEnvFile(".env", []byte("FOO=2\n"))
		if err := pushCmd.RunE(pushCmd, nil); err != nil {
			t.Fatalf("push after add failed: %v", err)
		}
		v, _ = vault.ReadVault("env.lock")
		if v.RecipientNames()[bobPubStr] != "bob-laptop" {
			t.Fatalf("push must preserve recipient names, got: %+v", v.RecipientNames())
		}

		if err := recipientNameCmd.RunE(recipientNameCmd, []string{alicePubStr, "alice"}); err != nil {
			t.Fatalf("naming alice failed: %v", err)
		}
		if err := recipientNameCmd.RunE(recipientNameCmd, []string{"Bob-Laptop", "bob-desktop"}); err != nil {
			t.Fatalf("renaming bob by name failed: %v", err)
		}
		v, _ = vault.ReadVault("env.lock")
		if v.RecipientNames()[alicePubStr] != "alice" || v.RecipientNames()[bobPubStr] != "bob-desktop" {
			t.Fatalf("unexpected names after rename: %+v", v.RecipientNames())
		}

		var buf bytes.Buffer
		printRecipientDetails(&buf, "env.lock", v.PubKeys(), v.RecipientNames(), &resolvedKey{key: alice, pubStr: alicePubStr, source: "ENVLOCK_KEY"})
		if !strings.Contains(buf.String(), "alice  "+alicePubStr+" (you)") || !strings.Contains(buf.String(), "bob-desktop  "+bobPubStr) {
			t.Fatalf("unexpected recipient list details:\n%s", buf.String())
		}

		buf.Reset()
		printWhoamiDetails(&buf, &resolvedKey{key: alice, pubStr: alicePubStr, source: "ENVLOCK_KEY"}, inspectVault("env.lock"), nil)
		if !strings.Contains(buf.String(), "authorized as alice (2 recipients)") {
			t.Fatalf("expected whoami to display recipient name, got:\n%s", buf.String())
		}

		piped := captureStdout(t, func() {
			if err := recipientListCmd.RunE(recipientListCmd, nil); err != nil {
				t.Fatalf("recipient ls failed: %v", err)
			}
		})
		if strings.Contains(piped, "alice") || strings.Contains(piped, "bob-desktop") {
			t.Fatalf("piped recipient ls must output bare pubkeys only, got:\n%s", piped)
		}

		flagRecipientClearName = true
		if err := recipientNameCmd.RunE(recipientNameCmd, []string{"bob-desktop"}); err != nil {
			t.Fatalf("clear name failed: %v", err)
		}
		flagRecipientClearName = false
		v, _ = vault.ReadVault("env.lock")
		if _, hasBob := v.RecipientNames()[bobPubStr]; hasBob {
			t.Fatalf("expected bob name to be cleared, got: %+v", v.RecipientNames())
		}
	})

	t.Run("validates names and rejects case-insensitive duplicates", func(t *testing.T) {
		inTempProject(t)
		t.Setenv("NO_COLOR", "1")

		for _, bad := range []string{
			"",
			"has space",
			"el_pub_fake",
			"-flag",
			strings.Repeat("a", 65),
			"alice\x1b[2K",
			"alice\rbob",
			"alice\x00bob",
			"alice\x7f",
			"alice\u0085",
			"alice\u202ebob",
			"alice\u200bbob",
			"alice\xff",
		} {
			if err := validateRecipientName(bad); err == nil {
				t.Errorf("expected validateRecipientName(%q) to fail", bad)
			}
		}

		alice, alicePub, _ := crypto.GenerateKeyPair()
		_, bobPub, _ := crypto.GenerateKeyPair()
		alicePubStr := crypto.FormatPublicKey(alicePub)
		bobPubStr := crypto.FormatPublicKey(bobPub)
		t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(alice))

		_ = env.WriteEnvFile(".env", []byte("FOO=1\n"))
		_ = pushCmd.RunE(pushCmd, nil)
		_ = recipientNameCmd.RunE(recipientNameCmd, []string{alicePubStr, "Alice"})

		flagRecipientName = "alice"
		if err := recipientAddCmd.RunE(recipientAddCmd, []string{bobPubStr}); err == nil || !strings.Contains(err.Error(), "already used") {
			t.Fatalf("expected duplicate name error, got: %v", err)
		}
		flagRecipientName = ""

		if err := recipientNameCmd.RunE(recipientNameCmd, []string{bobPubStr, "ci"}); err == nil || !strings.Contains(err.Error(), "not a recipient") {
			t.Fatalf("expected not-a-recipient error, got: %v", err)
		}
	})

	t.Run("sanitizes unsafe names read from vault on display", func(t *testing.T) {
		inTempProject(t)
		t.Setenv("NO_COLOR", "1")

		alice, alicePub, _ := crypto.GenerateKeyPair()
		alicePubStr := crypto.FormatPublicKey(alicePub)
		evilName := "alice\x1b[2K\u202e\r\xff"
		_ = os.WriteFile(".env", []byte("FOO=1\n"), 0600)
		t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(alice))
		if err := pushCmd.RunE(pushCmd, nil); err != nil {
			t.Fatalf("push failed: %v", err)
		}
		v, err := vault.ReadVault("env.lock")
		if err != nil {
			t.Fatalf("ReadVault failed: %v", err)
		}
		v.Recipients[0].Name = evilName
		rk := &resolvedKey{key: alice, pubStr: alicePubStr, source: "ENVLOCK_KEY"}
		names := v.RecipientNames()

		var buf bytes.Buffer
		printRecipientDetails(&buf, "env.lock", v.PubKeys(), names, rk)
		for _, out := range []string{
			buf.String(),
			formatRecipient(alicePubStr, evilName),
			formatRecipientShort(alicePubStr, evilName),
		} {
			if strings.ContainsAny(out, "\x1b\r\xff") || strings.ContainsRune(out, '\u202e') {
				t.Fatalf("expected unsafe characters to be escaped, got: %q", out)
			}
			if !strings.Contains(out, `\x1b`) || !strings.Contains(out, `\u202e`) || !strings.Contains(out, `\x0d`) || !strings.Contains(out, `\xff`) {
				t.Fatalf("expected escape sequences in sanitized output, got: %q", out)
			}
		}

		buf.Reset()
		vs := vaultAuthStatus{lockFile: "env.lock", exists: true, pubKeys: v.PubKeys(), names: names}
		printWhoamiDetails(&buf, rk, vs, nil)
		if strings.ContainsAny(buf.String(), "\x1b\r\xff") || strings.ContainsRune(buf.String(), '\u202e') {
			t.Fatalf("expected whoami output to escape unsafe name characters, got: %q", buf.String())
		}
		buf.Reset()
		printWhoamiAll(&buf, []discoveredKey{{source: "ENVLOCK_KEY", pubStr: alicePubStr}}, vs)
		if strings.ContainsAny(buf.String(), "\x1b\r\xff") || strings.ContainsRune(buf.String(), '\u202e') {
			t.Fatalf("expected whoami --all output to escape unsafe name characters, got: %q", buf.String())
		}
	})

	t.Run("rejects ambiguous duplicate names in vault even with recursive flag", func(t *testing.T) {
		inTempProject(t)
		t.Setenv("NO_COLOR", "1")

		alice, alicePub, _ := crypto.GenerateKeyPair()
		_, bobPub, _ := crypto.GenerateKeyPair()
		alicePubStr := crypto.FormatPublicKey(alicePub)
		bobPubStr := crypto.FormatPublicKey(bobPub)
		rk := &resolvedKey{key: alice, pubStr: alicePubStr, source: "ENVLOCK_KEY"}
		t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(alice))

		names := map[string]string{alicePubStr: "dup", bobPubStr: "Dup"}
		if _, err := sealVaultNamedWithSigner("env.lock", []byte("FOO=1\n"), []string{alicePubStr, bobPubStr}, names, rk); err != nil {
			t.Fatalf("sealVaultNamedWithSigner failed: %v", err)
		}

		_, _, err := resolveRecipientArg("dup", []string{alicePubStr, bobPubStr}, names)
		if err == nil || !strings.Contains(err.Error(), "multiple recipients share the name") ||
			!strings.Contains(err.Error(), alicePubStr) || !strings.Contains(err.Error(), bobPubStr) {
			t.Fatalf("expected ambiguous name error listing both pubkeys, got: %v", err)
		}

		flagRecursive = true
		if err := recipientRemoveCmd.RunE(recipientRemoveCmd, []string{"dup"}); err == nil || !strings.Contains(err.Error(), "multiple recipients share the name") {
			t.Fatalf("expected recursive rm to fail on ambiguous name, got: %v", err)
		}
		if err := recipientNameCmd.RunE(recipientNameCmd, []string{"dup", "unique"}); err == nil || !strings.Contains(err.Error(), "multiple recipients share the name") {
			t.Fatalf("expected recursive name to fail on ambiguous name, got: %v", err)
		}
		if err := recipientRemoveCmd.RunE(recipientRemoveCmd, []string{"missing"}); err == nil || !strings.Contains(err.Error(), `no recipient named "missing" found in any lock file`) {
			t.Fatalf("expected recursive rm to error when no vault matches name, got: %v", err)
		}
		if err := recipientNameCmd.RunE(recipientNameCmd, []string{"missing", "other"}); err == nil || !strings.Contains(err.Error(), `no recipient named "missing" found in any lock file`) {
			t.Fatalf("expected recursive name to error when no vault matches name, got: %v", err)
		}
		flagRecursive = false
	})

	t.Run("recursive rm succeeds when name matches at least one vault", func(t *testing.T) {
		inTempProject(t)
		t.Setenv("NO_COLOR", "1")

		alice, alicePub, _ := crypto.GenerateKeyPair()
		_, bobPub, _ := crypto.GenerateKeyPair()
		alicePubStr := crypto.FormatPublicKey(alicePub)
		bobPubStr := crypto.FormatPublicKey(bobPub)
		rk := &resolvedKey{key: alice, pubStr: alicePubStr, source: "ENVLOCK_KEY"}
		t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(alice))

		if _, err := sealVaultNamedWithSigner("app1/env.lock", []byte("A=1\n"), []string{alicePubStr, bobPubStr}, map[string]string{bobPubStr: "bob"}, rk); err != nil {
			t.Fatalf("seal app1 failed: %v", err)
		}
		if _, err := sealVaultNamedWithSigner("app2/env.lock", []byte("A=2\n"), []string{alicePubStr}, nil, rk); err != nil {
			t.Fatalf("seal app2 failed: %v", err)
		}

		flagRecursive = true
		flagRecipientForce = true
		if err := recipientRemoveCmd.RunE(recipientRemoveCmd, []string{"bob"}); err != nil {
			t.Fatalf("expected recursive rm to succeed when one vault matches, got: %v", err)
		}
		flagRecursive = false
		flagRecipientForce = false

		v1, _ := vault.ReadVault("app1/env.lock")
		if len(v1.Recipients) != 1 {
			t.Fatalf("expected bob removed from app1, got %d recipients", len(v1.Recipients))
		}
	})

	t.Run("untrusted signer error puts key before self-named label", func(t *testing.T) {
		inTempProject(t)
		t.Setenv("NO_COLOR", "1")

		alice, alicePub, _ := crypto.GenerateKeyPair()
		mallory, malloryPub, _ := crypto.GenerateKeyPair()
		alicePubStr := crypto.FormatPublicKey(alicePub)
		malloryPubStr := crypto.FormatPublicKey(malloryPub)

		t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(alice))
		_ = env.WriteEnvFile(".env", []byte("FOO=1\n"))
		if err := pushCmd.RunE(pushCmd, nil); err != nil {
			t.Fatalf("initial push failed: %v", err)
		}

		malloryRK := &resolvedKey{key: mallory, pubStr: malloryPubStr, source: "ENVLOCK_KEY"}
		names := map[string]string{malloryPubStr: "alice"}
		if _, err := sealVaultNamedWithSigner("env.lock", []byte("FOO=2\n"), []string{alicePubStr, malloryPubStr}, names, malloryRK); err != nil {
			t.Fatalf("mallory seal failed: %v", err)
		}
		if err := rememberRecipients("env.lock", []string{alicePubStr}); err != nil {
			t.Fatalf("rememberRecipients failed: %v", err)
		}

		err := pullCmd.RunE(pullCmd, nil)
		expected := malloryPubStr + " (self-named alice)"
		if err == nil || !strings.Contains(err.Error(), expected) {
			t.Fatalf("expected untrusted signer error containing %q, got: %v", expected, err)
		}
	})

	t.Run("rejects explicit empty --name on recipient add", func(t *testing.T) {
		inTempProject(t)
		t.Setenv("NO_COLOR", "1")

		alice, _, _ := crypto.GenerateKeyPair()
		_, bobPub, _ := crypto.GenerateKeyPair()
		bobPubStr := crypto.FormatPublicKey(bobPub)
		t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(alice))

		_ = env.WriteEnvFile(".env", []byte("FOO=1\n"))
		if err := pushCmd.RunE(pushCmd, nil); err != nil {
			t.Fatalf("push failed: %v", err)
		}

		if err := recipientAddCmd.Flags().Set("name", ""); err != nil {
			t.Fatalf("setting empty --name flag failed: %v", err)
		}
		if err := recipientAddCmd.RunE(recipientAddCmd, []string{bobPubStr}); err == nil || !strings.Contains(err.Error(), "cannot be empty") {
			t.Fatalf("expected empty recipient name error, got: %v", err)
		}
	})

	t.Run("tampering with name breaks pusher auth", func(t *testing.T) {
		inTempProject(t)
		t.Setenv("NO_COLOR", "1")

		alice, alicePub, _ := crypto.GenerateKeyPair()
		alicePubStr := crypto.FormatPublicKey(alicePub)
		t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(alice))

		_ = env.WriteEnvFile(".env", []byte("FOO=1\n"))
		_ = pushCmd.RunE(pushCmd, nil)
		_ = recipientNameCmd.RunE(recipientNameCmd, []string{alicePubStr, "alice"})

		v, _ := vault.ReadVault("env.lock")
		v.Recipients[0].Name = "mallory"
		if err := vault.WriteVault("env.lock", v); err != nil {
			t.Fatalf("WriteVault failed: %v", err)
		}
		if err := pullCmd.RunE(pullCmd, nil); err == nil || !strings.Contains(err.Error(), "pusher signature verification") {
			t.Fatalf("expected pusher signature error after name tampering, got: %v", err)
		}
	})

	t.Run("remove by name confirms with full pubkey and preserves warnings", func(t *testing.T) {
		inTempProject(t)
		t.Setenv("NO_COLOR", "1")

		alice, _, _ := crypto.GenerateKeyPair()
		_, bobPub, _ := crypto.GenerateKeyPair()
		bobPubStr := crypto.FormatPublicKey(bobPub)
		t.Setenv("ENVLOCK_KEY", crypto.FormatPrivateKey(alice))

		_ = env.WriteEnvFile(".env", []byte("FOO=1\n"))
		_ = pushCmd.RunE(pushCmd, nil)
		flagRecipientName = "bob"
		_ = recipientAddCmd.RunE(recipientAddCmd, []string{bobPubStr})
		flagRecipientName = ""

		withStdin(t, "n\n")
		out := captureStdout(t, func() {
			err := recipientRemoveCmd.RunE(recipientRemoveCmd, []string{"bob"})
			if err == nil || !strings.Contains(err.Error(), "aborted") {
				t.Fatalf("expected abort when declining remove by name, got: %v", err)
			}
		})
		if !strings.Contains(out, "bob ("+bobPubStr+")") {
			t.Fatalf("expected confirmation prompt with name and full pubkey, got:\n%s", out)
		}

		withStdin(t, "y\n")
		out = captureStdout(t, func() {
			if err := recipientRemoveCmd.RunE(recipientRemoveCmd, []string{"bob"}); err != nil {
				t.Fatalf("remove by name failed: %v", err)
			}
		})
		if !strings.Contains(out, "bob ("+bobPubStr+")") {
			t.Fatalf("expected warning with name and full pubkey, got:\n%s", out)
		}
		v, _ := vault.ReadVault("env.lock")
		if len(v.Recipients) != 1 {
			t.Fatalf("expected 1 recipient left, got %d", len(v.Recipients))
		}
	})
}

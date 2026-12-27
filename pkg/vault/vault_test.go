package vault

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestVaultReadWrite(t *testing.T) {
	tempDir := t.TempDir()
	vaultPath := filepath.Join(tempDir, "env.lock")

	envelope := &VaultEnvelope{
		Version:    VaultVersion,
		Cipher:     CipherAES256GCM,
		IV:         "0102030405060708090a0b0c",
		Ciphertext: "deadbeefcafebabe",
		Recipients: []RecipientEntry{
			{
				PubKey:          "el_pub_1111",
				EphemeralPubKey: "el_pub_2222",
				WrappedDEK:      "3333",
			},
		},
	}

	writeDigest, err := WriteVaultWithDigest(vaultPath, envelope)
	if err != nil {
		t.Fatalf("WriteVaultWithDigest failed: %v", err)
	}
	if info, err := os.Stat(vaultPath); err == nil && runtime.GOOS != "windows" && info.Mode().Perm() != 0644 {
		t.Errorf("env.lock mode = %v, want 0644", info.Mode().Perm())
	}

	diskBytes, err := os.ReadFile(vaultPath)
	if err != nil {
		t.Fatalf("os.ReadFile failed: %v", err)
	}
	wantSum := sha256.Sum256(diskBytes)
	wantDigest := hex.EncodeToString(wantSum[:])
	if writeDigest != wantDigest {
		t.Errorf("write digest = %q, want %q", writeDigest, wantDigest)
	}

	loaded, readDigest, err := ReadVaultWithDigest(vaultPath)
	if err != nil {
		t.Fatalf("ReadVaultWithDigest failed: %v", err)
	}
	if readDigest != wantDigest {
		t.Errorf("read digest = %q, want %q", readDigest, wantDigest)
	}

	if loaded.Version != envelope.Version {
		t.Errorf("version mismatch: expected %d, got %d", envelope.Version, loaded.Version)
	}
	if loaded.Cipher != envelope.Cipher {
		t.Errorf("cipher mismatch: expected %s, got %s", envelope.Cipher, loaded.Cipher)
	}
	if loaded.IV != envelope.IV {
		t.Errorf("IV mismatch: expected %s, got %s", envelope.IV, loaded.IV)
	}
	if loaded.Ciphertext != envelope.Ciphertext {
		t.Errorf("Ciphertext mismatch: expected %s, got %s", envelope.Ciphertext, loaded.Ciphertext)
	}
	if len(loaded.Recipients) != 1 || loaded.Recipients[0].PubKey != "el_pub_1111" {
		t.Errorf("Recipients mismatch")
	}

	// Overwrite test
	envelope.Ciphertext = "cafebabe"
	if err := WriteVault(vaultPath, envelope); err != nil {
		t.Fatalf("WriteVault overwrite failed: %v", err)
	}
	loaded2, readDigest2, err := ReadVaultWithDigest(vaultPath)
	if err != nil {
		t.Fatalf("ReadVaultWithDigest after overwrite failed: %v", err)
	}
	if loaded2.Ciphertext != "cafebabe" {
		t.Errorf("overwritten ciphertext mismatch: %s", loaded2.Ciphertext)
	}
	if readDigest2 == readDigest {
		t.Errorf("expected overwritten vault digest to change")
	}

	// Corrupt JSON test
	badPath := filepath.Join(tempDir, "bad.lock")
	if err := os.WriteFile(badPath, []byte("not valid json"), 0644); err != nil {
		t.Fatalf("failed to write bad file: %v", err)
	}
	if _, err := ReadVault(badPath); err == nil {
		t.Errorf("expected error reading corrupt vault")
	}
}

func TestVaultAuthPayloadDeterministicAndTamperSensitive(t *testing.T) {
	base := func() *VaultEnvelope {
		return &VaultEnvelope{
			Version:    VaultVersion,
			Cipher:     CipherAES256GCM,
			IV:         "0102030405060708090a0b0c",
			Ciphertext: "deadbeef",
			Pusher:     "el_pub_0000",
			Recipients: []RecipientEntry{
				{
					PubKey:          "el_pub_1111",
					EphemeralPubKey: "el_pub_2222",
					WrappedDEK:      "3333",
					PusherAuth:      "aaaa",
				},
			},
		}
	}

	e1 := base()
	e2 := base()
	e2.Recipients[0].PusherAuth = "bbbb"
	if !bytes.Equal(e1.AuthPayload(), e2.AuthPayload()) {
		t.Fatal("AuthPayload must be deterministic and exclude PusherAuth")
	}

	mutations := []func(*VaultEnvelope){
		func(v *VaultEnvelope) { v.Version = 2 },
		func(v *VaultEnvelope) { v.Cipher = "OTHER" },
		func(v *VaultEnvelope) { v.IV = "ff" },
		func(v *VaultEnvelope) { v.Ciphertext = "cafe" },
		func(v *VaultEnvelope) { v.Pusher = "el_pub_9999" },
		func(v *VaultEnvelope) { v.Recipients[0].PubKey = "el_pub_9999" },
		func(v *VaultEnvelope) { v.Recipients[0].Name = "alice" },
		func(v *VaultEnvelope) { v.Recipients[0].EphemeralPubKey = "el_pub_9999" },
		func(v *VaultEnvelope) { v.Recipients[0].WrappedDEK = "9999" },
	}
	for i, mutate := range mutations {
		m := base()
		mutate(m)
		if bytes.Equal(e1.AuthPayload(), m.AuthPayload()) {
			t.Fatalf("mutation %d did not change AuthPayload", i)
		}
	}
}

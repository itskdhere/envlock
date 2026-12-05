package crypto

import (
	"bytes"
	"crypto/ecdh"
	"testing"
)

func TestKeyFormattingAndParsing(t *testing.T) {
	priv, pub, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair failed: %v", err)
	}

	pubStr := FormatPublicKey(pub)
	if len(pubStr) != len(PubKeyPrefix)+KeyHexLen {
		t.Fatalf("unexpected pub key string length: %d", len(pubStr))
	}

	parsedPub, err := ParsePublicKey(pubStr)
	if err != nil {
		t.Fatalf("ParsePublicKey failed: %v", err)
	}
	if !bytes.Equal(pub.Bytes(), parsedPub.Bytes()) {
		t.Fatalf("parsed public key bytes do not match original")
	}

	privStr := FormatPrivateKey(priv)
	if len(privStr) != len(SecKeyPrefix)+KeyHexLen {
		t.Fatalf("unexpected priv key string length: %d", len(privStr))
	}

	parsedPriv, err := ParsePrivateKey(privStr)
	if err != nil {
		t.Fatalf("ParsePrivateKey failed: %v", err)
	}
	if !bytes.Equal(priv.Bytes(), parsedPriv.Bytes()) {
		t.Fatalf("parsed private key bytes do not match original")
	}

	if _, err := ParsePublicKey("bad_prefix_1234"); err == nil {
		t.Errorf("expected error for bad prefix")
	}
	if _, err := ParsePublicKey(PubKeyPrefix + "1234"); err == nil {
		t.Errorf("expected error for short key")
	}
	if _, err := ParsePrivateKey("bad_prefix_1234"); err == nil {
		t.Errorf("expected error for bad priv prefix")
	}
}

func TestECDHAndHKDF(t *testing.T) {
	privAlice, pubAlice, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("failed to generate Alice's keypair: %v", err)
	}
	privBob, pubBob, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("failed to generate Bob's keypair: %v", err)
	}

	secretAliceBob, err := DeriveSharedSecret(privAlice, pubBob)
	if err != nil {
		t.Fatalf("Alice ECDH failed: %v", err)
	}
	secretBobAlice, err := DeriveSharedSecret(privBob, pubAlice)
	if err != nil {
		t.Fatalf("Bob ECDH failed: %v", err)
	}

	if !bytes.Equal(secretAliceBob, secretBobAlice) {
		t.Fatalf("ECDH shared secrets do not match")
	}

	kekAlice, err := DeriveKEK(secretAliceBob, pubAlice.Bytes(), pubBob.Bytes())
	if err != nil {
		t.Fatalf("Alice KEK derivation failed: %v", err)
	}
	kekBob, err := DeriveKEK(secretBobAlice, pubAlice.Bytes(), pubBob.Bytes())
	if err != nil {
		t.Fatalf("Bob KEK derivation failed: %v", err)
	}

	if !bytes.Equal(kekAlice, kekBob) {
		t.Fatalf("derived KEKs do not match")
	}
}

func TestAESPayloadRoundTrip(t *testing.T) {
	dek, err := GenerateDEK()
	if err != nil {
		t.Fatalf("GenerateDEK failed: %v", err)
	}

	plaintext := []byte("SECRET_KEY=super_secret_value\nDATABASE_URL=postgres://localhost:5432\n# Comment line\n")
	iv, ciphertext, err := EncryptPayload(plaintext, dek, nil)
	if err != nil {
		t.Fatalf("EncryptPayload failed: %v", err)
	}

	if len(iv) != GCMIVLength {
		t.Fatalf("unexpected IV length: %d", len(iv))
	}

	decrypted, err := DecryptPayload(ciphertext, iv, dek, nil)
	if err != nil {
		t.Fatalf("DecryptPayload failed: %v", err)
	}

	if !bytes.Equal(decrypted, plaintext) {
		t.Fatalf("decrypted text does not match plaintext byte-for-byte")
	}

	tampered := make([]byte, len(ciphertext))
	copy(tampered, ciphertext)
	tampered[0] ^= 0xFF

	if _, err := DecryptPayload(tampered, iv, dek, nil); err == nil {
		t.Fatalf("expected error decrypting tampered ciphertext")
	}
}

func TestEnvelopeWrapAndUnwrap(t *testing.T) {
	privRecipient, pubRecipient, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair failed: %v", err)
	}

	dek, err := GenerateDEK()
	if err != nil {
		t.Fatalf("GenerateDEK failed: %v", err)
	}

	ephPub, wrappedHex, err := WrapDEK(dek, pubRecipient)
	if err != nil {
		t.Fatalf("WrapDEK failed: %v", err)
	}

	if len(wrappedHex) != WrappedDEKHexLength {
		t.Fatalf("expected wrapped DEK hex length %d, got %d", WrappedDEKHexLength, len(wrappedHex))
	}

	unwrappedDEK, err := UnwrapDEK(wrappedHex, ephPub, privRecipient)
	if err != nil {
		t.Fatalf("UnwrapDEK failed: %v", err)
	}

	if !bytes.Equal(dek, unwrappedDEK) {
		t.Fatalf("unwrapped DEK does not match original DEK")
	}

	privEve, _, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair failed: %v", err)
	}

	if _, err := UnwrapDEK(wrappedHex, ephPub, privEve); err == nil {
		t.Fatalf("expected error when unwrapping with unauthorized private key")
	}
}

func TestMultiRecipientWrapping(t *testing.T) {
	privAlice, pubAlice, _ := GenerateKeyPair()
	privBob, pubBob, _ := GenerateKeyPair()
	privCharlie, pubCharlie, _ := GenerateKeyPair()

	dek, err := GenerateDEK()
	if err != nil {
		t.Fatalf("GenerateDEK failed: %v", err)
	}

	ephPubAlice, wrapAlice, err := WrapDEK(dek, pubAlice)
	if err != nil {
		t.Fatalf("wrap for Alice failed: %v", err)
	}

	ephPubBob, wrapBob, err := WrapDEK(dek, pubBob)
	if err != nil {
		t.Fatalf("wrap for Bob failed: %v", err)
	}

	ephPubCharlie, wrapCharlie, err := WrapDEK(dek, pubCharlie)
	if err != nil {
		t.Fatalf("wrap for Charlie failed: %v", err)
	}

	dekAlice, err := UnwrapDEK(wrapAlice, ephPubAlice, privAlice)
	if err != nil {
		t.Fatalf("Alice unwrap failed: %v", err)
	}
	if !bytes.Equal(dek, dekAlice) {
		t.Fatalf("Alice DEK mismatch")
	}

	dekBob, err := UnwrapDEK(wrapBob, ephPubBob, privBob)
	if err != nil {
		t.Fatalf("Bob unwrap failed: %v", err)
	}
	if !bytes.Equal(dek, dekBob) {
		t.Fatalf("Bob DEK mismatch")
	}

	dekCharlie, err := UnwrapDEK(wrapCharlie, ephPubCharlie, privCharlie)
	if err != nil {
		t.Fatalf("Charlie unwrap failed: %v", err)
	}
	if !bytes.Equal(dek, dekCharlie) {
		t.Fatalf("Charlie DEK mismatch")
	}
}

func TestWipeBytes(t *testing.T) {
	buf := []byte{1, 2, 3, 4, 5, 6, 7, 8}
	WipeBytes(buf)
	for i, b := range buf {
		if b != 0 {
			t.Fatalf("byte at index %d was not wiped: %d", i, b)
		}
	}
}

func TestPusherAuthRoundTripAndTampering(t *testing.T) {
	privAlice, pubAlice, _ := GenerateKeyPair()
	privBob, pubBob, _ := GenerateKeyPair()
	privEve, pubEve, _ := GenerateKeyPair()
	transcript := []byte(`{"version":1,"cipher":"AES-256-GCM","iv":"00","ciphertext":"11"}`)

	tagForBob, err := ComputePusherAuth(transcript, privAlice, pubBob)
	if err != nil {
		t.Fatalf("ComputePusherAuth failed: %v", err)
	}
	if len(tagForBob) != PusherAuthHexLength {
		t.Fatalf("unexpected tag length: %d", len(tagForBob))
	}
	if err := VerifyPusherAuth(tagForBob, transcript, pubAlice, privBob); err != nil {
		t.Fatalf("VerifyPusherAuth failed: %v", err)
	}

	tagForAlice, err := ComputePusherAuth(transcript, privAlice, pubAlice)
	if err != nil {
		t.Fatalf("self ComputePusherAuth failed: %v", err)
	}
	if err := VerifyPusherAuth(tagForAlice, transcript, pubAlice, privAlice); err != nil {
		t.Fatalf("self VerifyPusherAuth failed: %v", err)
	}

	if err := VerifyPusherAuth(tagForBob, append(transcript, ' '), pubAlice, privBob); err == nil {
		t.Fatal("expected error for tampered transcript")
	}
	if err := VerifyPusherAuth(tagForBob, transcript, pubEve, privBob); err == nil {
		t.Fatal("expected error for wrong pusher key")
	}
	if err := VerifyPusherAuth(tagForBob, transcript, pubAlice, privEve); err == nil {
		t.Fatal("expected error for wrong recipient key")
	}
	if err := VerifyPusherAuth(tagForBob, transcript, pubBob, privAlice); err == nil {
		t.Fatal("expected directional separation to reject reflected verification")
	}
	if err := VerifyPusherAuth("deadbeef", transcript, pubAlice, privBob); err == nil {
		t.Fatal("expected error for short tag")
	}
	if err := VerifyPusherAuth(string(bytes.Repeat([]byte("zz"), PusherAuthByteLength)), transcript, pubAlice, privBob); err == nil {
		t.Fatal("expected error for non-hex tag")
	}
}

func BenchmarkGenerateKeyPair(b *testing.B) {
	for b.Loop() {
		if _, _, err := GenerateKeyPair(); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkWrapUnwrapDEK(b *testing.B) {
	priv, pub, err := GenerateKeyPair()
	if err != nil {
		b.Fatal(err)
	}
	dek, err := GenerateDEK()
	if err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for b.Loop() {
		ephPub, wrapped, err := WrapDEK(dek, pub)
		if err != nil {
			b.Fatal(err)
		}
		unwrapped, err := UnwrapDEK(wrapped, ephPub, priv)
		if err != nil {
			b.Fatal(err)
		}
		WipeBytes(unwrapped)
	}
}

func BenchmarkEncryptDecryptPayload(b *testing.B) {
	dek, err := GenerateDEK()
	if err != nil {
		b.Fatal(err)
	}
	plaintext := bytes.Repeat([]byte("DATABASE_URL=postgres://user:pass@localhost:5432/app?sslmode=require\n"), 32)
	aad := []byte(`["el_pub_test"]`)

	b.SetBytes(int64(len(plaintext)))
	b.ResetTimer()
	for b.Loop() {
		iv, ct, err := EncryptPayload(plaintext, dek, aad)
		if err != nil {
			b.Fatal(err)
		}
		out, err := DecryptPayload(ct, iv, dek, aad)
		if err != nil {
			b.Fatal(err)
		}
		WipeBytes(out)
	}
}

func BenchmarkEnvelopeCycle3Recipients(b *testing.B) {
	privs := make([]*ecdh.PrivateKey, 3)
	pubs := make([]*ecdh.PublicKey, 3)
	for i := range privs {
		priv, pub, err := GenerateKeyPair()
		if err != nil {
			b.Fatal(err)
		}
		privs[i], pubs[i] = priv, pub
	}
	plaintext := bytes.Repeat([]byte("API_SECRET=example_secret_0123456789abcdef012345\n"), 40)
	aad := []byte(`["el_pub_1","el_pub_2","el_pub_3"]`)

	b.SetBytes(int64(len(plaintext)))
	b.ResetTimer()
	for b.Loop() {
		dek, err := GenerateDEK()
		if err != nil {
			b.Fatal(err)
		}
		var targetEph *ecdh.PublicKey
		var targetWrapped string
		for i, pub := range pubs {
			ephPub, wrapped, err := WrapDEK(dek, pub)
			if err != nil {
				b.Fatal(err)
			}
			if i == 0 {
				targetEph = ephPub
				targetWrapped = wrapped
			}
		}
		iv, ct, err := EncryptPayload(plaintext, dek, aad)
		if err != nil {
			b.Fatal(err)
		}
		WipeBytes(dek)

		unwrappedDEK, err := UnwrapDEK(targetWrapped, targetEph, privs[0])
		if err != nil {
			b.Fatal(err)
		}
		out, err := DecryptPayload(ct, iv, unwrappedDEK, aad)
		if err != nil {
			b.Fatal(err)
		}
		WipeBytes(unwrappedDEK)
		WipeBytes(out)
	}
}

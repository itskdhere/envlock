package crypto

import (
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
)

const (
	PusherAuthByteLength = 32
	PusherAuthHexLength  = PusherAuthByteLength * 2
)

var (
	PusherAuthSalt       = []byte("envlock_pusher_v1")
	ErrInvalidPusherAuth = errors.New("invalid pusher authentication tag")
)

// DerivePusherAuthKey binds the MAC key to the ordered (pusher, recipient) pair to prevent reflection.
func DerivePusherAuthKey(sharedSecret, pusherPubBytes, recipientPubBytes []byte) ([]byte, error) {
	key, err := hkdf.Key(sha256.New, sharedSecret, PusherAuthSalt, string(pusherPubBytes)+string(recipientPubBytes), PusherAuthByteLength)
	if err != nil {
		return nil, fmt.Errorf("hkdf pusher auth key derivation failed: %w", err)
	}
	return key, nil
}

func ComputePusherAuth(transcript []byte, pusherPriv *ecdh.PrivateKey, recipientPub *ecdh.PublicKey) (string, error) {
	if pusherPriv == nil || recipientPub == nil {
		return "", errors.New("pusher and recipient keys are required")
	}

	sharedSecret, err := DeriveSharedSecret(pusherPriv, recipientPub)
	if err != nil {
		return "", err
	}
	defer WipeBytes(sharedSecret)

	authKey, err := DerivePusherAuthKey(sharedSecret, pusherPriv.PublicKey().Bytes(), recipientPub.Bytes())
	if err != nil {
		return "", err
	}
	defer WipeBytes(authKey)

	mac := hmac.New(sha256.New, authKey)
	mac.Write(transcript)
	return hex.EncodeToString(mac.Sum(nil)), nil
}

func VerifyPusherAuth(authHex string, transcript []byte, pusherPub *ecdh.PublicKey, recipientPriv *ecdh.PrivateKey) error {
	if pusherPub == nil || recipientPriv == nil {
		return fmt.Errorf("%w: missing key", ErrInvalidPusherAuth)
	}
	if len(authHex) != PusherAuthHexLength {
		return fmt.Errorf("%w: expected %d hex chars, got %d", ErrInvalidPusherAuth, PusherAuthHexLength, len(authHex))
	}

	got, err := hex.DecodeString(authHex)
	if err != nil {
		return fmt.Errorf("%w: invalid hex encoding: %v", ErrInvalidPusherAuth, err)
	}
	if len(got) != PusherAuthByteLength {
		return fmt.Errorf("%w: expected %d bytes, got %d", ErrInvalidPusherAuth, PusherAuthByteLength, len(got))
	}

	sharedSecret, err := DeriveSharedSecret(recipientPriv, pusherPub)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidPusherAuth, err)
	}
	defer WipeBytes(sharedSecret)

	authKey, err := DerivePusherAuthKey(sharedSecret, pusherPub.Bytes(), recipientPriv.PublicKey().Bytes())
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidPusherAuth, err)
	}
	defer WipeBytes(authKey)

	mac := hmac.New(sha256.New, authKey)
	mac.Write(transcript)
	expected := mac.Sum(nil)

	if !hmac.Equal(got, expected) {
		return ErrInvalidPusherAuth
	}
	return nil
}

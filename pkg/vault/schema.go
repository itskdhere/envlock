package vault

import "encoding/json"

// VaultVersion represents the current vault envelope schema version.
const VaultVersion = 1

// CipherAES256GCM is the cipher algorithm used for payload encryption.
const CipherAES256GCM = "AES-256-GCM"

// RecipientEntry stores the wrapped DEK and optional pusher authentication tag for a recipient.
type RecipientEntry struct {
	PubKey          string `json:"pubkey"`
	Name            string `json:"name,omitempty"`
	EphemeralPubKey string `json:"ephemeral_pubkey"`
	WrappedDEK      string `json:"wrapped_dek"`
	PusherAuth      string `json:"pusher_auth,omitempty"`
}

// VaultEnvelope represents the top-level env.lock JSON schema.
type VaultEnvelope struct {
	Version    int              `json:"version"`
	Cipher     string           `json:"cipher"`
	IV         string           `json:"iv"`
	Ciphertext string           `json:"ciphertext"`
	Pusher     string           `json:"pusher,omitempty"`
	Recipients []RecipientEntry `json:"recipients"`
}

type authRecipient struct {
	PubKey          string `json:"pubkey"`
	Name            string `json:"name,omitempty"`
	EphemeralPubKey string `json:"ephemeral_pubkey"`
	WrappedDEK      string `json:"wrapped_dek"`
}

type authEnvelope struct {
	Version    int             `json:"version"`
	Cipher     string          `json:"cipher"`
	IV         string          `json:"iv"`
	Ciphertext string          `json:"ciphertext"`
	Pusher     string          `json:"pusher"`
	Recipients []authRecipient `json:"recipients"`
}

// PubKeys is untrusted on its own without pusher verification against a trusted baseline.
func (v *VaultEnvelope) PubKeys() []string {
	keys := make([]string, len(v.Recipients))
	for i, r := range v.Recipients {
		keys[i] = r.PubKey
	}
	return keys
}

func (v *VaultEnvelope) RecipientNames() map[string]string {
	names := make(map[string]string)
	for _, r := range v.Recipients {
		if r.Name != "" {
			names[r.PubKey] = r.Name
		}
	}
	return names
}

// PayloadAAD binds the recipient list to the payload, so editing the list breaks decryption.
func (v *VaultEnvelope) PayloadAAD() []byte {
	aad, _ := json.Marshal(v.PubKeys())
	return aad
}

// AuthPayload returns the canonical JSON bytes authenticated by each recipient's PusherAuth tag.
func (v *VaultEnvelope) AuthPayload() []byte {
	recs := make([]authRecipient, len(v.Recipients))
	for i, r := range v.Recipients {
		recs[i] = authRecipient{
			PubKey:          r.PubKey,
			Name:            r.Name,
			EphemeralPubKey: r.EphemeralPubKey,
			WrappedDEK:      r.WrappedDEK,
		}
	}
	payload, _ := json.Marshal(authEnvelope{
		Version:    v.Version,
		Cipher:     v.Cipher,
		IV:         v.IV,
		Ciphertext: v.Ciphertext,
		Pusher:     v.Pusher,
		Recipients: recs,
	})
	return payload
}

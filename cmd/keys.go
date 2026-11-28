package cmd

import (
	"crypto/ecdh"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/itskdhere/envlock/pkg/crypto"
	"github.com/itskdhere/envlock/pkg/ui"
	"github.com/mattn/go-isatty"
)

type keySourceKind int

const (
	keySourceFlag keySourceKind = iota
	keySourceEnv
	keySourceEnvPath
	keySourceLocal
	keySourceGlobal
)

type resolvedKey struct {
	key    *ecdh.PrivateKey
	pubStr string
	source string
	path   string
	kind   keySourceKind
}

type keyCandidate struct {
	pubStr string
	source string
	path   string
	kind   keySourceKind
}

type unauthorizedError struct {
	lockFile  string
	pubKey    string
	keySource string
}

func (e *unauthorizedError) Error() string {
	if e.keySource != "" {
		return fmt.Sprintf("unauthorized: your public key (%s) from %s is not authorized in %s", e.pubKey, e.keySource, e.lockFile)
	}
	return fmt.Sprintf("unauthorized: your public key (%s) is not authorized in %s", e.pubKey, e.lockFile)
}

// DefaultKeyDir returns the OS user config directory for envlock keys.
// Windows: %APPDATA%\envlock\keys\
// Linux/macOS: ~/.config/envlock/keys/
func DefaultKeyDir() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("unable to determine user config directory: %w", err)
	}
	return filepath.Join(configDir, "envlock", "keys"), nil
}

// GlobalKeyPaths returns the path for the global private and public keys.
func GlobalKeyPaths() (privPath string, pubPath string, err error) {
	dir, err := DefaultKeyDir()
	if err != nil {
		return "", "", err
	}
	return filepath.Join(dir, "default.key"), filepath.Join(dir, "default.pub"), nil
}

// ResolvePrivateKey returns the private key from the first source that has one:
// --key-file (path or "-" for stdin), ENVLOCK_KEY, ENVLOCK_KEY_PATH, ./envlock.key, global default.key.
func ResolvePrivateKey(keyFileFlag string) (string, error) {
	raw, _, _, _, err := resolvePrivateKeyWithSource(keyFileFlag)
	return raw, err
}

func resolvePrivateKeyWithSource(keyFileFlag string) (raw string, source string, path string, kind keySourceKind, err error) {
	if keyFileFlag != "" {
		if keyFileFlag == "-" {
			line, err := readLine(os.Stdin)
			if err != nil {
				return "", "", "", keySourceFlag, fmt.Errorf("failed to read private key from stdin: %w", err)
			}
			return strings.TrimSpace(line), "stdin (--key-file -)", "", keySourceFlag, nil
		}
		data, err := os.ReadFile(keyFileFlag)
		if err != nil {
			return "", "", "", keySourceFlag, fmt.Errorf("failed to read private key file %q: %w", keyFileFlag, err)
		}
		return strings.TrimSpace(string(data)), fmt.Sprintf("%s (--key-file)", keyFileFlag), keyFileFlag, keySourceFlag, nil
	}

	if keyEnv := strings.TrimSpace(os.Getenv("ENVLOCK_KEY")); keyEnv != "" {
		return keyEnv, "ENVLOCK_KEY", "", keySourceEnv, nil
	}

	if keyPathEnv := strings.TrimSpace(os.Getenv("ENVLOCK_KEY_PATH")); keyPathEnv != "" {
		data, err := os.ReadFile(keyPathEnv)
		if err != nil {
			return "", "", "", keySourceEnvPath, fmt.Errorf("failed to read private key from ENVLOCK_KEY_PATH %q: %w", keyPathEnv, err)
		}
		return strings.TrimSpace(string(data)), fmt.Sprintf("%s (ENVLOCK_KEY_PATH)", keyPathEnv), keyPathEnv, keySourceEnvPath, nil
	}

	localKey := "envlock.key"
	if data, err := os.ReadFile(localKey); err == nil {
		return strings.TrimSpace(string(data)), "./envlock.key (local)", localKey, keySourceLocal, nil
	}

	if privGlobal, _, err := GlobalKeyPaths(); err == nil {
		if data, err := os.ReadFile(privGlobal); err == nil {
			return strings.TrimSpace(string(data)), fmt.Sprintf("%s (global)", privGlobal), privGlobal, keySourceGlobal, nil
		}
	}

	return "", "", "", keySourceFlag, errors.New("no private key found. Set ENVLOCK_KEY, use --key-file, or run 'envlock keygen'")
}

// readLine reads a byte at a time so the rest of stdin stays unread for the command or a prompt.
// Windows PowerShell 5.1 prefixes piped input with a UTF-8 BOM.
func readLine(r io.Reader) (string, error) {
	var line []byte
	b := make([]byte, 1)
	for {
		n, err := r.Read(b)
		if n == 1 {
			if b[0] == '\n' {
				return strings.TrimPrefix(string(line), "\xef\xbb\xbf"), nil
			}
			line = append(line, b[0])
		}
		if err == io.EOF {
			return strings.TrimPrefix(string(line), "\xef\xbb\xbf"), nil
		}
		if err != nil {
			return "", err
		}
	}
}

func confirm(question string) bool {
	fmt.Printf("%s %s ", ui.Bold(question), ui.Subtle("[y/N]:"))
	answer, _ := readLine(os.Stdin)
	// A piped answer isn't echoed, so the next output would join the prompt line.
	if fd := os.Stdin.Fd(); !isatty.IsTerminal(fd) && !isatty.IsCygwinTerminal(fd) {
		fmt.Println()
	}
	answer = strings.ToLower(strings.TrimSpace(answer))
	return answer == "y" || answer == "yes"
}

func loadResolvedKey() (*resolvedKey, error) {
	keyStr, source, path, kind, err := resolvePrivateKeyWithSource(flagKeyFile)
	if err != nil {
		return nil, err
	}
	privKey, err := crypto.ParsePrivateKey(keyStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse private key from %s: %w", source, err)
	}
	return &resolvedKey{
		key:    privKey,
		pubStr: crypto.FormatPublicKey(privKey.PublicKey()),
		source: source,
		path:   path,
		kind:   kind,
	}, nil
}

func loadPrivateKey() (*ecdh.PrivateKey, error) {
	rk, err := loadResolvedKey()
	if err != nil {
		return nil, err
	}
	return rk.key, nil
}

func shortPubKey(pub string) string {
	if len(pub) <= 26 {
		return pub
	}
	return pub[:15] + "..." + pub[len(pub)-8:]
}

func formatKeySummary(rk *resolvedKey) string {
	return fmt.Sprintf("Key: %s (%s)", rk.source, shortPubKey(rk.pubStr))
}

func listOtherKeyCandidates(activePubKey, activeSource string) []keyCandidate {
	type rawCandidate struct {
		raw    string
		source string
		path   string
		kind   keySourceKind
	}

	var raw []rawCandidate
	if keyEnv := strings.TrimSpace(os.Getenv("ENVLOCK_KEY")); keyEnv != "" {
		raw = append(raw, rawCandidate{raw: keyEnv, source: "ENVLOCK_KEY", kind: keySourceEnv})
	}
	if keyPathEnv := strings.TrimSpace(os.Getenv("ENVLOCK_KEY_PATH")); keyPathEnv != "" {
		if data, err := os.ReadFile(keyPathEnv); err == nil {
			raw = append(raw, rawCandidate{
				raw:    strings.TrimSpace(string(data)),
				source: fmt.Sprintf("%s (ENVLOCK_KEY_PATH)", keyPathEnv),
				path:   keyPathEnv,
				kind:   keySourceEnvPath,
			})
		}
	}
	if data, err := os.ReadFile("envlock.key"); err == nil {
		raw = append(raw, rawCandidate{
			raw:    strings.TrimSpace(string(data)),
			source: "./envlock.key (local)",
			path:   "envlock.key",
			kind:   keySourceLocal,
		})
	}
	if privGlobal, _, err := GlobalKeyPaths(); err == nil {
		if data, err := os.ReadFile(privGlobal); err == nil {
			raw = append(raw, rawCandidate{
				raw:    strings.TrimSpace(string(data)),
				source: fmt.Sprintf("%s (global)", privGlobal),
				path:   privGlobal,
				kind:   keySourceGlobal,
			})
		}
	}

	var candidates []keyCandidate
	for _, c := range raw {
		if c.source == activeSource {
			continue
		}
		priv, err := crypto.ParsePrivateKey(c.raw)
		if err != nil {
			continue
		}
		pubStr := crypto.FormatPublicKey(priv.PublicKey())
		if pubStr == activePubKey {
			continue
		}
		candidates = append(candidates, keyCandidate{
			pubStr: pubStr,
			source: c.source,
			path:   c.path,
			kind:   c.kind,
		})
	}
	return candidates
}

func findAuthorizedCandidates(vaultPubKeys []string, activePubKey, activeSource string) []keyCandidate {
	var authorized []keyCandidate
	for _, c := range listOtherKeyCandidates(activePubKey, activeSource) {
		if slices.Contains(vaultPubKeys, c.pubStr) {
			authorized = append(authorized, c)
		}
	}
	return authorized
}

func envTargetFlagSuffix() string {
	if flagEnv != "" {
		return fmt.Sprintf(" -e %s", flagEnv)
	}
	if flagFile != "" {
		return fmt.Sprintf(" -f %q", flagFile)
	}
	return ""
}

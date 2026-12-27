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

type resolvedKey struct {
	key    *ecdh.PrivateKey
	pubStr string
	source string
	path   string
}

type keyCandidate struct {
	pubStr string
	source string
	path   string
}

type discoveredKey struct {
	source string
	path   string
	pubStr string
	err    error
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

// DefaultKeyDir returns envlock/keys under os.UserConfigDir.
func DefaultKeyDir() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("unable to determine user config directory: %w", err)
	}
	return filepath.Join(configDir, "envlock", "keys"), nil
}

func GlobalKeyPaths() (privPath string, pubPath string, err error) {
	dir, err := DefaultKeyDir()
	if err != nil {
		return "", "", err
	}
	return filepath.Join(dir, "default.key"), filepath.Join(dir, "default.pub"), nil
}

// stdinKey caches --key-file - across vaults during --recursive because stdin cannot be reread.
var (
	cacheStdinKey bool
	stdinKey      string
)

// ResolvePrivateKey returns the private key from the first source that has one:
// --key-file (path or "-" for stdin), ENVLOCK_KEY, ENVLOCK_KEY_PATH, ./envlock.key, global default.key.
func ResolvePrivateKey(keyFileFlag string) (string, error) {
	raw, _, _, err := resolvePrivateKeyWithSource(keyFileFlag)
	return raw, err
}

func resolvePrivateKeyWithSource(keyFileFlag string) (raw string, source string, path string, err error) {
	if keyFileFlag != "" {
		if keyFileFlag == "-" {
			if cacheStdinKey && stdinKey != "" {
				return stdinKey, "stdin (--key-file -)", "", nil
			}
			line, err := readLine(os.Stdin)
			if err != nil {
				return "", "", "", fmt.Errorf("failed to read private key from stdin: %w", err)
			}
			trimmed := strings.TrimSpace(line)
			if cacheStdinKey {
				stdinKey = trimmed
			}
			return trimmed, "stdin (--key-file -)", "", nil
		}
		data, err := os.ReadFile(keyFileFlag)
		if err != nil {
			return "", "", "", fmt.Errorf("failed to read private key file %q: %w", keyFileFlag, err)
		}
		return strings.TrimSpace(string(data)), fmt.Sprintf("%s (--key-file)", keyFileFlag), keyFileFlag, nil
	}

	if keyEnv := strings.TrimSpace(os.Getenv("ENVLOCK_KEY")); keyEnv != "" {
		return keyEnv, "ENVLOCK_KEY", "", nil
	}

	if keyPathEnv := strings.TrimSpace(os.Getenv("ENVLOCK_KEY_PATH")); keyPathEnv != "" {
		data, err := os.ReadFile(keyPathEnv)
		if err != nil {
			return "", "", "", fmt.Errorf("failed to read private key from ENVLOCK_KEY_PATH %q: %w", keyPathEnv, err)
		}
		return strings.TrimSpace(string(data)), fmt.Sprintf("%s (ENVLOCK_KEY_PATH)", keyPathEnv), keyPathEnv, nil
	}

	if data, source, path, ok := findLocalKey(); ok {
		return data, source, path, nil
	}

	if privGlobal, _, err := GlobalKeyPaths(); err == nil {
		data, err := os.ReadFile(privGlobal)
		if err == nil {
			return strings.TrimSpace(string(data)), fmt.Sprintf("%s (global)", privGlobal), privGlobal, nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", "", "", fmt.Errorf("failed to read global private key %q: %w", privGlobal, err)
		}
	}

	return "", "", "", errors.New("no private key found. Set ENVLOCK_KEY, use --key-file, or run 'envlock keygen'")
}

// Stop at .git so keys outside the repository are never picked up.
func findLocalKey() (data, source, path string, ok bool) {
	if raw, err := os.ReadFile("envlock.key"); err == nil {
		return strings.TrimSpace(string(raw)), "./envlock.key (local)", "envlock.key", true
	}

	wd, err := os.Getwd()
	if err != nil {
		return "", "", "", false
	}

	var ancestors []string
	inGitRepo := false
	dir := wd
	for {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			inGitRepo = true
			if dir != wd {
				ancestors = append(ancestors, dir)
			}
			break
		}
		if dir != wd {
			ancestors = append(ancestors, dir)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	if !inGitRepo {
		return "", "", "", false
	}

	for _, d := range ancestors {
		candidate := filepath.Join(d, "envlock.key")
		raw, err := os.ReadFile(candidate)
		if err != nil {
			continue
		}
		displayPath := candidate
		if rel, err := filepath.Rel(wd, candidate); err == nil {
			displayPath = filepath.ToSlash(rel)
		}
		return strings.TrimSpace(string(raw)), fmt.Sprintf("%s (local)", displayPath), displayPath, true
	}
	return "", "", "", false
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
	keyStr, source, path, err := resolvePrivateKeyWithSource(flagKeyFile)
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
	}, nil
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
	}

	var rawCandidates []rawCandidate
	if keyEnv := strings.TrimSpace(os.Getenv("ENVLOCK_KEY")); keyEnv != "" {
		rawCandidates = append(rawCandidates, rawCandidate{raw: keyEnv, source: "ENVLOCK_KEY"})
	}
	if keyPathEnv := strings.TrimSpace(os.Getenv("ENVLOCK_KEY_PATH")); keyPathEnv != "" {
		if data, err := os.ReadFile(keyPathEnv); err == nil {
			rawCandidates = append(rawCandidates, rawCandidate{
				raw:    strings.TrimSpace(string(data)),
				source: fmt.Sprintf("%s (ENVLOCK_KEY_PATH)", keyPathEnv),
				path:   keyPathEnv,
			})
		}
	}
	if raw, source, path, ok := findLocalKey(); ok {
		rawCandidates = append(rawCandidates, rawCandidate{
			raw:    raw,
			source: source,
			path:   path,
		})
	}
	if privGlobal, _, err := GlobalKeyPaths(); err == nil {
		if data, err := os.ReadFile(privGlobal); err == nil {
			rawCandidates = append(rawCandidates, rawCandidate{
				raw:    strings.TrimSpace(string(data)),
				source: fmt.Sprintf("%s (global)", privGlobal),
				path:   privGlobal,
			})
		}
	}

	var candidates []keyCandidate
	for _, c := range rawCandidates {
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

func discoverAllKeySources(keyFileFlag string) ([]discoveredKey, error) {
	var entries []discoveredKey
	parseRaw := func(raw, source, path string) discoveredKey {
		privKey, err := crypto.ParsePrivateKey(strings.TrimSpace(raw))
		if err != nil {
			return discoveredKey{source: source, path: path, err: err}
		}
		return discoveredKey{
			source: source,
			path:   path,
			pubStr: crypto.FormatPublicKey(privKey.PublicKey()),
		}
	}

	if keyFileFlag != "" {
		if keyFileFlag == "-" {
			raw, source, _, err := resolvePrivateKeyWithSource("-")
			if err != nil {
				entries = append(entries, discoveredKey{source: "stdin (--key-file -)", err: err})
			} else {
				entries = append(entries, parseRaw(raw, source, ""))
			}
		} else {
			source := fmt.Sprintf("%s (--key-file)", keyFileFlag)
			data, err := os.ReadFile(keyFileFlag)
			if err != nil {
				entries = append(entries, discoveredKey{source: source, path: keyFileFlag, err: err})
			} else {
				entries = append(entries, parseRaw(string(data), source, keyFileFlag))
			}
		}
	}

	if keyEnv := strings.TrimSpace(os.Getenv("ENVLOCK_KEY")); keyEnv != "" {
		entries = append(entries, parseRaw(keyEnv, "ENVLOCK_KEY", ""))
	}

	if keyPathEnv := strings.TrimSpace(os.Getenv("ENVLOCK_KEY_PATH")); keyPathEnv != "" {
		source := fmt.Sprintf("%s (ENVLOCK_KEY_PATH)", keyPathEnv)
		data, err := os.ReadFile(keyPathEnv)
		if err != nil {
			entries = append(entries, discoveredKey{source: source, path: keyPathEnv, err: err})
		} else {
			entries = append(entries, parseRaw(string(data), source, keyPathEnv))
		}
	}

	if raw, source, path, ok := findLocalKey(); ok {
		entries = append(entries, parseRaw(raw, source, path))
	}

	if privGlobal, _, err := GlobalKeyPaths(); err == nil {
		source := fmt.Sprintf("%s (global)", privGlobal)
		data, err := os.ReadFile(privGlobal)
		if err == nil {
			entries = append(entries, parseRaw(string(data), source, privGlobal))
		} else if !errors.Is(err, os.ErrNotExist) {
			entries = append(entries, discoveredKey{source: source, path: privGlobal, err: err})
		}
	}

	if len(entries) == 0 {
		return nil, errors.New("no private key found. Set ENVLOCK_KEY, use --key-file, or run 'envlock keygen'")
	}
	return entries, nil
}

func targetFlagForLock(lockFile string) string {
	if flagFile != "" {
		return fmt.Sprintf(` -f "%s"`, flagFile)
	}
	dir := filepath.Dir(lockFile)
	if dir != "." && dir != "" {
		base := filepath.Base(lockFile)
		envName := ".env"
		if strings.HasPrefix(base, "env.") && strings.HasSuffix(base, ".lock") {
			suffix := strings.TrimSuffix(strings.TrimPrefix(base, "env."), ".lock")
			if suffix != "" {
				envName = ".env." + suffix
			}
		}
		return fmt.Sprintf(` -f "%s"`, filepath.ToSlash(filepath.Join(dir, envName)))
	}
	if flagEnv != "" {
		return fmt.Sprintf(" -e %s", flagEnv)
	}
	return ""
}

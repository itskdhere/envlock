package env

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
)

// Paths holds the resolved file paths for the plaintext .env and ciphertext env.lock.
type Paths struct {
	EnvFile  string
	LockFile string
}

// ResolvePaths resolves the plaintext and lock file paths from --file, --env, or defaults.
func ResolvePaths(baseDir string, envName string, fileFlag string) Paths {
	if fileFlag != "" {
		cleanFile := filepath.Clean(fileFlag)
		if !filepath.IsAbs(cleanFile) {
			cleanFile = filepath.Join(baseDir, cleanFile)
		}

		base := filepath.Base(cleanFile)
		dir := filepath.Dir(cleanFile)

		var envFile, lockFile string
		switch {
		case base == ".env":
			envFile = cleanFile
			lockFile = filepath.Join(dir, "env.lock")
		case strings.HasPrefix(base, ".env."):
			envSuffix := strings.TrimPrefix(base, ".env.")
			envFile = cleanFile
			lockFile = filepath.Join(dir, fmt.Sprintf("env.%s.lock", envSuffix))
		case base == "env.lock":
			envFile = filepath.Join(dir, ".env")
			lockFile = cleanFile
		case strings.HasPrefix(base, "env.") && strings.HasSuffix(base, ".lock") && len(base) > len("env..lock"):
			envSuffix := strings.TrimSuffix(strings.TrimPrefix(base, "env."), ".lock")
			envFile = filepath.Join(dir, fmt.Sprintf(".env.%s", envSuffix))
			lockFile = cleanFile
		default:
			envFile = cleanFile
			lockFile = cleanFile + ".lock"
		}

		return Paths{
			EnvFile:  envFile,
			LockFile: lockFile,
		}
	}

	envName = strings.TrimSpace(envName)
	if envName != "" {
		envFileName := fmt.Sprintf(".env.%s", envName)
		lockFileName := fmt.Sprintf("env.%s.lock", envName)
		return Paths{
			EnvFile:  filepath.Join(baseDir, envFileName),
			LockFile: filepath.Join(baseDir, lockFileName),
		}
	}

	return Paths{
		EnvFile:  filepath.Join(baseDir, ".env"),
		LockFile: filepath.Join(baseDir, "env.lock"),
	}
}

// FindDirs walks root and returns directories containing name, skipping hidden folders, node_modules, vendor, and __pycache__.
func FindDirs(root, name string) []string {
	var dirs []string
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if d == nil || d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			if path != root && isSkippedDir(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Name() == name {
			dirs = append(dirs, filepath.Dir(path))
		}
		return nil
	})
	return dirs
}

func isSkippedDir(name string) bool {
	return strings.HasPrefix(name, ".") || name == "node_modules" || name == "vendor" || name == "__pycache__"
}

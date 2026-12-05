package cmd

import (
	"fmt"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/itskdhere/envlock/pkg/ui"
	"github.com/mattn/go-isatty"
)

const (
	latestReleaseURL    = "https://github.com/itskdhere/envlock/releases/latest"
	updateCheckInterval = 6 * time.Hour
)

var (
	latestRelease chan string
	noticeOnce    sync.Once
)

func startUpdateCheck() {
	if _, ok := parseVersion(Version); !ok || os.Getenv("ENVLOCK_NO_UPDATE_CHECK") != "" || os.Getenv("CI") != "" {
		return
	}
	if fd := os.Stderr.Fd(); !isatty.IsTerminal(fd) && !isatty.IsCygwinTerminal(fd) {
		return
	}
	latestRelease = make(chan string, 1)
	go func() { latestRelease <- cachedLatestRelease() }()
}

func printUpdateNotice() {
	noticeOnce.Do(func() {
		if latestRelease == nil {
			return
		}
		latest := <-latestRelease
		if !newerVersion(latest, Version) {
			return
		}
		exe, _ := os.Executable()
		resolved, _ := filepath.EvalSymlinks(exe)
		fmt.Fprintf(os.Stderr, "\n%s\n  %s %s\n",
			ui.Warning("EnvLock %s is available (you have %s)",
				ui.Good("v"+strings.TrimPrefix(latest, "v")), ui.Subtle("v"+strings.TrimPrefix(Version, "v"))),
			ui.Subtle("Update with:"), ui.Command(updateCommand(exe+"\n"+resolved, Commit, runtime.GOOS)))
	})
}

func updateCommand(exePaths, commit, goos string) string {
	p := strings.ToLower(strings.ReplaceAll(exePaths, `\`, "/"))
	switch {
	case strings.Contains(p, "/cellar/"):
		return "brew upgrade envlock"
	case strings.Contains(p, "/winget/"):
		return "winget upgrade itskdhere.EnvLock"
	case commit == "dev":
		return "go install github.com/itskdhere/envlock@latest"
	case goos == "windows":
		return "irm https://envlock.itskdhere.com/install | iex"
	}
	return "curl -fsSL https://envlock.itskdhere.com/install | bash"
}

func cachedLatestRelease() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	file := filepath.Join(dir, "envlock", "latest-release")
	cached, _ := os.ReadFile(file)
	if info, err := os.Stat(file); err == nil && time.Since(info.ModTime()) < updateCheckInterval {
		return string(cached)
	}
	latest, err := fetchLatestRelease()
	if err != nil {
		latest = string(cached)
	}
	_ = os.MkdirAll(filepath.Dir(file), 0755)
	_ = os.WriteFile(file, []byte(latest), 0644)
	return latest
}

func fetchLatestRelease() (string, error) {
	client := &http.Client{
		Timeout:       2 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	resp, err := client.Head(latestReleaseURL)
	if err != nil {
		return "", err
	}
	resp.Body.Close()
	location := resp.Header.Get("Location")
	tag := path.Base(location)
	if _, ok := parseVersion(tag); !ok {
		return "", fmt.Errorf("unexpected redirect to %q", location)
	}
	return tag, nil
}

func parseVersion(v string) ([]uint64, bool) {
	parts := strings.Split(strings.TrimPrefix(v, "v"), ".")
	if len(parts) != 3 {
		return nil, false
	}
	nums := make([]uint64, len(parts))
	for i, p := range parts {
		n, err := strconv.ParseUint(p, 10, 32)
		if err != nil {
			return nil, false
		}
		nums[i] = n
	}
	return nums, true
}

func newerVersion(latest, current string) bool {
	l, okLatest := parseVersion(latest)
	c, okCurrent := parseVersion(current)
	return okLatest && okCurrent && slices.Compare(l, c) > 0
}

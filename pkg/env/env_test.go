package env

import (
	"bytes"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadWriteEnvFile(t *testing.T) {
	tempDir := t.TempDir()
	envPath := filepath.Join(tempDir, ".env")

	original := []byte("# Header comment\r\n\nVAR1=value1\nVAR2=\"multi\nline\nvalue\"\n  # Indented comment\nEMPTY=\nTRAILING_SPACE=abc   \n")

	if err := WriteEnvFile(envPath, original); err != nil {
		t.Fatalf("WriteEnvFile failed: %v", err)
	}

	readBack, err := ReadEnvFile(envPath)
	if err != nil {
		t.Fatalf("ReadEnvFile failed: %v", err)
	}

	if !bytes.Equal(original, readBack) {
		t.Fatalf("readBack does not match original byte-for-byte:\nGot:\n%s\nExpected:\n%s", string(readBack), string(original))
	}
}

func TestEnsureGitignore(t *testing.T) {
	tempDir := t.TempDir()

	added, err := EnsureGitignore(tempDir)
	if err != nil {
		t.Fatalf("EnsureGitignore failed: %v", err)
	}
	if len(added) != 7 {
		t.Fatalf("expected 7 entries added, got %d", len(added))
	}

	added2, err := EnsureGitignore(tempDir)
	if err != nil {
		t.Fatalf("EnsureGitignore second run failed: %v", err)
	}
	if len(added2) != 0 {
		t.Fatalf("expected 0 entries added on second run, got %d", len(added2))
	}

	content, _ := os.ReadFile(filepath.Join(tempDir, ".gitignore"))
	str := string(content)
	for _, expected := range []string{".env", ".env.*", "*.key", "*.pub", "!.env.example", "!env.lock", "!env.*.lock"} {
		if !strings.Contains(str, expected) {
			t.Errorf("gitignore missing expected entry: %s", expected)
		}
	}
}

func TestGitignoreRules(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir := t.TempDir()
	if err := exec.Command("git", "-C", dir, "init", "-q").Run(); err != nil {
		t.Fatalf("git init failed: %v", err)
	}
	if _, err := EnsureGitignore(dir); err != nil {
		t.Fatalf("EnsureGitignore failed: %v", err)
	}

	for name, wantIgnored := range map[string]bool{
		".env":            true,
		".env.prod":       true,
		".env.prod.local": true,
		"envlock.key":     true,
		".env.example":    false,
		"env.lock":        false,
		"env.prod.lock":   false,
	} {
		ignored := exec.Command("git", "-C", dir, "check-ignore", "-q", name).Run() == nil
		if ignored != wantIgnored {
			t.Errorf("%s: ignored = %v, want %v", name, ignored, wantIgnored)
		}
	}
}

func TestEnsureGitattributes(t *testing.T) {
	tempDir := t.TempDir()

	added, err := EnsureGitattributes(tempDir)
	if err != nil {
		t.Fatalf("EnsureGitattributes failed: %v", err)
	}
	if len(added) != 2 {
		t.Fatalf("expected 2 entries added, got %d", len(added))
	}

	added2, err := EnsureGitattributes(tempDir)
	if err != nil {
		t.Fatalf("EnsureGitattributes second run failed: %v", err)
	}
	if len(added2) != 0 {
		t.Fatalf("expected 0 entries added on second run, got %d", len(added2))
	}

	content, _ := os.ReadFile(filepath.Join(tempDir, ".gitattributes"))
	str := string(content)
	if !strings.Contains(str, "env.lock merge=binary") || !strings.Contains(str, "env.*.lock merge=binary") {
		t.Errorf("gitattributes missing binary merge rules: %s", str)
	}
}

func TestResolvePaths(t *testing.T) {
	base := filepath.Clean("/my/project")

	p1 := ResolvePaths(base, "", "")
	if p1.EnvFile != filepath.Join(base, ".env") || p1.LockFile != filepath.Join(base, "env.lock") {
		t.Errorf("default paths mismatch: %+v", p1)
	}

	p2 := ResolvePaths(base, "production", "")
	if p2.EnvFile != filepath.Join(base, ".env.production") || p2.LockFile != filepath.Join(base, "env.production.lock") {
		t.Errorf("named env mismatch: %+v", p2)
	}

	p3 := ResolvePaths(base, "", "custom.env")
	if p3.EnvFile != filepath.Join(base, "custom.env") || p3.LockFile != filepath.Join(base, "custom.env.lock") {
		t.Errorf("explicit file mismatch: %+v", p3)
	}

	p4 := ResolvePaths(base, "", ".env")
	if p4.EnvFile != filepath.Join(base, ".env") || p4.LockFile != filepath.Join(base, "env.lock") {
		t.Errorf("explicit .env mismatch: %+v", p4)
	}

	p5 := ResolvePaths(base, "", filepath.Join("apps", "api", "env.lock"))
	if p5.EnvFile != filepath.Join(base, "apps", "api", ".env") || p5.LockFile != filepath.Join(base, "apps", "api", "env.lock") {
		t.Errorf("explicit env.lock mismatch: %+v", p5)
	}

	p6 := ResolvePaths(base, "", filepath.Join("apps", "api", "env.prod.lock"))
	if p6.EnvFile != filepath.Join(base, "apps", "api", ".env.prod") || p6.LockFile != filepath.Join(base, "apps", "api", "env.prod.lock") {
		t.Errorf("explicit env.prod.lock mismatch: %+v", p6)
	}
}

func TestParse(t *testing.T) {
	t.Setenv("ENVLOCK_PARSE_TEST", "from-host")
	src := "\xef\xbb\xbf# comment\r\n" +
		"export EXPORTED=yes\n" +
		"REF=${EXPORTED}/x $EXPORTED\n" +
		"HOST=$ENVLOCK_PARSE_TEST\n" +
		"UNKNOWN=$NOPE_UNSET_X ${NOPE_UNSET_X} p@$$w0rd\n" +
		`ESCAPED="\$EXPORTED \\$EXPORTED"` + "\n" +
		"LITERAL='${EXPORTED}'\n" +
		"  INDENTED = spaced value   # inline comment\n" +
		"HASH=abc#123\n" +
		"COLOR=#ff0000\n" +
		"EMPTY=\n" +
		`DOUBLE="line1\nline2 \"quoted\" \\n"` + "\n" +
		"SINGLE='raw \\n $HOME # not a comment'\n" +
		"BACKTICK=`it's \"mixed\"`\n" +
		"MULTI=\"-----BEGIN-----\nabc\n-----END-----\" # trailing\n" +
		"DUP=first\n" +
		"DUP=second\n" +
		"LAST=no-newline"

	want := map[string]string{
		"EXPORTED": "yes",
		"REF":      "yes/x yes",
		"HOST":     "from-host",
		"UNKNOWN":  "$NOPE_UNSET_X ${NOPE_UNSET_X} p@$$w0rd",
		"ESCAPED":  `$EXPORTED \yes`,
		"LITERAL":  "${EXPORTED}",
		"INDENTED": "spaced value",
		"HASH":     "abc#123",
		"COLOR":    "#ff0000",
		"EMPTY":    "",
		"DOUBLE":   "line1\nline2 \"quoted\" \\n",
		"SINGLE":   `raw \n $HOME # not a comment`,
		"BACKTICK": `it's "mixed"`,
		"MULTI":    "-----BEGIN-----\nabc\n-----END-----",
		"DUP":      "second",
		"LAST":     "no-newline",
	}

	got, err := Parse([]byte(src))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if !maps.Equal(got, want) {
		t.Fatalf("Parse mismatch:\nGot:  %q\nWant: %q", got, want)
	}

	for input, wantLine := range map[string]string{
		"NOEQUALS":                         "line 1:",
		"A=\"multi\nline\"\nBAD KEY=1":     "line 3:",
		"OK=1\nOPEN=\"never closed\nX=1\n": "line 2:",
		"TAIL=\"abc\"def":                  "line 1:",
		"SQ='it\\'s'":                      "line 1:",
		"A=\"oops\nB=1\nC=\"x\"":           "line 3:",
	} {
		if _, err := Parse([]byte(input)); err == nil || !strings.HasPrefix(err.Error(), wantLine) {
			t.Errorf("Parse(%q) error = %v, want prefix %q", input, err, wantLine)
		}
	}
}

func FuzzParse(f *testing.F) {
	f.Add([]byte("A=1\nexport B=\"multi\nline ${A} \\$x\" # c\nC='raw $A'\nD=`tick`\n"))
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = Parse(data)
	})
}

func TestCreateDefaultEnv(t *testing.T) {
	tempDir := t.TempDir()
	envPath := filepath.Join(tempDir, ".env")

	created, err := CreateDefaultEnv(envPath)
	if err != nil {
		t.Fatalf("CreateDefaultEnv failed: %v", err)
	}
	if !created {
		t.Errorf("expected created to be true")
	}

	created2, err := CreateDefaultEnv(envPath)
	if err != nil {
		t.Fatalf("CreateDefaultEnv second run failed: %v", err)
	}
	if created2 {
		t.Errorf("expected created2 to be false")
	}
}

func TestFindDirs(t *testing.T) {
	root := t.TempDir()
	for _, d := range []string{".", filepath.Join("apps", "api"), filepath.Join("apps", "web"), ".venv", "node_modules", "vendor", "__pycache__", "empty"} {
		full := filepath.Join(root, d)
		if err := os.MkdirAll(full, 0755); err != nil {
			t.Fatalf("mkdir %s failed: %v", full, err)
		}
		if d != "empty" {
			if err := os.WriteFile(filepath.Join(full, ".env"), []byte("A=1\n"), 0600); err != nil {
				t.Fatalf("write .env in %s failed: %v", full, err)
			}
		}
	}

	got := FindDirs(root, ".env")
	want := []string{
		root,
		filepath.Join(root, "apps", "api"),
		filepath.Join(root, "apps", "web"),
	}
	if len(got) != len(want) {
		t.Fatalf("FindDirs = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("FindDirs[%d] = %q, want %q", i, got[i], want[i])
		}
	}

	if none := FindDirs(root, "env.lock"); len(none) != 0 {
		t.Fatalf("expected no dirs for missing env.lock, got %v", none)
	}
}

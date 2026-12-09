package gate_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/thulaen/leviathan/cmd/leviathan-gate/gate"
)

func writeRepoFile(t *testing.T, repo string, rel string, data string) {
	t.Helper()
	full := filepath.Join(repo, rel)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatalf("mkdir error = %v", err)
	}
	if err := os.WriteFile(full, []byte(data), 0o600); err != nil {
		t.Fatalf("write error = %v", err)
	}
}

func hashStr(data string) string {
	sum := sha256.Sum256([]byte(data))
	return hex.EncodeToString(sum[:])
}

func writeVault(t *testing.T, vault string, files map[string]string) {
	t.Helper()
	raw, err := json.Marshal(map[string]map[string]string{
		"locked_files": files,
	})
	if err != nil {
		t.Fatalf("marshal error = %v", err)
	}
	writeRepoFile(t, vault, filepath.Join("policy", "skills.lock"), string(raw))
}

func TestCollectFiles(t *testing.T) {
	t.Parallel()
	repo := t.TempDir()
	writeRepoFile(t, repo, "a.go", "package p\n")
	writeRepoFile(t, repo, filepath.Join("sub", "b.txt"), "x")
	writeRepoFile(t, repo, filepath.Join(".git", "x"), "y")
	writeRepoFile(t, repo, filepath.Join(".cache", "x"), "y")
	writeRepoFile(t, repo, filepath.Join("node_modules", "x"), "y")
	writeRepoFile(t, repo, filepath.Join(".angular", "x"), "y")
	got, err := gate.CollectFiles(repo)
	if err != nil {
		t.Fatalf("collect error = %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("files = %q", got)
	}
	if _, err := gate.CollectFiles(filepath.Join(repo, "nope")); err == nil {
		t.Fatal("expected walk error")
	}
}

func TestCheckRepo(t *testing.T) {
	t.Parallel()
	repo := t.TempDir()
	vault := t.TempDir()
	writeRepoFile(t, repo, "a.go", "package p\n")
	writeRepoFile(t, repo, "b.md", "# Hi\n")
	writeRepoFile(t, repo, "logo.png", "not really png but skipped")
	aHash := hashStr("package p\n")
	bHash := hashStr("# Hi\n")
	writeVault(t, vault, map[string]string{"a.go": aHash, "b.md": bHash})
	if err := gate.CheckRepo(repo, vault, 2); err != nil {
		t.Fatalf("valid repo error = %v", err)
	}
	badVault := t.TempDir()
	writeVault(t, badVault, map[string]string{"a.go": aHash})
	if err := gate.CheckRepo(repo, badVault, 2); err == nil {
		t.Fatal("expected lock count error")
	}
	writeRepoFile(t, repo, "bad.go", "a\r\n")
	if err := gate.CheckRepo(repo, vault, 2); err == nil {
		t.Fatal("expected geometry error")
	}
	missing := filepath.Join(repo, "nope")
	if err := gate.CheckRepo(missing, vault, 2); err == nil {
		t.Fatal("expected walk error")
	}
}

func TestCheckRepoBinarySkip(t *testing.T) {
	t.Parallel()
	repo := t.TempDir()
	vault := t.TempDir()
	good := "package p\n"
	writeRepoFile(t, repo, "a.go", good)
	bin := strings.Repeat("x", 500) + "\r\n"
	writeRepoFile(t, repo, "font.woff2", bin)
	writeVault(t, vault, map[string]string{"a.go": hashStr(good)})
	if err := gate.CheckRepo(repo, vault, 1); err != nil {
		t.Fatalf("binary skip error = %v", err)
	}
}

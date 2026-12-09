package gate_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/thulaen/leviathan/cmd/leviathan-gate/gate"
)

func writeFile(t *testing.T, path string, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir error = %v", err)
	}
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatalf("write error = %v", err)
	}
}

func hashOf(data string) string {
	sum := sha256.Sum256([]byte(data))
	return hex.EncodeToString(sum[:])
}

func writeLock(t *testing.T, vault string, files map[string]string) {
	t.Helper()
	doc := map[string]map[string]string{"locked_files": files}
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatalf("marshal error = %v", err)
	}
	writeFile(t, filepath.Join(vault, "policy", "skills.lock"), string(raw))
}

func TestGateErrorMessage(t *testing.T) {
	t.Parallel()
	if got := gate.ErrTamperedFile.Error(); got == "" {
		t.Fatal("GateError.Error() returned empty string")
	}
}

func TestLockPath(t *testing.T) {
	t.Parallel()
	got := gate.LockPath("vault")
	want := filepath.Join("vault", "policy", "skills.lock")
	if got != want {
		t.Fatalf("path = %q, want %q", got, want)
	}
}

func TestVerifySkillsLock(t *testing.T) {
	t.Parallel()
	repo := t.TempDir()
	vault := t.TempDir()
	writeFile(t, filepath.Join(repo, "a.txt"), "hello")
	writeFile(t, filepath.Join(repo, "sub", "b.txt"), "world")
	files := map[string]string{
		"a.txt":       hashOf("hello"),
		"sub/b.txt":   hashOf("world"),
	}
	_ = files
	writeLock(t, vault, map[string]string{
		"a.txt":     hashOf("hello"),
		"sub/b.txt": hashOf("world"),
	})
	if err := gate.VerifySkillsLock(repo, vault, 2); err != nil {
		t.Fatalf("valid lock error = %v", err)
	}
	if err := gate.VerifySkillsLock(repo, vault, 3); err == nil {
		t.Fatal("expected count mismatch error")
	}
	badVault := t.TempDir()
	if err := gate.VerifySkillsLock(repo, badVault, 2); err == nil {
		t.Fatal("expected missing lock error")
	}
	writeFile(
		t,
		filepath.Join(badVault, "policy", "skills.lock"),
		"not-json",
	)
	if err := gate.VerifySkillsLock(repo, badVault, 2); err == nil {
		t.Fatal("expected bad json error")
	}
	writeFile(
		t,
		filepath.Join(badVault, "policy", "skills.lock"),
		`{"locked_files":null}`,
	)
	if err := gate.VerifySkillsLock(repo, badVault, 2); err == nil {
		t.Fatal("expected null lock error")
	}
	missVault := t.TempDir()
	writeLock(t, missVault, map[string]string{"gone.txt": hashOf("x")})
	if err := gate.VerifySkillsLock(repo, missVault, 1); err == nil {
		t.Fatal("expected missing file error")
	}
	tamperVault := t.TempDir()
	writeLock(t, tamperVault, map[string]string{"a.txt": hashOf("other")})
	if err := gate.VerifySkillsLock(repo, tamperVault, 1); err == nil {
		t.Fatal("expected tampered error")
	}
}

// Package gate verifies 19/19 skills.lock governance integrity.
package gate

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// GateError identifies a deterministic gate verification failure.
type GateError string

// Error returns the human-readable gate failure message.
func (e GateError) Error() string {
	return string(e)
}

// Deterministic gate sentinel errors enforced on every commit.
const (
	ErrMissingLock  GateError = "skills.lock missing"
	ErrBadLockJSON  GateError = "skills.lock is not valid JSON"
	ErrCountMismatch GateError = "skills.lock must lock want files"
	ErrMissingFile  GateError = "locked governance file missing"
	ErrTamperedFile GateError = "tampered governance file"
)

// lockDoc mirrors ../leviathan-vault/policy/skills.lock shape.
type lockDoc struct {
	LockedFiles map[string]string `json:"locked_files"`
}

// LockPath returns the vault policy file path.
func LockPath(vaultDir string) string {
	return filepath.Join(vaultDir, "policy", "skills.lock")
}

// hashFile returns lower-case SHA-256 hex of one file.
func hashFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

// readLock loads and parses the lock document.
func readLock(path string) (lockDoc, error) {
	var doc lockDoc
	data, err := os.ReadFile(path)
	if err != nil {
		return doc, fmt.Errorf("lock %q: %w", path, ErrMissingLock)
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return doc, fmt.Errorf("lock: %w", ErrBadLockJSON)
	}
	if doc.LockedFiles == nil {
		return doc, fmt.Errorf("lock: %w", ErrBadLockJSON)
	}
	return doc, nil
}

// VerifySkillsLock checks every pinned hash against the live tree.
func VerifySkillsLock(
	repoRoot string,
	vaultDir string,
	want int,
) error {
	doc, err := readLock(LockPath(vaultDir))
	if err != nil {
		return err
	}
	if len(doc.LockedFiles) != want {
		return fmt.Errorf(
			"got %d want %d: %w",
			len(doc.LockedFiles),
			want,
			ErrCountMismatch,
		)
	}
	for rel, wantHash := range doc.LockedFiles {
		full := filepath.Join(repoRoot, rel)
		got, err := hashFile(full)
		if err != nil {
			return fmt.Errorf(
				"file %q: %w",
				rel,
				ErrMissingFile,
			)
		}
		if !strings.EqualFold(got, wantHash) {
			return fmt.Errorf(
				"file %q: %w",
				rel,
				ErrTamperedFile,
			)
		}
	}
	return nil
}

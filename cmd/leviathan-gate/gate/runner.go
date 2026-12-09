// Package gate verifies 19/19 skills.lock and repo geometry.
package gate

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// isBinary reports vendored binary artifacts skipped by geometry.
func isBinary(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".png", ".ico", ".woff2", ".onnx", ".gguf":
		return true
	default:
		return false
	}
}

// shouldSkipDir reports build and VCS dirs excluded from checks.
func shouldSkipDir(name string) bool {
	switch name {
	case ".git", ".cache", "node_modules", ".angular":
		return true
	default:
		return false
	}
}

// CollectFiles lists repo-relative slash paths excluding build dirs.
func CollectFiles(repoRoot string) ([]string, error) {
	var out []string
	walk := func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != repoRoot && shouldSkipDir(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(repoRoot, path)
		if err != nil {
			return err
		}
		out = append(out, filepath.ToSlash(rel))
		return nil
	}
	err := filepath.WalkDir(repoRoot, walk)
	if err != nil {
		return nil, fmt.Errorf("walk %q: %w", repoRoot, err)
	}
	return out, nil
}

// CheckRepo verifies lock then every text file geometry rule.
func CheckRepo(repoRoot string, vaultDir string, want int) error {
	if err := VerifySkillsLock(repoRoot, vaultDir, want); err != nil {
		return err
	}
	files, err := CollectFiles(repoRoot)
	if err != nil {
		return err
	}
	for _, rel := range files {
		if isBinary(rel) {
			continue
		}
		full := filepath.Join(repoRoot, rel)
		data, err := os.ReadFile(full)
		if err != nil {
			return fmt.Errorf("read %q: %w", rel, err)
		}
		if err := ValidateGeometry(rel, data); err != nil {
			return err
		}
	}
	return nil
}

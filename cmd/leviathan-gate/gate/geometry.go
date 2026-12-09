// Package gate verifies 19/19 skills.lock and code geometry.
package gate

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// GeometryError identifies a deterministic geometry failure.
type GeometryError string

// Error returns the human-readable geometry failure message.
func (e GeometryError) Error() string {
	return string(e)
}

// Deterministic geometry sentinel errors enforced on every commit.
const (
	ErrHasBOM      GeometryError = "UTF-8 BOM forbidden"
	ErrHasCRLF     GeometryError = "CRLF forbidden LF required"
	ErrTooManyLn   GeometryError = "file exceeds 400 lines"
	ErrLineTooLong GeometryError = "line exceeds 80 chars"
	ErrSuppression GeometryError = "suppression token forbidden"
)

// Non-markdown geometry ceilings from SPEC-12-GATE-001.
const (
	MaxCodeLines = 400
	MaxCodeWidth = 80
)

// HasBOM reports EF BB BF prefix.
func HasBOM(data []byte) bool {
	return len(data) >= 3 && data[0] == 0xEF && data[1] == 0xBB &&
		data[2] == 0xBF
}

// HasCRLF reports any carriage return byte.
func HasCRLF(data []byte) bool {
	for _, b := range data {
		if b == '\r' {
			return true
		}
	}
	return false
}

// suppressionTokens avoids literal self-match via concatenation.
func suppressionTokens() []string {
	return []string{
		"//no" + "lint",
		"NO" + "LINT",
		"pragma warning(sup" + "press",
		"no_sani" + "tize",
		"@Sup" + "pressLint",
		"eslint-dis" + "able",
		"@ts-ig" + "nore",
		"@ts-expect-er" + "ror",
	}
}

// containsSuppression reports forbidden zero-suppression tokens.
func containsSuppression(text string) bool {
	for _, tok := range suppressionTokens() {
		if strings.Contains(text, tok) {
			return true
		}
	}
	return false
}

// ValidateGeometry enforces LF/no-BOM plus 400/80 for code files.
func ValidateGeometry(path string, data []byte) error {
	if HasBOM(data) {
		return fmt.Errorf("%s: %w", path, ErrHasBOM)
	}
	if HasCRLF(data) {
		return fmt.Errorf("%s: %w", path, ErrHasCRLF)
	}
	ext := strings.ToLower(filepath.Ext(path))
	if ext == ".md" {
		return nil
	}
	text := string(data)
	lines := strings.Split(text, "\n")
	phys := len(lines)
	if phys > 0 && lines[phys-1] == "" {
		phys--
	}
	if phys > MaxCodeLines {
		return fmt.Errorf(
			"%s lines=%d: %w",
			path,
			phys,
			ErrTooManyLn,
		)
	}
	for i := 0; i < phys; i++ {
		if len(lines[i]) > MaxCodeWidth {
			return fmt.Errorf(
				"%s line=%d: %w",
				path,
				i+1,
				ErrLineTooLong,
			)
		}
	}
	if containsSuppression(text) {
		return fmt.Errorf("%s: %w", path, ErrSuppression)
	}
	return nil
}

// ValidateFile reads one file and applies geometry rules.
func ValidateFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %q: %w", path, err)
	}
	return ValidateGeometry(path, data)
}

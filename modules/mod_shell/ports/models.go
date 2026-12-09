// Package ports defines public contracts and immutable DTOs for mod_shell.
package ports

import (
	"context"
	"fmt"
	"strings"
)

// ModelError identifies a deterministic model registry failure.
type ModelError string

// Error returns the human-readable validation failure message.
func (e ModelError) Error() string {
	return string(e)
}

// Deterministic model sentinel errors enforced across mod_shell.
const (
	ErrEmptyModelID   ModelError = "model id must not be empty"
	ErrInvalidModelID ModelError = "model id uses a-z0-9._- max 64"
	ErrInvalidSlot    ModelError = "unknown neural slot key"
	ErrInvalidFormat  ModelError = "format must be ONNX/GGUF/SAFETENSORS"
	ErrInvalidDigest  ModelError = "sha256 must be 64 lower hex"
	ErrInvalidDims    ModelError = "vector dims must be 64..4000"
	ErrInvalidVaultP  ModelError = "vault path escapes models root"
	ErrInvalidDiskB   ModelError = "disk bytes must be positive"
	ErrInvalidLeases  ModelError = "active leases must be >= 0"
	ErrInvalidModelFn ModelError = "model fencing token invalid"
)

// Seven swappable neural slots from SPEC-04-MODMGR-001.
const (
	SlotEmbedding    string = "embedding"
	SlotReranker     string = "reranker"
	SlotSparseColb   string = "sparse_colbert"
	SlotNLI          string = "nli"
	SlotExtractQA    string = "extractive_qa"
	SlotEntityNER    string = "entity_ner"
	SlotCausalLM     string = "causal_lm"
	FormatONNX       string = "ONNX"
	FormatGGUF       string = "GGUF"
	FormatSafeTensor string = "SAFETENSORS"
)

// Model bounds from SPEC-02-SCH-002 and SPEC-04.
const (
	MinModelDims  = 64
	MaxModelDims  = 4000
	MaxModelIDLen = 64
	MaxVaultRel   = 256
)

// ModelRecord is the immutable registry row for one model file.
type ModelRecord struct {
	ModelID      string `json:"model_id"`
	SlotKey      string `json:"slot_key"`
	Format       string `json:"format"`
	VaultRelPath string `json:"vault_rel_path"`
	Sha256Digest string `json:"sha256_digest"`
	VectorDims   int    `json:"vector_dims"`
	DiskBytes    int64  `json:"disk_bytes"`
	IsActive     bool   `json:"is_active"`
	ActiveLeases int    `json:"active_leases"`
	FencingToken int64  `json:"fencing_token"`
}

// ModelRegistry persists the seven-slot registry without SQL types.
type ModelRegistry interface {
	Register(ctx context.Context, m ModelRecord) error
	Load(ctx context.Context, modelID string) (ModelRecord, error)
}

// IsValidSlot reports the seven allowlisted slot keys only.
func IsValidSlot(s string) bool {
	switch s {
	case SlotEmbedding,
		SlotReranker,
		SlotSparseColb,
		SlotNLI,
		SlotExtractQA,
		SlotEntityNER,
		SlotCausalLM:
		return true
	default:
		return false
	}
}

// IsValidFormat reports ONNX, GGUF, and SAFETENSORS only.
func IsValidFormat(f string) bool {
	return f == FormatONNX || f == FormatGGUF || f == FormatSafeTensor
}

// IsHex64 reports 64 lower-case hex digest shape.
func IsHex64(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, r := range s {
		isDigit := r >= '0' && r <= '9'
		isHex := r >= 'a' && r <= 'f'
		if !(isDigit || isHex) {
			return false
		}
	}
	return true
}

// IsValidModelID reports a-z0-9._- max 64 without traversal.
func IsValidModelID(id string) bool {
	if len(id) == 0 || len(id) > MaxModelIDLen {
		return false
	}
	if strings.TrimSpace(id) != id {
		return false
	}
	if strings.Contains(id, "..") {
		return false
	}
	for _, r := range id {
		isLower := r >= 'a' && r <= 'z'
		isDigit := r >= '0' && r <= '9'
		if !(isLower || isDigit || r == '.' || r == '_' || r == '-') {
			return false
		}
	}
	return true
}

// IsValidVaultRel reports root-contained relative model paths.
func IsValidVaultRel(p string) bool {
	if len(p) == 0 || len(p) > MaxVaultRel {
		return false
	}
	if strings.TrimSpace(p) != p {
		return false
	}
	if strings.Contains(p, "..") {
		return false
	}
	if strings.Contains(p, "\\") || strings.Contains(p, ":") {
		return false
	}
	if strings.HasPrefix(p, "/") {
		return false
	}
	for _, r := range p {
		isLower := r >= 'a' && r <= 'z'
		isUpper := r >= 'A' && r <= 'Z'
		isDigit := r >= '0' && r <= '9'
		if !(isLower || isUpper || isDigit ||
			r == '.' || r == '_' || r == '-' || r == '/') {
			return false
		}
	}
	first := p[0]
	isAlNum := (first >= 'a' && first <= 'z') ||
		(first >= 'A' && first <= 'Z') ||
		(first >= '0' && first <= '9')
	return isAlNum
}

// ValidateModel enforces slot, format, digest, dims, and path bounds.
func ValidateModel(m ModelRecord) error {
	if strings.TrimSpace(m.ModelID) == "" {
		return fmt.Errorf("model id: %w", ErrEmptyModelID)
	}
	if !IsValidModelID(m.ModelID) {
		return fmt.Errorf("model %q: %w", m.ModelID, ErrInvalidModelID)
	}
	if !IsValidSlot(m.SlotKey) {
		return fmt.Errorf("slot %q: %w", m.SlotKey, ErrInvalidSlot)
	}
	if !IsValidFormat(m.Format) {
		return fmt.Errorf("format %q: %w", m.Format, ErrInvalidFormat)
	}
	if !IsHex64(m.Sha256Digest) {
		return fmt.Errorf("digest: %w", ErrInvalidDigest)
	}
	if !IsValidVaultRel(m.VaultRelPath) {
		return fmt.Errorf("path %q: %w", m.VaultRelPath, ErrInvalidVaultP)
	}
	if m.VectorDims < MinModelDims || m.VectorDims > MaxModelDims {
		return fmt.Errorf("dims: %w", ErrInvalidDims)
	}
	if m.DiskBytes <= 0 {
		return fmt.Errorf("disk: %w", ErrInvalidDiskB)
	}
	if m.ActiveLeases < 0 {
		return fmt.Errorf("leases: %w", ErrInvalidLeases)
	}
	if m.FencingToken <= 0 {
		return fmt.Errorf("fence: %w", ErrInvalidModelFn)
	}
	return nil
}

// CanSwap reports monotonic fenced slot handoff rules.
func CanSwap(cur ModelRecord, next ModelRecord) bool {
	if cur.SlotKey != next.SlotKey {
		return false
	}
	if cur.ModelID == next.ModelID {
		return false
	}
	return next.FencingToken > cur.FencingToken
}

// CheckSwap validates both records then applies handoff rules.
func CheckSwap(cur ModelRecord, next ModelRecord) error {
	if err := ValidateModel(cur); err != nil {
		return err
	}
	if err := ValidateModel(next); err != nil {
		return err
	}
	if next.SlotKey != cur.SlotKey {
		return fmt.Errorf("slot: %w", ErrInvalidSlot)
	}
	if next.ModelID == cur.ModelID {
		return fmt.Errorf("model id: %w", ErrInvalidModelID)
	}
	if next.FencingToken <= cur.FencingToken {
		return fmt.Errorf("fence: %w", ErrInvalidModelFn)
	}
	return nil
}

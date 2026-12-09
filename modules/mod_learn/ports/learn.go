// Package ports defines public contracts and immutable DTOs for mod_learn.
package ports

import (
	"context"
	"fmt"
	"math"
	"strings"
)

// LearnError identifies a deterministic learning validation failure.
type LearnError string

// Error returns the human-readable validation failure message.
func (e LearnError) Error() string {
	return string(e)
}

// Deterministic learn sentinel errors enforced across mod_learn.
const (
	ErrEmptyLearnRef LearnError = "learn refs must not be empty"
	ErrInvalidEngine LearnError = "engine must be XGBOOST_CUDA/RESIDUAL_MLP"
	ErrInvalidVaultP LearnError = "artifact path escapes vault root"
	ErrInvalidDigest LearnError = "digest must be 64 lower hex"
	ErrInvalidCRC    LearnError = "crc32 must be 8 lower hex"
	ErrInvalidNDCG   LearnError = "cv ndcg must be 0..1 finite"
	ErrInvalidBounds LearnError = "bounds must be finite min < max"
	ErrInvalidObjVec LearnError = "objective vector must be 1..8 finite"
	ErrInvalidPareto LearnError = "pareto rank/crowding out of range"
	ErrInvalidFence  LearnError = "fencing token must be > 0"
)

// Learn engines from SPEC-07-ARCH-002.
const (
	EngineXGB string = "XGBOOST_CUDA"
	EngineMLP string = "RESIDUAL_MLP"
	MaxIDLn          = 128
	MaxKeyLn         = 128
	MaxPathLn        = 256
	MinDims          = 1
	MaxObjs          = 8
	CVFloor          = 0.95
)

// FeatureDescriptor names one extractor with bounds.
type FeatureDescriptor struct {
	FeatureKey    string  `json:"feature_key"`
	ExtractorHook string  `json:"extractor_hook"`
	MinVal        float64 `json:"min_val"`
	MaxVal        float64 `json:"max_val"`
	Active        bool    `json:"active"`
}

// ScoringModel is one calibrated champion with vault artifact.
type ScoringModel struct {
	ScoringModelID string  `json:"scoring_model_id"`
	WorkspaceID    string  `json:"workspace_id"`
	EngineKind     string  `json:"engine_kind"`
	VaultPath      string  `json:"vault_artifact_path"`
	ArtifactSHA    string  `json:"artifact_sha256"`
	WeightsCRC     string  `json:"weights_crc32"`
	CvNDCG         float64 `json:"cv_ndcg_at_10"`
	IsActive       bool    `json:"is_active"`
	FencingToken   int64   `json:"fencing_token"`
}

// ShapAttribution holds top drivers for one evaluation.
type ShapAttribution struct {
	EvalID         string  `json:"eval_id"`
	ScoringModelID string  `json:"scoring_model_id"`
	BaseValue      float64 `json:"base_value"`
}

// TpeTrial is one autotuner trial with fenced idempotency.
type TpeTrial struct {
	TrialID        string    `json:"trial_id"`
	WorkspaceID    string    `json:"workspace_id"`
	SafetyFloorSHA string    `json:"safety_floor_sha256"`
	Objectives     []float64 `json:"objective_vector"`
	ParetoRank     int       `json:"pareto_rank"`
	Crowding       float64   `json:"crowding_distance"`
	IdempotencyKey string    `json:"idempotency_key"`
	FencingToken   int64     `json:"fencing_token"`
}

// LearnPort persists models and trials without SQL leakage.
type LearnPort interface {
	RegisterModel(ctx context.Context, m ScoringModel) error
	RecordTrial(ctx context.Context, t TpeTrial) error
}

// isFinite reports non-NaN non-Inf floats for MISRA guards.
func isFinite(f float64) bool {
	return !math.IsNaN(f) && !math.IsInf(f, 0)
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

// IsHex8 reports 8 lower-case hex CRC shape.
func IsHex8(s string) bool {
	if len(s) != 8 {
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

// IsValidEngine reports XGBOOST_CUDA or RESIDUAL_MLP.
func IsValidEngine(e string) bool {
	return e == EngineXGB || e == EngineMLP
}

// IsValidVaultPath reports root-contained relative artifact paths.
func IsValidVaultPath(p string) bool {
	if len(p) == 0 || len(p) > MaxPathLn {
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

// ValidateFeature enforces hook and finite min/max bounds.
func ValidateFeature(f FeatureDescriptor) error {
	if strings.TrimSpace(f.FeatureKey) == "" ||
		strings.TrimSpace(f.ExtractorHook) == "" {
		return fmt.Errorf("refs: %w", ErrEmptyLearnRef)
	}
	if len(f.FeatureKey) > MaxKeyLn {
		return fmt.Errorf("key: %w", ErrEmptyLearnRef)
	}
	if !isFinite(f.MinVal) || !isFinite(f.MaxVal) {
		return fmt.Errorf("bounds: %w", ErrInvalidBounds)
	}
	if f.MinVal >= f.MaxVal {
		return fmt.Errorf("bounds: %w", ErrInvalidBounds)
	}
	return nil
}

// ValidateModel enforces engine, vault, digest, crc, and NDCG floor.
func ValidateModel(m ScoringModel) error {
	if strings.TrimSpace(m.ScoringModelID) == "" ||
		strings.TrimSpace(m.WorkspaceID) == "" {
		return fmt.Errorf("refs: %w", ErrEmptyLearnRef)
	}
	if len(m.ScoringModelID) > MaxIDLn {
		return fmt.Errorf("model id: %w", ErrEmptyLearnRef)
	}
	if !IsValidEngine(m.EngineKind) {
		return fmt.Errorf("engine: %w", ErrInvalidEngine)
	}
	if !IsValidVaultPath(m.VaultPath) {
		return fmt.Errorf("path: %w", ErrInvalidVaultP)
	}
	if !IsHex64(m.ArtifactSHA) {
		return fmt.Errorf("digest: %w", ErrInvalidDigest)
	}
	if !IsHex8(m.WeightsCRC) {
		return fmt.Errorf("crc: %w", ErrInvalidCRC)
	}
	if m.CvNDCG < 0 || m.CvNDCG > 1 || !isFinite(m.CvNDCG) {
		return fmt.Errorf("ndcg: %w", ErrInvalidNDCG)
	}
	if m.FencingToken <= 0 {
		return fmt.Errorf("fence: %w", ErrInvalidFence)
	}
	return nil
}

// ValidateAttribution enforces eval refs and finite base value.
func ValidateAttribution(s ShapAttribution) error {
	if strings.TrimSpace(s.EvalID) == "" ||
		strings.TrimSpace(s.ScoringModelID) == "" {
		return fmt.Errorf("refs: %w", ErrEmptyLearnRef)
	}
	if !isFinite(s.BaseValue) {
		return fmt.Errorf("base: %w", ErrInvalidBounds)
	}
	return nil
}

// ValidateTrial enforces 1-8 finite objectives and pareto bounds.
func ValidateTrial(t TpeTrial) error {
	if strings.TrimSpace(t.TrialID) == "" ||
		strings.TrimSpace(t.WorkspaceID) == "" {
		return fmt.Errorf("refs: %w", ErrEmptyLearnRef)
	}
	if !IsHex64(t.SafetyFloorSHA) {
		return fmt.Errorf("floor: %w", ErrInvalidDigest)
	}
	if len(t.Objectives) == 0 || len(t.Objectives) > MaxObjs {
		return fmt.Errorf("objectives: %w", ErrInvalidObjVec)
	}
	for _, o := range t.Objectives {
		if !isFinite(o) {
			return fmt.Errorf("objective: %w", ErrInvalidObjVec)
		}
	}
	if t.ParetoRank < 0 {
		return fmt.Errorf("rank: %w", ErrInvalidPareto)
	}
	if t.Crowding < 0 || !isFinite(t.Crowding) {
		return fmt.Errorf("crowding: %w", ErrInvalidPareto)
	}
	if strings.TrimSpace(t.IdempotencyKey) == "" {
		return fmt.Errorf("key: %w", ErrEmptyLearnRef)
	}
	if t.FencingToken <= 0 {
		return fmt.Errorf("fence: %w", ErrInvalidFence)
	}
	return nil
}

// MeetsPromotionFloor reports NDCG at or above 0.95 champion bar.
func MeetsPromotionFloor(m ScoringModel) bool {
	return m.CvNDCG >= CVFloor && isFinite(m.CvNDCG)
}

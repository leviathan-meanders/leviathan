// Package ports defines public contracts and immutable DTOs for mod_gate.
package ports

import (
	"context"
	"fmt"
	"math"
	"strings"
)

// GateError identifies a deterministic gate validation failure.
type GateError string

// Error returns the human-readable validation failure message.
func (e GateError) Error() string {
	return string(e)
}

// Deterministic gate sentinel errors enforced across mod_gate.
const (
	ErrEmptyRuleRef   GateError = "rule refs must not be empty"
	ErrInvalidFamily  GateError = "family must be FAM-01..FAM-12"
	ErrInvalidSev     GateError = "severity must be HARD_GATE/SCORED_SIGNAL"
	ErrInvalidRuleID  GateError = "rule id must be R001..R108 or MOD_NS_ID"
	ErrInvalidScore   GateError = "rank score must be 0..100 finite"
	ErrInvalidDigest  GateError = "digest must be 64 lower hex"
	ErrInvalidMeasure GateError = "measured value must be finite"
	ErrEmptyFix       GateError = "plain fix must be 1..512 chars"
	ErrInvalidSpan    GateError = "word span must be >= 0"
	ErrInvalidProb    GateError = "probability must be 0..1 finite"
	ErrOversizedHTML  GateError = "export html exceeds 4 MB"
)

// Twelve check families and two severities from SPEC-05.
const (
	SevHard   string = "HARD_GATE"
	SevScored string = "SCORED_SIGNAL"
)

// Gate bounds from SPEC-05-ARCH-001 and SPEC-02-SCH-005.
const (
	MaxRuleIDLn   = 64
	MaxFamilyLn   = 7
	MaxFixLn      = 512
	MaxExportHTML = 4194304
	MinScore      = 0.0
	MaxScore      = 100.0
)

// RuleDescriptor is the versioned parameterized check definition.
type RuleDescriptor struct {
	RuleID      string `json:"rule_id"`
	FamilyCode  string `json:"family_code"`
	Version     int    `json:"version"`
	ParamsJSON  string `json:"params_json"`
	SafetyFloor string `json:"safety_floor_json"`
	Enabled     bool   `json:"enabled"`
	Severity    string `json:"severity"`
	Remediation string `json:"remediation_template_en"`
	TooltipEn   string `json:"tooltip_en"`
}

// Evaluation is one 0-100 draft scoring run.
type Evaluation struct {
	EvalID         string  `json:"eval_id"`
	WorkspaceID    string  `json:"workspace_id"`
	TargetDocID    string  `json:"target_doc_id"`
	DraftSHA256    string  `json:"draft_sha256"`
	ContentRankSc  float64 `json:"content_rank_score"`
	AllGatesPassed bool    `json:"all_gates_passed"`
}

// CheckVerdict is one rule result inside an evaluation.
type CheckVerdict struct {
	EvalID        string  `json:"eval_id"`
	RuleID        string  `json:"rule_id"`
	Passed        bool    `json:"passed"`
	MeasuredValue float64 `json:"measured_value"`
	PlainFixEn    string  `json:"plain_english_fix"`
}

// DualExport holds verified WordPress and XenForo artifacts.
type DualExport struct {
	EvalID        string  `json:"eval_id"`
	WordSpanLen   int     `json:"word_span_len"`
	SPOScore      float64 `json:"spo_score"`
	NLIEntail     float64 `json:"nli_entailment"`
	SquadConf     float64 `json:"squad2_confidence"`
	GlinerCov     float64 `json:"gliner_coverage"`
	CanonicalHTML string  `json:"canonical_html"`
	WordPressHTML string  `json:"wordpress_gutenberg_html"`
	XenForoBBCode string  `json:"xenforo_bbcode"`
}

// GatePort evaluates canonical HTML without engine leakage.
type GatePort interface {
	Evaluate(ctx context.Context, e Evaluation) error
	Load(ctx context.Context, evalID string) (Evaluation, error)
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

// IsValidFamily reports FAM-01 through FAM-12.
func IsValidFamily(f string) bool {
	if len(f) != 6 {
		return false
	}
	if f[0] != 'F' || f[1] != 'A' || f[2] != 'M' || f[3] != '-' {
		return false
	}
	if f[4] < '0' || f[4] > '9' || f[5] < '0' || f[5] > '9' {
		return false
	}
	n := int(f[4]-'0')*10 + int(f[5]-'0')
	return n >= 1 && n <= 12
}

// IsValidSeverity reports HARD_GATE or SCORED_SIGNAL.
func IsValidSeverity(s string) bool {
	return s == SevHard || s == SevScored
}

// IsValidRuleID reports R001..R108 or MOD_<NS>_<ID>.
func IsValidRuleID(id string) bool {
	if len(id) == 0 || len(id) > MaxRuleIDLn {
		return false
	}
	if strings.HasPrefix(id, "R") && len(id) == 4 {
		if id[1] < '0' || id[1] > '9' || id[2] < '0' || id[2] > '9' {
			return false
		}
		if id[3] < '0' || id[3] > '9' {
			return false
		}
		n := int(id[1]-'0')*100 + int(id[2]-'0')*10 + int(id[3]-'0')
		return n >= 1 && n <= 108
	}
	if !strings.HasPrefix(id, "MOD_") {
		return false
	}
	if strings.Contains(id, "..") {
		return false
	}
	for _, r := range id {
		isUpper := r >= 'A' && r <= 'Z'
		isDigit := r >= '0' && r <= '9'
		if !(isUpper || isDigit || r == '_') {
			return false
		}
	}
	parts := strings.Split(id, "_")
	return len(parts) >= 3
}

// ValidateRule enforces family, severity, and descriptor bounds.
func ValidateRule(r RuleDescriptor) error {
	if strings.TrimSpace(r.RuleID) == "" {
		return fmt.Errorf("rule: %w", ErrEmptyRuleRef)
	}
	if !IsValidRuleID(r.RuleID) {
		return fmt.Errorf("rule %q: %w", r.RuleID, ErrInvalidRuleID)
	}
	if !IsValidFamily(r.FamilyCode) {
		return fmt.Errorf("family: %w", ErrInvalidFamily)
	}
	if !IsValidSeverity(r.Severity) {
		return fmt.Errorf("severity: %w", ErrInvalidSev)
	}
	if r.Version <= 0 {
		return fmt.Errorf("version: %w", ErrEmptyRuleRef)
	}
	return nil
}

// ValidateEvaluation enforces 0-100 score and digest bounds.
func ValidateEvaluation(e Evaluation) error {
	if strings.TrimSpace(e.EvalID) == "" ||
		strings.TrimSpace(e.WorkspaceID) == "" {
		return fmt.Errorf("refs: %w", ErrEmptyRuleRef)
	}
	if !IsHex64(e.DraftSHA256) {
		return fmt.Errorf("digest: %w", ErrInvalidDigest)
	}
	if e.ContentRankSc < MinScore || e.ContentRankSc > MaxScore ||
		!isFinite(e.ContentRankSc) {
		return fmt.Errorf("score: %w", ErrInvalidScore)
	}
	return nil
}

// ValidateVerdict enforces finite measure and plain fix bounds.
func ValidateVerdict(v CheckVerdict) error {
	if strings.TrimSpace(v.EvalID) == "" {
		return fmt.Errorf("eval: %w", ErrEmptyRuleRef)
	}
	if !IsValidRuleID(v.RuleID) {
		return fmt.Errorf("rule: %w", ErrInvalidRuleID)
	}
	if !isFinite(v.MeasuredValue) {
		return fmt.Errorf("measure: %w", ErrInvalidMeasure)
	}
	if strings.TrimSpace(v.PlainFixEn) == "" ||
		len(v.PlainFixEn) > MaxFixLn {
		return fmt.Errorf("fix: %w", ErrEmptyFix)
	}
	return nil
}

// ValidateDualExport enforces 0-1 neural probs and 4 MB cap.
func ValidateDualExport(d DualExport) error {
	if strings.TrimSpace(d.EvalID) == "" {
		return fmt.Errorf("eval: %w", ErrEmptyRuleRef)
	}
	if d.WordSpanLen < 0 {
		return fmt.Errorf("span: %w", ErrInvalidSpan)
	}
	for _, p := range []float64{d.SPOScore, d.NLIEntail, d.SquadConf} {
		if p < 0 || p > 1 || !isFinite(p) {
			return fmt.Errorf("prob: %w", ErrInvalidProb)
		}
	}
	if d.GlinerCov < 0 || d.GlinerCov > 1 || !isFinite(d.GlinerCov) {
		return fmt.Errorf("prob: %w", ErrInvalidProb)
	}
	for _, h := range []string{
		d.CanonicalHTML, d.WordPressHTML, d.XenForoBBCode,
	} {
		if len(h) > MaxExportHTML {
			return fmt.Errorf("html: %w", ErrOversizedHTML)
		}
	}
	return nil
}

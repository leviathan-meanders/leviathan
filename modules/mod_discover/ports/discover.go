// Package ports defines public contracts and immutable DTOs for discover.
package ports

import (
	"context"
	"fmt"
	"math"
	"strings"
)

// DiscoverError identifies a deterministic discovery failure.
type DiscoverError string

// Error returns the human-readable validation failure message.
func (e DiscoverError) Error() string {
	return string(e)
}

// Deterministic discover sentinel errors enforced across mod_discover.
const (
	ErrEmptyDisRef      DiscoverError = "discover refs must not be empty"
	ErrInvalidPolicy    DiscoverError = "policy must be LINUCB/THOMPSON"
	ErrInvalidCtxDim    DiscoverError = "context dim must be 1..32"
	ErrInvalidPosterior DiscoverError = "posterior must be > 0 finite"
	ErrInvalidCoherence DiscoverError = "coherence must be -1..1 finite"
	ErrInvalidProb      DiscoverError = "probability must be 0..1 finite"
	ErrInvalidReward    DiscoverError = "reward must be finite"
	ErrInvalidUncert    DiscoverError = "uncertainty must be >= 0 finite"
	ErrInvalidCannib    DiscoverError = "cannibal sim must be 0..1 finite"
	ErrInvalidOppState  DiscoverError = "opportunity state invalid"
	ErrInvalidCount     DiscoverError = "counts must be >= 0"
	ErrInvalidFence     DiscoverError = "fencing token must be > 0"
)

// Bandit policies and opportunity states from SPEC-06.
const (
	PolicyLinUCB   string = "LINUCB"
	PolicyThompson string = "THOMPSON"
	OppCandidate   string = "CANDIDATE"
	OppRanked      string = "RANKED"
	OppBlocked     string = "BLOCKED"
	OppPromoted    string = "PROMOTED"
)

// Discover bounds from SPEC-06-ARCH-002.
const (
	MinCtxDim    = 1
	MaxCtxDim    = 32
	MaxLabelLn   = 256
	MaxQueryLn   = 256
	MaxDisIDLn   = 128
	MinRidge     = 0.0001
	MinAlpha     = 0.05
	MaxAlpha     = 5.0
	MinForget    = 0.90
	MaxForget    = 1.0
	CannibalHard = 0.92
)

// TopicCluster is one HDBSCAN plus c-TF-IDF group.
type TopicCluster struct {
	ClusterID   string  `json:"cluster_id"`
	WorkspaceID string  `json:"workspace_id"`
	ModelGenID  int     `json:"model_gen_id"`
	Label       string  `json:"label"`
	DocCount    int     `json:"doc_count"`
	Coherence   float64 `json:"coherence_score"`
}

// ClusterMembership links one doc to one cluster.
type ClusterMembership struct {
	ClusterID   string  `json:"cluster_id"`
	DocID       string  `json:"doc_id"`
	Probability float64 `json:"probability"`
}

// BanditArm holds one LinUCB or Thompson posterior.
type BanditArm struct {
	ArmID        string  `json:"arm_id"`
	WorkspaceID  string  `json:"workspace_id"`
	PolicyKind   string  `json:"policy_kind"`
	ContextDim   int     `json:"context_dim"`
	AlphaPost    float64 `json:"alpha_post"`
	BetaPost     float64 `json:"beta_post"`
	FencingToken int64   `json:"fencing_token"`
}

// Opportunity is one ranked query chance with anti-cannibal guard.
type Opportunity struct {
	OppID          string  `json:"opp_id"`
	WorkspaceID    string  `json:"workspace_id"`
	ClusterID      string  `json:"cluster_id"`
	QueryNorm      string  `json:"query_norm"`
	ExpectedReward float64 `json:"expected_reward"`
	Uncertainty    float64 `json:"uncertainty"`
	CannibalMaxSim float64 `json:"cannibal_max_sim"`
	State          string  `json:"state"`
	FencingToken   int64   `json:"fencing_token"`
}

// DiscoverPort isolates clustering and bandits without SQL leakage.
type DiscoverPort interface {
	UpsertCluster(ctx context.Context, c TopicCluster) error
	UpsertArm(ctx context.Context, a BanditArm) error
	UpsertOpportunity(ctx context.Context, o Opportunity) error
}

// isFinite reports non-NaN non-Inf floats for MISRA guards.
func isFinite(f float64) bool {
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}

// IsValidPolicy reports LINUCB or THOMPSON.
func IsValidPolicy(p string) bool {
	return p == PolicyLinUCB || p == PolicyThompson
}

// IsValidOppState reports the four allowlisted opportunity states.
func IsValidOppState(s string) bool {
	switch s {
	case OppCandidate, OppRanked, OppBlocked, OppPromoted:
		return true
	default:
		return false
	}
}

// ValidateCluster enforces label, counts, and coherence bounds.
func ValidateCluster(c TopicCluster) error {
	if strings.TrimSpace(c.ClusterID) == "" ||
		strings.TrimSpace(c.WorkspaceID) == "" {
		return fmt.Errorf("refs: %w", ErrEmptyDisRef)
	}
	if len(c.ClusterID) > MaxDisIDLn {
		return fmt.Errorf("cluster id: %w", ErrEmptyDisRef)
	}
	if strings.TrimSpace(c.Label) == "" || len(c.Label) > MaxLabelLn {
		return fmt.Errorf("label: %w", ErrEmptyDisRef)
	}
	if c.DocCount < 0 {
		return fmt.Errorf("docs: %w", ErrInvalidCount)
	}
	if c.Coherence < -1 || c.Coherence > 1 || !isFinite(c.Coherence) {
		return fmt.Errorf("coherence: %w", ErrInvalidCoherence)
	}
	return nil
}

// ValidateMembership enforces cluster link probability bounds.
func ValidateMembership(m ClusterMembership) error {
	if strings.TrimSpace(m.ClusterID) == "" ||
		strings.TrimSpace(m.DocID) == "" {
		return fmt.Errorf("refs: %w", ErrEmptyDisRef)
	}
	if m.Probability < 0 || m.Probability > 1 || !isFinite(m.Probability) {
		return fmt.Errorf("prob: %w", ErrInvalidProb)
	}
	return nil
}

// ValidateArm enforces policy, dim, and posterior bounds.
func ValidateArm(a BanditArm) error {
	if strings.TrimSpace(a.ArmID) == "" ||
		strings.TrimSpace(a.WorkspaceID) == "" {
		return fmt.Errorf("refs: %w", ErrEmptyDisRef)
	}
	if !IsValidPolicy(a.PolicyKind) {
		return fmt.Errorf("policy: %w", ErrInvalidPolicy)
	}
	if a.ContextDim < MinCtxDim || a.ContextDim > MaxCtxDim {
		return fmt.Errorf("dim: %w", ErrInvalidCtxDim)
	}
	if a.AlphaPost <= 0 || !isFinite(a.AlphaPost) {
		return fmt.Errorf("alpha: %w", ErrInvalidPosterior)
	}
	if a.BetaPost <= 0 || !isFinite(a.BetaPost) {
		return fmt.Errorf("beta: %w", ErrInvalidPosterior)
	}
	if a.FencingToken <= 0 {
		return fmt.Errorf("fence: %w", ErrInvalidFence)
	}
	return nil
}

// ValidateOpportunity enforces reward, uncertainty, and cannibal guard.
func ValidateOpportunity(o Opportunity) error {
	if strings.TrimSpace(o.OppID) == "" ||
		strings.TrimSpace(o.WorkspaceID) == "" ||
		strings.TrimSpace(o.ClusterID) == "" {
		return fmt.Errorf("refs: %w", ErrEmptyDisRef)
	}
	if strings.TrimSpace(o.QueryNorm) == "" || len(o.QueryNorm) > MaxQueryLn {
		return fmt.Errorf("query: %w", ErrEmptyDisRef)
	}
	if !isFinite(o.ExpectedReward) {
		return fmt.Errorf("reward: %w", ErrInvalidReward)
	}
	if o.Uncertainty < 0 || !isFinite(o.Uncertainty) {
		return fmt.Errorf("uncertainty: %w", ErrInvalidUncert)
	}
	if o.CannibalMaxSim < 0 || o.CannibalMaxSim > 1 ||
		!isFinite(o.CannibalMaxSim) {
		return fmt.Errorf("cannibal: %w", ErrInvalidCannib)
	}
	if !IsValidOppState(o.State) {
		return fmt.Errorf("state: %w", ErrInvalidOppState)
	}
	if o.FencingToken <= 0 {
		return fmt.Errorf("fence: %w", ErrInvalidFence)
	}
	return nil
}

// IsBlocked reports hard cannibal collision at or above 0.92.
func IsBlocked(o Opportunity) bool {
	return o.CannibalMaxSim >= CannibalHard || o.State == OppBlocked
}

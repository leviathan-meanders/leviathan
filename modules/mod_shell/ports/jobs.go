// Package ports defines public contracts and immutable DTOs for mod_shell.
package ports

import (
	"context"
	"fmt"
	"strings"
)

// JobState identifies the lifecycle state of a shell job.
type JobState string

// Closed job lifecycle states shared by PG19, Go, and console.
const (
	JobQueued       JobState = "QUEUED"
	JobRunning      JobState = "RUNNING"
	JobPaused       JobState = "PAUSED"
	JobCheckpointed JobState = "CHECKPOINTED"
	JobStuck        JobState = "STUCK"
	JobRepairing    JobState = "REPAIRING"
	JobCompleted    JobState = "COMPLETED"
	JobFailed       JobState = "FAILED"
)

// JobError identifies a deterministic job validation failure.
type JobError string

// Error returns the human-readable validation failure message.
func (e JobError) Error() string {
	return string(e)
}

// Deterministic job sentinel errors enforced across mod_shell.
const (
	ErrEmptyJobRef       JobError = "job ids must not be empty"
	ErrUnknownJobState   JobError = "unknown job state"
	ErrIllegalTransition JobError = "illegal job transition"
	ErrInvalidProgress   JobError = "invalid job progress"
	ErrOversizedCursor   JobError = "cursor payload exceeds 64 KB"
	ErrInvalidFence      JobError = "fencing token out of range"
	ErrInvalidRowVersion JobError = "row version out of range"
	ErrInvalidSyncEpoch  JobError = "sync epoch must be positive"
	ErrStaleFence        JobError = "stale fencing token"
	ErrOwnCursorReplayed JobError = "own cursor already committed"
)

// Fenced checkpoint size and label ceilings from SPEC-08.
const (
	MaxCursorPayloadBytes = 65536
	MaxPhaseLabelLen      = 64
	MaxJobKindLen         = 64
)

// JobCheckpoint is the immutable fenced progress record for one job.
type JobCheckpoint struct {
	JobID           string   `json:"job_id"`
	WorkspaceID     string   `json:"workspace_id"`
	JobKind         string   `json:"job_kind"`
	State           JobState `json:"state"`
	ItemsDone       int64    `json:"items_done"`
	ItemsTotal      int64    `json:"items_total"`
	PhaseLabel      string   `json:"phase_label"`
	EtaSeconds      int64    `json:"eta_seconds"`
	CursorPayload   string   `json:"cursor_payload"`
	RemainingDigest string   `json:"remaining_digest"`
	FencingToken    int64    `json:"fencing_token"`
	RowVersion      int64    `json:"row_version"`
	IdempotencyKey  string   `json:"idempotency_key"`
	SyncEpoch       int64    `json:"sync_epoch"`
	PauseRequested  bool     `json:"pause_requested"`
	RepairHintEn    string   `json:"repair_hint_en"`
}

// CheckpointStore persists fenced checkpoints without leaking SQL.
type CheckpointStore interface {
	Checkpoint(ctx context.Context, next JobCheckpoint) error
	Load(ctx context.Context, jobID string) (JobCheckpoint, error)
}

// IsTerminal reports whether the state ends the lifecycle.
func IsTerminal(s JobState) bool {
	return s == JobCompleted
}

// CanTransition reports whether a from -> to edge is legal.
func CanTransition(from JobState, to JobState) bool {
	switch from {
	case JobQueued:
		return to == JobRunning
	case JobRunning:
		return to == JobPaused ||
			to == JobCheckpointed ||
			to == JobStuck ||
			to == JobCompleted ||
			to == JobFailed
	case JobPaused:
		return to == JobRunning
	case JobCheckpointed:
		return to == JobRunning
	case JobStuck:
		return to == JobRepairing
	case JobRepairing:
		return to == JobRunning
	case JobFailed:
		return to == JobRepairing
	default:
		return false
	}
}

// ValidateCheckpoint enforces ids, progress, fence, and size bounds.
func ValidateCheckpoint(c JobCheckpoint) error {
	if err := validateJobRefs(c); err != nil {
		return err
	}
	if err := validateJobProgress(c); err != nil {
		return err
	}
	return validateJobFence(c)
}

func validateJobRefs(c JobCheckpoint) error {
	if strings.TrimSpace(c.JobID) == "" {
		return fmt.Errorf("job id: %w", ErrEmptyJobRef)
	}
	if strings.TrimSpace(c.WorkspaceID) == "" {
		return fmt.Errorf("workspace id: %w", ErrEmptyJobRef)
	}
	if strings.TrimSpace(c.IdempotencyKey) == "" {
		return fmt.Errorf("idempotency key: %w", ErrEmptyJobRef)
	}
	if strings.TrimSpace(c.JobKind) == "" ||
		len(c.JobKind) > MaxJobKindLen {
		return fmt.Errorf("job kind: %w", ErrInvalidProgress)
	}
	switch c.State {
	case JobQueued,
		JobRunning,
		JobPaused,
		JobCheckpointed,
		JobStuck,
		JobRepairing,
		JobCompleted,
		JobFailed:
		return nil
	default:
		return fmt.Errorf("state %q: %w", c.State, ErrUnknownJobState)
	}
}

func validateJobProgress(c JobCheckpoint) error {
	if c.ItemsDone < 0 ||
		c.ItemsTotal < 0 ||
		c.ItemsDone > c.ItemsTotal {
		return fmt.Errorf("progress: %w", ErrInvalidProgress)
	}
	if c.EtaSeconds < 0 {
		return fmt.Errorf("eta: %w", ErrInvalidProgress)
	}
	if len(c.PhaseLabel) > MaxPhaseLabelLen {
		return fmt.Errorf("phase: %w", ErrInvalidProgress)
	}
	if len(c.CursorPayload) > MaxCursorPayloadBytes {
		return fmt.Errorf("cursor: %w", ErrOversizedCursor)
	}
	return nil
}

func validateJobFence(c JobCheckpoint) error {
	if c.FencingToken <= 0 {
		return fmt.Errorf("fence: %w", ErrInvalidFence)
	}
	if c.RowVersion < 0 {
		return fmt.Errorf("row: %w", ErrInvalidRowVersion)
	}
	if c.SyncEpoch <= 0 {
		return fmt.Errorf("epoch: %w", ErrInvalidSyncEpoch)
	}
	return nil
}

// CheckFencedWrite rejects stale workers and replays deterministically.
func CheckFencedWrite(cur JobCheckpoint, next JobCheckpoint) error {
	if next.JobID != cur.JobID {
		return fmt.Errorf("job id: %w", ErrInvalidProgress)
	}
	if next.FencingToken < cur.FencingToken {
		return fmt.Errorf("fence: %w", ErrStaleFence)
	}
	if next.FencingToken == cur.FencingToken &&
		next.RowVersion != cur.RowVersion {
		return fmt.Errorf("row: %w", ErrOwnCursorReplayed)
	}
	if !CanTransition(cur.State, next.State) &&
		!(cur.State == next.State && next.State == JobRunning) {
		return fmt.Errorf(
			"%s->%s: %w",
			cur.State,
			next.State,
			ErrIllegalTransition,
		)
	}
	return ValidateCheckpoint(next)
}

// Package ports defines public contracts and immutable DTOs for mod_shell.
package ports

import (
	"context"
	"fmt"
	"strings"
)

// BusError identifies a deterministic bus validation failure.
type BusError string

// Error returns the human-readable validation failure message.
func (e BusError) Error() string {
	return string(e)
}

// Deterministic bus sentinel errors enforced across mod_shell.
const (
	ErrInvalidSubject   BusError = "subject must be leviathan.*.v1.*"
	ErrInvalidTopic     BusError = "unknown console topic"
	ErrInvalidSockKind  BusError = "kind must be SNAPSHOT_INIT/DELTA"
	ErrInvalidSeq       BusError = "seq id out of range"
	ErrInvalidSockTs    BusError = "timestamp must be positive"
	ErrOversizedSock    BusError = "socket payload exceeds 64 KB"
	ErrInvalidSockCmd   BusError = "unknown upstream command"
	ErrEmptySockRef     BusError = "socket refs must not be empty"
	ErrInvalidSockFence BusError = "socket fence must be >= 0"
	ErrInvalidWorkflow  BusError = "workflow envelope invalid"
)

// Tier-1 bus ceilings from SPEC-08 and SPEC-11.
const (
	MaxSubjectLen     = 128
	MaxSockPayloadB   = 65536
	MaxFrameBytes     = 65536
	MaxUpstreamPerSec = 30
	RingCapEvents     = 16384
	CoalesceWindowMs  = 33
	MaxClientBufferB  = 524288
	PingIntervalSec   = 10
	PongDeadlineSec   = 5
	AckDeadlineMs     = 25
	MaxReqIDLen       = 64
	MaxWorkflowIDLen  = 128
)

// Console topics streamed to the Angular SignalStore.
const (
	TopicSystemHealth string = "system.health"
	TopicJobsProgress string = "jobs.progress"
	TopicPercolator   string = "percolator.live"
	TopicCoverage     string = "coverage.ledger"
	TopicAioTelemetry string = "aio.telemetry"
	TopicGraphWatch   string = "graph.watchlist"
	TopicPluginsModel string = "plugins.models"
)

// Downstream kinds sent from server to SPA.
const (
	KindSnapshot string = "SNAPSHOT_INIT"
	KindDelta    string = "DELTA"
)

// ReplayDecision tells the hub to replay or snapshot.
type ReplayDecision string

// Deterministic replay outcomes for gap-free reconnect.
const (
	ReplayDeltas ReplayDecision = "REPLAY_DELTAS"
	SendSnapshot ReplayDecision = "SEND_SNAPSHOT"
)

// DownstreamFrame is the stateful multiplex envelope server to SPA.
type DownstreamFrame struct {
	V             int    `json:"v"`
	SeqID         uint64 `json:"seq_id"`
	TsUnixMs      int64  `json:"ts_unix_ms"`
	Topic         string `json:"topic"`
	Kind          string `json:"kind"`
	PrivacyMasked bool   `json:"privacy_masked"`
	PayloadJSON   string `json:"payload_json"`
}

// UpstreamCommand is the idempotent SPA to server command envelope.
type UpstreamCommand struct {
	V                    int    `json:"v"`
	ReqID                string `json:"req_id"`
	Cmd                  string `json:"cmd"`
	IdempotencyKey       string `json:"idempotency_key"`
	ExpectedFencingToken int64  `json:"expected_fencing_token"`
	PayloadJSON          string `json:"payload_json"`
}

// WorkflowEnvelope carries Temporal identity without SDK types.
type WorkflowEnvelope struct {
	Namespace      string `json:"namespace"`
	WorkflowID     string `json:"workflow_id"`
	RunID          string `json:"run_id"`
	IdempotencyKey string `json:"idempotency_key"`
	FencingToken   int64  `json:"fencing_token"`
	SyncEpoch      int64  `json:"sync_epoch"`
}

// BusPort publishes versioned DTOs without leaking NATS types.
type BusPort interface {
	Publish(ctx context.Context, subject string, data string) error
}

// RunnerPort starts crash-resumable workflows without SDK types.
type RunnerPort interface {
	Start(
		ctx context.Context,
		env WorkflowEnvelope,
	) error
}

// SocketHub replays missed deltas without leaking socket types.
type SocketHub interface {
	Broadcast(ctx context.Context, frame DownstreamFrame) error
	Decide(
		lastApplied uint64,
		sNow uint64,
		bootChanged bool,
	) ReplayDecision
}

// IsValidSubject reports leviathan.*.v1.* lowercase shape.
func IsValidSubject(s string) bool {
	if len(s) == 0 || len(s) > MaxSubjectLen {
		return false
	}
	if strings.TrimSpace(s) != s {
		return false
	}
	if !strings.HasPrefix(s, "leviathan.") {
		return false
	}
	if !strings.Contains(s, ".v1.") {
		return false
	}
	for _, r := range s {
		isLower := r >= 'a' && r <= 'z'
		isDigit := r >= '0' && r <= '9'
		if !(isLower || isDigit || r == '.' || r == '_' || r == '-') {
			return false
		}
	}
	return true
}

// IsValidTopic reports allowlisted console topics only.
func IsValidTopic(t string) bool {
	switch t {
	case TopicSystemHealth,
		TopicJobsProgress,
		TopicPercolator,
		TopicCoverage,
		TopicAioTelemetry,
		TopicGraphWatch,
		TopicPluginsModel:
		return true
	default:
		return false
	}
}

// IsValidSockCmd reports allowlisted upstream commands only.
func IsValidSockCmd(c string) bool {
	switch c {
	case "JOB_PAUSE",
		"JOB_RESUME",
		"PAUSE_ALL",
		"RESUME_ALL",
		"REPAIR_JOB",
		"RESUME_STREAM",
		"SUBSCRIBE_VIEW",
		"UNSUBSCRIBE_VIEW",
		"PRIVACY_MODE_SET",
		"ENGINE_SHUTDOWN":
		return true
	default:
		return false
	}
}

// ValidateSubject enforces NATS subject shape deterministically.
func ValidateSubject(s string) error {
	if strings.TrimSpace(s) == "" {
		return fmt.Errorf("subject: %w", ErrInvalidSubject)
	}
	if !IsValidSubject(s) {
		return fmt.Errorf("subject %q: %w", s, ErrInvalidSubject)
	}
	return nil
}

// ValidateDownstream enforces v, seq, ts, topic, kind, and size.
func ValidateDownstream(f DownstreamFrame) error {
	if f.V != 1 {
		return fmt.Errorf("version: %w", ErrInvalidSeq)
	}
	if f.TsUnixMs <= 0 {
		return fmt.Errorf("timestamp: %w", ErrInvalidSockTs)
	}
	if !IsValidTopic(f.Topic) {
		return fmt.Errorf("topic %q: %w", f.Topic, ErrInvalidTopic)
	}
	if f.Kind != KindSnapshot && f.Kind != KindDelta {
		return fmt.Errorf("kind %q: %w", f.Kind, ErrInvalidSockKind)
	}
	if len(f.PayloadJSON) > MaxSockPayloadB {
		return fmt.Errorf("payload: %w", ErrOversizedSock)
	}
	return nil
}

// ValidateUpstream enforces idempotent command envelope bounds.
func ValidateUpstream(c UpstreamCommand) error {
	if c.V != 1 {
		return fmt.Errorf("version: %w", ErrInvalidSeq)
	}
	if strings.TrimSpace(c.ReqID) == "" || len(c.ReqID) > MaxReqIDLen {
		return fmt.Errorf("req id: %w", ErrEmptySockRef)
	}
	if !IsValidSockCmd(c.Cmd) {
		return fmt.Errorf("cmd %q: %w", c.Cmd, ErrInvalidSockCmd)
	}
	if strings.TrimSpace(c.IdempotencyKey) == "" {
		return fmt.Errorf("idempotency: %w", ErrEmptySockRef)
	}
	if c.ExpectedFencingToken < 0 {
		return fmt.Errorf("fence: %w", ErrInvalidSockFence)
	}
	if len(c.PayloadJSON) > MaxFrameBytes {
		return fmt.Errorf("payload: %w", ErrOversizedSock)
	}
	return nil
}

// ValidateWorkflow enforces Temporal identity without SDK leakage.
func ValidateWorkflow(w WorkflowEnvelope) error {
	if strings.TrimSpace(w.Namespace) == "" ||
		strings.TrimSpace(w.WorkflowID) == "" ||
		len(w.WorkflowID) > MaxWorkflowIDLen {
		return fmt.Errorf("workflow: %w", ErrInvalidWorkflow)
	}
	if strings.TrimSpace(w.IdempotencyKey) == "" {
		return fmt.Errorf("idempotency: %w", ErrInvalidWorkflow)
	}
	if w.FencingToken <= 0 || w.SyncEpoch <= 0 {
		return fmt.Errorf("fence/epoch: %w", ErrInvalidWorkflow)
	}
	return nil
}

// DecideReplay chooses deltas or snapshot for gap-free resume.
func DecideReplay(last uint64, sNow uint64, changed bool) ReplayDecision {
	if changed {
		return SendSnapshot
	}
	if last == 0 {
		return SendSnapshot
	}
	if sNow < last {
		return SendSnapshot
	}
	if sNow-last <= RingCapEvents {
		return ReplayDeltas
	}
	return SendSnapshot
}

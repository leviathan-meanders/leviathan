// Package ports defines public contracts and immutable DTOs for mod_shell.
package ports

import (
	"context"
	"fmt"
	"sort"
	"strings"
)

// HookKind identifies whether a hook observes or transforms data.
type HookKind string

// Deterministic hook kinds enforced across the RCU hook bus.
const (
	HookAction HookKind = "action"
	HookFilter HookKind = "filter"
)

// HookError identifies a deterministic hook validation failure.
type HookError string

// Error returns the human-readable validation failure message.
func (e HookError) Error() string {
	return string(e)
}

// Deterministic hook sentinel errors enforced across mod_shell.
const (
	ErrEmptyHookName    HookError = "hook name must not be empty"
	ErrInvalidHookName  HookError = "hook name must be a.b lowercase"
	ErrInvalidHookKind  HookError = "hook kind must be action/filter"
	ErrInvalidPriority  HookError = "priority must be 1..999"
	ErrEmptyModID       HookError = "mod id must not be empty"
	ErrInvalidModID     HookError = "mod id uses a-z0-9_- max 64"
	ErrInvalidTimeout   HookError = "timeout must be 1..5 ms"
	ErrInvalidMemoryMB  HookError = "memory cap must be 1..16 MB"
	ErrOversizedHook    HookError = "hook payload exceeds 64 KB"
	ErrInvalidHookFence HookError = "hook fencing token invalid"
)

// Hook budget ceilings from SPEC-00-EXT-003 and SPEC-02-MOD-003.
const (
	MinHookPriority  = 1
	MaxHookPriority  = 999
	MinHookTimeoutMs = 1
	MaxHookTimeoutMs = 5
	MinHookMemoryMB  = 1
	MaxHookMemoryMB  = 16
	MaxHookPayloadB  = 65536
	MaxHookNameLen   = 128
	MaxModIDLen      = 64
)

// HookRegistration is the immutable subscription record for one mod.
type HookRegistration struct {
	HookName  string   `json:"hook_name"`
	Kind      HookKind `json:"kind"`
	ModID     string   `json:"mod_id"`
	Priority  int      `json:"priority"`
	TimeoutMs int      `json:"timeout_ms"`
	MemoryMB  int      `json:"memory_mb"`
}

// HookEvent is the immutable dispatch envelope for actions/filters.
type HookEvent struct {
	HookName       string   `json:"hook_name"`
	Kind           HookKind `json:"kind"`
	PayloadJSON    string   `json:"payload_json"`
	IdempotencyKey string   `json:"idempotency_key"`
	FencingToken   int64    `json:"fencing_token"`
}

// HookBus persists registrations and dispatches without leaking NATS.
type HookBus interface {
	Register(ctx context.Context, reg HookRegistration) error
	Registrations(
		ctx context.Context,
		hookName string,
	) ([]HookRegistration, error)
	Dispatch(
		ctx context.Context,
		event HookEvent,
	) (HookEvent, error)
}

// IsValidHookName reports whether the name matches a.b lowercase form.
func IsValidHookName(name string) bool {
	if len(name) == 0 || len(name) > MaxHookNameLen {
		return false
	}
	if strings.TrimSpace(name) != name {
		return false
	}
	dot := strings.Index(name, ".")
	if dot <= 0 || dot >= len(name)-1 {
		return false
	}
	for _, r := range name {
		isLower := r >= 'a' && r <= 'z'
		isDigit := r >= '0' && r <= '9'
		if !(isLower || isDigit || r == '_' || r == '.') {
			return false
		}
	}
	return true
}

// IsValidModID reports whether the mod id uses a-z0-9_- max 64.
func IsValidModID(id string) bool {
	if len(id) == 0 || len(id) > MaxModIDLen {
		return false
	}
	for _, r := range id {
		isLower := r >= 'a' && r <= 'z'
		isDigit := r >= '0' && r <= '9'
		if !(isLower || isDigit || r == '-' || r == '_') {
			return false
		}
	}
	return true
}

// ValidateRegistration enforces name, kind, priority, and sandbox caps.
func ValidateRegistration(r HookRegistration) error {
	if strings.TrimSpace(r.HookName) == "" {
		return fmt.Errorf("hook name: %w", ErrEmptyHookName)
	}
	if !IsValidHookName(r.HookName) {
		return fmt.Errorf("hook %q: %w", r.HookName, ErrInvalidHookName)
	}
	if r.Kind != HookAction && r.Kind != HookFilter {
		return fmt.Errorf("kind %q: %w", r.Kind, ErrInvalidHookKind)
	}
	if r.Priority < MinHookPriority || r.Priority > MaxHookPriority {
		return fmt.Errorf("priority: %w", ErrInvalidPriority)
	}
	if strings.TrimSpace(r.ModID) == "" {
		return fmt.Errorf("mod id: %w", ErrEmptyModID)
	}
	if !IsValidModID(r.ModID) {
		return fmt.Errorf("mod %q: %w", r.ModID, ErrInvalidModID)
	}
	if r.TimeoutMs < MinHookTimeoutMs || r.TimeoutMs > MaxHookTimeoutMs {
		return fmt.Errorf("timeout: %w", ErrInvalidTimeout)
	}
	if r.MemoryMB < MinHookMemoryMB || r.MemoryMB > MaxHookMemoryMB {
		return fmt.Errorf("memory: %w", ErrInvalidMemoryMB)
	}
	return nil
}

// ValidateEvent enforces dispatch envelope bounds deterministically.
func ValidateEvent(e HookEvent) error {
	if !IsValidHookName(e.HookName) {
		if strings.TrimSpace(e.HookName) == "" {
			return fmt.Errorf("hook name: %w", ErrEmptyHookName)
		}
		return fmt.Errorf("hook %q: %w", e.HookName, ErrInvalidHookName)
	}
	if e.Kind != HookAction && e.Kind != HookFilter {
		return fmt.Errorf("kind %q: %w", e.Kind, ErrInvalidHookKind)
	}
	if len(e.PayloadJSON) > MaxHookPayloadB {
		return fmt.Errorf("payload: %w", ErrOversizedHook)
	}
	if strings.TrimSpace(e.IdempotencyKey) == "" {
		return fmt.Errorf("idempotency: %w", ErrEmptyHookName)
	}
	if e.FencingToken <= 0 {
		return fmt.Errorf("fence: %w", ErrInvalidHookFence)
	}
	return nil
}

// SortRegistrations returns priority-ordered copy for O(H) dispatch.
func SortRegistrations(in []HookRegistration) []HookRegistration {
	out := make([]HookRegistration, len(in))
	copy(out, in)
	sort.Slice(out, func(i int, j int) bool {
		if out[i].Priority == out[j].Priority {
			return out[i].ModID < out[j].ModID
		}
		return out[i].Priority < out[j].Priority
	})
	return out
}

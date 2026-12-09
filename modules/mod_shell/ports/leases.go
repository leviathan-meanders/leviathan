// Package ports defines public contracts and immutable DTOs for mod_shell.
package ports

import (
	"context"
	"fmt"
	"strings"
)

// LeaseError identifies a deterministic slot lease failure.
type LeaseError string

// Error returns the human-readable validation failure message.
func (e LeaseError) Error() string {
	return string(e)
}

// Deterministic lease sentinel errors enforced across mod_shell.
const (
	ErrEmptySlotKey   LeaseError = "slot key must not be empty"
	ErrInvalidSlotKey LeaseError = "slot key uses a-z0-9_.- max 64"
	ErrEmptyHolder    LeaseError = "holder actor must not be empty"
	ErrInvalidLeaseTm LeaseError = "lease timestamps out of range"
	ErrExpiredLease   LeaseError = "lease window already expired"
	ErrStaleLease     LeaseError = "stale fencing token for slot"
)

// Slot lease ceilings from SPEC-02-SCH-001 and SPEC-04-MODMGR-003.
const (
	MaxSlotKeyLen = 64
	MaxHolderLen  = 128
	MinLeaseFence = 1
)

// SlotLease is the immutable fenced lease record for one slot.
type SlotLease struct {
	SlotKey      string `json:"slot_key"`
	HolderActor  string `json:"holder_actor"`
	FencingToken int64  `json:"fencing_token"`
	ExpiresAtMs  int64  `json:"expires_at_ms"`
	CreatedAtMs  int64  `json:"created_at_ms"`
}

// LeaseStore persists fenced leases without leaking SQL types.
type LeaseStore interface {
	Acquire(ctx context.Context, next SlotLease, nowMs int64) error
	Release(ctx context.Context, slot string, fence int64) error
	Load(ctx context.Context, slot string) (SlotLease, error)
}

// IsValidSlotKey reports a-z0-9_.- max 64 shape.
func IsValidSlotKey(s string) bool {
	if len(s) == 0 || len(s) > MaxSlotKeyLen {
		return false
	}
	if strings.TrimSpace(s) != s {
		return false
	}
	for _, r := range s {
		isLower := r >= 'a' && r <= 'z'
		isDigit := r >= '0' && r <= '9'
		if !(isLower || isDigit || r == '_' || r == '.' || r == '-') {
			return false
		}
	}
	return true
}

// ValidateLease enforces key, holder, fence, and time bounds.
func ValidateLease(l SlotLease, nowMs int64) error {
	if strings.TrimSpace(l.SlotKey) == "" {
		return fmt.Errorf("slot: %w", ErrEmptySlotKey)
	}
	if !IsValidSlotKey(l.SlotKey) {
		return fmt.Errorf("slot %q: %w", l.SlotKey, ErrInvalidSlotKey)
	}
	if strings.TrimSpace(l.HolderActor) == "" ||
		len(l.HolderActor) > MaxHolderLen {
		return fmt.Errorf("holder: %w", ErrEmptyHolder)
	}
	if l.FencingToken < MinLeaseFence {
		return fmt.Errorf("fence: %w", ErrStaleLease)
	}
	if l.CreatedAtMs <= 0 || l.ExpiresAtMs <= 0 {
		return fmt.Errorf("time: %w", ErrInvalidLeaseTm)
	}
	if l.ExpiresAtMs <= l.CreatedAtMs {
		return fmt.Errorf("window: %w", ErrInvalidLeaseTm)
	}
	if l.ExpiresAtMs <= nowMs {
		return fmt.Errorf("expired: %w", ErrExpiredLease)
	}
	return nil
}

// IsExpired reports whether the lease window passed at nowMs.
func IsExpired(l SlotLease, nowMs int64) bool {
	return l.ExpiresAtMs <= nowMs
}

// CanAcquire reports monotonic fence plus expiry takeover rules.
func CanAcquire(cur SlotLease, next SlotLease, nowMs int64) bool {
	if next.SlotKey != cur.SlotKey {
		return false
	}
	if next.FencingToken <= cur.FencingToken {
		return false
	}
	if !IsExpired(cur, nowMs) && next.HolderActor != cur.HolderActor {
		return false
	}
	return true
}

// CheckAcquire validates next then applies fence and expiry rules.
func CheckAcquire(cur SlotLease, next SlotLease, nowMs int64) error {
	if err := ValidateLease(next, nowMs); err != nil {
		return err
	}
	if next.SlotKey != cur.SlotKey {
		return fmt.Errorf("slot: %w", ErrInvalidSlotKey)
	}
	if next.FencingToken <= cur.FencingToken {
		return fmt.Errorf("fence: %w", ErrStaleLease)
	}
	if !IsExpired(cur, nowMs) && next.HolderActor != cur.HolderActor {
		return fmt.Errorf("held: %w", ErrStaleLease)
	}
	return nil
}

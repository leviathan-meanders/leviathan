// Package ports defines public contracts and immutable DTOs for mod_shell.
package ports

import (
	"context"
	"fmt"
	"strings"
)

// PluginError identifies a deterministic plugin validation failure.
type PluginError string

// Error returns the human-readable validation failure message.
func (e PluginError) Error() string {
	return string(e)
}

// Deterministic plugin sentinel errors enforced across mod_shell.
const (
	ErrEmptyPluginID  PluginError = "plugin id must not be empty"
	ErrInvalidPlugID  PluginError = "plugin id uses a-z0-9._- max 64"
	ErrInvalidPlugKnd PluginError = "kind must be engine/claude_check"
	ErrInvalidCap     PluginError = "capability uses a-z0-9_.:- max 64"
	ErrTooManyCaps    PluginError = "too many capabilities max 8"
	ErrInvalidPlugHk  PluginError = "plugin hook name invalid"
	ErrTooManyHooks   PluginError = "too many hooks max 8"
	ErrInvalidPlugDg  PluginError = "artifact sha must be 64 lower hex"
	ErrInvalidPlugTm  PluginError = "timeout must be 1..5 ms"
	ErrInvalidPlugMm  PluginError = "memory cap must be 1..16 MB"
	ErrInvalidPlugVr  PluginError = "version must be 1..32 chars"
	ErrInvalidFaultCt PluginError = "fault count must be 0..100"
)

// Unified plugin kinds from SPEC-09.
const (
	PluginEngine      string = "engine"
	PluginClaudeCheck string = "claude_check"
)

// Plugin sandbox ceilings from SPEC-00-EXT-003.
const (
	MaxPluginIDLen  = 64
	MaxCapLen       = 64
	MaxCapsPerPlug  = 8
	MaxHooksPerPlug = 8
	MaxPlugTimeout  = 5
	MaxPlugMemoryMB = 16
	BreakerTripCt   = 3
	MaxFaultCount   = 100
	MaxVersionLen   = 32
)

// PluginRecord is the immutable registry row for one plugin.
type PluginRecord struct {
	PluginID    string   `json:"plugin_id"`
	Kind        string   `json:"kind"`
	Version     string   `json:"version"`
	ArtifactSHA string   `json:"artifact_sha256"`
	Capability  []string `json:"capabilities"`
	Hooks       []string `json:"hooks"`
	TimeoutMs   int      `json:"timeout_ms"`
	MemoryMB    int      `json:"memory_mb"`
	FaultCount  int      `json:"fault_count"`
	BreakerOpen bool     `json:"breaker_open"`
	FencingTok  int64    `json:"fencing_token"`
}

// PluginStore persists the unified registry without SQL types.
type PluginStore interface {
	Register(ctx context.Context, p PluginRecord) error
	Load(ctx context.Context, id string) (PluginRecord, error)
}

// IsValidPluginID reports a-z0-9._- max 64 without traversal.
func IsValidPluginID(id string) bool {
	if len(id) == 0 || len(id) > MaxPluginIDLen {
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

// IsValidCapability reports a-z0-9_.:- max 64 capability grants.
func IsValidCapability(c string) bool {
	if len(c) == 0 || len(c) > MaxCapLen {
		return false
	}
	if strings.TrimSpace(c) != c {
		return false
	}
	for _, r := range c {
		isLower := r >= 'a' && r <= 'z'
		isDigit := r >= '0' && r <= '9'
		if !(isLower || isDigit ||
			r == '_' || r == '.' || r == '-' || r == ':') {
			return false
		}
	}
	return true
}

// ValidatePlugin enforces kind, caps, hooks, digest, and sandbox caps.
func ValidatePlugin(p PluginRecord) error {
	if strings.TrimSpace(p.PluginID) == "" {
		return fmt.Errorf("plugin id: %w", ErrEmptyPluginID)
	}
	if !IsValidPluginID(p.PluginID) {
		return fmt.Errorf("plugin %q: %w", p.PluginID, ErrInvalidPlugID)
	}
	if p.Kind != PluginEngine && p.Kind != PluginClaudeCheck {
		return fmt.Errorf("kind %q: %w", p.Kind, ErrInvalidPlugKnd)
	}
	if strings.TrimSpace(p.Version) == "" ||
		len(p.Version) > MaxVersionLen {
		return fmt.Errorf("version: %w", ErrInvalidPlugVr)
	}
	if !IsHex64(p.ArtifactSHA) {
		return fmt.Errorf("digest: %w", ErrInvalidPlugDg)
	}
	if len(p.Capability) > MaxCapsPerPlug {
		return fmt.Errorf("caps: %w", ErrTooManyCaps)
	}
	for _, c := range p.Capability {
		if !IsValidCapability(c) {
			return fmt.Errorf("cap %q: %w", c, ErrInvalidCap)
		}
	}
	if len(p.Hooks) > MaxHooksPerPlug {
		return fmt.Errorf("hooks: %w", ErrTooManyHooks)
	}
	for _, h := range p.Hooks {
		if !IsValidHookName(h) {
			return fmt.Errorf("hook %q: %w", h, ErrInvalidPlugHk)
		}
	}
	if p.TimeoutMs < 1 || p.TimeoutMs > MaxPlugTimeout {
		return fmt.Errorf("timeout: %w", ErrInvalidPlugTm)
	}
	if p.MemoryMB < 1 || p.MemoryMB > MaxPlugMemoryMB {
		return fmt.Errorf("memory: %w", ErrInvalidPlugMm)
	}
	if p.FaultCount < 0 || p.FaultCount > MaxFaultCount {
		return fmt.Errorf("faults: %w", ErrInvalidFaultCt)
	}
	if p.BreakerOpen && p.FaultCount < BreakerTripCt {
		return fmt.Errorf("breaker: %w", ErrInvalidFaultCt)
	}
	if p.FencingTok <= 0 {
		return fmt.Errorf("fence: %w", ErrInvalidFaultCt)
	}
	return nil
}

// IsTripped reports whether the 3-fault breaker is open.
func IsTripped(p PluginRecord) bool {
	return p.BreakerOpen || p.FaultCount >= BreakerTripCt
}

// NextFault returns the record after one fault with breaker update.
func NextFault(p PluginRecord) PluginRecord {
	out := p
	out.FaultCount++
	if out.FaultCount >= BreakerTripCt {
		out.BreakerOpen = true
	}
	return out
}

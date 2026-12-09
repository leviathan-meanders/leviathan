// Package hookbus provides an in-memory RCU-style hook registry.
package hookbus

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/thulaen/leviathan/modules/mod_shell/ports"
)

// BusError identifies a deterministic hook bus failure.
type BusError string

// Error returns the human-readable bus failure message.
func (e BusError) Error() string {
	return string(e)
}

// Deterministic bus sentinel errors.
const (
	ErrNotFound BusError = "hook bus record not found"
)

// Bus holds registrations by hook name with a mutex and no NATS.
type Bus struct {
	mu   sync.Mutex
	regs map[string][]ports.HookRegistration
}

// New returns an empty hook bus.
func New() *Bus {
	return &Bus{
		regs: make(map[string][]ports.HookRegistration),
	}
}

// Register validates and stores one subscription priority ordered.
func (b *Bus) Register(
	ctx context.Context,
	reg ports.HookRegistration,
) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("ctx: %w", err)
	}
	if err := ports.ValidateRegistration(reg); err != nil {
		return err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	cur := append([]ports.HookRegistration{}, b.regs[reg.HookName]...)
	cur = append(cur, reg)
	b.regs[reg.HookName] = ports.SortRegistrations(cur)
	return nil
}

// List returns a copy of priority-ordered regs for one hook.
func (b *Bus) List(
	ctx context.Context,
	hookName string,
) ([]ports.HookRegistration, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("ctx: %w", err)
	}
	if !ports.IsValidHookName(hookName) {
		return nil, fmt.Errorf(
			"hook %q: %w",
			hookName,
			ErrNotFound,
		)
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	cur, ok := b.regs[hookName]
	if !ok {
		return nil, fmt.Errorf(
			"hook %q: %w",
			hookName,
			ErrNotFound,
		)
	}
	out := make([]ports.HookRegistration, len(cur))
	copy(out, cur)
	return out, nil
}

// Dispatch validates one event and reports fan-out without execution.
func (b *Bus) Dispatch(
	ctx context.Context,
	event ports.HookEvent,
) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, fmt.Errorf("ctx: %w", err)
	}
	if err := ports.ValidateEvent(event); err != nil {
		return 0, err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	cur, ok := b.regs[event.HookName]
	if !ok {
		return 0, nil
	}
	return len(cur), nil
}

// Count returns registration and hook name totals for gauges.
func (b *Bus) Count(
	ctx context.Context,
) (int, int, error) {
	if err := ctx.Err(); err != nil {
		return 0, 0, fmt.Errorf("ctx: %w", err)
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	total := 0
	for _, v := range b.regs {
		total += len(v)
	}
	return total, len(b.regs), nil
}

// Has checks exact mod registration without leaking internals.
func (b *Bus) Has(
	ctx context.Context,
	hookName string,
	modID string,
) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, fmt.Errorf("ctx: %w", err)
	}
	if !ports.IsValidHookName(hookName) ||
		strings.TrimSpace(modID) == "" {
		return false, fmt.Errorf(
			"lookup: %w",
			ErrNotFound,
		)
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, r := range b.regs[hookName] {
		if r.ModID == modID {
			return true, nil
		}
	}
	return false, nil
}

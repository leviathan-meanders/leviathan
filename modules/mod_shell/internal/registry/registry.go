// Package registry provides in-memory model and plugin stores.
package registry

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/thulaen/leviathan/modules/mod_shell/ports"
)

// RegistryError identifies a deterministic registry failure.
type RegistryError string

// Error returns the human-readable registry failure message.
func (e RegistryError) Error() string {
	return string(e)
}

// Deterministic registry sentinel errors.
const (
	ErrNotFound RegistryError = "record not found"
	ErrStale    RegistryError = "stale fencing token"
)

// Registry holds models and plugins behind a mutex with no SQL.
type Registry struct {
	mu      sync.Mutex
	models  map[string]ports.ModelRecord
	plugins map[string]ports.PluginRecord
}

// New returns an empty model and plugin registry.
func New() *Registry {
	return &Registry{
		models:  make(map[string]ports.ModelRecord),
		plugins: make(map[string]ports.PluginRecord),
	}
}

// RegisterModel validates and stores one model record.
func (r *Registry) RegisterModel(
	ctx context.Context,
	m ports.ModelRecord,
) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("ctx: %w", err)
	}
	if err := ports.ValidateModel(m); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	cur, ok := r.models[m.ModelID]
	if !ok {
		r.models[m.ModelID] = m
		return nil
	}
	if m.FencingToken <= cur.FencingToken {
		return fmt.Errorf("fence: %w", ErrStale)
	}
	r.models[m.ModelID] = m
	return nil
}

// LoadModel returns one model or ErrNotFound.
func (r *Registry) LoadModel(
	ctx context.Context,
	id string,
) (ports.ModelRecord, error) {
	if err := ctx.Err(); err != nil {
		return ports.ModelRecord{}, fmt.Errorf("ctx: %w", err)
	}
	if strings.TrimSpace(id) == "" {
		return ports.ModelRecord{}, fmt.Errorf(
			"model id: %w",
			ErrNotFound,
		)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	m, ok := r.models[id]
	if !ok {
		return ports.ModelRecord{}, fmt.Errorf(
			"model %q: %w",
			id,
			ErrNotFound,
		)
	}
	return m, nil
}

// RegisterPlugin validates and stores one plugin record.
func (r *Registry) RegisterPlugin(
	ctx context.Context,
	p ports.PluginRecord,
) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("ctx: %w", err)
	}
	if err := ports.ValidatePlugin(p); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	cur, ok := r.plugins[p.PluginID]
	if !ok {
		r.plugins[p.PluginID] = p
		return nil
	}
	if p.FencingTok <= cur.FencingTok {
		return fmt.Errorf("fence: %w", ErrStale)
	}
	r.plugins[p.PluginID] = p
	return nil
}

// LoadPlugin returns one plugin or ErrNotFound.
func (r *Registry) LoadPlugin(
	ctx context.Context,
	id string,
) (ports.PluginRecord, error) {
	if err := ctx.Err(); err != nil {
		return ports.PluginRecord{}, fmt.Errorf("ctx: %w", err)
	}
	if strings.TrimSpace(id) == "" {
		return ports.PluginRecord{}, fmt.Errorf(
			"plugin id: %w",
			ErrNotFound,
		)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.plugins[id]
	if !ok {
		return ports.PluginRecord{}, fmt.Errorf(
			"plugin %q: %w",
			id,
			ErrNotFound,
		)
	}
	return p, nil
}

// TripFault increments one plugin fault with breaker update.
func (r *Registry) TripFault(
	ctx context.Context,
	id string,
) (ports.PluginRecord, error) {
	if err := ctx.Err(); err != nil {
		return ports.PluginRecord{}, fmt.Errorf("ctx: %w", err)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	cur, ok := r.plugins[id]
	if !ok {
		return ports.PluginRecord{}, fmt.Errorf(
			"plugin %q: %w",
			id,
			ErrNotFound,
		)
	}
	next := ports.NextFault(cur)
	r.plugins[id] = next
	return next, nil
}

// Count returns model and plugin totals for health gauges.
func (r *Registry) Count(
	ctx context.Context,
) (int, int, error) {
	if err := ctx.Err(); err != nil {
		return 0, 0, fmt.Errorf("ctx: %w", err)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.models), len(r.plugins), nil
}

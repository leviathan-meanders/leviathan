// Package memstore provides in-memory fenced stores for mod_shell.
package memstore

import (
	"context"
	"fmt"
	"sync"

	"github.com/thulaen/leviathan/modules/mod_shell/ports"
)

// StoreError identifies a deterministic memory store failure.
type StoreError string

// Error returns the human-readable store failure message.
func (e StoreError) Error() string {
	return string(e)
}

// Deterministic store sentinel errors.
const (
	ErrNotFound StoreError = "record not found"
)

// MemStore holds jobs and leases behind a mutex with no SQL.
type MemStore struct {
	mu     sync.Mutex
	jobs   map[string]ports.JobCheckpoint
	leases map[string]ports.SlotLease
}

// New returns an empty fenced in-memory store.
func New() *MemStore {
	return &MemStore{
		jobs:   make(map[string]ports.JobCheckpoint),
		leases: make(map[string]ports.SlotLease),
	}
}

// Checkpoint validates and stores one fenced job record.
func (s *MemStore) Checkpoint(
	ctx context.Context,
	next ports.JobCheckpoint,
) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("ctx: %w", err)
	}
	if err := ports.ValidateCheckpoint(next); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, ok := s.jobs[next.JobID]
	if !ok {
		s.jobs[next.JobID] = next
		return nil
	}
	if err := ports.CheckFencedWrite(cur, next); err != nil {
		return err
	}
	s.jobs[next.JobID] = next
	return nil
}

// LoadJob returns one job record or ErrNotFound.
func (s *MemStore) LoadJob(
	ctx context.Context,
	jobID string,
) (ports.JobCheckpoint, error) {
	if err := ctx.Err(); err != nil {
		return ports.JobCheckpoint{}, fmt.Errorf("ctx: %w", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, ok := s.jobs[jobID]
	if !ok {
		return ports.JobCheckpoint{}, fmt.Errorf(
			"job %q: %w",
			jobID,
			ErrNotFound,
		)
	}
	return cur, nil
}

// Acquire validates and stores one fenced slot lease.
func (s *MemStore) Acquire(
	ctx context.Context,
	next ports.SlotLease,
	nowMs int64,
) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("ctx: %w", err)
	}
	if err := ports.ValidateLease(next, nowMs); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, ok := s.leases[next.SlotKey]
	if !ok {
		s.leases[next.SlotKey] = next
		return nil
	}
	if err := ports.CheckAcquire(cur, next, nowMs); err != nil {
		return err
	}
	s.leases[next.SlotKey] = next
	return nil
}

// Release drops one lease when the fence matches.
func (s *MemStore) Release(
	ctx context.Context,
	slot string,
	fence int64,
) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("ctx: %w", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, ok := s.leases[slot]
	if !ok {
		return fmt.Errorf("slot %q: %w", slot, ErrNotFound)
	}
	if cur.FencingToken != fence {
		return fmt.Errorf(
			"fence: %w",
			ports.ErrStaleLease,
		)
	}
	delete(s.leases, slot)
	return nil
}

// LoadLease returns one lease record or ErrNotFound.
func (s *MemStore) LoadLease(
	ctx context.Context,
	slot string,
) (ports.SlotLease, error) {
	if err := ctx.Err(); err != nil {
		return ports.SlotLease{}, fmt.Errorf("ctx: %w", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, ok := s.leases[slot]
	if !ok {
		return ports.SlotLease{}, fmt.Errorf(
			"slot %q: %w",
			slot,
			ErrNotFound,
		)
	}
	return cur, nil
}

// Count returns job and lease totals for health gauges.
func (s *MemStore) Count(
	ctx context.Context,
) (int, int, error) {
	if err := ctx.Err(); err != nil {
		return 0, 0, fmt.Errorf("ctx: %w", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.jobs), len(s.leases), nil
}

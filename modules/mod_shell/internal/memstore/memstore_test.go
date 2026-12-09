package memstore_test

import (
	"context"
	"errors"
	"testing"

	"github.com/thulaen/leviathan/modules/mod_shell/internal/memstore"
	"github.com/thulaen/leviathan/modules/mod_shell/ports"
)

const leaseNowMs int64 = 1796812200000

func validJob() ports.JobCheckpoint {
	return ports.JobCheckpoint{
		JobID:          "job-001",
		WorkspaceID:    "ws-001",
		JobKind:        "MODEL_REINDEX",
		State:          ports.JobRunning,
		ItemsDone:      10,
		ItemsTotal:     100,
		PhaseLabel:     "EMBEDDING",
		EtaSeconds:     42,
		CursorPayload:  "{}",
		FencingToken:   7,
		RowVersion:     3,
		IdempotencyKey: "job-001-7",
		SyncEpoch:      9,
	}
}

func validLease() ports.SlotLease {
	return ports.SlotLease{
		SlotKey:      "embedding",
		HolderActor:  "cli-manage-models",
		FencingToken: 7,
		ExpiresAtMs:  leaseNowMs + 60000,
		CreatedAtMs:  leaseNowMs,
	}
}

func TestStoreErrorMessage(t *testing.T) {
	t.Parallel()
	if got := memstore.ErrNotFound.Error(); got == "" {
		t.Fatal("StoreError.Error() returned empty string")
	}
}

func TestCheckpointAndLoadJob(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := memstore.New()
	if err := s.Checkpoint(ctx, validJob()); err != nil {
		t.Fatalf("first checkpoint error = %v", err)
	}
	got, err := s.LoadJob(ctx, "job-001")
	if err != nil {
		t.Fatalf("load error = %v", err)
	}
	if got.ItemsDone != 10 {
		t.Fatalf("items = %d, want 10", got.ItemsDone)
	}
	next := validJob()
	next.State = ports.JobCheckpointed
	next.FencingToken = 8
	next.RowVersion = 4
	if err := s.Checkpoint(ctx, next); err != nil {
		t.Fatalf("fenced write error = %v", err)
	}
	stale := validJob()
	stale.FencingToken = 1
	if err := s.Checkpoint(ctx, stale); !errors.Is(
		err,
		ports.ErrStaleFence,
	) {
		t.Fatalf("stale error = %v", err)
	}
	if _, err := s.LoadJob(ctx, "missing"); !errors.Is(
		err,
		memstore.ErrNotFound,
	) {
		t.Fatalf("missing error = %v", err)
	}
	bad := validJob()
	bad.JobID = ""
	if err := s.Checkpoint(ctx, bad); err == nil {
		t.Fatal("expected validation error")
	}
	canceled, stop := context.WithCancel(ctx)
	stop()
	if err := s.Checkpoint(canceled, validJob()); err == nil {
		t.Fatal("expected canceled ctx error")
	}
	if _, err := s.LoadJob(canceled, "job-001"); err == nil {
		t.Fatal("expected canceled load error")
	}
}

func TestAcquireLoadLease(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := memstore.New()
	if err := s.Acquire(ctx, validLease(), leaseNowMs); err != nil {
		t.Fatalf("first acquire error = %v", err)
	}
	got, err := s.LoadLease(ctx, "embedding")
	if err != nil {
		t.Fatalf("load lease error = %v", err)
	}
	if got.HolderActor != "cli-manage-models" {
		t.Fatalf("holder = %q", got.HolderActor)
	}
	next := validLease()
	next.FencingToken = 8
	if err := s.Acquire(ctx, next, leaseNowMs); err != nil {
		t.Fatalf("monotonic acquire error = %v", err)
	}
	stale := validLease()
	stale.FencingToken = 1
	if err := s.Acquire(ctx, stale, leaseNowMs); err == nil {
		t.Fatal("expected stale acquire error")
	}
	bad := validLease()
	bad.SlotKey = ""
	if err := s.Acquire(ctx, bad, leaseNowMs); err == nil {
		t.Fatal("expected validation error")
	}
	if _, err := s.LoadLease(ctx, "missing"); !errors.Is(
		err,
		memstore.ErrNotFound,
	) {
		t.Fatalf("missing error = %v", err)
	}
}

func TestReleaseLease(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := memstore.New()
	seed := validLease()
	seed.FencingToken = 8
	if err := s.Acquire(ctx, seed, leaseNowMs); err != nil {
		t.Fatalf("seed acquire error = %v", err)
	}
	if err := s.Release(ctx, "missing", 7); !errors.Is(
		err,
		memstore.ErrNotFound,
	) {
		t.Fatalf("release missing error = %v", err)
	}
	if err := s.Release(ctx, "embedding", 1); !errors.Is(
		err,
		ports.ErrStaleLease,
	) {
		t.Fatalf("release fence error = %v", err)
	}
	if err := s.Release(ctx, "embedding", 8); err != nil {
		t.Fatalf("release error = %v", err)
	}
	if _, err := s.LoadLease(ctx, "embedding"); !errors.Is(
		err,
		memstore.ErrNotFound,
	) {
		t.Fatalf("post release error = %v", err)
	}
	canceled, stop := context.WithCancel(ctx)
	stop()
	if err := s.Acquire(canceled, validLease(), leaseNowMs); err == nil {
		t.Fatal("expected canceled acquire error")
	}
	if _, err := s.LoadLease(canceled, "embedding"); err == nil {
		t.Fatal("expected canceled load error")
	}
	if err := s.Release(canceled, "embedding", 8); err == nil {
		t.Fatal("expected canceled release error")
	}
}

func TestCount(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := memstore.New()
	jobs, leases, err := s.Count(ctx)
	if err != nil {
		t.Fatalf("empty count error = %v", err)
	}
	if jobs != 0 || leases != 0 {
		t.Fatalf("empty = %d/%d, want 0/0", jobs, leases)
	}
	if err := s.Checkpoint(ctx, validJob()); err != nil {
		t.Fatalf("checkpoint error = %v", err)
	}
	if err := s.Acquire(ctx, validLease(), leaseNowMs); err != nil {
		t.Fatalf("acquire error = %v", err)
	}
	jobs, leases, err = s.Count(ctx)
	if err != nil {
		t.Fatalf("count error = %v", err)
	}
	if jobs != 1 || leases != 1 {
		t.Fatalf("counts = %d/%d, want 1/1", jobs, leases)
	}
	canceled, stop := context.WithCancel(ctx)
	stop()
	if _, _, err := s.Count(canceled); err == nil {
		t.Fatal("expected canceled count error")
	}
}

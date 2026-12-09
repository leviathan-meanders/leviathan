package ports_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/thulaen/leviathan/modules/mod_shell/ports"
)

func validJobCheckpoint() ports.JobCheckpoint {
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
		RepairHintEn:   "",
		PauseRequested: false,
	}
}

func TestJobErrorMessage(t *testing.T) {
	t.Parallel()
	if got := ports.ErrStaleFence.Error(); got == "" {
		t.Fatal("JobError.Error() returned empty string")
	}
	if got := ports.ErrOwnCursorReplayed.Error(); got == "" {
		t.Fatal("JobError.Error() returned empty string")
	}
}

func TestIsTerminal(t *testing.T) {
	t.Parallel()
	if !ports.IsTerminal(ports.JobCompleted) {
		t.Fatal("COMPLETED must be terminal")
	}
	for _, s := range []ports.JobState{
		ports.JobQueued,
		ports.JobRunning,
		ports.JobPaused,
		ports.JobCheckpointed,
		ports.JobStuck,
		ports.JobRepairing,
		ports.JobFailed,
	} {
		if ports.IsTerminal(s) {
			t.Fatalf("state %q must not be terminal", s)
		}
	}
}

func TestCanTransition(t *testing.T) {
	t.Parallel()
	type edge struct {
		from ports.JobState
		to   ports.JobState
		want bool
	}
	edges := []edge{
		{ports.JobQueued, ports.JobRunning, true},
		{ports.JobQueued, ports.JobPaused, false},
		{ports.JobRunning, ports.JobPaused, true},
		{ports.JobRunning, ports.JobCheckpointed, true},
		{ports.JobRunning, ports.JobStuck, true},
		{ports.JobRunning, ports.JobCompleted, true},
		{ports.JobRunning, ports.JobFailed, true},
		{ports.JobRunning, ports.JobRunning, false},
		{ports.JobPaused, ports.JobRunning, true},
		{ports.JobPaused, ports.JobFailed, false},
		{ports.JobCheckpointed, ports.JobRunning, true},
		{ports.JobStuck, ports.JobRepairing, true},
		{ports.JobRepairing, ports.JobRunning, true},
		{ports.JobFailed, ports.JobRepairing, true},
		{ports.JobCompleted, ports.JobRunning, false},
		{ports.JobState("BOGUS"), ports.JobRunning, false},
	}
	for _, e := range edges {
		if got := ports.CanTransition(e.from, e.to); got != e.want {
			t.Fatalf("CanTransition(%q,%q)=%v want %v",
				e.from, e.to, got, e.want)
		}
	}
}

func TestValidateCheckpointRefs(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		mutate func(*ports.JobCheckpoint)
		want   error
	}{
		{"empty_job", func(c *ports.JobCheckpoint) {
			c.JobID = " "
		}, ports.ErrEmptyJobRef},
		{"empty_ws", func(c *ports.JobCheckpoint) {
			c.WorkspaceID = ""
		}, ports.ErrEmptyJobRef},
		{"empty_key", func(c *ports.JobCheckpoint) {
			c.IdempotencyKey = ""
		}, ports.ErrEmptyJobRef},
		{"empty_kind", func(c *ports.JobCheckpoint) {
			c.JobKind = ""
		}, ports.ErrInvalidProgress},
		{"long_kind", func(c *ports.JobCheckpoint) {
			c.JobKind = strings.Repeat("k", 65)
		}, ports.ErrInvalidProgress},
		{"bogus_state", func(c *ports.JobCheckpoint) {
			c.State = ports.JobState("BOGUS")
		}, ports.ErrUnknownJobState},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cfg := validJobCheckpoint()
			tc.mutate(&cfg)
			if err := ports.ValidateCheckpoint(cfg); !errors.Is(
				err,
				tc.want,
			) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestValidateCheckpointProgressAndFence(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		mutate func(*ports.JobCheckpoint)
		want   error
	}{
		{"done_gt_total", func(c *ports.JobCheckpoint) {
			c.ItemsDone = 101
		}, ports.ErrInvalidProgress},
		{"neg_eta", func(c *ports.JobCheckpoint) {
			c.EtaSeconds = -1
		}, ports.ErrInvalidProgress},
		{"long_phase", func(c *ports.JobCheckpoint) {
			c.PhaseLabel = strings.Repeat("p", 65)
		}, ports.ErrInvalidProgress},
		{"big_cursor", func(c *ports.JobCheckpoint) {
			c.CursorPayload = strings.Repeat("x", 65537)
		}, ports.ErrOversizedCursor},
		{"bad_fence", func(c *ports.JobCheckpoint) {
			c.FencingToken = 0
		}, ports.ErrInvalidFence},
		{"bad_row", func(c *ports.JobCheckpoint) {
			c.RowVersion = -1
		}, ports.ErrInvalidRowVersion},
		{"bad_epoch", func(c *ports.JobCheckpoint) {
			c.SyncEpoch = 0
		}, ports.ErrInvalidSyncEpoch},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cfg := validJobCheckpoint()
			tc.mutate(&cfg)
			if err := ports.ValidateCheckpoint(cfg); !errors.Is(
				err,
				tc.want,
			) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
		})
	}
	if err := ports.ValidateCheckpoint(validJobCheckpoint()); err != nil {
		t.Fatalf("valid checkpoint error = %v", err)
	}
}

func TestCheckFencedWrite(t *testing.T) {
	t.Parallel()
	cur := validJobCheckpoint()
	next := validJobCheckpoint()
	next.State = ports.JobCheckpointed
	if err := ports.CheckFencedWrite(cur, next); err != nil {
		t.Fatalf("legal RUNNING->CHECKPOINTED error = %v", err)
	}
	same := validJobCheckpoint()
	if err := ports.CheckFencedWrite(cur, same); err != nil {
		t.Fatalf("RUNNING->RUNNING same-state error = %v", err)
	}
	badID := validJobCheckpoint()
	badID.JobID = "other"
	if err := ports.CheckFencedWrite(cur, badID); !errors.Is(
		err,
		ports.ErrInvalidProgress,
	) {
		t.Fatalf("mismatched id error = %v", err)
	}
	stale := validJobCheckpoint()
	stale.FencingToken = cur.FencingToken - 1
	if err := ports.CheckFencedWrite(cur, stale); !errors.Is(
		err,
		ports.ErrStaleFence,
	) {
		t.Fatalf("stale fence error = %v", err)
	}
	replay := validJobCheckpoint()
	replay.RowVersion = cur.RowVersion + 1
	if err := ports.CheckFencedWrite(cur, replay); !errors.Is(
		err,
		ports.ErrOwnCursorReplayed,
	) {
		t.Fatalf("replay error = %v", err)
	}
	illegal := validJobCheckpoint()
	illegal.State = ports.JobRepairing
	if err := ports.CheckFencedWrite(cur, illegal); err == nil {
		t.Fatal("expected illegal transition error")
	} else if !errors.Is(err, ports.ErrIllegalTransition) &&
		!errors.Is(err, ports.ErrInvalidProgress) {
		t.Fatalf("unexpected error = %v", err)
	}
	jump := validJobCheckpoint()
	jump.State = ports.JobQueued
	if err := ports.CheckFencedWrite(cur, jump); !errors.Is(
		err,
		ports.ErrIllegalTransition,
	) {
		t.Fatalf("jump error = %v, want illegal transition", err)
	}
}

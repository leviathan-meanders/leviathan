package ports_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/thulaen/leviathan/modules/mod_shell/ports"
)

const leaseNowMs int64 = 1796812200000

func validLease() ports.SlotLease {
	return ports.SlotLease{
		SlotKey:      "embedding",
		HolderActor:  "cli-manage-models",
		FencingToken: 7,
		ExpiresAtMs:  leaseNowMs + 60000,
		CreatedAtMs:  leaseNowMs,
	}
}

func TestLeaseErrorMessage(t *testing.T) {
	t.Parallel()
	if got := ports.ErrStaleLease.Error(); got == "" {
		t.Fatal("LeaseError.Error() returned empty string")
	}
}

func TestIsValidSlotKey(t *testing.T) {
	t.Parallel()
	valid := []string{"embedding", "sparse_colbert", "cuda-lease.0", "a"}
	for _, s := range valid {
		if !ports.IsValidSlotKey(s) {
			t.Fatalf("slot %q must be valid", s)
		}
	}
	invalid := []string{
		"",
		" ",
		"UPPER",
		"bad key",
		"bad/key",
		strings.Repeat("s", 65),
	}
	for _, s := range invalid {
		if ports.IsValidSlotKey(s) {
			t.Fatalf("slot %q must be invalid", s)
		}
	}
}

func TestValidateLease(t *testing.T) {
	t.Parallel()
	if err := ports.ValidateLease(validLease(), leaseNowMs); err != nil {
		t.Fatalf("valid lease error = %v", err)
	}
	cases := []struct {
		name   string
		mutate func(*ports.SlotLease)
		now    int64
		want   error
	}{
		{"empty_key", func(l *ports.SlotLease) { l.SlotKey = " " },
			leaseNowMs, ports.ErrEmptySlotKey},
		{"bad_key", func(l *ports.SlotLease) { l.SlotKey = "BAD KEY" },
			leaseNowMs, ports.ErrInvalidSlotKey},
		{"empty_holder", func(l *ports.SlotLease) { l.HolderActor = "" },
			leaseNowMs, ports.ErrEmptyHolder},
		{"long_holder", func(l *ports.SlotLease) {
			l.HolderActor = strings.Repeat("h", 129)
		}, leaseNowMs, ports.ErrEmptyHolder},
		{"bad_fence", func(l *ports.SlotLease) { l.FencingToken = 0 },
			leaseNowMs, ports.ErrStaleLease},
		{"bad_created", func(l *ports.SlotLease) { l.CreatedAtMs = 0 },
			leaseNowMs, ports.ErrInvalidLeaseTm},
		{"bad_window", func(l *ports.SlotLease) {
			l.ExpiresAtMs = l.CreatedAtMs
		}, leaseNowMs, ports.ErrInvalidLeaseTm},
		{"already_expired", func(l *ports.SlotLease) {}, leaseNowMs + 60001,
			ports.ErrExpiredLease},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			l := validLease()
			tc.mutate(&l)
			if err := ports.ValidateLease(l, tc.now); !errors.Is(
				err,
				tc.want,
			) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestIsExpired(t *testing.T) {
	t.Parallel()
	l := validLease()
	if ports.IsExpired(l, leaseNowMs) {
		t.Fatal("lease must not be expired yet")
	}
	if !ports.IsExpired(l, leaseNowMs+60000) {
		t.Fatal("lease must be expired at window end")
	}
}

func TestCanAcquire(t *testing.T) {
	t.Parallel()
	cur := validLease()
	next := validLease()
	next.FencingToken = cur.FencingToken + 1
	if !ports.CanAcquire(cur, next, leaseNowMs) {
		t.Fatal("same holder monotonic must acquire")
	}
	diffSlot := next
	diffSlot.SlotKey = "reranker"
	if ports.CanAcquire(cur, diffSlot, leaseNowMs) {
		t.Fatal("different slot must not acquire")
	}
	stale := next
	stale.FencingToken = cur.FencingToken
	if ports.CanAcquire(cur, stale, leaseNowMs) {
		t.Fatal("stale fence must not acquire")
	}
	foreign := validLease()
	foreign.HolderActor = "other-actor"
	foreign.FencingToken = cur.FencingToken + 1
	if ports.CanAcquire(cur, foreign, leaseNowMs) {
		t.Fatal("foreign holder must not steal unexpired lease")
	}
	expiredCur := validLease()
	expiredCur.ExpiresAtMs = leaseNowMs - 1
	expiredCur.CreatedAtMs = leaseNowMs - 60000
	if !ports.CanAcquire(expiredCur, foreign, leaseNowMs) {
		t.Fatal("expired lease must allow foreign takeover")
	}
}

func TestCheckAcquire(t *testing.T) {
	t.Parallel()
	cur := validLease()
	next := validLease()
	next.FencingToken = cur.FencingToken + 1
	if err := ports.CheckAcquire(cur, next, leaseNowMs); err != nil {
		t.Fatalf("valid acquire error = %v", err)
	}
	badNext := validLease()
	badNext.FencingToken = 0
	if err := ports.CheckAcquire(cur, badNext, leaseNowMs); err == nil {
		t.Fatal("expected invalid next error")
	}
	diffSlot := next
	diffSlot.SlotKey = "reranker"
	if err := ports.CheckAcquire(cur, diffSlot, leaseNowMs); !errors.Is(
		err,
		ports.ErrInvalidSlotKey,
	) {
		t.Fatalf("slot error = %v", err)
	}
	stale := next
	stale.FencingToken = cur.FencingToken
	if err := ports.CheckAcquire(cur, stale, leaseNowMs); !errors.Is(
		err,
		ports.ErrStaleLease,
	) {
		t.Fatalf("stale error = %v", err)
	}
	foreign := validLease()
	foreign.HolderActor = "other-actor"
	foreign.FencingToken = cur.FencingToken + 1
	if err := ports.CheckAcquire(cur, foreign, leaseNowMs); !errors.Is(
		err,
		ports.ErrStaleLease,
	) {
		t.Fatalf("held error = %v", err)
	}
}

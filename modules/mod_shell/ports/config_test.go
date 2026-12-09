package ports_test

import (
	"errors"
	"testing"

	"github.com/thulaen/leviathan/modules/mod_shell/ports"
)

type configFailureCase struct {
	name    string
	mutate  func(*ports.PortableConfig)
	wantErr error
}

func assertValidationCases(t *testing.T, cases []configFailureCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cfg := ports.DefaultPortableConfig()
			tc.mutate(&cfg)
			err := cfg.Validate()
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Validate() error = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestDefaultPortableConfigValid(t *testing.T) {
	t.Parallel()
	cfg := ports.DefaultPortableConfig()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("DefaultPortableConfig().Validate() error = %v", err)
	}
	if got, want := cfg.LoopbackAddr(), "127.0.0.1:7777"; got != want {
		t.Fatalf("LoopbackAddr() = %q, want %q", got, want)
	}
	if got := ports.ErrNonLoopbackHost.Error(); got == "" {
		t.Fatal("ConfigError.Error() returned empty string")
	}
	cfg.Paths.VaultDir = t.TempDir()
	cfg.Server.LoopbackHost = "localhost"
	cfg.Compute.WorkerPriority = "idle"
	if err := cfg.Validate(); err != nil {
		t.Fatalf("valid overrides Validate() error = %v", err)
	}
}

func TestValidateRejectsPathAndServerViolations(t *testing.T) {
	t.Parallel()
	cases := []configFailureCase{
		{"empty_vault", func(c *ports.PortableConfig) {
			c.Paths.VaultDir = " "
		}, ports.ErrEmptyPath},
		{"empty_cache", func(c *ports.PortableConfig) {
			c.Paths.CacheDir = ""
		}, ports.ErrEmptyPath},
		{"repo_local_vault", func(c *ports.PortableConfig) {
			c.Paths.VaultDir = "local-vault"
		}, ports.ErrVaultInsideRepo},
		{"dot_vault", func(c *ports.PortableConfig) {
			c.Paths.VaultDir = "."
		}, ports.ErrVaultInsideRepo},
		{"wildcard_bind", func(c *ports.PortableConfig) {
			c.Server.LoopbackHost = "0.0.0.0"
		}, ports.ErrNonLoopbackHost},
		{"low_port", func(c *ports.PortableConfig) {
			c.Server.LoopbackPort = 80
		}, ports.ErrInvalidPort},
		{"high_port", func(c *ports.PortableConfig) {
			c.Server.LoopbackPort = 70000
		}, ports.ErrInvalidPort},
		{"bad_idle", func(c *ports.PortableConfig) {
			c.Server.IdleAutoExitMinutes = 2000
		}, ports.ErrInvalidIdleMinutes},
	}
	assertValidationCases(t, cases)
}

func TestValidateRejectsCacheViolations(t *testing.T) {
	t.Parallel()
	cases := []configFailureCase{
		{"zero_retention", func(c *ports.PortableConfig) {
			c.Cache.RetentionDays = 0
		}, ports.ErrInvalidCacheBounds},
		{"excess_retention", func(c *ports.PortableConfig) {
			c.Cache.RetentionDays = 31
		}, ports.ErrInvalidCacheBounds},
		{"cache_over_2gb", func(c *ports.PortableConfig) {
			c.Cache.MaxMegabytes = 2048
		}, ports.ErrInvalidCacheBounds},
		{"target_ge_max", func(c *ports.PortableConfig) {
			c.Cache.TargetMegabytes = 1800
		}, ports.ErrInvalidCacheBounds},
	}
	assertValidationCases(t, cases)
}

func TestValidateRejectsMemoryViolations(t *testing.T) {
	t.Parallel()
	cases := []configFailureCase{
		{"job_cap_too_low", func(c *ports.PortableConfig) {
			c.Compute.JobObjectMaxRAMMB = 1024
		}, ports.ErrInvalidJobRamCap},
		{"job_cap_over_8gb", func(c *ports.PortableConfig) {
			c.Compute.JobObjectMaxRAMMB = 16384
		}, ports.ErrInvalidJobRamCap},
		{"go_floor", func(c *ports.PortableConfig) {
			c.Compute.GoMemLimitMB = 64
		}, ports.ErrInvalidSubsystemMb},
		{"temporal_floor", func(c *ports.PortableConfig) {
			c.Compute.TemporalMemLimitMB = 64
		}, ports.ErrInvalidSubsystemMb},
		{"pg_shared_ge_max", func(c *ports.PortableConfig) {
			c.Compute.PgSharedBuffersMB = 768
		}, ports.ErrInvalidSubsystemMb},
		{"budget_overflow", func(c *ports.PortableConfig) {
			c.Compute.JobObjectMaxRAMMB = 3072
			c.Compute.CppLsiHostArenaMB = 2560
		}, ports.ErrRamBudgetOverflow},
	}
	assertValidationCases(t, cases)
}

func TestValidateRejectsVramAndWorkerViolations(t *testing.T) {
	t.Parallel()
	cases := []configFailureCase{
		{"cuda_over_3800", func(c *ports.PortableConfig) {
			c.Compute.CudaMaxVramMB = 4096
		}, ports.ErrInvalidVramBounds},
		{"obs_reserve_under_1500", func(c *ports.PortableConfig) {
			c.Compute.ObsVramReserveMB = 1024
		}, ports.ErrInvalidVramBounds},
		{"negative_threads", func(c *ports.PortableConfig) {
			c.Compute.CPUThreads = -1
		}, ports.ErrInvalidWorkerSetup},
		{"zero_daw_reserve", func(c *ports.PortableConfig) {
			c.Compute.DawObsThreadReserve = 0
		}, ports.ErrInvalidWorkerSetup},
		{"fast_poll", func(c *ports.PortableConfig) {
			c.Compute.PercolatorPollSec = 2
		}, ports.ErrInvalidWorkerSetup},
		{"high_priority_forbidden", func(c *ports.PortableConfig) {
			c.Compute.WorkerPriority = "high"
		}, ports.ErrInvalidWorkerSetup},
	}
	assertValidationCases(t, cases)
}

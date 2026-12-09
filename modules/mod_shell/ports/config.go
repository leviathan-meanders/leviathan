// Package ports defines public contracts and immutable DTOs for mod_shell.
package ports

import (
	"fmt"
	"path/filepath"
	"strings"
)

// ConfigError identifies a deterministic configuration validation failure.
type ConfigError string

// Error returns the human-readable validation failure message.
func (e ConfigError) Error() string {
	return string(e)
}

// Deterministic configuration sentinel errors enforced across mod_shell.
const (
	ErrEmptyPath          ConfigError = "paths must not be empty"
	ErrVaultInsideRepo    ConfigError = "vault_dir must be outside repo"
	ErrNonLoopbackHost    ConfigError = "host must bind loopback only"
	ErrInvalidPort        ConfigError = "port must be 1024..65535"
	ErrInvalidIdleMinutes ConfigError = "idle minutes must be 0..1440"
	ErrInvalidCacheBounds ConfigError = "cache bounds violate <2 GB cap"
	ErrInvalidJobRamCap   ConfigError = "job RAM cap must be 2048..8192"
	ErrRamBudgetOverflow  ConfigError = "subsystem RAM sum exceeds cap"
	ErrInvalidSubsystemMb ConfigError = "subsystem RAM out of range"
	ErrInvalidVramBounds  ConfigError = "VRAM bounds out of range"
	ErrInvalidWorkerSetup ConfigError = "worker setup out of range"
)

// Hardware and loopback ceiling constants from SPEC-08, SPEC-09, and SPEC-12.
const (
	MinLoopbackPort      = 1024
	MaxLoopbackPort      = 65535
	DefaultLoopbackPort  = 7777
	MaxIdleExitMinutes   = 1440
	MinCacheRetentionDay = 1
	MaxCacheRetentionDay = 30
	MaxCacheCeilingMB    = 1999
	MinJobObjectRAMMB    = 2048
	MaxJobObjectRAMMB    = 8192
	MinObsVramReserveMB  = 1500
	MaxCudaLeaseVramMB   = 3800
	MinPercolatorPollSec = 5
	MaxPercolatorPollSec = 300
	MaxThreadReserve     = 8
)

// PathsConfig holds portable split-folder directory paths (SPEC-00, SPEC-08).
type PathsConfig struct {
	VaultDir string `json:"vault_dir"`
	CacheDir string `json:"cache_dir"`
}

// ServerConfig holds strict loopback console and MCP settings (SPEC-10/11).
type ServerConfig struct {
	LoopbackHost        string `json:"loopback_host"`
	LoopbackPort        int    `json:"loopback_port"`
	IdleAutoExitMinutes int    `json:"idle_auto_exit_minutes"`
}

// CacheConfig holds 7-day <2 GB auto-pruning thresholds (SPEC-00, SPEC-08).
type CacheConfig struct {
	RetentionDays   int `json:"retention_days"`
	MaxMegabytes    int `json:"max_megabytes"`
	TargetMegabytes int `json:"target_megabytes"`
}

// ComputeConfig holds <=8 GB Job Object and GPU/DAW/OBS limits (SPEC-08/09).
type ComputeConfig struct {
	CPUThreads            int    `json:"cpu_threads"`
	DawObsThreadReserve   int    `json:"daw_obs_thread_reserve"`
	WorkerPriority        string `json:"worker_priority"`
	JobObjectMaxRAMMB     int    `json:"job_object_max_ram_mb"`
	GoMemLimitMB          int    `json:"go_mem_limit_mb"`
	NatsJetStreamMaxMemMB int    `json:"nats_jetstream_max_mem_mb"`
	TemporalMemLimitMB    int    `json:"temporal_mem_limit_mb"`
	PgMaxRAMMB            int    `json:"pg_max_ram_mb"`
	PgSharedBuffersMB     int    `json:"pg_shared_buffers_mb"`
	CppLsiHostArenaMB     int    `json:"cpp_lsi_host_arena_mb"`
	CudaMaxVramMB         int    `json:"cuda_max_vram_mb"`
	ObsVramReserveMB      int    `json:"obs_vram_reserve_mb"`
	PercolatorPollSec     int    `json:"percolator_poll_sec"`
}

// PortableConfig aggregates the validated runtime envelope for Leviathan.
type PortableConfig struct {
	Paths   PathsConfig   `json:"paths"`
	Server  ServerConfig  `json:"server"`
	Cache   CacheConfig   `json:"cache"`
	Compute ComputeConfig `json:"compute"`
}

// DefaultPortableConfig returns the SPEC-08/09/11/12 default configuration.
func DefaultPortableConfig() PortableConfig {
	return PortableConfig{
		Paths: PathsConfig{
			VaultDir: "../leviathan-vault",
			CacheDir: "./.cache",
		},
		Server: ServerConfig{
			LoopbackHost:        "127.0.0.1",
			LoopbackPort:        DefaultLoopbackPort,
			IdleAutoExitMinutes: 15,
		},
		Cache: CacheConfig{
			RetentionDays:   7,
			MaxMegabytes:    1800,
			TargetMegabytes: 1400,
		},
		Compute: ComputeConfig{
			CPUThreads:            0,
			DawObsThreadReserve:   2,
			WorkerPriority:        "below_normal",
			JobObjectMaxRAMMB:     MaxJobObjectRAMMB,
			GoMemLimitMB:          512,
			NatsJetStreamMaxMemMB: 128,
			TemporalMemLimitMB:    256,
			PgMaxRAMMB:            768,
			PgSharedBuffersMB:     384,
			CppLsiHostArenaMB:     2560,
			CudaMaxVramMB:         MaxCudaLeaseVramMB,
			ObsVramReserveMB:      MinObsVramReserveMB,
			PercolatorPollSec:     20,
		},
	}
}

// Validate enforces all safety, loopback, and <=8 GB memory invariants.
func (c PortableConfig) Validate() error {
	if err := validatePaths(c.Paths); err != nil {
		return err
	}
	if err := validateServer(c.Server); err != nil {
		return err
	}
	if err := validateCache(c.Cache); err != nil {
		return err
	}
	return validateCompute(c.Compute)
}

// LoopbackAddr formats the validated host:port pair for Gin and WebSockets.
func (c PortableConfig) LoopbackAddr() string {
	return fmt.Sprintf("%s:%d", c.Server.LoopbackHost, c.Server.LoopbackPort)
}

func validatePaths(p PathsConfig) error {
	vault := strings.TrimSpace(p.VaultDir)
	cache := strings.TrimSpace(p.CacheDir)
	if vault == "" || cache == "" {
		return fmt.Errorf("paths check: %w", ErrEmptyPath)
	}
	cleanVault := filepath.ToSlash(filepath.Clean(vault))
	inRepoRel := cleanVault == "." || !strings.HasPrefix(cleanVault, "../")
	if !filepath.IsAbs(vault) && inRepoRel {
		return fmt.Errorf("vault_dir %q: %w", vault, ErrVaultInsideRepo)
	}
	return nil
}

func validateServer(s ServerConfig) error {
	host := strings.TrimSpace(strings.ToLower(s.LoopbackHost))
	if host != "127.0.0.1" && host != "localhost" {
		return fmt.Errorf("host %q: %w", s.LoopbackHost, ErrNonLoopbackHost)
	}
	if s.LoopbackPort < MinLoopbackPort || s.LoopbackPort > MaxLoopbackPort {
		return fmt.Errorf("port %d: %w", s.LoopbackPort, ErrInvalidPort)
	}
	if s.IdleAutoExitMinutes < 0 ||
		s.IdleAutoExitMinutes > MaxIdleExitMinutes {
		return fmt.Errorf(
			"idle minutes %d: %w",
			s.IdleAutoExitMinutes,
			ErrInvalidIdleMinutes,
		)
	}
	return nil
}

func validateCache(c CacheConfig) error {
	if c.RetentionDays < MinCacheRetentionDay ||
		c.RetentionDays > MaxCacheRetentionDay {
		return fmt.Errorf(
			"retention %d: %w",
			c.RetentionDays,
			ErrInvalidCacheBounds,
		)
	}
	if c.MaxMegabytes < 128 || c.MaxMegabytes > MaxCacheCeilingMB {
		return fmt.Errorf(
			"max_mb %d: %w",
			c.MaxMegabytes,
			ErrInvalidCacheBounds,
		)
	}
	if c.TargetMegabytes < 64 || c.TargetMegabytes >= c.MaxMegabytes {
		return fmt.Errorf(
			"target_mb %d: %w",
			c.TargetMegabytes,
			ErrInvalidCacheBounds,
		)
	}
	return nil
}

func validateCompute(c ComputeConfig) error {
	if err := validateComputeRAM(c); err != nil {
		return err
	}
	return validateComputeRuntime(c)
}

func hasValidSubsystemFloors(c ComputeConfig) bool {
	if c.GoMemLimitMB < 128 || c.NatsJetStreamMaxMemMB < 32 {
		return false
	}
	if c.TemporalMemLimitMB < 128 || c.CppLsiHostArenaMB < 256 {
		return false
	}
	return c.PgMaxRAMMB >= 256 &&
		c.PgSharedBuffersMB >= 64 &&
		c.PgSharedBuffersMB < c.PgMaxRAMMB
}

func validateComputeRAM(c ComputeConfig) error {
	if c.JobObjectMaxRAMMB < MinJobObjectRAMMB ||
		c.JobObjectMaxRAMMB > MaxJobObjectRAMMB {
		return fmt.Errorf(
			"job ram %d: %w",
			c.JobObjectMaxRAMMB,
			ErrInvalidJobRamCap,
		)
	}
	if !hasValidSubsystemFloors(c) {
		return fmt.Errorf("subsystem bounds: %w", ErrInvalidSubsystemMb)
	}
	sumMB := c.GoMemLimitMB + c.NatsJetStreamMaxMemMB +
		c.TemporalMemLimitMB + c.PgMaxRAMMB + c.CppLsiHostArenaMB
	if sumMB > c.JobObjectMaxRAMMB {
		return fmt.Errorf(
			"sum %d > cap %d: %w",
			sumMB,
			c.JobObjectMaxRAMMB,
			ErrRamBudgetOverflow,
		)
	}
	return nil
}

func validateComputeRuntime(c ComputeConfig) error {
	if c.CudaMaxVramMB < 512 ||
		c.CudaMaxVramMB > MaxCudaLeaseVramMB ||
		c.ObsVramReserveMB < MinObsVramReserveMB {
		return fmt.Errorf("vram bounds: %w", ErrInvalidVramBounds)
	}
	if c.CPUThreads < 0 ||
		c.DawObsThreadReserve < 1 ||
		c.DawObsThreadReserve > MaxThreadReserve ||
		c.PercolatorPollSec < MinPercolatorPollSec ||
		c.PercolatorPollSec > MaxPercolatorPollSec {
		return fmt.Errorf("worker setup: %w", ErrInvalidWorkerSetup)
	}
	if c.WorkerPriority != "below_normal" && c.WorkerPriority != "idle" {
		return fmt.Errorf(
			"priority %q: %w",
			c.WorkerPriority,
			ErrInvalidWorkerSetup,
		)
	}
	return nil
}

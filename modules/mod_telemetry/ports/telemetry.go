// Package ports defines public contracts and immutable DTOs for telemetry.
package ports

import (
	"context"
	"fmt"
	"strings"
)

// TelError identifies a deterministic telemetry validation failure.
type TelError string

// Error returns the human-readable validation failure message.
func (e TelError) Error() string {
	return string(e)
}

// Deterministic telemetry sentinel errors enforced across mod_telemetry.
const (
	ErrEmptyTelRef   TelError = "telemetry refs must not be empty"
	ErrInvalidSource TelError = "source must be GSC/BING/GA4"
	ErrInvalidProv   TelError = "provider must be DIRECT/WINDSOR"
	ErrInvalidRank   TelError = "precedence rank must be >= 0"
	ErrInvalidGen    TelError = "provider generation must be > 0"
	ErrInvalidEpoch  TelError = "sync epoch must be > 0"
	ErrInvalidDate   TelError = "date must be YYYY-MM-DD"
	ErrInvalidHash   TelError = "url hash must be 64 lower hex"
	ErrInvalidMetric TelError = "metric out of range"
)

// Telemetry source and provider kinds from SPEC-02-SCH-007.
const (
	SourceGSC   string = "GSC"
	SourceBing  string = "BING"
	SourceGA4   string = "GA4"
	ProvDirect  string = "DIRECT"
	ProvWindsor string = "WINDSOR"
)

// Telemetry bounds from SPEC-03-TEL-001..003.
const (
	MaxQueryLen   = 256
	MaxAccountLen = 128
	MaxStreamLen  = 128
	MaxCursorLen  = 512
)

// SearchRow is one (date, url, query) GSC/Bing daily row.
type SearchRow struct {
	WorkspaceID    string  `json:"workspace_id"`
	ConnectorID    string  `json:"connector_id"`
	AccountRef     string  `json:"account_ref"`
	SourceKind     string  `json:"source_kind"`
	ProviderKind   string  `json:"provider_kind"`
	PrecedenceRank int     `json:"precedence_rank"`
	ProviderGen    int64   `json:"provider_generation"`
	SyncEpoch      int64   `json:"sync_epoch"`
	MetricDate     string  `json:"metric_date"`
	URLHash        string  `json:"url_hash"`
	QueryNorm      string  `json:"query_norm"`
	Impressions    int64   `json:"impressions"`
	Clicks         int64   `json:"clicks"`
	CTR            float64 `json:"ctr"`
	AvgPosition    float64 `json:"avg_position"`
}

// EngageRow is one (date, url) GA4 daily engagement row.
type EngageRow struct {
	WorkspaceID    string  `json:"workspace_id"`
	ConnectorID    string  `json:"connector_id"`
	AccountRef     string  `json:"account_ref"`
	ProviderKind   string  `json:"provider_kind"`
	PrecedenceRank int     `json:"precedence_rank"`
	ProviderGen    int64   `json:"provider_generation"`
	SyncEpoch      int64   `json:"sync_epoch"`
	MetricDate     string  `json:"metric_date"`
	URLHash        string  `json:"url_hash"`
	EngagedSession int64   `json:"engaged_sessions"`
	AvgDwellSec    float64 `json:"avg_dwell_sec"`
	Conversions    float64 `json:"conversions"`
}

// SyncCursor is the per-stream watermark with fencing.
type SyncCursor struct {
	ConnectorID  string `json:"connector_id"`
	StreamKey    string `json:"stream_key"`
	Datasource   string `json:"datasource_slug"`
	AccountRef   string `json:"account_ref"`
	WatermarkDay string `json:"watermark_date"`
	CursorToken  string `json:"cursor_token"`
	FencingToken int64  `json:"fencing_token"`
}

// TelemetryStore persists rows without SQL leakage.
type TelemetryStore interface {
	UpsertSearch(ctx context.Context, r SearchRow) error
	UpsertEngage(ctx context.Context, r EngageRow) error
	SaveCursor(ctx context.Context, c SyncCursor) error
}

// IsHex64 reports 64 lower-case hex digest shape.
func IsHex64(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, r := range s {
		isDigit := r >= '0' && r <= '9'
		isHex := r >= 'a' && r <= 'f'
		if !(isDigit || isHex) {
			return false
		}
	}
	return true
}

// IsValidDate reports YYYY-MM-DD calendar shape.
func IsValidDate(s string) bool {
	if len(s) != 10 {
		return false
	}
	if s[4] != '-' || s[7] != '-' {
		return false
	}
	for i, r := range s {
		if i == 4 || i == 7 {
			continue
		}
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// IsValidSource reports GSC, BING, or GA4.
func IsValidSource(s string) bool {
	return s == SourceGSC || s == SourceBing || s == SourceGA4
}

// IsValidProvider reports DIRECT or WINDSOR.
func IsValidProvider(p string) bool {
	return p == ProvDirect || p == ProvWindsor
}

// validateBase checks shared refs, rank, generation, and epoch.
func validateBase(
	ws string,
	conn string,
	rank int,
	gen int64,
	epoch int64,
) error {
	if strings.TrimSpace(ws) == "" || strings.TrimSpace(conn) == "" {
		return fmt.Errorf("refs: %w", ErrEmptyTelRef)
	}
	if rank < 0 {
		return fmt.Errorf("rank: %w", ErrInvalidRank)
	}
	if gen <= 0 {
		return fmt.Errorf("generation: %w", ErrInvalidGen)
	}
	if epoch <= 0 {
		return fmt.Errorf("epoch: %w", ErrInvalidEpoch)
	}
	return nil
}

// ValidateSearch enforces GSC/Bing partitioned row bounds.
func ValidateSearch(r SearchRow) error {
	if err := validateBase(
		r.WorkspaceID,
		r.ConnectorID,
		r.PrecedenceRank,
		r.ProviderGen,
		r.SyncEpoch,
	); err != nil {
		return err
	}
	if r.SourceKind != SourceGSC && r.SourceKind != SourceBing {
		return fmt.Errorf("source %q: %w", r.SourceKind, ErrInvalidSource)
	}
	if !IsValidProvider(r.ProviderKind) {
		return fmt.Errorf("provider: %w", ErrInvalidProv)
	}
	if len(r.AccountRef) > MaxAccountLen {
		return fmt.Errorf("account: %w", ErrInvalidMetric)
	}
	if !IsValidDate(r.MetricDate) {
		return fmt.Errorf("date: %w", ErrInvalidDate)
	}
	if !IsHex64(r.URLHash) {
		return fmt.Errorf("hash: %w", ErrInvalidHash)
	}
	if strings.TrimSpace(r.QueryNorm) == "" ||
		len(r.QueryNorm) > MaxQueryLen {
		return fmt.Errorf("query: %w", ErrInvalidMetric)
	}
	if r.Impressions < 0 || r.Clicks < 0 || r.Clicks > r.Impressions {
		return fmt.Errorf("clicks: %w", ErrInvalidMetric)
	}
	if r.CTR < 0 || r.CTR > 1 {
		return fmt.Errorf("ctr: %w", ErrInvalidMetric)
	}
	if r.AvgPosition < 0 {
		return fmt.Errorf("position: %w", ErrInvalidMetric)
	}
	return nil
}

// ValidateEngage enforces GA4 engagement row bounds.
func ValidateEngage(r EngageRow) error {
	if err := validateBase(
		r.WorkspaceID,
		r.ConnectorID,
		r.PrecedenceRank,
		r.ProviderGen,
		r.SyncEpoch,
	); err != nil {
		return err
	}
	if !IsValidProvider(r.ProviderKind) {
		return fmt.Errorf("provider: %w", ErrInvalidProv)
	}
	if len(r.AccountRef) > MaxAccountLen {
		return fmt.Errorf("account: %w", ErrInvalidMetric)
	}
	if !IsValidDate(r.MetricDate) {
		return fmt.Errorf("date: %w", ErrInvalidDate)
	}
	if !IsHex64(r.URLHash) {
		return fmt.Errorf("hash: %w", ErrInvalidHash)
	}
	if r.EngagedSession < 0 {
		return fmt.Errorf("sessions: %w", ErrInvalidMetric)
	}
	if r.AvgDwellSec < 0 {
		return fmt.Errorf("dwell: %w", ErrInvalidMetric)
	}
	if r.Conversions < 0 {
		return fmt.Errorf("conversions: %w", ErrInvalidMetric)
	}
	return nil
}

// ValidateCursor enforces per-stream watermark fencing.
func ValidateCursor(c SyncCursor) error {
	if strings.TrimSpace(c.ConnectorID) == "" ||
		strings.TrimSpace(c.StreamKey) == "" {
		return fmt.Errorf("refs: %w", ErrEmptyTelRef)
	}
	if len(c.StreamKey) > MaxStreamLen {
		return fmt.Errorf("stream: %w", ErrInvalidMetric)
	}
	if len(c.AccountRef) > MaxAccountLen {
		return fmt.Errorf("account: %w", ErrInvalidMetric)
	}
	if !IsValidDate(c.WatermarkDay) {
		return fmt.Errorf("date: %w", ErrInvalidDate)
	}
	if len(c.CursorToken) > MaxCursorLen {
		return fmt.Errorf("cursor: %w", ErrInvalidMetric)
	}
	if c.FencingToken <= 0 {
		return fmt.Errorf("fence: %w", ErrInvalidGen)
	}
	return nil
}

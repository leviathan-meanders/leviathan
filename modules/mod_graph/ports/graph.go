// Package ports defines public contracts and immutable DTOs for mod_graph.
package ports

import (
	"context"
	"fmt"
	"math"
	"strings"
)

// GraphError identifies a deterministic graph validation failure.
type GraphError string

// Error returns the human-readable validation failure message.
func (e GraphError) Error() string {
	return string(e)
}

// Deterministic graph sentinel errors enforced across mod_graph.
const (
	ErrEmptyGraphRef   GraphError = "graph refs must not be empty"
	ErrInvalidVtxKind  GraphError = "vertex kind must be DOCUMENT/ENTITY/TOPIC"
	ErrInvalidEdgeKind GraphError = "edge kind must be LINKS/MENTIONS/BELONGS"
	ErrInvalidSalience GraphError = "salience must be >= 0 finite"
	ErrInvalidWeight   GraphError = "weight must be 1e-4..100 finite"
	ErrSelfLoop        GraphError = "self loop edges forbidden"
	ErrInvalidDamping  GraphError = "damping must be 0.50..0.98"
	ErrInvalidIters    GraphError = "iters must be 0..50"
	ErrInvalidDriver   GraphError = "driver must be AGE_CYPHER/NATIVE_CSR"
	ErrInvalidCounts   GraphError = "vertex/edge counts must be >= 0"
)

// Tri-partite vertex and directed edge kinds from SPEC-06.
const (
	VertexDocument string = "DOCUMENT"
	VertexEntity   string = "ENTITY"
	VertexTopic    string = "TOPIC"
	EdgeLinksTo    string = "LINKS_TO"
	EdgeMentions   string = "MENTIONS"
	EdgeBelongsTo  string = "BELONGS_TO"
	DriverAge      string = "AGE_CYPHER"
	DriverNative   string = "NATIVE_CSR"
)

// Graph bounds from SPEC-06-ARCH-002.
const (
	MaxLabelLen  = 256
	MinWeight    = 0.0001
	MaxWeight    = 100.0
	MinDamping   = 0.50
	MaxDamping   = 0.98
	MaxIters     = 50
	MaxGraphIDLn = 128
)

// GraphVertex is one DOCUMENT, ENTITY, or TOPIC node.
type GraphVertex struct {
	VertexID    string  `json:"vertex_id"`
	WorkspaceID string  `json:"workspace_id"`
	Kind        string  `json:"vertex_kind"`
	ExternalRef string  `json:"external_ref"`
	LabelNorm   string  `json:"label_norm"`
	Salience    float64 `json:"salience"`
}

// GraphEdge is one directed weighted link between vertices.
type GraphEdge struct {
	SrcID  string  `json:"src_vertex_id"`
	DstID  string  `json:"dst_vertex_id"`
	Kind   string  `json:"edge_kind"`
	Weight float64 `json:"weight"`
}

// GraphSnapshot records one CSR/PageRank build with driver used.
type GraphSnapshot struct {
	SnapshotID    string  `json:"snapshot_id"`
	WorkspaceID   string  `json:"workspace_id"`
	DriverUsed    string  `json:"driver_used"`
	VertexCount   int     `json:"vertex_count"`
	EdgeCount     int     `json:"edge_count"`
	Damping       float64 `json:"damping_factor"`
	ConvergedIter int     `json:"converged_iters"`
}

// GraphPort isolates AGE and native CSR drivers behind DTOs.
type GraphPort interface {
	UpsertVertex(ctx context.Context, v GraphVertex) error
	UpsertEdge(ctx context.Context, e GraphEdge) error
	LoadVertex(ctx context.Context, id string) (GraphVertex, error)
}

// IsValidVertexKind reports DOCUMENT, ENTITY, or TOPIC.
func IsValidVertexKind(k string) bool {
	return k == VertexDocument || k == VertexEntity || k == VertexTopic
}

// IsValidEdgeKind reports LINKS_TO, MENTIONS, or BELONGS_TO.
func IsValidEdgeKind(k string) bool {
	return k == EdgeLinksTo || k == EdgeMentions || k == EdgeBelongsTo
}

// IsValidDriver reports AGE_CYPHER or NATIVE_CSR.
func IsValidDriver(d string) bool {
	return d == DriverAge || d == DriverNative
}

// isFinite reports non-NaN non-Inf floats for MISRA guards.
func isFinite(f float64) bool {
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}

// ValidateVertex enforces kind, label, and salience bounds.
func ValidateVertex(v GraphVertex) error {
	if strings.TrimSpace(v.VertexID) == "" ||
		strings.TrimSpace(v.WorkspaceID) == "" ||
		strings.TrimSpace(v.ExternalRef) == "" {
		return fmt.Errorf("refs: %w", ErrEmptyGraphRef)
	}
	if len(v.VertexID) > MaxGraphIDLn {
		return fmt.Errorf("vertex id: %w", ErrEmptyGraphRef)
	}
	if !IsValidVertexKind(v.Kind) {
		return fmt.Errorf("kind %q: %w", v.Kind, ErrInvalidVtxKind)
	}
	if strings.TrimSpace(v.LabelNorm) == "" ||
		len(v.LabelNorm) > MaxLabelLen {
		return fmt.Errorf("label: %w", ErrEmptyGraphRef)
	}
	if v.Salience < 0 || !isFinite(v.Salience) {
		return fmt.Errorf("salience: %w", ErrInvalidSalience)
	}
	return nil
}

// ValidateEdge enforces kind, anti-self-loop, and weight clamp.
func ValidateEdge(e GraphEdge) error {
	if strings.TrimSpace(e.SrcID) == "" ||
		strings.TrimSpace(e.DstID) == "" {
		return fmt.Errorf("refs: %w", ErrEmptyGraphRef)
	}
	if e.SrcID == e.DstID {
		return fmt.Errorf("loop: %w", ErrSelfLoop)
	}
	if !IsValidEdgeKind(e.Kind) {
		return fmt.Errorf("kind %q: %w", e.Kind, ErrInvalidEdgeKind)
	}
	if e.Weight < MinWeight || e.Weight > MaxWeight || !isFinite(e.Weight) {
		return fmt.Errorf("weight: %w", ErrInvalidWeight)
	}
	return nil
}

// ValidateSnapshot enforces driver, counts, damping, and iters.
func ValidateSnapshot(s GraphSnapshot) error {
	if strings.TrimSpace(s.SnapshotID) == "" ||
		strings.TrimSpace(s.WorkspaceID) == "" {
		return fmt.Errorf("refs: %w", ErrEmptyGraphRef)
	}
	if !IsValidDriver(s.DriverUsed) {
		return fmt.Errorf("driver: %w", ErrInvalidDriver)
	}
	if s.VertexCount < 0 || s.EdgeCount < 0 {
		return fmt.Errorf("counts: %w", ErrInvalidCounts)
	}
	if s.Damping < MinDamping || s.Damping > MaxDamping ||
		!isFinite(s.Damping) {
		return fmt.Errorf("damping: %w", ErrInvalidDamping)
	}
	if s.ConvergedIter < 0 || s.ConvergedIter > MaxIters {
		return fmt.Errorf("iters: %w", ErrInvalidIters)
	}
	return nil
}

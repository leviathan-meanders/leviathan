package ports_test

import (
	"math"
	"strings"
	"testing"

	"github.com/thulaen/leviathan/modules/mod_graph/ports"
)

func validVertex() ports.GraphVertex {
	return ports.GraphVertex{
		VertexID:    "v-doc-001",
		WorkspaceID: "ws-001",
		Kind:        ports.VertexDocument,
		ExternalRef: "doc-001",
		LabelNorm:   "levi jeans",
		Salience:    0.85,
	}
}

func validEdge() ports.GraphEdge {
	return ports.GraphEdge{
		SrcID:  "v-doc-001",
		DstID:  "v-doc-002",
		Kind:   ports.EdgeLinksTo,
		Weight: 1.4,
	}
}

func validSnapshot() ports.GraphSnapshot {
	return ports.GraphSnapshot{
		SnapshotID:    "snap-001",
		WorkspaceID:   "ws-001",
		DriverUsed:    ports.DriverNative,
		VertexCount:   100,
		EdgeCount:     250,
		Damping:       0.85,
		ConvergedIter: 32,
	}
}

func TestGraphErrorMessage(t *testing.T) {
	t.Parallel()
	if got := ports.ErrInvalidVtxKind.Error(); got == "" {
		t.Fatal("GraphError.Error() returned empty string")
	}
}

func TestIsValidKinds(t *testing.T) {
	t.Parallel()
	if !ports.IsValidVertexKind(ports.VertexDocument) {
		t.Fatal("DOCUMENT must be valid")
	}
	if !ports.IsValidVertexKind(ports.VertexEntity) {
		t.Fatal("ENTITY must be valid")
	}
	if !ports.IsValidVertexKind(ports.VertexTopic) {
		t.Fatal("TOPIC must be valid")
	}
	if ports.IsValidVertexKind("BOGUS") {
		t.Fatal("bogus vertex must be invalid")
	}
	if !ports.IsValidEdgeKind(ports.EdgeLinksTo) {
		t.Fatal("LINKS_TO must be valid")
	}
	if !ports.IsValidEdgeKind(ports.EdgeMentions) {
		t.Fatal("MENTIONS must be valid")
	}
	if !ports.IsValidEdgeKind(ports.EdgeBelongsTo) {
		t.Fatal("BELONGS_TO must be valid")
	}
	if ports.IsValidEdgeKind("BOGUS") {
		t.Fatal("bogus edge must be invalid")
	}
	if !ports.IsValidDriver(ports.DriverAge) {
		t.Fatal("AGE_CYPHER must be valid")
	}
	if !ports.IsValidDriver(ports.DriverNative) {
		t.Fatal("NATIVE_CSR must be valid")
	}
	if ports.IsValidDriver("BOGUS") {
		t.Fatal("bogus driver must be invalid")
	}
}

func TestValidateVertex(t *testing.T) {
	t.Parallel()
	if err := ports.ValidateVertex(validVertex()); err != nil {
		t.Fatalf("valid vertex error = %v", err)
	}
	cases := []struct {
		name   string
		mutate func(*ports.GraphVertex)
	}{
		{"empty_refs", func(v *ports.GraphVertex) { v.VertexID = " " }},
		{"long_id", func(v *ports.GraphVertex) {
			v.VertexID = strings.Repeat("v", 129)
		}},
		{"bad_kind", func(v *ports.GraphVertex) { v.Kind = "BOGUS" }},
		{"empty_label", func(v *ports.GraphVertex) { v.LabelNorm = "" }},
		{"long_label", func(v *ports.GraphVertex) {
			v.LabelNorm = strings.Repeat("l", 257)
		}},
		{"neg_salience", func(v *ports.GraphVertex) { v.Salience = -0.1 }},
		{"nan_salience", func(v *ports.GraphVertex) {
			v.Salience = math.NaN()
		}},
		{"inf_salience", func(v *ports.GraphVertex) {
			v.Salience = math.Inf(1)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			v := validVertex()
			tc.mutate(&v)
			if err := ports.ValidateVertex(v); err == nil {
				t.Fatalf("%s expected error", tc.name)
			}
		})
	}
}

func TestValidateEdge(t *testing.T) {
	t.Parallel()
	if err := ports.ValidateEdge(validEdge()); err != nil {
		t.Fatalf("valid edge error = %v", err)
	}
	if err := ports.ValidateEdge(ports.GraphEdge{
		SrcID: "a", DstID: "b", Kind: ports.EdgeMentions, Weight: 0.0001,
	}); err != nil {
		t.Fatalf("min weight error = %v", err)
	}
	cases := []struct {
		name   string
		mutate func(*ports.GraphEdge)
	}{
		{"empty_refs", func(e *ports.GraphEdge) { e.SrcID = "" }},
		{"self_loop", func(e *ports.GraphEdge) { e.DstID = e.SrcID }},
		{"bad_kind", func(e *ports.GraphEdge) { e.Kind = "BOGUS" }},
		{"low_weight", func(e *ports.GraphEdge) { e.Weight = 0.00001 }},
		{"high_weight", func(e *ports.GraphEdge) { e.Weight = 101 }},
		{"nan_weight", func(e *ports.GraphEdge) {
			e.Weight = math.NaN()
		}},
		{"inf_weight", func(e *ports.GraphEdge) {
			e.Weight = math.Inf(1)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			e := validEdge()
			tc.mutate(&e)
			if err := ports.ValidateEdge(e); err == nil {
				t.Fatalf("%s expected error", tc.name)
			}
		})
	}
}

func TestValidateSnapshot(t *testing.T) {
	t.Parallel()
	if err := ports.ValidateSnapshot(validSnapshot()); err != nil {
		t.Fatalf("valid snapshot error = %v", err)
	}
	age := validSnapshot()
	age.DriverUsed = ports.DriverAge
	if err := ports.ValidateSnapshot(age); err != nil {
		t.Fatalf("age snapshot error = %v", err)
	}
	cases := []struct {
		name   string
		mutate func(*ports.GraphSnapshot)
	}{
		{"empty_refs", func(s *ports.GraphSnapshot) { s.SnapshotID = "" }},
		{"bad_driver", func(s *ports.GraphSnapshot) { s.DriverUsed = "X" }},
		{"neg_counts", func(s *ports.GraphSnapshot) { s.VertexCount = -1 }},
		{"low_damping", func(s *ports.GraphSnapshot) { s.Damping = 0.1 }},
		{"high_damping", func(s *ports.GraphSnapshot) { s.Damping = 0.99 }},
		{"nan_damping", func(s *ports.GraphSnapshot) {
			s.Damping = math.NaN()
		}},
		{"bad_iters", func(s *ports.GraphSnapshot) { s.ConvergedIter = 51 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := validSnapshot()
			tc.mutate(&s)
			if err := ports.ValidateSnapshot(s); err == nil {
				t.Fatalf("%s expected error", tc.name)
			}
		})
	}
}

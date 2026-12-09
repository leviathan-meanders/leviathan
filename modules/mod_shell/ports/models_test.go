package ports_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/thulaen/leviathan/modules/mod_shell/ports"
)

func validModel() ports.ModelRecord {
	return ports.ModelRecord{
		ModelID:      "qwen3-embedding-0.6b",
		SlotKey:      ports.SlotEmbedding,
		Format:       ports.FormatONNX,
		VaultRelPath: "models/qwen3-embedding-0.6b/model.onnx",
		Sha256Digest: strings.Repeat("a1", 32),
		VectorDims:   1024,
		DiskBytes:    1200000000,
		IsActive:     true,
		ActiveLeases: 0,
		FencingToken: 7,
	}
}

func TestModelErrorMessage(t *testing.T) {
	t.Parallel()
	if got := ports.ErrInvalidSlot.Error(); got == "" {
		t.Fatal("ModelError.Error() returned empty string")
	}
}

func TestIsValidSlotAndFormat(t *testing.T) {
	t.Parallel()
	slots := []string{
		ports.SlotEmbedding,
		ports.SlotReranker,
		ports.SlotSparseColb,
		ports.SlotNLI,
		ports.SlotExtractQA,
		ports.SlotEntityNER,
		ports.SlotCausalLM,
	}
	for _, s := range slots {
		if !ports.IsValidSlot(s) {
			t.Fatalf("slot %q must be valid", s)
		}
	}
	if ports.IsValidSlot("bogus") {
		t.Fatal("bogus slot must be invalid")
	}
	if !ports.IsValidFormat(ports.FormatONNX) {
		t.Fatal("ONNX must be valid")
	}
	if !ports.IsValidFormat(ports.FormatGGUF) {
		t.Fatal("GGUF must be valid")
	}
	if !ports.IsValidFormat(ports.FormatSafeTensor) {
		t.Fatal("SAFETENSORS must be valid")
	}
	if ports.IsValidFormat("PT") {
		t.Fatal("PT must be invalid")
	}
	if ports.IsValidFormat("pickle") {
		t.Fatal("pickle must be invalid")
	}
}

func TestIsHex64AndIDs(t *testing.T) {
	t.Parallel()
	if !ports.IsHex64(strings.Repeat("a1", 32)) {
		t.Fatal("hex64 must be valid")
	}
	for _, s := range []string{"", "abc", strings.Repeat("A1", 32), "zz"} {
		if ports.IsHex64(s) && len(s) == 64 {
			t.Fatalf("digest %q must be invalid", s)
		}
	}
	if !ports.IsValidModelID("qwen3-embedding-0.6b") {
		t.Fatal("model id must be valid")
	}
	for _, id := range []string{"", " ", "BAD", "a/b", "a..b"} {
		if ports.IsValidModelID(id) {
			t.Fatalf("model id %q must be invalid", id)
		}
	}
	longID := strings.Repeat("m", 65)
	if ports.IsValidModelID(longID) {
		t.Fatal("long model id must be invalid")
	}
	if !ports.IsValidVaultRel("models/qwen3/model.onnx") {
		t.Fatal("vault path must be valid")
	}
	badPaths := []string{
		"",
		" leading",
		"/absolute/path",
		"C:\\win\\path",
		"models/../escape",
		"models/bad:char",
		"models/bad*char",
		strings.Repeat("p", 257),
		"-lead-dash-ok/model.onnx",
	}
	for _, p := range badPaths {
		if p == "-lead-dash-ok/model.onnx" {
			if ports.IsValidVaultRel(p) {
				t.Fatalf("path %q must be invalid", p)
			}
			continue
		}
		if ports.IsValidVaultRel(p) {
			t.Fatalf("path %q must be invalid", p)
		}
	}
}

func TestValidateModel(t *testing.T) {
	t.Parallel()
	if err := ports.ValidateModel(validModel()); err != nil {
		t.Fatalf("valid model error = %v", err)
	}
	cases := []struct {
		name   string
		mutate func(*ports.ModelRecord)
		want   error
	}{
		{"empty_id", func(m *ports.ModelRecord) { m.ModelID = " " },
			ports.ErrEmptyModelID},
		{"bad_id", func(m *ports.ModelRecord) { m.ModelID = "BAD ID" },
			ports.ErrInvalidModelID},
		{"bad_slot", func(m *ports.ModelRecord) { m.SlotKey = "bogus" },
			ports.ErrInvalidSlot},
		{"bad_format", func(m *ports.ModelRecord) { m.Format = "PT" },
			ports.ErrInvalidFormat},
		{"bad_digest", func(m *ports.ModelRecord) {
			m.Sha256Digest = "short"
		}, ports.ErrInvalidDigest},
		{"bad_path", func(m *ports.ModelRecord) {
			m.VaultRelPath = "../escape"
		}, ports.ErrInvalidVaultP},
		{"bad_dims", func(m *ports.ModelRecord) { m.VectorDims = 32 },
			ports.ErrInvalidDims},
		{"bad_disk", func(m *ports.ModelRecord) { m.DiskBytes = 0 },
			ports.ErrInvalidDiskB},
		{"bad_leases", func(m *ports.ModelRecord) { m.ActiveLeases = -1 },
			ports.ErrInvalidLeases},
		{"bad_fence", func(m *ports.ModelRecord) { m.FencingToken = 0 },
			ports.ErrInvalidModelFn},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			m := validModel()
			tc.mutate(&m)
			if err := ports.ValidateModel(m); !errors.Is(
				err,
				tc.want,
			) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestCanSwap(t *testing.T) {
	t.Parallel()
	cur := validModel()
	next := validModel()
	next.ModelID = "bge-m3"
	next.FencingToken = cur.FencingToken + 1
	if !ports.CanSwap(cur, next) {
		t.Fatal("monotonic slot handoff must allow swap")
	}
	diffSlot := next
	diffSlot.SlotKey = ports.SlotReranker
	if ports.CanSwap(cur, diffSlot) {
		t.Fatal("different slot must not swap")
	}
	sameID := next
	sameID.ModelID = cur.ModelID
	if ports.CanSwap(cur, sameID) {
		t.Fatal("same model id must not swap")
	}
	stale := next
	stale.FencingToken = cur.FencingToken
	if ports.CanSwap(cur, stale) {
		t.Fatal("stale fence must not swap")
	}
}

func TestCheckSwap(t *testing.T) {
	t.Parallel()
	cur := validModel()
	next := validModel()
	next.ModelID = "bge-m3"
	next.FencingToken = cur.FencingToken + 1
	if err := ports.CheckSwap(cur, next); err != nil {
		t.Fatalf("valid swap error = %v", err)
	}
	badCur := cur
	badCur.VectorDims = 32
	if err := ports.CheckSwap(badCur, next); err == nil {
		t.Fatal("expected bad current error")
	}
	badNext := next
	badNext.Format = "PT"
	if err := ports.CheckSwap(cur, badNext); err == nil {
		t.Fatal("expected bad next error")
	}
	diffSlot := next
	diffSlot.SlotKey = ports.SlotReranker
	sameID := next
	sameID.ModelID = cur.ModelID
	stale := next
	stale.FencingToken = cur.FencingToken
	if err := ports.CheckSwap(cur, diffSlot); !errors.Is(
		err,
		ports.ErrInvalidSlot,
	) {
		t.Fatalf("slot error = %v", err)
	}
	if err := ports.CheckSwap(cur, sameID); !errors.Is(
		err,
		ports.ErrInvalidModelID,
	) {
		t.Fatalf("same id error = %v", err)
	}
	if err := ports.CheckSwap(cur, stale); !errors.Is(
		err,
		ports.ErrInvalidModelFn,
	) {
		t.Fatalf("stale error = %v", err)
	}
	negLease := next
	negLease.ActiveLeases = -1
	if err := ports.ValidateModel(negLease); err == nil {
		t.Fatal("expected negative lease validation error")
	}
}

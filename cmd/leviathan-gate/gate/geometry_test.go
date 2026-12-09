package gate_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/thulaen/leviathan/cmd/leviathan-gate/gate"
)

func writeTemp(t *testing.T, name string, data string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatalf("write error = %v", err)
	}
	return path
}

func TestHasBOMAndCRLF(t *testing.T) {
	t.Parallel()
	if gate.HasBOM([]byte("hi")) {
		t.Fatal("short must not be BOM")
	}
	if !gate.HasBOM([]byte{0xEF, 0xBB, 0xBF, 'h', 'i'}) {
		t.Fatal("BOM prefix must report true")
	}
	if gate.HasCRLF([]byte("a\nb\n")) {
		t.Fatal("LF only must not report CRLF")
	}
	if !gate.HasCRLF([]byte("a\r\nb\n")) {
		t.Fatal("CRLF must report true")
	}
}

func TestValidateGeometryMarkdown(t *testing.T) {
	t.Parallel()
	if err := gate.ValidateGeometry("x.md", []byte("# Hi\n")); err != nil {
		t.Fatalf("md valid error = %v", err)
	}
	longLine := strings.Repeat("m", 200)
	if err := gate.ValidateGeometry("x.md", []byte(longLine+"\n")); err != nil {
		t.Fatalf("md long line must pass, got %v", err)
	}
	bom := []byte{0xEF, 0xBB, 0xBF}
	if err := gate.ValidateGeometry("x.md", bom); err == nil {
		t.Fatal("expected md BOM error")
	}
	if err := gate.ValidateGeometry("x.md", []byte("a\r\n")); err == nil {
		t.Fatal("expected md CRLF error")
	}
}

func TestValidateGeometryCode(t *testing.T) {
	t.Parallel()
	if err := gate.ValidateGeometry("a.go", []byte("package p\n")); err != nil {
		t.Fatalf("valid code error = %v", err)
	}
	bom := []byte{0xEF, 0xBB, 0xBF}
	if err := gate.ValidateGeometry("a.go", bom); err == nil {
		t.Fatal("expected BOM error")
	}
	if err := gate.ValidateGeometry("a.go", []byte("a\r\n")); err == nil {
		t.Fatal("expected CRLF error")
	}
	big := strings.Repeat("x\n", 401)
	if err := gate.ValidateGeometry("a.go", []byte(big)); err == nil {
		t.Fatal("expected too many lines error")
	}
	wide := strings.Repeat("y", 81) + "\n"
	if err := gate.ValidateGeometry("a.go", []byte(wide)); err == nil {
		t.Fatal("expected long line error")
	}
	suppress := []byte("//no" + "lint\n")
	if err := gate.ValidateGeometry("a.go", suppress); err == nil {
		t.Fatal("expected suppression error")
	}
}

func TestValidateFile(t *testing.T) {
	t.Parallel()
	path := writeTemp(t, "ok.go", "package p\n")
	if err := gate.ValidateFile(path); err != nil {
		t.Fatalf("valid file error = %v", err)
	}
	missing := filepath.Join(t.TempDir(), "nope.go")
	if err := gate.ValidateFile(missing); err == nil {
		t.Fatal("expected missing file error")
	}
}

package output

import (
	"os"
	"path/filepath"
	"testing"
)

func make2(t *testing.T, name, content string) string {
	t.Helper()
	dir := t.TempDir()
	d := New(dir)
	for _, err := range []error{d.Write("a/"+name, []byte(content)), d.Link("a/link", name), d.Close()} {
		if err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestDirKeepsOnlyWhatWasWritten(t *testing.T) {
	dir := make2(t, "one", "1")
	if err := os.WriteFile(filepath.Join(dir, "a/old"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	d := New(dir)
	d.Keep("a/one")
	if err := d.Write("a/link", []byte("no link any more")); err != nil {
		t.Fatal(err)
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	if names, err := list(dir); err != nil || len(names) != 2 {
		t.Errorf("%v (%v)", names, err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "a/one")); string(b) != "1" {
		t.Errorf("writing over a link changed its target: %q", b)
	}
}

func TestSame(t *testing.T) {
	a := make2(t, "one", "1")
	if err := Same(a, make2(t, "one", "1")); err != nil {
		t.Error(err)
	}
	if Same(a, make2(t, "one", "2")) == nil || Same(a, make2(t, "two", "1")) == nil {
		t.Error("a difference went unnoticed")
	}
}

func TestManifest(t *testing.T) {
	dir := make2(t, "one", "1")
	m := Manifest{"a/one": {SHA256: Hash([]byte("1")), Sample: []float64{.5, 1}}}
	b, err := m.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	if m, err = ReadManifest(filepath.Join(dir, "manifest.json")); err != nil {
		t.Fatal(err)
	}
	if err := m.Check(dir, map[string][]float64{"a/one": {.501, 1}}, .01); err != nil {
		t.Error(err)
	}
	if m.Check(dir, map[string][]float64{"a/one": {.6, 1}}, .01) == nil {
		t.Error("another source went unnoticed")
	}
	if m.Check(dir, map[string][]float64{"a/one": {.5, 1}, "a/two": {1}}, .01) == nil {
		t.Error("a missing file went unnoticed")
	}
	if err := os.WriteFile(filepath.Join(dir, "a/one"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if m.Check(dir, map[string][]float64{"a/one": {.5, 1}}, .01) == nil {
		t.Error("a change by hand went unnoticed")
	}
}

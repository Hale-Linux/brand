// Package output writes generated files and remembers what they were made from, so that a check can
// tell whether the files in the repository still belong to the program and the tokens.
package output

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
)

// Dir collects the files of one directory. Files that nobody wrote are deleted by Close.
type Dir struct {
	path string
	seen map[string]bool
}

// New starts a directory.
func New(path string) *Dir { return &Dir{path, map[string]bool{}} }

// Write stores a file, if its content changed.
func (d *Dir) Write(name string, data []byte) error {
	d.seen[filepath.Clean(name)] = true
	path := filepath.Join(d.path, name)
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, data) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	_ = os.Remove(path) // it may be a link
	return os.WriteFile(path, data, 0o644)
}

// Link stores a relative symbolic link in the same directory as its target.
func (d *Dir) Link(name, target string) error {
	d.seen[filepath.Clean(name)] = true
	path := filepath.Join(d.path, name)
	if old, err := os.Readlink(path); err == nil && old == target {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.RemoveAll(path); err != nil {
		return err
	}
	return os.Symlink(target, path)
}

// Keep marks a file as wanted without writing it.
func (d *Dir) Keep(name string) { d.seen[filepath.Clean(name)] = true }

// Close removes files left over from an earlier run.
func (d *Dir) Close() error {
	names, err := list(d.path)
	if err != nil {
		return err
	}
	for _, n := range names {
		if !d.seen[n] {
			if err := os.Remove(filepath.Join(d.path, n)); err != nil {
				return err
			}
		}
	}
	return nil
}

func list(root string) (names []string, err error) {
	err = filepath.WalkDir(root, func(p string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		rel, err := filepath.Rel(root, p)
		names = append(names, rel)
		return err
	})
	return names, err
}

// Same compares two directories, links included, and names the first differences.
func Same(want, got string) error {
	a, err := list(want)
	if err != nil {
		return err
	}
	b, err := list(got)
	if err != nil {
		return err
	}
	for _, n := range a {
		if !slices.Contains(b, n) {
			return fmt.Errorf("%s is missing", n)
		}
		x, y := filepath.Join(want, n), filepath.Join(got, n)
		tx, errX := os.Readlink(x)
		ty, errY := os.Readlink(y)
		if (errX == nil) != (errY == nil) || tx != ty {
			return fmt.Errorf("%s should be a link to %q, is %q", n, tx, ty)
		}
		if errX == nil {
			continue
		}
		p, err := os.ReadFile(x)
		if err != nil {
			return err
		}
		q, err := os.ReadFile(y)
		if err != nil {
			return err
		}
		if !bytes.Equal(p, q) {
			return fmt.Errorf("%s is out of date", n)
		}
	}
	for _, n := range b {
		if !slices.Contains(a, n) {
			return fmt.Errorf("%s is left over", n)
		}
	}
	return nil
}

// Entry describes an encoded file: its own hash, and numbers taken from what was encoded.
type Entry struct {
	SHA256 string    `json:"sha256"`
	Sample []float64 `json:"sample"`
}

// Hash is the hash an Entry holds.
func Hash(data []byte) string {
	s := sha256.Sum256(data)
	return hex.EncodeToString(s[:])
}

// Manifest maps file names to entries.
type Manifest map[string]Entry

// Encode writes the manifest in a stable form.
func (m Manifest) Encode() ([]byte, error) {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetIndent("", " ")
	err := e.Encode(m)
	return b.Bytes(), err
}

// ReadManifest reads what Encode wrote.
func ReadManifest(path string) (m Manifest, err error) {
	b, err := os.ReadFile(path)
	if err == nil {
		err = json.Unmarshal(b, &m)
	}
	return m, err
}

// Check compares the files in dir and freshly computed samples with the manifest. The encoders are
// not needed for that. Samples may differ by a hair between processors.
func (m Manifest) Check(dir string, samples map[string][]float64, tolerance float64) error {
	for name, want := range samples {
		e, ok := m[name]
		if !ok {
			return fmt.Errorf("%s is not in the manifest", name)
		}
		if !slices.EqualFunc(e.Sample, want, func(a, b float64) bool { return math.Abs(a-b) <= tolerance }) {
			return fmt.Errorf("%s was made by an older version of the generator or with other colours", name)
		}
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		if Hash(data) != e.SHA256 {
			return fmt.Errorf("%s was changed by hand", name)
		}
	}
	if len(m) != len(samples) {
		return fmt.Errorf("the manifest has %d files, there should be %d", len(m), len(samples))
	}
	return nil
}

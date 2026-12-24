package icons

import (
	"bufio"
	"compress/gzip"
	"encoding/xml"
	"image/png"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Hale-Linux/brand/draw"
)

func load(t *testing.T) (map[string][]part, map[string]name) {
	t.Helper()
	d, err := drawings()
	if err != nil {
		t.Fatal(err)
	}
	n, err := names(d)
	if err != nil {
		t.Fatal(err)
	}
	return d, n
}

// Lines must not be cut off at the border, not even with the heavy pen of the smallest size.
func TestDrawingsStayInside(t *testing.T) {
	all, _ := load(t)
	for n, parts := range all {
		for _, p := range parts {
			lo, hi, ok := draw.MustParse(p.d).Bounds()
			edge := 0.0
			if !roles[p.kind].filled {
				edge = sizes[0].line * 24 / float64(sizes[0].px) / 2
			}
			if !ok || lo.X-edge < 0 || lo.Y-edge < 0 || hi.X+edge > 24 || hi.Y+edge > 24 {
				t.Errorf("%s reaches from %.2f,%.2f to %.2f,%.2f", n, lo.X-edge, lo.Y-edge, hi.X+edge, hi.Y+edge)
			}
		}
	}
}

func TestEveryDrawingIsUsed(t *testing.T) {
	all, list := load(t)
	used := map[string]bool{"battery": true, "battery-charging": true}
	for _, e := range list {
		used[e.drawing] = true
	}
	for n := range all {
		if !used[n] {
			t.Errorf("nothing shows %s", n)
		}
	}
}

// Colours may only come from the scheme; the style sheet is what KDE replaces.
func TestFilesFollowTheScheme(t *testing.T) {
	all, _ := load(t)
	for _, theme := range Themes() {
		for n, parts := range all {
			for _, s := range sizes {
				doc := string(theme.svg(parts, s))
				if err := xml.Unmarshal([]byte(doc), new(struct{ XMLName xml.Name })); err != nil {
					t.Fatalf("%s: %v", n, err)
				}
				_, body, ok := strings.Cut(doc, "</style>")
				if !ok || !strings.Contains(doc, `id="current-color-scheme"`) || strings.Contains(body, "#") {
					t.Fatalf("%s does not take its colours from the scheme: %s", n, doc)
				}
			}
		}
	}
}

func readLines(t *testing.T, path string) []string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var r io.Reader = f
	if strings.HasSuffix(path, ".gz") {
		if r, err = gzip.NewReader(f); err != nil {
			t.Fatal(err)
		}
	}
	var out []string
	for s := bufio.NewScanner(r); s.Scan(); {
		if l := strings.TrimSpace(s.Text()); l != "" && l[0] != '#' {
			out = append(out, l)
		}
	}
	return out
}

func found(list map[string]name, n string) string {
	return find(func(n string) bool { _, ok := list[n]; return ok }, n)
}

// Whoever draws a program gives it a face; ours would hide it. Not even a shorter name may answer.
func TestProgramsKeepTheirIcons(t *testing.T) {
	_, all := load(t)
	hale, lines := split(all)
	breeze := readLines(t, "testdata/breeze-6.33.txt.gz")
	shipped := readLines(t, "testdata/own-icons.txt")
	count := 0
	for n, e := range all {
		if !e.line {
			continue
		}
		count++
		if f := found(hale, n); f != "" {
			t.Errorf("%s would show %s of Hale", n, f)
		}
		if lines[n].drawing == "" {
			t.Errorf("Hale-line does not draw %s", n)
		}
		// Somebody has to have an icon for it.
		if has, own := slices.Contains(breeze, n), slices.Contains(shipped, n); has == own {
			t.Errorf("%s: in Breeze %v, in own-icons.txt %v; it has to be in one of them", n, has, own)
		}
	}
	if count == 0 {
		t.Error("no program of other people is known")
	}
	for _, n := range []string{"org.halelinux.Installer", "org.halelinux.center", "org.halelinux.Memo", "memo", "hale", "folder", "applications-other"} {
		if _, ok := hale[n]; !ok {
			t.Errorf("%s is Hale's own and missing", n)
		}
	}
}

// Hale-line comes first when it is chosen: what it answers for must be what was meant.
func TestLinesHideNothingOfHale(t *testing.T) {
	_, all := load(t)
	hale, lines := split(all)
	for n, e := range hale {
		// Left to what it inherits, Breeze would answer for the names that end in -symbolic.
		if lines[n].drawing != e.drawing {
			t.Errorf("Hale-line shows %s for %s", lines[n].drawing, n)
		}
	}
	for n, e := range lines {
		if lines[e.first].drawing != e.drawing {
			t.Errorf("%s links to %s, which Hale-line does not have", n, e.first)
		}
	}
	for n, e := range hale {
		if hale[e.first].drawing != e.drawing {
			t.Errorf("%s links to %s, which Hale does not have", n, e.first)
		}
	}
}

// Every size and scale that index.theme names is there, every link leads to a file, and a theme does
// not name a directory twice.
func TestFilesAreWhereTheIndexSays(t *testing.T) {
	dir := t.TempDir()
	if err := Generate(dir); err != nil {
		t.Fatal(err)
	}
	for _, theme := range Themes() {
		root := filepath.Join(dir, theme.Name)
		b, err := os.ReadFile(filepath.Join(root, "index.theme"))
		if err != nil {
			t.Fatal(err)
		}
		dirs := map[string]bool{}
		for _, l := range strings.Split(string(b), "\n") {
			key, v, _ := strings.Cut(l, "=")
			if key != "Directories" && key != "ScaledDirectories" {
				continue
			}
			for _, d := range strings.Split(v, ",") {
				if dirs[d] {
					t.Errorf("%s names %s twice", theme.Name, d)
				}
				dirs[d] = true
				files, err := os.ReadDir(filepath.Join(root, d))
				if err != nil || len(files) == 0 {
					t.Errorf("%s: %s is empty: %v", theme.Name, d, err)
				}
				for _, f := range files {
					if i, err := os.Stat(filepath.Join(root, d, f.Name())); err != nil || i.Size() == 0 {
						t.Errorf("%s: %s/%s leads nowhere", theme.Name, d, f.Name())
					}
				}
			}
		}
		if len(dirs) == 0 || len(dirs)%(3*len(sizes)) != 0 {
			t.Errorf("%s has %d directories", theme.Name, len(dirs))
		}
	}
}

// Everything the parts of Plasma ask for is either drawn here or knowingly left to Breeze.
// testdata/asked.txt holds the names found in the sources of Plasma 6.8.4.
func TestPlasmaGetsItsIcons(t *testing.T) {
	_, list := load(t)
	hale, _ := split(list)
	left := readLines(t, "testdata/left-to-breeze.txt")
	for _, n := range readLines(t, "testdata/asked.txt") {
		has, meant := found(hale, n) != "" || list[n].line, slices.Contains(left, n)
		if !has && !meant {
			t.Errorf("%s is asked for and not drawn", n)
		}
		if has && meant {
			t.Errorf("%s is drawn now; remove it from left-to-breeze.txt", n)
		}
	}
}

// A name of ours also answers for longer names that only Breeze has: edit-copy hides Breeze's
// edit-copy-path. testdata/hidden.txt lists the reviewed ones.
func TestHiddenNamesAreReviewed(t *testing.T) {
	_, list := load(t)
	hidden := map[string]bool{}
	for _, n := range readLines(t, "testdata/breeze-6.33.txt.gz") {
		if f := found(list, n); f != "" && f != n {
			hidden[n] = true
		}
	}
	known := readLines(t, "testdata/hidden.txt")
	if os.Getenv("UPDATE") != "" {
		b := []byte("# Names of Breeze 6.33 that a shorter name of Hale answers for. UPDATE=1 go test rewrites this list.\n" + strings.Join(slices.Sorted(maps.Keys(hidden)), "\n") + "\n")
		if err := os.WriteFile("testdata/hidden.txt", b, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	for _, n := range known {
		if !hidden[n] {
			t.Errorf("%s is not hidden any more", n)
		}
		delete(hidden, n)
	}
	for _, n := range slices.Sorted(maps.Keys(hidden)) {
		t.Errorf("%s would now show %s; draw it, or add it to hidden.txt if that is right", n, found(list, n))
	}
}

func TestBraces(t *testing.T) {
	if got := strings.Join(braces("a-{b,c}-{d,e}"), " "); got != "a-b-d a-b-e a-c-d a-c-e" {
		t.Error(got)
	}
}

func TestMistakesInTheTables(t *testing.T) {
	for _, l := range []string{"x", "x = q M1 1h2", "x = s M1", "x = on nothing", "x = s 5 5"} {
		if read(map[string][]part{}, l) == nil {
			t.Errorf("%q was accepted", l)
		}
	}
}

func TestSheetsAreUpToDate(t *testing.T) {
	for _, theme := range Themes() {
		f, err := os.Open("../../sheets/icons-" + theme.Name + ".png")
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		old, err := png.Decode(f)
		if err != nil {
			t.Fatal(err)
		}
		now, err := theme.Sheet()
		if err != nil {
			t.Fatal(err)
		}
		if old.Bounds() != now.Bounds() {
			t.Fatalf("the sheet of %s has another size; run: make generate", theme.Name)
		}
		for y := range now.Bounds().Dy() {
			for x := range now.Bounds().Dx() {
				r, g, b, _ := old.At(x, y).RGBA()
				c := now.NRGBAAt(x, y)
				if max(diff(r, c.R), diff(g, c.G), diff(b, c.B)) > 3 {
					t.Fatalf("the sheet of %s differs at %d,%d; run: make generate", theme.Name, x, y)
				}
			}
		}
	}
}

func diff(a uint32, b uint8) int {
	d := int(a>>8) - int(b)
	return max(d, -d)
}

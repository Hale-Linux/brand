package logo

import (
	"bytes"
	"encoding/xml"
	"image/png"
	"testing"

	"github.com/Hale-Linux/brand"
	"github.com/Hale-Linux/brand/draw"
	"github.com/Hale-Linux/brand/internal/output"
)

func TestFilesAreUpToDate(t *testing.T) {
	dir := t.TempDir()
	if err := Generate(dir); err != nil {
		t.Fatal(err)
	}
	if err := output.Same(dir, "../../logo"); err != nil {
		t.Errorf("%v; run: make generate", err)
	}
}

// At 16 pixels the mark must still be a ring on a line: open in the middle, closed all around,
// with the line on whole pixels.
func TestSmallest(t *testing.T) {
	b, err := For(16).PNG(brand.Color{A: 255}, brand.Color{A: 255})
	if err != nil {
		t.Fatal(err)
	}
	m, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	alpha := func(x, y int) uint32 { _, _, _, a := m.At(x, y).RGBA(); return a >> 8 }
	for y := 4; y < 10; y++ {
		for x := 5; x < 11; x++ {
			if alpha(x, y) != 0 {
				t.Fatalf("the ring is not open at %d,%d", x, y)
			}
		}
	}
	for x := range 16 {
		if alpha(x, 13) != 255 || alpha(x, 14) != 255 || alpha(x, 15) != 0 {
			t.Fatalf("the line is blurred at column %d", x)
		}
	}
	for _, p := range [][2]int{{8, 1}, {2, 7}, {13, 7}, {8, 12}} {
		if alpha(p[0], p[1]) < 230 {
			t.Errorf("the ring is weak at %v: %d", p, alpha(p[0], p[1]))
		}
	}
}

func TestMarksStayInTheirSquare(t *testing.T) {
	for _, s := range append([]int{17, 40, 96}, Sizes...) {
		m := For(s)
		c, b := m.Paths()
		lo, hi, _ := append(append(draw.Path{}, c...), b...).Bounds()
		if lo.X < 0 || lo.Y < 0 || hi.X > m.Size || hi.Y > m.Size {
			t.Errorf("%d: %v to %v", s, lo, hi)
		}
	}
}

func TestSVGIsWellFormed(t *testing.T) {
	for name, c := range Palettes() {
		s, err := LockupSVG(c)
		if err != nil {
			t.Fatal(err)
		}
		for _, doc := range []string{s, Master.SVG(c)} {
			if err := xml.Unmarshal([]byte(doc), new(struct{ XMLName xml.Name })); err != nil {
				t.Errorf("%s: %v", name, err)
			}
		}
	}
}

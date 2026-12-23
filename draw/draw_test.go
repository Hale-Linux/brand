package draw

import (
	"math"
	"strconv"
	"testing"
)

func area(m *Mask) (s float64) {
	for _, v := range m.A {
		s += float64(v)
	}
	return s
}

func TestFillCoversTheRightArea(t *testing.T) {
	for name, c := range map[string]struct {
		path Path
		want float64
	}{
		"box between pixels":   {Rect(2.25, 3.5, 10.5, 4.25), 10.5 * 4.25},
		"circle":               {Circle(32, 32, 20.3), math.Pi * 20.3 * 20.3},
		"overlapping boxes":    {append(Rect(5, 5, 10, 10), Rect(10, 5, 10, 10)...), 150},
		"stroked ring":         {Circle(32, 32, 20).Stroke(3), math.Pi * (21.5*21.5 - 18.5*18.5)},
		"line with round caps": {MustParse("M10 20h30").Stroke(4), 30*4 + math.Pi*4},
		"hole by direction":    {MustParse("M10 10h20v20h-20zM15 15v10h10v-10z"), 400 - 100},
		"bent line":            {MustParse("M10 10h20v20").Stroke(2), 78 + 1 + math.Pi/4 + math.Pi},
	} {
		m := NewMask(64, 64)
		m.Fill(c.path)
		if got := area(m); math.Abs(got-c.want) > 0.01*c.want {
			t.Errorf("%s: area %.2f, want %.2f", name, got, c.want)
		}
	}
}

func TestParse(t *testing.T) {
	// the same corner box written in four ways
	for _, d := range []string{"M1 2H11V8H1Z", "m1 2h10v6h-10z", "M1,2L11,2 11,8 1,8z", "M1 2l10 0 0 6-10 0z"} {
		p, err := Parse(d)
		if err != nil {
			t.Fatal(d, err)
		}
		m := NewMask(20, 20)
		m.Fill(p)
		if a := area(m); math.Abs(a-60) > 1e-3 {
			t.Errorf("%s has area %v", d, a)
		}
	}
	lo, hi, ok := MustParse("M0 10a10 10 0 0 1 20 0").Bounds()
	if !ok || math.Abs(lo.Y) > 0.01 || math.Abs(hi.X-20) > 0.01 || math.Abs(hi.Y-10) > 0.01 {
		t.Errorf("half circle has bounds %v %v", lo, hi)
	}
	// compact flags, as minifiers write them
	if _, _, ok := MustParse("M0 10a10 10 0 01 20 0").Bounds(); !ok {
		t.Error("compact arc flags are not understood")
	}
	for _, d := range []string{"L1", "M1 2 X", "10 10", "M0 0A1 1 0 2 1 3 3", "M0 0z 3 4"} {
		if _, err := Parse(d); err == nil {
			t.Errorf("%q was accepted", d)
		}
	}
}

func TestContoursAsLinesAndAsData(t *testing.T) {
	// a circle of four quadratic arcs, written as fonts do: only control points
	k := []Curve{{Point{10, 0}, false}, {Point{20, 0}, false}, {Point{20, 20}, false}, {Point{0, 20}, false}, {Point{0, 0}, false}}
	mask := func(p Path) float64 { m := NewMask(24, 24); m.Fill(p.Transform(1, 2, 2)); return area(m) }
	flat := mask(Path{Contour(k)})
	data := mask(MustParse(ContourData(k, func(v float64) string { return strconv.FormatFloat(v, 'f', 3, 64) })))
	if math.Abs(flat-data) > .3 || flat < 300 {
		t.Errorf("area as line %.2f, as path data %.2f", flat, data)
	}
}

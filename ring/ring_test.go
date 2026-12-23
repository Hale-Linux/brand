package ring

import (
	"math"
	"testing"

	"github.com/Hale-Linux/brand"
	"github.com/Hale-Linux/brand/draw"
)

func mask(d float64, s []Shape) *draw.Mask {
	m := draw.NewMask(int(d), int(d))
	m.Fill(Outline(s...))
	return m
}

func covered(m *draw.Mask, deg, r float64) float64 {
	s, c := math.Sincos(deg * math.Pi / 180)
	h := float64(m.W) / 2
	return float64(m.A[int(h+r*s)*m.W+int(h+r*c)])
}

func TestStates(t *testing.T) {
	const d, k = 200, 8.0
	r := (d - k) / 2
	for a := 0.0; a < 360; a += 15 {
		if covered(mask(d, Idle(d, k)), a, r) < .99 {
			t.Errorf("the closed ring has a hole at %v°", a)
		}
	}
	open := mask(d, Open(d, k, OpenGap()))
	if covered(open, -40, r) != 0 || covered(open, 0, r) < .9 || covered(open, 140, r) < .9 {
		t.Error("the gap is not at -40°")
	}
	heavy := mask(d, []Shape{Heavy(d, k, 0)})
	if covered(heavy, -8, r) < .99 || covered(heavy, 6, r) != 0 || covered(heavy, 175, r) != 0 {
		t.Error("the heavy part does not end at its head")
	}
	w := brand.Load().Ring.WorkingWeight
	if covered(heavy, -12, d/2-k*w+3) < .99 || covered(heavy, -12, d/2-k*w-3) != 0 {
		t.Error("the head has the wrong weight")
	}
}

func TestEverythingStaysInItsBox(t *testing.T) {
	const d = 32
	for name, s := range map[string][]Shape{
		"idle": Idle(d, 2), "open": Open(d, 2, OpenGap()), "working": Working(d, 2, 77),
		"broken": Broken(d, 2, 1), "half broken": Broken(d, 2, .5), "closing": Open(d, 2, 5),
	} {
		lo, hi, _ := Outline(s...).Bounds()
		over := .02
		if name == "broken" || name == "half broken" {
			over = Overhang * d
		}
		if lo.X < -over || lo.Y < -.02 || hi.X > d+over || hi.Y > d+.02 {
			t.Errorf("%s reaches from %v to %v", name, lo, hi)
		}
	}
}

func TestNum(t *testing.T) {
	for v, want := range map[float64]string{0: "0", -0.0001: "0", 1.23456: "1.235", 12: "12", -.5: "-0.5"} {
		if got := Num(v); got != want {
			t.Errorf("%v became %s", v, got)
		}
	}
}

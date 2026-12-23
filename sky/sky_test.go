package sky

import (
	"math"
	"testing"

	"github.com/Hale-Linux/brand"
)

func TestThresholdSpreadsEvenly(t *testing.T) {
	sum := 0.0
	seen := map[float64]bool{}
	for _, v := range threshold() {
		sum += v
		seen[v] = true
	}
	if len(seen) != tile*tile || math.Abs(sum/(tile*tile)-.5) > 1e-9 {
		t.Errorf("%d different values with an average of %v", len(seen), sum/(tile*tile))
	}
	// a quarter level must show up in every 8x8 block, else the picture gets blotchy
	for by := 0; by < tile; by += 8 {
		for bx := 0; bx < tile; bx += 8 {
			n := 0
			for y := range 8 {
				for x := range 8 {
					n += int(Quantize(100.25, bx+x, by+y)) - 100
				}
			}
			if n < 12 || n > 20 {
				t.Errorf("block %d,%d rounds up %d of 64 pixels, wanted about 16", bx, by, n)
			}
		}
	}
}

// The averages of blocks must follow the calculated colour closely: that is what no banding means.
func TestNoBanding(t *testing.T) {
	for _, m := range []Mood{Night, Day} {
		s := Scene{W: 960, H: 540, Mood: m}
		img, deep := s.Paint(), s.PaintDeep()
		for y := 0; y+16 <= s.H; y += 16 {
			for x := 0; x+16 <= s.W; x += 16 {
				var a, b float64
				for j := range 16 {
					for i := range 16 {
						a += float64(img.RGBAAt(x+i, y+j).G)
						b += float64(deep.RGBA64At(x+i, y+j).G) / 257
					}
				}
				if d := math.Abs(a-b) / 256; d > .12 {
					t.Fatalf("mood %d: the block at %d,%d is off by %.2f levels", m, x, y, d)
				}
			}
		}
	}
}

func TestRingStandsWhereCircleSays(t *testing.T) {
	for _, size := range [][2]int{{1920, 1080}, {1366, 768}, {3440, 1440}, {1080, 1920}, {1024, 768}} {
		for _, m := range []Mood{Night, Day} {
			s := Scene{W: size[0], H: size[1], Mood: m, Ring: true}
			cx, cy, r := s.Circle()
			if top := cy - r; top < 0 || cx-r < 0 || cx+r > float64(s.W)*1.1 {
				t.Errorf("%v: the ring leaves the screen: centre %.0f,%.0f radius %.0f", size, cx, cy, r)
			}
			img := s.Paint()
			lum := func(y float64) float64 {
				c := img.RGBAAt(int(cx), int(y))
				return float64(c.R) + float64(c.G) + float64(c.B)
			}
			on, off := lum(cy-r+.5), lum(cy-r-60*r/refR)
			if m == Night && on < off+60 || m == Day && on > off-150 {
				t.Errorf("%v, mood %d: the ring does not stand out: %.0f on it, %.0f beside it", size, m, on, off)
			}
		}
	}
}

// Words and icons lie directly on the plain sky. Single pixels are noise; the eye sees small areas.
func TestTextCanBeReadOnTheSky(t *testing.T) {
	const block = 12
	tok := brand.Load()
	for m, p := range map[Mood]brand.Mood{Night: tok.Moods.Night, Day: tok.Moods.Day} {
		img := Scene{W: 960, H: 540, Mood: m}.Paint()
		var areas []brand.Color
		for y := 0; y+block <= 540; y += block {
			for x := 0; x+block <= 960; x += block {
				var sum [3]int
				for i := range block * block {
					q := img.RGBAAt(x+i%block, y+i/block)
					sum[0], sum[1], sum[2] = sum[0]+int(q.R), sum[1]+int(q.G), sum[2]+int(q.B)
				}
				mean := func(n int) uint8 { return uint8(math.Round(float64(n) / block / block)) }
				areas = append(areas, brand.Color{R: mean(sum[0]), G: mean(sum[1]), B: mean(sum[2]), A: 255})
			}
		}
		for name, c := range map[string]brand.Color{"text": p.Text, "text2": p.Text2, "text3": p.Text3, "accentText": p.AccentText} {
			worst := 21.0
			for _, a := range areas {
				worst = math.Min(worst, brand.Contrast(c, a))
			}
			if worst < 4.5 {
				t.Errorf("mood %d: %s has only %.2f:1 somewhere on the sky", m, name, worst)
			}
		}
	}
}

func TestEnds(t *testing.T) {
	top, bottom := Ends(Night)
	want := brand.Load().Moods.Night.Sky
	for i, v := range []uint8{want.R, want.G, want.B} {
		if math.Abs(top[i]*255-float64(v)) > 5 || bottom[i] <= top[i] {
			t.Errorf("part %d of the night goes from %.1f to %.1f, the token is %d", i, top[i]*255, bottom[i]*255, v)
		}
	}
}

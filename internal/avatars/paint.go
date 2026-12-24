package avatars

import (
	"math"

	"github.com/Hale-Linux/brand/sky"
)

// rgb is a colour from 0 to 255.
type rgb [3]float64

func hex(v uint32) rgb {
	return rgb{float64(v >> 16 & 255), float64(v >> 8 & 255), float64(v & 255)}
}

// pixel is the width of a pixel: a picture reaches from -1 to 1 in both directions, y points down.
const pixel = 2.0 / Size

func mix(a, b, t float64) float64 { return a + (b-a)*t }

// lay puts a colour on top, t from 0 to 1.
func (c rgb) lay(over rgb, t float64) rgb {
	t = math.Min(1, math.Max(0, t))
	for i := range c {
		c[i] = mix(c[i], over[i], t)
	}
	return c
}

// light adds light of a colour, as a glow does.
func (c rgb) light(of rgb, t float64) rgb {
	for i := range c {
		c[i] = 255 - (255-c[i])*(1-of[i]/255*math.Min(1, math.Max(0, t)))
	}
	return c
}

// step rises smoothly from 0 at a to 1 at b; a may be the larger one.
func step(a, b, x float64) float64 {
	x = math.Min(1, math.Max(0, (x-a)/(b-a)))
	return x * x * (3 - 2*x)
}

// inside turns a distance, negative inside a shape, into how much of a pixel is covered.
func inside(d float64) float64 { return math.Min(1, math.Max(0, .5-d/pixel)) }

// soft is inside with an edge as wide as w.
func soft(d, w float64) float64 { return step(w, -w, d) }

func disc(x, y, cx, cy, r float64) float64 { return math.Hypot(x-cx, y-cy) - r }

// segment is the distance from the line between two points.
func segment(x, y, ax, ay, bx, by float64) float64 {
	px, py, dx, dy := x-ax, y-ay, bx-ax, by-ay
	t := math.Min(1, math.Max(0, (px*dx+py*dy)/(dx*dx+dy*dy)))
	return math.Hypot(px-t*dx, py-t*dy)
}

// oval is roughly the distance from an ellipse.
func oval(x, y, cx, cy, rx, ry float64) float64 {
	u, v := (x-cx)/rx, (y-cy)/ry
	k := math.Hypot(u, v)
	if k == 0 {
		return -math.Min(rx, ry)
	}
	return (k - 1) * k / math.Hypot(u/rx, v/ry)
}

// sweep is a gradient through several colours from top to bottom.
func sweep(y float64, colors ...rgb) rgb {
	t := math.Min(1, math.Max(0, (y+1)/2)) * float64(len(colors)-1)
	i := min(int(t), len(colors)-2)
	return colors[i].lay(colors[i+1], t-float64(i))
}

// cloud is a wide, level haze from 0 to 1.
func cloud(x, y, seed float64) float64 { return step(.35, .7, sky.Noise(x*1.1+seed, y*3.2+seed*2, 4)) }

// ring is the thin bright line of the wallpaper with its glow outside.
func (c rgb) ring(x, y, cx, cy, r, w float64, line, glow rgb) rgb {
	out := disc(x, y, cx, cy, r)
	facing := .5 + .5*math.Cos(math.Atan2(y-cy, x-cx)+2.2)
	if out > 0 {
		c = c.light(glow, (.55*math.Exp(-out/.05)+.4*math.Exp(-out/.22))*(.35+.65*facing))
	}
	return c.lay(line, inside(math.Abs(out)-w)*(.45+.55*facing))
}

// stars are a few points of light, always the same ones for a seed.
func (c rgb) stars(x, y float64, seed int, n int, until float64) rgb {
	h := uint32(seed)*2654435761 + 12345
	next := func() float64 { h ^= h << 13; h ^= h >> 17; h ^= h << 5; return float64(h) / 4294967296 }
	for range n {
		sx, sy, s := next()*1.9-.95, mix(-.95, until, next()), .006+.009*next()
		d := math.Hypot(x-sx, y-sy)
		c = c.light(rgb{245, 236, 220}, .85*math.Exp(-d*d/(s*s))+.12*math.Exp(-d/.03))
	}
	return c
}

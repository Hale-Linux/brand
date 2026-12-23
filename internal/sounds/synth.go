// Package sounds makes the sound theme: soft strikes on one small bell, short and rare.
package sounds

import (
	"math"
	"math/rand/v2"
)

// Rate is the number of samples per second.
const Rate = 48000

// Signal is a stereo sound.
type Signal struct{ L, R []float64 }

// partial is one way the bell swings: its pitch and strength next to the lowest tone, and how long
// it lives compared to that.
type partial struct{ ratio, level, life float64 }

// The bell is a thin bowl struck with felt. The second partial beats slowly against the first, which
// keeps the tone alive; the bright ones are gone before they are noticed.
var bell = []partial{{1, 1, 1}, {1.0032, .28, .85}, {2.003, .15, .5}, {2.74, .085, .3}, {5.21, .022, .14}}

// strike is one touch of the bell.
type strike struct {
	at    float64 // seconds
	pitch float64 // Hz
	level float64
	life  float64 // seconds until the tone has fallen by 60 dB
	pan   float64 // -1 left to 1 right
}

// click is a touch of paper or wood: a few milliseconds of noise around one pitch.
type click struct {
	at, pitch, level, life float64
}

const (
	attack = .006 // seconds in which a tone rises
	tail   = .06  // seconds at the end in which everything falls to nothing
)

func (s strike) add(out Signal) {
	left, right := math.Sincos((1 - s.pan) * math.Pi / 4)
	start := int(s.at * Rate)
	for _, p := range bell {
		w := 2 * math.Pi * s.pitch * p.ratio / Rate
		fall := math.Log(1000) / (s.life * p.life * Rate)
		for i := start; i < len(out.L); i++ {
			t := float64(i - start)
			v := s.level * p.level * math.Exp(-fall*t) * math.Sin(w*t)
			if v0 := t / (attack * Rate); v0 < 1 {
				v *= .5 - .5*math.Cos(math.Pi*v0)
			}
			out.L[i] += v * left
			out.R[i] += v * right
		}
	}
}

func (c click) add(out Signal, r *rand.Rand) {
	// a resonance (two poles) on noise that dies quickly
	w := 2 * math.Pi * c.pitch / Rate
	const pole = .9
	a1, a2 := 2*pole*math.Cos(w), -pole*pole
	var y [2][2]float64
	start := int(c.at * Rate)
	fall := math.Log(1000) / (c.life * Rate)
	for i := start; i < len(out.L); i++ {
		t := float64(i - start)
		e := c.level * math.Exp(-fall*t) * math.Min(1, t/(.0015*Rate))
		both := r.Float64() - .5
		for ch, side := range [2][]float64{out.L, out.R} {
			x := e * (.75*both + .25*(r.Float64()-.5))
			v := x + a1*y[ch][0] + a2*y[ch][1]
			y[ch][1], y[ch][0] = y[ch][0], v
			side[i] += v * (1 - pole)
		}
	}
}

// air lets the sound stand in a small room: sparse, quickly fading echoes, different in both ears.
func air(in Signal, level float64, r *rand.Rand) Signal {
	out := Signal{append([]float64(nil), in.L...), append([]float64(nil), in.R...)}
	for ch, side := range [2]struct{ in, out []float64 }{{in.L, out.L}, {in.R, out.R}} {
		_ = ch
		soft, last := make([]float64, len(side.in)), 0.0
		for i, v := range side.in { // echoes are duller than the bell
			last += .28 * (v - last)
			soft[i] = last
		}
		const taps = 48
		for k := range taps {
			t := .009 + .15*(float64(k)+r.Float64())/taps
			g := level * math.Exp(-t/.05) * math.Copysign(1, r.Float64()-.5) * math.Sqrt(2./taps*4)
			d := int(t * Rate)
			for i := d; i < len(side.out); i++ {
				side.out[i] += g * soft[i-d]
			}
		}
	}
	return out
}

// finish fades the last moments to nothing.
func finish(s Signal) {
	n := int(tail * Rate)
	for _, side := range [][]float64{s.L, s.R} {
		for i := range n {
			side[len(side)-1-i] *= .5 - .5*math.Cos(math.Pi*float64(i)/float64(n))
		}
	}
}

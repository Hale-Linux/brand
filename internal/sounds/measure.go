package sounds

import "math"

// biquad is one second-order filter.
type biquad struct{ b0, b1, b2, a1, a2, x1, x2, y1, y2 float64 }

func (f *biquad) step(x float64) float64 {
	y := f.b0*x + f.b1*f.x1 + f.b2*f.x2 - f.a1*f.y1 - f.a2*f.y2
	f.x2, f.x1, f.y2, f.y1 = f.x1, x, f.y1, y
	return y
}

// Loudness is the highest momentary loudness (ITU-R BS.1770, windows of 400 ms) in LUFS. Shorter
// sounds are judged as if silence followed, which is also how short sounds seem quieter to the ear.
func Loudness(s Signal) float64 {
	const window, hop = Rate * 4 / 10, Rate / 100
	n := len(s.L) + window
	sum := make([]float64, n+1)
	for _, side := range [][]float64{s.L, s.R} {
		shelf := biquad{b0: 1.53512485958697, b1: -2.69169618940638, b2: 1.19839281085285, a1: -1.69065929318241, a2: .73248077421585}
		high := biquad{b0: 1, b1: -2, b2: 1, a1: -1.99004745483398, a2: .99007225036621}
		total := 0.0
		for i := range n {
			x := 0.0
			if i < len(side) {
				x = side[i]
			}
			y := high.step(shelf.step(x))
			total += y * y
			sum[i+1] += total
		}
	}
	best := 0.0
	for i := window; i <= n; i += hop {
		best = max(best, (sum[i]-sum[i-window])/window)
	}
	return -.691 + 10*math.Log10(best)
}

// Peak is the highest value between the samples too (four times oversampled), in dB below full scale.
func Peak(s Signal) float64 {
	const taps = 12
	best := 0.0
	for _, side := range [][]float64{s.L, s.R} {
		at := func(i int) float64 {
			if i < 0 || i >= len(side) {
				return 0
			}
			return side[i]
		}
		for i := range side {
			best = max(best, math.Abs(side[i]))
			if math.Abs(side[i]) < best*.7 {
				continue // too far below to matter
			}
			for q := 1; q < 4; q++ {
				f, v := float64(q)/4, 0.0
				for k := -taps + 1; k <= taps; k++ {
					x := f - float64(k)
					v += at(i+k) * math.Sin(math.Pi*x) / (math.Pi * x) * (.5 + .5*math.Cos(math.Pi*x/taps))
				}
				best = max(best, math.Abs(v))
			}
		}
	}
	return 20 * math.Log10(best)
}

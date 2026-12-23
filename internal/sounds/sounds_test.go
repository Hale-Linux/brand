package sounds

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Hale-Linux/brand/internal/output"
)

const dir = "../../sounds"

func TestFilesAreUpToDate(t *testing.T) {
	m, err := output.ReadManifest(dir + "/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Check(dir, Samples(), .001); err != nil {
		t.Errorf("%v; run: make generate", err)
	}
	for _, s := range All {
		for _, l := range s.Names {
			if to, err := os.Readlink(filepath.Join(dir, file(l))); err != nil || to != s.Name+".oga" {
				t.Errorf("%s should be a link to %s.oga, is %q (%v)", l, s.Name, to, err)
			}
		}
	}
	if b, err := os.ReadFile(dir + "/Hale/index.theme"); err != nil || string(b) != index {
		t.Errorf("index.theme is out of date (%v)", err)
	}
}

func rms(v []float64) float64 {
	sum := 0.0
	for _, x := range v {
		sum += x * x
	}
	return 10 * math.Log10(sum/float64(len(v))+1e-30)
}

func TestSoundsAreShortSoftAndClean(t *testing.T) {
	seen := map[string]bool{}
	for _, s := range All {
		for _, n := range append([]string{s.Name}, s.Names...) {
			if seen[n] {
				t.Errorf("%s is there twice", n)
			}
			seen[n] = true
		}
		x := s.Signal()
		if l := Loudness(x); math.Abs(l-s.Target) > .1 {
			t.Errorf("%s has %.1f LUFS, wanted %.1f", s.Name, l, s.Target)
		}
		if p := Peak(x); p > -6 {
			t.Errorf("%s peaks at %.1f dB", s.Name, p)
		}
		if s.Length > 2.5 {
			t.Errorf("%s lasts %.1f s", s.Name, s.Length)
		}
		for _, side := range [][]float64{x.L, x.R} {
			// no click: it starts and ends at nothing, and no step is larger than a tone of 6 kHz would make
			peak, sum := 0.0, 0.0
			for _, v := range side {
				peak = max(peak, math.Abs(v))
				sum += v
			}
			ms := Rate / 1000
			if side[0] != 0 || math.Abs(side[ms/4]) > peak*.1 {
				t.Errorf("%s starts with %.4f and has %.0f%% of its peak after a quarter of a millisecond", s.Name, side[0], 100*math.Abs(side[ms/4])/peak)
			}
			if end := rms(side[len(side)-5*ms:]); end > 20*math.Log10(peak)-55 {
				t.Errorf("%s still has %.0f dB in its last 5 ms (peak %.0f dB)", s.Name, end, 20*math.Log10(peak))
			}
			if dc := math.Abs(sum / float64(len(side))); dc > peak*.002 {
				t.Errorf("%s is off centre by %.5f", s.Name, dc)
			}
			for i := 1; i < len(side); i++ {
				if d := math.Abs(side[i] - side[i-1]); d > peak*2*math.Pi*6000/Rate {
					t.Errorf("%s jumps by %.4f at sample %d", s.Name, d, i)
					break
				}
			}
		}
	}
	// the names used by the events of Plasma 6.8, its volume control, its start and its settings page
	for _, n := range strings.Fields(`bell-window-system dialog-error-serious dialog-information dialog-error battery-caution trash-empty
		power-unplug power-plug message-new-instant dialog-warning-auth dialog-warning dialog-question dialog-error-critical device-removed
		device-added desktop-logout desktop-login completion-success completion-rotation completion-fail battery-low battery-full
		audio-volume-change bell theme-demo service-login message-attention screen-capture camera-shutter`) {
		if !seen[n] {
			t.Errorf("there is no %s", n)
		}
	}
}

// The meter must agree with the standard: a sine of 997 Hz at full scale on one side has -3.01 LUFS.
func TestLoudnessMeter(t *testing.T) {
	x := Signal{make([]float64, Rate), make([]float64, Rate)}
	for i := range x.L {
		x.L[i] = math.Sin(2 * math.Pi * 997 / Rate * float64(i))
	}
	if l := Loudness(x); math.Abs(l+3.01) > .05 {
		t.Errorf("%.3f LUFS", l)
	}
	// samples of a sine at a quarter of the rate, 45 degrees off, reach only 0.707 of its true peak
	for i := range x.L {
		x.L[i] = math.Sin(math.Pi/2*float64(i) + math.Pi/4)
	}
	if p := Peak(x); math.Abs(p) > .15 {
		t.Errorf("%.2f dB", p)
	}
}

func TestWAV(t *testing.T) {
	b := wav(Signal{[]float64{0, .5, -1}, []float64{1, 0, 2}})
	if !bytes.HasPrefix(b, []byte("RIFF")) || len(b) != 44+18 || int(binary.LittleEndian.Uint32(b[4:])) != len(b)-8 {
		t.Fatalf("%d bytes: %x", len(b), b[:44])
	}
	if !bytes.Equal(b[44:], []byte{0, 0, 0, 0xff, 0xff, 0x7f, 0, 0, 0x40, 0, 0, 0, 1, 0, 0x80, 0xff, 0xff, 0x7f}) {
		t.Errorf("%x", b[44:])
	}
}

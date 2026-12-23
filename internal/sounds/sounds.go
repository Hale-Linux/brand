package sounds

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/Hale-Linux/brand/internal/output"
)

// Notes of the family: everything is taken from a few tones around D, so any two sounds go together.
const (
	d4, es4, a4 = 293.66, 311.13, 440.00
	d5, e5, fs5 = 587.33, 659.26, 739.99
	a5, b5, d6  = 880.00, 987.77, 1174.66
)

// Loudness targets in LUFS, highest momentary value. KDE's own sounds have about -13.
const (
	tick  = -29. // heard many times in a row
	soft  = -20. // the normal case
	asks  = -18. // somebody is needed
	alarm = -17. // must be heard in the next room
)

// Sound is one file of the theme.
type Sound struct {
	Name    string
	Names   []string // further names of the same sound
	Length  float64  // seconds
	Target  float64  // LUFS
	strikes []strike
	clicks  []click
}

// All is the whole theme.
var All = []Sound{
	// The ring closes and comes to rest.
	{"desktop-login", []string{"service-login", "theme-demo", "system-ready"}, 2.1, soft, []strike{
		{0, a4, .55, 1.3, -.2}, {.16, d5, .7, 1.5, .2}, {.34, a5, .55, 1.5, 0}, {.34, d4, .5, 1.9, 0}}, nil},
	{"desktop-logout", []string{"service-logout"}, 1.15, soft, []strike{
		{0, a5, .55, .8, .1}, {.15, d5, .6, 1, -.1}}, nil},
	// Something arrived: one strike.
	{"message-new-instant", []string{"message", "message-attention", "message-new-email", "message-contact-in", "message-highlight",
		"dialog-information", "window-attention", "complete-media-burn"}, .9, soft, []strike{
		{0, d5, .5, .7, 0}, {.012, a5, .8, .8, 0}}, nil},
	// Memo or a program waits for an answer: two strikes that stay open.
	{"dialog-question", []string{"window-question", "dialog-warning-auth", "media-insert-request"}, 1.15, asks, []strike{
		{0, e5, .7, .8, -.15}, {.17, b5, .7, .95, .15}}, nil},
	// Done: two strikes that arrive at home.
	{"completion-success", []string{"outcome-success", "complete", "completion-partial", "completion-rotation", "battery-full",
		"network-connectivity-established", "game-over-winner"}, 1, soft, []strike{
		{0, a5, .6, .6, .1}, {.11, d6, .7, .8, -.1}, {.11, d5, .4, .9, 0}}, nil},
	// It did not work: a bell that is held, twice, with a wrong tone in it.
	{"dialog-error", []string{"dialog-error-serious", "dialog-error-critical", "completion-fail", "outcome-failure",
		"complete-media-error", "suspend-error", "network-connectivity-lost", "game-over-loser"}, .62, soft - 1, []strike{
		{0, a4, .8, .2, 0}, {.16, es4, .8, .26, 0}, {.16, d4, .5, .26, 0}}, nil},
	// Look here before it becomes a problem: the same tone twice.
	{"dialog-warning", []string{"battery-low", "battery-caution"}, .95, asks, []strike{
		{0, fs5, .8, .4, 0}, {.2, fs5, .65, .7, 0}}, nil},
	{"audio-volume-change", []string{"bell", "bell-window-system", "button-pressed", "button-pressed-modifier"}, .16, tick, []strike{
		{0, a5, .8, .12, 0}}, nil},
	{"screen-capture", []string{"camera-shutter"}, .5, soft - 2, []strike{{.05, d6, .3, .4, 0}},
		[]click{{0, 2600, 1, .03}, {.055, 1900, .8, .045}}},
	{"device-added", []string{"power-plug"}, .6, soft - 1, []strike{
		{0, d5, .7, .22, -.2}, {.09, a5, .7, .45, .2}}, nil},
	{"device-removed", []string{"power-unplug", "trash-empty", "message-contact-out", "message-sent-instant"}, .6, soft - 1, []strike{
		{0, a5, .7, .22, .2}, {.09, d5, .7, .45, -.2}}, nil},
	{"alarm-clock-elapsed", []string{"phone-incoming-call"}, 2.4, alarm, []strike{
		{0, a5, .7, .5, -.2}, {.16, d6, .7, .6, .2}, {.48, a5, .7, .5, -.2}, {.64, d6, .7, .9, .2}, {1.1, a5, .5, 1.1, 0}, {1.1, d5, .5, 1.2, 0}}, nil},
}

// Signal calculates the sound at its target loudness.
func (s Sound) Signal() Signal {
	n := int(s.Length * Rate)
	out := Signal{make([]float64, n), make([]float64, n)}
	seed := uint64(0)
	for _, c := range []byte(s.Name) {
		seed = seed*131 + uint64(c)
	}
	r := rand.New(rand.NewPCG(seed, 1))
	for _, t := range s.strikes {
		t.add(out)
	}
	for _, c := range s.clicks {
		c.add(out, r)
	}
	if s.Length > .3 {
		out = air(out, .2, r)
	}
	finish(out)
	g := math.Pow(10, (s.Target-Loudness(out))/20)
	for i := range out.L {
		out.L[i] *= g
		out.R[i] *= g
	}
	return out
}

// sample picks numbers that change when the sound changes.
func (s Sound) sample() []float64 {
	x := s.Signal()
	v := []float64{s.Length, s.Target}
	for i := 1; i < 24; i++ {
		v = append(v, 10*x.L[len(x.L)*i/24], 10*x.R[len(x.R)*i/29])
	}
	for i := range v {
		v[i] = math.Round(v[i]*1e4) / 1e4
	}
	return v
}

func file(name string) string { return "Hale/stereo/" + name + ".oga" }

// Samples returns the numbers the manifest keeps for every file.
func Samples() map[string][]float64 {
	out := map[string][]float64{}
	for _, s := range All {
		out[file(s.Name)] = s.sample()
	}
	return out
}

const index = `[Sound Theme]
Name=Hale
Comment=Soft strikes on one small bell
Comment[tr]=Küçük bir çana yumuşak dokunuşlar
Inherits=freedesktop
Directories=stereo
Example=theme-demo

[stereo]
OutputProfile=stereo
`

// Generate writes the theme below dir. It needs oggenc from vorbis-tools: libcanberra, which plays
// the sounds of the desktop, reads Vorbis and WAV, but not Opus.
func Generate(dir string, log func(string)) error {
	d := output.New(dir)
	m := output.Manifest{}
	samples := Samples()
	old, _ := output.ReadManifest(filepath.Join(dir, "manifest.json"))
	for _, s := range All {
		n := file(s.Name)
		if old != nil && (output.Manifest{n: old[n]}).Check(dir, map[string][]float64{n: samples[n]}, .001) == nil {
			d.Keep(n)
			m[n] = old[n]
		} else {
			data, err := encode(s.Signal())
			if err != nil {
				return fmt.Errorf("%s: %w", s.Name, err)
			}
			if err := d.Write(n, data); err != nil {
				return err
			}
			m[n] = output.Entry{SHA256: output.Hash(data), Sample: samples[n]}
			log(fmt.Sprintf("%s: %.1f kB", s.Name, float64(len(data))/1024))
		}
		for _, l := range s.Names {
			if err := d.Link(file(l), s.Name+".oga"); err != nil {
				return err
			}
		}
	}
	if err := d.Write("Hale/index.theme", []byte(index)); err != nil {
		return err
	}
	b, err := m.Encode()
	if err != nil {
		return err
	}
	if err := d.Write("manifest.json", b); err != nil {
		return err
	}
	return d.Close()
}

func encode(s Signal) ([]byte, error) {
	tmp, err := os.MkdirTemp("", "hale-sound")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	in, out := filepath.Join(tmp, "in.wav"), filepath.Join(tmp, "out.oga")
	if err := os.WriteFile(in, wav(s), 0o644); err != nil {
		return nil, err
	}
	// a fixed serial number, so that the same sound always gives the same file
	if msg, err := exec.Command("oggenc", "-Q", "-q", "6", "-s", "1", "-o", out, in).CombinedOutput(); err != nil {
		return nil, fmt.Errorf("oggenc: %w: %s", err, strings.TrimSpace(string(msg)))
	}
	return os.ReadFile(out)
}

// wav packs a sound as 24 bit PCM.
func wav(s Signal) []byte {
	var b bytes.Buffer
	size := uint32(len(s.L) * 6)
	b.WriteString("RIFF")
	w := func(v any) { _ = binary.Write(&b, binary.LittleEndian, v) } // a buffer does not fail
	w(36 + size)
	b.WriteString("WAVEfmt ")
	w(uint32(16))
	w([]uint16{1, 2})
	w([]uint32{Rate, Rate * 6})
	w([]uint16{6, 24})
	b.WriteString("data")
	w(size)
	for i := range s.L {
		for _, v := range []float64{s.L[i], s.R[i]} {
			n := int32(math.Round(max(-1, min(1, v)) * (1<<23 - 1)))
			b.Write([]byte{byte(n), byte(n >> 8), byte(n >> 16)})
		}
	}
	return b.Bytes()
}

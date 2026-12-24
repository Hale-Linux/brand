// Package wallpaper makes the pictures of the sky: KDE wallpaper packages with a night and a day
// version, and plain skies for the screens of Hale that draw their own ring.
package wallpaper

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/Hale-Linux/brand/draw"
	"github.com/Hale-Linux/brand/internal/output"
	"github.com/Hale-Linux/brand/sky"
)

// Sizes of the wallpapers. Plasma takes the one whose shape and width fit the screen best; with its
// own size the ring keeps its fine edge.
var Sizes = [][2]int{
	{1366, 768}, {1600, 900}, {1920, 1080}, {2560, 1440}, {3840, 2160}, {5120, 2880}, // 16:9
	{1280, 800}, {1920, 1200}, {2560, 1600}, {2880, 1800}, {3840, 2400}, // 16:10
	{2256, 1504}, {2880, 1920}, // 3:2
	{1024, 768}, {1280, 1024}, {1600, 1200}, // 4:3 and 5:4
	{2560, 1080}, {3440, 1440}, {5120, 2160}, // 21:9
	{5120, 1440},                                           // 32:9
	{1080, 1920}, {1200, 1920}, {1440, 2560}, {2160, 3840}, // upright
}

// lookSizes are enough for the further pictures, which are larger files: one for each shape of screen.
var lookSizes = [][2]int{{1920, 1080}, {3840, 2160}, {2880, 1800}, {2880, 1920}, {3440, 1440}, {1440, 2560}}

// Package is one KDE wallpaper package.
type Package struct {
	ID       string
	Name, TR string
	Ring     bool
	Look     sky.Look
}

// Sizes returns the sizes this package comes in.
func (p Package) Sizes() [][2]int {
	if p.Look != "" {
		return lookSizes
	}
	return Sizes
}

// Packages lists them: Hale is the default of the desktop.
var Packages = []Package{
	{"Hale", "Hale", "Hale", true, ""},
	{"HaleSky", "Hale, sky without the ring", "Hale, halkasız gökyüzü", false, ""},
	{"HaleEclipse", "Hale, eclipse", "Hale, tutulma", true, sky.Eclipse},
	{"HaleSea", "Hale, horizon", "Hale, ufuk", true, sky.Sea},
	{"HaleRidges", "Hale, ridges", "Hale, sırtlar", true, sky.Ridges},
	{"HaleTrails", "Hale, star trails", "Hale, yıldız izi", true, sky.Trails},
	{"HaleFrost", "Hale, frost", "Hale, ayaz", true, sky.Frost},
}

func (p Package) metadata() ([]byte, error) {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetIndent("", "    ")
	err := e.Encode(map[string]any{"KPlugin": map[string]any{
		"Id": p.ID, "Name": p.Name, "Name[tr]": p.TR, "Authors": []any{map[string]string{"Name": "Hale"}},
	}})
	return b.Bytes(), err
}

type picture struct {
	name  string
	scene sky.Scene
}

func pictures() (out []picture) {
	for _, p := range Packages {
		for _, s := range p.Sizes() {
			for _, m := range []sky.Mood{sky.Night, sky.Day} {
				dir := map[sky.Mood]string{sky.Night: "images_dark", sky.Day: "images"}[m]
				out = append(out, picture{fmt.Sprintf("%s/contents/%s/%dx%d.jxl", p.ID, dir, s[0], s[1]), sky.Scene{W: s[0], H: s[1], Mood: m, Ring: p.Ring, Look: p.Look}})
			}
		}
	}
	return out
}

// Samples returns the colour at some points of every picture; they change when the sky changes.
func Samples() map[string][]float64 {
	out := map[string][]float64{}
	for _, p := range pictures() {
		out[p.name] = p.scene.Samples()
	}
	return out
}

// Generate writes the packages below dir. It needs cjxl from libjxl.
func Generate(dir string, log func(string)) error {
	d := output.New(dir)
	m := output.Manifest{}
	samples := Samples()
	old, _ := output.ReadManifest(filepath.Join(dir, "manifest.json"))
	for _, p := range pictures() {
		if old != nil && (output.Manifest{p.name: old[p.name]}).Check(dir, map[string][]float64{p.name: samples[p.name]}, .01) == nil {
			d.Keep(p.name) // already up to date
			m[p.name] = old[p.name]
			continue
		}
		data, err := encode(p.scene)
		if err != nil {
			return fmt.Errorf("%s: %w", p.name, err)
		}
		if err := d.Write(p.name, data); err != nil {
			return err
		}
		m[p.name] = output.Entry{SHA256: output.Hash(data), Sample: samples[p.name]}
		log(fmt.Sprintf("%s: %d kB", p.name, (len(data)+512)/1024))
	}
	for _, p := range Packages {
		b, err := p.metadata()
		if err != nil {
			return err
		}
		if err := d.Write(p.ID+"/metadata.json", b); err != nil {
			return err
		}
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

// encode makes a JPEG XL file. The source has 16 bits and the file says 8: then the decoder dithers
// on output and a file of 30 kB shows no steps. Without --override_bitdepth Qt would ask for 16 bits
// and round them without dithering.
func encode(s sky.Scene) ([]byte, error) {
	tmp, err := os.MkdirTemp("", "hale-sky")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	in, out := filepath.Join(tmp, "in.png"), filepath.Join(tmp, "out.jxl")
	f, err := os.Create(in)
	if err != nil {
		return nil, err
	}
	if err := (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(f, s.PaintDeep()); err != nil {
		return nil, err
	}
	if err := f.Close(); err != nil {
		return nil, err
	}
	distance := "0.3"
	if s.Look != "" {
		distance = "0.7" // stars and rock hide more than an empty sky
	}
	if msg, err := exec.Command("cjxl", in, out, "-d", distance, "-e", "8", "--override_bitdepth=8").CombinedOutput(); err != nil {
		return nil, fmt.Errorf("cjxl: %w: %s", err, msg)
	}
	return os.ReadFile(out)
}

// GeneratePlain writes night.png and day.png, the skies without ring.
func GeneratePlain(dir string) error {
	d := output.New(dir)
	for name, m := range map[string]sky.Mood{"night.png": sky.Night, "day.png": sky.Day} {
		b, err := Plain(m)
		if err != nil {
			return err
		}
		if err := d.Write(name, b); err != nil {
			return err
		}
	}
	return d.Close()
}

// Plain returns the sky without ring as a PNG, 1920x1080. The night has so few colours that a palette
// makes the file much smaller.
func Plain(m sky.Mood) ([]byte, error) {
	src := sky.Scene{W: 1920, H: 1080, Mood: m}.Paint()
	index := map[color.RGBA]uint8{}
	var pal color.Palette
	out := image.NewPaletted(src.Bounds(), nil)
	for i := 0; i < len(src.Pix); i += 4 {
		c := color.RGBA{src.Pix[i], src.Pix[i+1], src.Pix[i+2], 255}
		k, ok := index[c]
		if !ok {
			if len(pal) == 256 {
				return draw.PNG(src)
			}
			k = uint8(len(pal))
			index[c], pal = k, append(pal, c)
		}
		out.Pix[i/4] = k
	}
	out.Palette = pal
	var b bytes.Buffer
	err := (&png.Encoder{CompressionLevel: png.BestCompression}).Encode(&b, out)
	return b.Bytes(), err
}

// Steps measures banding: the share of neighbouring pixels that differ in a quiet part of the
// picture. Without dithering it is nearly zero.
func Steps(m image.Image) float64 {
	b := m.Bounds()
	n, diff := 0, 0
	for y := b.Min.Y + b.Dy()/8; y < b.Min.Y+b.Dy()/4; y++ {
		for x := b.Min.X + b.Dx()/16; x < b.Min.X+b.Dx()/6; x++ {
			_, g1, _, _ := m.At(x, y).RGBA()
			_, g2, _, _ := m.At(x+1, y).RGBA()
			if math.Abs(float64(g1)-float64(g2)) > 0 {
				diff++
			}
			n++
		}
	}
	return float64(diff) / float64(n)
}

// Package avatars draws the pictures a person can choose for themselves: small places and things from the
// world of the wallpapers. Every one has a colour and a shape of its own, so that they can be told apart in
// the size of a list. There are no faces.
package avatars

import (
	"encoding/json"
	"fmt"
	"image"
	"runtime"
	"sync"

	"github.com/Hale-Linux/brand"
	"github.com/Hale-Linux/brand/draw"
	"github.com/Hale-Linux/brand/internal/output"
	"github.com/Hale-Linux/brand/internal/sheet"
	"github.com/Hale-Linux/brand/sky"
)

// Size is the width and height of a picture.
const Size = 512

// Avatar is one picture. The name is what a plan of the installer calls it.
type Avatar struct {
	Name  string `json:"name"`
	TR    string `json:"tr"`
	EN    string `json:"en"`
	paint func(x, y float64) rgb
}

// All are the pictures in the order they are offered in: neighbours differ most.
var All = []Avatar{
	{"tutulma", "Tutulma", "Eclipse", eclipse},
	{"balon", "Balon", "Balloon", balloon},
	{"orman", "Orman", "Forest", forest},
	{"gezegen", "Gezegen", "Planet", planet},
	{"kumul", "Kumul", "Dunes", dunes},
	{"hilal", "Hilal", "Crescent", crescent},
	{"lale", "Lale", "Tulip", tulip},
	{"kedi", "Kedi", "Cat", cat},
	{"deniz", "Deniz", "Sea", sea},
	{"safak", "Şafak", "Dawn", dawn},
	{"kuzey-isigi", "Kuzey ışığı", "Northern lights", aurora},
	{"dag", "Dağ", "Mountain", mountain},
	{"yaprak", "Yaprak", "Leaf", leaf},
	{"kuyrukluyildiz", "Kuyruklu yıldız", "Comet", comet},
	{"fener", "Deniz feneri", "Lighthouse", lighthouse},
	{"takimyildiz", "Takımyıldız", "Constellation", constellation},
}

// Paint draws the picture.
func (a Avatar) Paint() *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, Size, Size))
	var wg sync.WaitGroup
	rows := make(chan int)
	for range runtime.NumCPU() {
		wg.Go(func() {
			for j := range rows {
				for i := range Size {
					c := a.paint((float64(i)+.5)*pixel-1, (float64(j)+.5)*pixel-1)
					p := out.Pix[j*out.Stride+4*i:]
					for k := range c {
						p[k] = sky.Quantize(c[k], i, j)
					}
					p[3] = 255
				}
			}
		})
	}
	for j := range Size {
		rows <- j
	}
	close(rows)
	wg.Wait()
	return out
}

// Generate writes the pictures and index.json, which has their order and names.
func Generate(path string) error {
	dir := output.New(path)
	for _, a := range All {
		data, err := draw.PNG(a.Paint())
		if err != nil {
			return fmt.Errorf("%s: %w", a.Name, err)
		}
		if err := dir.Write(a.Name+".png", data); err != nil {
			return err
		}
	}
	index, err := json.MarshalIndent(All, "", " ")
	if err != nil {
		return err
	}
	if err := dir.Write("index.json", append(index, '\n')); err != nil {
		return err
	}
	return dir.Close()
}

// Sheet shows all of them as circles, large and in the size of a list.
func Sheet() image.Image {
	const cell, large, small = 200, 144, 48
	t := brand.Load()
	s := sheet.New(8*cell, 2*(cell+80), t.Moods.Night.Base)
	out := s.Image()
	for i, a := range All {
		x, y := i%8*cell+(cell-large)/2, i/8*(cell+80)+24
		full := a.Paint()
		round(out, full, x, y, large)
		round(out, full, x, y+large+16, small)
	}
	return out
}

// round lays a picture down as a circle, made smaller by averaging.
func round(out *image.NRGBA, from *image.RGBA, x, y, size int) {
	r := float64(size) / 2
	for j := range size {
		for i := range size {
			dx, dy := float64(i)+.5-r, float64(j)+.5-r
			if dx*dx+dy*dy > r*r {
				continue
			}
			var sum [3]int
			n := 0
			for v := j * Size / size; v < (j+1)*Size/size; v++ {
				for u := i * Size / size; u < (i+1)*Size/size; u++ {
					p := from.Pix[v*from.Stride+4*u:]
					sum[0], sum[1], sum[2], n = sum[0]+int(p[0]), sum[1]+int(p[1]), sum[2]+int(p[2]), n+1
				}
			}
			p := out.Pix[(y+j)*out.Stride+4*(x+i):]
			for k := range sum {
				p[k] = uint8(sum[k] / n)
			}
			p[3] = 255
		}
	}
}

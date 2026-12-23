package logo

import (
	"bytes"
	"encoding/binary"
	"fmt"

	"github.com/Hale-Linux/brand"
	"github.com/Hale-Linux/brand/draw"
	"github.com/Hale-Linux/brand/internal/output"
)

// Sizes of the pictures for the icon directories.
var Sizes = []int{16, 22, 24, 32, 48, 64, 128, 256, 512}

// PNG paints the mark.
func (m Mark) PNG(circle, bar brand.Color) ([]byte, error) {
	n := int(m.Size)
	c := draw.NewCanvas(n, n)
	a, b := m.Paths()
	for _, part := range []struct {
		p   draw.Path
		col brand.Color
	}{{a, circle}, {b, bar}} {
		k := draw.NewMask(n, n)
		k.Fill(part.p)
		c.Paint(k, part.col, 1)
	}
	return draw.PNG(c.Image())
}

// ico packs pictures for browsers that ask for favicon.ico.
func ico(sizes []int, png map[int][]byte) []byte {
	var b, body bytes.Buffer
	_ = binary.Write(&b, binary.LittleEndian, []uint16{0, 1, uint16(len(sizes))})
	for _, s := range sizes {
		b.Write([]byte{uint8(s), uint8(s), 0, 0})
		_ = binary.Write(&b, binary.LittleEndian, []uint16{1, 32})
		_ = binary.Write(&b, binary.LittleEndian, []uint32{uint32(len(png[s])), uint32(6 + 16*len(sizes) + body.Len())})
		body.Write(png[s])
	}
	b.Write(body.Bytes())
	return b.Bytes()
}

// Generate writes every form of the logo into dir.
func Generate(dir string) error {
	d := output.New(dir)
	for name, c := range Palettes() {
		lockup, err := LockupSVG(c)
		if err != nil {
			return err
		}
		word, err := WordSVG(c)
		if err != nil {
			return err
		}
		for file, data := range map[string]string{"hale": Master.SVG(c), "hale-lockup": lockup, "hale-word": word} {
			if err := d.Write(file+name+".svg", []byte(data)); err != nil {
				return err
			}
		}
	}
	t := brand.Load().Moods.Night
	icons := map[int][]byte{}
	for _, s := range Sizes {
		b, err := For(s).PNG(t.Bronze, t.Bronze)
		if err != nil {
			return err
		}
		icons[s] = b
		if err := d.Write(fmt.Sprintf("png/hale-%d.png", s), b); err != nil {
			return err
		}
	}
	if err := d.Write("favicon.ico", ico([]int{16, 32, 48}, icons)); err != nil {
		return err
	}
	white, err := For(128).PNG(t.Ring, t.Ring)
	if err != nil {
		return err
	}
	if err := d.Write("png/hale-ivory-128.png", white); err != nil {
		return err
	}
	return d.Close()
}

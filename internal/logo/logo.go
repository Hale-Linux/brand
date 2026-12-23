// Package logo draws the mark of Hale, the ring resting on its line, and the lines that carry the
// name with it.
package logo

import (
	"fmt"
	"math"
	"strings"

	"github.com/Hale-Linux/brand"
	"github.com/Hale-Linux/brand/draw"
	"github.com/Hale-Linux/brand/ring"
	"github.com/Hale-Linux/brand/typeset"
)

// Mark is the drawing in a square of Size pixels: a ring of diameter D standing on a line.
type Mark struct {
	Size, D, Stroke, Top float64
	Line, Inset          float64 // height of the line, its distance from the sides
}

// Master is the drawing for every size that has no fitted one.
var Master = Mark{Size: 64, D: 46, Stroke: 5, Top: 6.5, Line: 5, Inset: 1}

// Small sizes are drawn on whole pixels: the line and the ring's extremes fall on their borders.
var fitted = map[int]Mark{
	16: {Size: 16, D: 12, Stroke: 1.75, Top: 1, Line: 2, Inset: 0},
	22: {Size: 22, D: 16, Stroke: 2, Top: 2, Line: 2, Inset: 0},
	24: {Size: 24, D: 18, Stroke: 2, Top: 2, Line: 2, Inset: 0},
	32: {Size: 32, D: 24, Stroke: 2.6, Top: 2, Line: 3, Inset: 0},
	48: {Size: 48, D: 34, Stroke: 3.75, Top: 5, Line: 4, Inset: 1},
}

// For returns the drawing for a size in pixels.
func For(size int) Mark {
	if m, ok := fitted[size]; ok {
		return m
	}
	f := float64(size) / Master.Size
	m := Master
	return Mark{float64(size), m.D * f, m.Stroke * f, m.Top * f, m.Line * f, m.Inset * f}
}

// Ring and Bar are the two parts as SVG path data; the ring is stroked, the bar filled.
func (m Mark) Ring() string { return ring.Circle(m.Size/2, m.Top+m.D/2, (m.D-m.Stroke)/2) }

// Bar is the line under the ring.
func (m Mark) Bar() string {
	return fmt.Sprintf("M%s %sh%sv%sh%sz", ring.Num(m.Inset), ring.Num(m.Top+m.D), ring.Num(m.Size-2*m.Inset), ring.Num(m.Line), ring.Num(2*m.Inset-m.Size))
}

// Paths are the areas of ring and bar.
func (m Mark) Paths() (circle, bar draw.Path) {
	return draw.MustParse(m.Ring()).Stroke(m.Stroke), draw.MustParse(m.Bar())
}

// Colors of a drawing, as SVG paint: "#B08D57" or "currentColor".
type Colors struct{ Ring, Rest string }

// Palettes of the files in logo/. Bronze keeps 3:1 on light and on dark and is the one to use where
// the background is not known.
func Palettes() map[string]Colors {
	t := brand.Load()
	bronze := t.Moods.Night.Bronze.Hex()
	return map[string]Colors{
		"":       {bronze, bronze},
		"-night": {bronze, t.Moods.Night.Text.Hex()},
		"-day":   {t.Moods.Day.Ring.Hex(), t.Moods.Day.Text.Hex()},
		"-mono":  {"currentColor", "currentColor"},
	}
}

func svg(w, h float64, title, body string) string {
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%s" height="%s" viewBox="0 0 %[1]s %[2]s" role="img" aria-label="%s">%s</svg>`+"\n",
		ring.Num(w), ring.Num(h), title, body)
}

func (m Mark) body(c Colors) string {
	return fmt.Sprintf(`<path d="%s" fill="none" stroke="%s" stroke-width="%s"/><path d="%s" fill="%s"/>`,
		m.Ring(), c.Ring, ring.Num(m.Stroke), m.Bar(), c.Rest)
}

// SVG is the mark alone.
func (m Mark) SVG(c Colors) string { return svg(m.Size, m.Size, "Hale", m.body(c)) }

// word sets the name in the headings' typeface. It starts at (0, 0), its top left corner, and has the
// given height of a capital letter.
func word(capital float64) (c [][]draw.Curve, w, h float64, err error) {
	f := typeset.Heading()
	st := typeset.Style{Font: f, Size: capital / f.CapHeight, Tracking: brand.Load().Type.HeadingTracking}
	c, _, err = st.Curves("Hale")
	if err != nil {
		return nil, 0, 0, err
	}
	lo, hi, _ := outline(c).Bounds()
	for _, pts := range c {
		for i := range pts {
			pts[i].At.X -= lo.X
			pts[i].At.Y -= lo.Y
		}
	}
	return c, hi.X - lo.X, hi.Y - lo.Y, nil
}

func outline(c [][]draw.Curve) (p draw.Path) {
	for _, pts := range c {
		p = append(p, draw.Contour(pts))
	}
	return p
}

func letters(c [][]draw.Curve, x, y float64, paint string) string {
	var b strings.Builder
	for _, pts := range c {
		moved := make([]draw.Curve, len(pts))
		for i, p := range pts {
			moved[i] = draw.Curve{At: draw.Point{X: p.At.X + x, Y: p.At.Y + y}, On: p.On}
		}
		b.WriteString(draw.ContourData(moved, ring.Num))
	}
	return fmt.Sprintf(`<path d="%s" fill="%s"/>`, b.String(), paint)
}

// WordSVG is the name alone.
func WordSVG(c Colors) (string, error) {
	p, w, h, err := word(40)
	if err != nil {
		return "", err
	}
	return svg(math.Ceil(w), math.Ceil(h), "Hale", letters(p, 0, 0, c.Rest)), nil
}

const (
	gap     = 16  // between mark and name
	capital = .74 // height of the H, in ring diameters
)

// lockup places the name beside the mark. The letters stand on the same line as the ring.
func lockup() (c [][]draw.Curve, x, y, width float64, err error) {
	c, w, h, err := word(Master.D * capital)
	return c, Master.Size + gap, Master.Top + Master.D + Master.Line - h, math.Ceil(Master.Size + gap + w + 1), err
}

// Lockup is mark and name side by side, as areas: the ring, and everything else.
func Lockup() (circle, rest draw.Path, w, h float64, err error) {
	c, x, y, w, err := lockup()
	if err != nil {
		return nil, nil, 0, 0, err
	}
	circle, bar := Master.Paths()
	return circle, append(bar, outline(c).Transform(1, x, y)...), w, Master.Size, nil
}

// LockupSVG is Lockup as a file.
func LockupSVG(col Colors) (string, error) {
	c, x, y, w, err := lockup()
	if err != nil {
		return "", err
	}
	return svg(w, Master.Size, "Hale", Master.body(col)+letters(c, x, y, col.Rest)), nil
}

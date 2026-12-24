package icons

import (
	"image"
	"maps"
	"slices"

	"github.com/Hale-Linux/brand"
	"github.com/Hale-Linux/brand/draw"
	"github.com/Hale-Linux/brand/internal/output"
	"github.com/Hale-Linux/brand/internal/sheet"
	"github.com/Hale-Linux/brand/typeset"
)

// GenerateSheets writes one contact sheet for each theme.
func GenerateSheets(dir string) error {
	d := output.New(dir)
	for _, t := range Themes() {
		m, err := t.Sheet()
		if err != nil {
			return err
		}
		b, err := draw.PNG(m)
		if err != nil {
			return err
		}
		if err := d.Write("icons-"+t.Name+".png", b); err != nil {
			return err
		}
	}
	return d.Close()
}

// Sheet shows every drawing once, at 48, 22 and 16 pixels, under the first name it has. What Hale-line
// has from Hale is on the sheet of Hale.
func (t Theme) Sheet() (*image.NRGBA, error) {
	all, err := drawings()
	if err != nil {
		return nil, err
	}
	every, err := names(all)
	if err != nil {
		return nil, err
	}
	list := t.names(every)
	groups := map[string][]string{}
	shown := map[string]bool{}
	order := []string{"Status", "Devices", "Places", "MimeTypes", "Applications", "Actions", "Categories", "Emblems"}
	for _, context := range order {
		for _, n := range slices.Sorted(maps.Keys(list)) {
			if e := list[n]; e.context == context && e.first == n && e.line == t.lines && !shown[e.drawing] {
				shown[e.drawing] = true
				groups[context] = append(groups[context], n)
			}
		}
	}
	const cols, w, h, head = 9, 176, 104, 76
	height := 24
	for _, g := range groups {
		height += head + (len(g)+cols-1)/cols*h
	}
	s := sheet.New(cols*w+24, height, t.Mood.Base)
	top := 0.0
	for _, context := range order {
		g := groups[context]
		if len(g) == 0 {
			continue
		}
		title := typeset.Style{Font: typeset.Heading(), Size: 22, Tracking: brand.Load().Type.HeadingTracking}
		if _, err := s.Text(title, 24, top+48, context, t.Mood.Text); err != nil {
			return nil, err
		}
		for i, n := range g {
			x, y := float64(24+i%cols*w), top+head+float64(i/cols*h)
			for _, p := range []struct {
				px   int
				x, y float64
			}{{48, 0, 4}, {22, 62, 16}, {16, 98, 19}} {
				t.paint(all[list[n].drawing], p.px, func(o draw.Path, c brand.Color) { s.Path(o, 1, x+p.x, y+p.y, c) })
			}
			label := n
			if len(label) > 26 {
				label = label[:25] + "…"
			}
			if _, err := s.Text(typeset.Style{Font: typeset.Text(), Size: 11}, x, y+74, label, t.Mood.Text3); err != nil {
				return nil, err
			}
		}
		top += head + float64((len(g)+cols-1)/cols*h)
	}
	return s.Image(), nil
}

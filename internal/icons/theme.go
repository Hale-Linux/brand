// Package icons makes the icon themes from the tables in this directory: Hale and Hale-dark for the
// desktop, where programs of other people keep their own icons, and on top of them Hale-line and
// Hale-line-dark, which draw those as lines too.
//
// The icons are lines on a grid of 24. Every size has its own files, because the line keeps its weight
// on the screen while the drawing grows. Programs of KDE paint them with the colours of the scheme in
// use; for all others each theme carries the colours of its mood.
package icons

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/Hale-Linux/brand"
	"github.com/Hale-Linux/brand/draw"
	"github.com/Hale-Linux/brand/internal/output"
	"github.com/Hale-Linux/brand/ring"
)

// size is one directory: the size it is drawn for, the sizes it serves, the weight of a line in pixels.
type size struct {
	px, from, to int
	line         float64
}

var sizes = []size{{16, 8, 18, 1.3}, {22, 19, 27, 1.5}, {32, 28, 47, 1.7}, {64, 48, 1024, 2.4}}

// Theme is one of the themes.
type Theme struct {
	Name, Inherits, Comment, CommentTR string
	Mood                               brand.Mood
	lines                              bool // draws the programs of other people
}

// Themes lists them: dark is the night, the default.
func Themes() []Theme {
	t := brand.Load()
	return []Theme{
		{"Hale", "breeze,hicolor", "Lines for the day", "Gündüz için çizgiler", t.Moods.Day, false},
		{"Hale-dark", "breeze-dark,hicolor", "Lines for the night", "Gece için çizgiler", t.Moods.Night, false},
		{"Hale-line", "Hale,breeze,hicolor", "Lines for the day, for every program", "Gündüz için çizgiler, bütün uygulamalarda", t.Moods.Day, true},
		{"Hale-line-dark", "Hale-dark,breeze-dark,hicolor", "Lines for the night, for every program", "Gece için çizgiler, bütün uygulamalarda", t.Moods.Night, true},
	}
}

// names are the ones this theme holds.
func (t Theme) names(all map[string]name) map[string]name {
	hale, lines := split(all)
	if t.lines {
		return lines
	}
	return hale
}

func (t Theme) colors() map[string]brand.Color {
	return map[string]brand.Color{
		"Text": t.Mood.Text, "Accent": t.Mood.Accent,
		"NegativeText": t.Mood.Red, "NeutralText": t.Mood.Orange, "PositiveText": t.Mood.Green,
	}
}

// svg writes a drawing for one size.
func (t Theme) svg(parts []part, s size) []byte {
	used := map[string]bool{}
	var body strings.Builder
	for _, p := range parts {
		r := roles[p.kind]
		used[r.class] = true
		paint := `fill="none" stroke="currentColor"`
		if r.filled {
			paint = `fill="currentColor"`
		}
		if r.alpha != 1 {
			paint += fmt.Sprintf(` opacity="%s"`, ring.Num(r.alpha))
		}
		fmt.Fprintf(&body, `<path class="ColorScheme-%s" %s d="%s"/>`, r.class, paint, p.d)
	}
	var style strings.Builder
	for _, c := range slices.Sorted(maps.Keys(used)) {
		fmt.Fprintf(&style, ".ColorScheme-%s{color:%s}", c, t.colors()[c].Hex())
	}
	return fmt.Appendf(nil, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%[1]d" viewBox="0 0 24 24"><style type="text/css" id="current-color-scheme">%s</style><g stroke-width="%s" stroke-linecap="round" stroke-linejoin="round">%s</g></svg>`+"\n",
		s.px, style.String(), ring.Num(s.line*24/float64(s.px)), body.String())
}

func (t Theme) index(used []string) []byte {
	var dirs, scaled, body strings.Builder
	for _, scale := range []int{1, 2, 3} {
		for _, s := range sizes {
			for _, c := range used {
				dir := fmt.Sprintf("%d/%s", s.px, contexts[c])
				list := &dirs
				if scale > 1 {
					dir = fmt.Sprintf("%d@%dx/%s", s.px, scale, contexts[c])
					list = &scaled
				}
				list.WriteString(dir + ",")
				fmt.Fprintf(&body, "\n[%s]\nContext=%s\nSize=%d\nScale=%d\nMinSize=%d\nMaxSize=%d\nType=Scalable\n", dir, c, s.px, scale, s.from, s.to)
			}
		}
	}
	return fmt.Appendf(nil, `[Icon Theme]
Name=%s
Comment=%s
Comment[tr]=%s
Inherits=%s
Example=%s
FollowsColorScheme=true
DesktopDefault=48
DesktopSizes=16,22,32,48,64,128,256
ToolbarDefault=22
ToolbarSizes=16,22,32,48
MainToolbarDefault=22
MainToolbarSizes=16,22,32,48
SmallDefault=16
SmallSizes=16,22,32,48
PanelDefault=48
PanelSizes=16,22,32,48,64,128,256
DialogDefault=32
DialogSizes=16,22,32,48,64,128,256
Directories=%s
ScaledDirectories=%s
%s`, t.Name, t.Comment, t.CommentTR, t.Inherits, map[bool]string{false: "folder", true: "system-file-manager"}[t.lines], strings.TrimSuffix(dirs.String(), ","), strings.TrimSuffix(scaled.String(), ","), body.String())
}

// Generate writes the themes below dir.
func Generate(dir string) error {
	all, err := drawings()
	if err != nil {
		return err
	}
	every, err := names(all)
	if err != nil {
		return err
	}
	for _, t := range Themes() {
		list, used := t.names(every), map[string]bool{}
		d := output.New(dir + "/" + t.Name)
		for _, n := range slices.Sorted(maps.Keys(list)) {
			e := list[n]
			used[e.context] = true
			for _, s := range sizes {
				path := fmt.Sprintf("%d/%s/%s.svg", s.px, contexts[e.context], n)
				if n == e.first {
					err = d.Write(path, t.svg(all[e.drawing], s))
				} else {
					err = d.Link(path, e.first+".svg")
				}
				if err != nil {
					return err
				}
			}
		}
		for _, scale := range []int{2, 3} {
			for _, s := range sizes {
				if err := d.Link(fmt.Sprintf("%d@%dx", s.px, scale), fmt.Sprint(s.px)); err != nil {
					return err
				}
			}
		}
		if err := d.Write("index.theme", t.index(slices.Sorted(maps.Keys(used)))); err != nil {
			return err
		}
		if err := d.Close(); err != nil {
			return err
		}
	}
	return nil
}

// paint draws an icon at the given size, for the contact sheets.
func (t Theme) paint(parts []part, px int, put func(p draw.Path, c brand.Color)) {
	s := sizes[len(sizes)-1]
	for _, z := range sizes {
		if px <= z.to {
			s = z
			break
		}
	}
	f := float64(px) / 24
	for _, p := range parts {
		r := roles[p.kind]
		path := draw.MustParse(p.d).Transform(f, 0, 0)
		if !r.filled {
			path = path.Stroke(s.line * float64(px) / float64(s.px))
		}
		c := t.colors()[r.class]
		c.A = uint8(255 * r.alpha)
		put(path, c)
	}
}

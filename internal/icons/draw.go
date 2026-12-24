package icons

import (
	"embed"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/Hale-Linux/brand/draw"
	"github.com/Hale-Linux/brand/internal/logo"
	"github.com/Hale-Linux/brand/ring"
)

//go:embed drawings-*.txt names.txt
var files embed.FS

// part is one path of a drawing.
type part struct {
	kind byte // see drawings-status.txt
	d    string
}

// role says how a part is painted.
type role struct {
	class  string // the colour of the desktop's scheme that it takes
	filled bool
	alpha  float64
}

var roles = map[byte]role{
	's': {"Text", false, 1}, 'f': {"Text", true, 1},
	'w': {"Text", false, .42}, 'F': {"Text", true, .42},
	'a': {"Accent", false, 1}, 'A': {"Accent", true, 1}, 'l': {"Accent", true, .2},
	'n': {"NegativeText", false, 1}, 'N': {"NegativeText", true, 1},
	'o': {"NeutralText", false, 1}, 'O': {"NeutralText", true, 1},
	'p': {"PositiveText", false, 1}, 'P': {"PositiveText", true, 1},
}

const slash = "M4.500 4.500l15 15"

var (
	circle = regexp.MustCompile(`\(\s*([\d.]+)\s+([\d.]+)\s+([\d.]+)\s*\)`)
	box    = regexp.MustCompile(`\[\s*([\d.]+)\s+([\d.]+)\s+([\d.]+)\s+([\d.]+)\s+([\d.]+)\s*\]`)
	digits = regexp.MustCompile(`\d*\.\d+|\d+`)
)

func numbers(s []string) (out []float64) {
	for _, v := range s {
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			panic(err) // the pattern only lets numbers through
		}
		out = append(out, f)
	}
	return out
}

// expand replaces the shorthands for circles and boxes, and shortens the numbers.
func expand(d string) string {
	d = circle.ReplaceAllStringFunc(d, func(m string) string {
		v := numbers(circle.FindStringSubmatch(m)[1:])
		return ring.Circle(v[0], v[1], v[2])
	})
	d = box.ReplaceAllStringFunc(d, func(m string) string {
		v := numbers(box.FindStringSubmatch(m)[1:])
		x, y, w, h, r := v[0], v[1], v[2], v[3], v[4]
		n := ring.Num
		return fmt.Sprintf("M%s %sh%sa%[5]s %[5]s 0 0 1 %[5]s %[5]sv%[4]sa%[5]s %[5]s 0 0 1 -%[5]s %[5]sh-%[3]sa%[5]s %[5]s 0 0 1 -%[5]s -%[5]sv-%[4]sa%[5]s %[5]s 0 0 1 %[5]s -%[5]sz",
			n(x+r), n(y), n(w-2*r), n(h-2*r), n(r))
	})
	return digits.ReplaceAllStringFunc(strings.Join(strings.Fields(d), " "), func(m string) string {
		return ring.Num(numbers([]string{m})[0])
	})
}

// drawings reads the text files and adds what is calculated: the ring in its states, the mark, the
// battery at every level.
func drawings() (map[string][]part, error) {
	out := map[string][]part{
		"working": {{'s', ring.Idle(18, 1.5)[0].D}, {'A', ring.Heavy(18, 1.5, -40).D}},
		"memo":    {{'s', ring.Idle(18, 1.5)[0].D}, {'A', ring.Heavy(18, 1.5, -40).D}},
	}
	for name, parts := range out {
		out[name] = shift(parts, 3, 3)
	}
	broken := ring.Broken(20, 1.5, 1)
	out["failed"] = append(shift([]part{{'n', broken[0].D}, {'n', broken[1].D}}, 2, 2), part{'n', "M12 8v4.700"}, part{'N', expand("(12 15.700 1.050)")})
	out["waiting"] = append(shift([]part{{'s', ring.Open(18, 1.5, ring.OpenGap())[0].D}}, 3, 3),
		part{'s', "M9.800 10a2.300 2.300 0 1 1 3.300 2.100c-.7.4-1.100.9-1.100 1.700"}, part{'f', expand("(12 16.300 1)")})
	m := logo.Mark{Size: 24, D: 17, Stroke: 1.5, Top: 2.25, Line: 1.5}
	out["hale"] = []part{{'a', m.Ring()}, {'s', "M1.500 20h21"}}

	names, err := files.ReadDir(".")
	if err != nil {
		return nil, err
	}
	for _, e := range names {
		if !strings.HasPrefix(e.Name(), "drawings-") {
			continue
		}
		b, err := files.ReadFile(e.Name())
		if err != nil {
			return nil, err
		}
		for i, line := range strings.Split(string(b), "\n") {
			if line = strings.TrimSpace(line); line == "" || line[0] == '#' {
				continue
			}
			if err := read(out, line); err != nil {
				return nil, fmt.Errorf("%s:%d: %w", e.Name(), i+1, err)
			}
		}
	}
	for level := 0; level <= 100; level += 10 {
		body, kind := out["battery"], byte('f')
		if level <= 10 {
			kind = 'N'
		} else if level <= 20 {
			kind = 'O'
		}
		charge := func(k byte) []part {
			if level == 0 {
				return nil
			}
			return []part{{k, fmt.Sprintf("M5.200 10.200h%sv3.600H5.200z", ring.Num(11.2*float64(max(level, 12))/100))}}
		}
		out[fmt.Sprintf("battery-%03d", level)] = append(slices.Clone(body), charge(kind)...)
		out[fmt.Sprintf("battery-%03d-charging", level)] = append(charge('F'), out["battery-charging"]...)
	}
	return out, nil
}

func read(out map[string][]part, line string) error {
	name, rest, ok := strings.Cut(line, " = ")
	if !ok {
		return fmt.Errorf("no \" = \" in %q", line)
	}
	if out[name] != nil {
		return fmt.Errorf("%s is drawn twice", name)
	}
	var parts []part
	for _, p := range strings.Split(rest, ";") {
		p = strings.TrimSpace(p)
		word, d, _ := strings.Cut(p, " ")
		switch {
		case word == "on" || word == "off":
			base := out[d]
			if base == nil {
				return fmt.Errorf("%s uses %q, which is not drawn yet", name, d)
			}
			for _, b := range base {
				if word == "off" {
					filled := roles[b.kind].filled
					if b.kind = 'w'; filled {
						b.kind = 'F'
					}
				}
				parts = append(parts, b)
			}
			if word == "off" {
				parts = append(parts, part{'s', slash})
			}
		case len(word) == 1 && roles[word[0]].class != "":
			d = expand(d)
			if _, err := draw.Parse(d); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			parts = append(parts, part{word[0], d})
		default:
			return fmt.Errorf("%s: unknown part %q", name, word)
		}
	}
	out[name] = parts
	return nil
}

// shift moves parts whose commands are absolute at the start of each line and relative or arcs after
// it; the ring's paths are the only ones it is used for.
func shift(parts []part, x, y float64) []part {
	out := make([]part, len(parts))
	for i, p := range parts {
		moved := draw.MustParse(p.d).Transform(1, x, y)
		var b strings.Builder
		for _, l := range moved {
			for j, q := range l.Points {
				b.WriteString(map[bool]string{true: "M", false: "L"}[j == 0])
				b.WriteString(ring.Num(q.X) + " " + ring.Num(q.Y))
			}
			if l.Closed {
				b.WriteString("Z")
			}
		}
		out[i] = part{p.kind, b.String()}
	}
	return out
}

// name is one icon name: the drawing it shows and where it belongs.
type name struct {
	drawing, context, first string
	line                    bool // only for whoever chooses lines for all programs
}

// contexts and their directories.
var contexts = map[string]string{
	"Status": "status", "Devices": "devices", "Places": "places", "MimeTypes": "mimetypes",
	"Applications": "apps", "Categories": "preferences", "Emblems": "emblems", "Actions": "actions",
}

// names reads names.txt.
func names(known map[string][]part) (map[string]name, error) {
	b, err := files.ReadFile("names.txt")
	if err != nil {
		return nil, err
	}
	out := map[string]name{}
	context, line := "", false
	first := map[string]string{} // context and drawing to the file that holds it
	add := func(n, drawing string) error {
		if known[drawing] == nil {
			return fmt.Errorf("%s shows %q, which is not drawn", n, drawing)
		}
		if old, twice := out[n]; twice {
			return fmt.Errorf("%s is named twice, for %s and %s", n, old.drawing, drawing)
		}
		key := fmt.Sprint(context, "/", drawing, line) // no link leads from one theme into another
		if first[key] == "" {
			first[key] = n
		}
		out[n] = name{drawing, context, first[key], line}
		return nil
	}
	for i, text := range strings.Split(string(b), "\n") {
		text = strings.TrimSpace(text)
		switch {
		case text == "" || text[0] == '#':
			continue
		case text[0] == '[':
			context = strings.Trim(text, "[]")
			if line = context == "Lines"; line {
				context = "Applications"
			}
			if contexts[context] == "" {
				return nil, fmt.Errorf("names.txt:%d: unknown context %q", i+1, context)
			}
			continue
		}
		drawing, list, ok := strings.Cut(text, ":")
		if !ok {
			return nil, fmt.Errorf("names.txt:%d: no colon", i+1)
		}
		for _, w := range strings.Fields(list) {
			for _, n := range braces(w) {
				if err := add(n, drawing); err != nil {
					return nil, fmt.Errorf("names.txt:%d: %w", i+1, err)
				}
			}
		}
	}
	context, line = "Status", false
	words := map[string]int{"empty": 0, "caution": 10, "low": 20, "good": 60, "full": 100}
	for level := 0; level <= 100; level += 10 {
		for _, c := range []string{"", "-charging"} {
			d := fmt.Sprintf("battery-%03d%s", level, c)
			list := []string{d}
			for _, w := range slices.Sorted(maps.Keys(words)) {
				if words[w] == level {
					list = append(list, "battery-"+w+c)
				}
			}
			for _, n := range list {
				if err := add(n, d); err != nil {
					return nil, err
				}
			}
		}
	}
	return out, nil
}

// find is how KDE looks for an icon inside one theme: the name itself, then ever shorter names. Only
// when a theme has none of them, the ones it inherits are asked.
func find(has func(string) bool, n string) string {
	for !has(n) {
		i := strings.LastIndexByte(n, '-')
		if i < 0 {
			return ""
		}
		n = n[:i]
	}
	return n
}

// split divides the names between the theme for everybody and the one with lines for all programs.
// That one also repeats the longer names that one of its own would hide: preferences-system there must
// not answer for preferences-system-time.
func split(all map[string]name) (hale, lines map[string]name) {
	hale, lines = map[string]name{}, map[string]name{}
	for n, e := range all {
		if e.line {
			lines[n] = e
		} else {
			hale[n] = e
		}
	}
	hides := func(n string) bool { return all[n].line }
	for _, n := range slices.Sorted(maps.Keys(hale)) {
		if e := hale[n]; find(hides, n) != "" {
			e.first = n // a file of its own: what it links to may not be here
			lines[n] = e
		}
	}
	return hale, lines
}

// braces writes out every combination of a{b,c}d.
func braces(s string) []string {
	i := strings.IndexByte(s, '{')
	if i < 0 {
		return []string{s}
	}
	j := i + strings.IndexByte(s[i:], '}')
	var out []string
	for _, w := range strings.Split(s[i+1:j], ",") {
		out = append(out, braces(s[:i]+w+s[j+1:])...)
	}
	return out
}

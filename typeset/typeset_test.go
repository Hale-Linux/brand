package typeset

import (
	"math"
	"testing"

	"github.com/Hale-Linux/brand/draw"
)

func TestWidths(t *testing.T) {
	f := Text()
	_, zero, _ := Style{Font: f, Size: 100, Tabular: true}.Line("0")
	for _, c := range "123456789" {
		if _, w, err := (Style{Font: f, Size: 100, Tabular: true}).Line(string(c)); err != nil || math.Abs(w-zero) > 1e-9 {
			t.Errorf("figure %c is %.2f wide, 0 is %.2f (%v)", c, w, zero, err)
		}
	}
	_, plain, _ := Style{Font: f, Size: 100}.Line("A")
	_, v, _ := Style{Font: f, Size: 100}.Line("V")
	_, av, _ := Style{Font: f, Size: 100}.Line("AV")
	if av >= plain+v-1 {
		t.Errorf("AV is not kerned: %.2f, letters %.2f", av, plain+v)
	}
}

// The words of Hale are Turkish and English. Every letter must be drawn, and differ from its bare form.
func TestTurkish(t *testing.T) {
	for name, f := range map[string]*Font{"Inter": Text(), "Inter Medium": Medium(), "Inter SemiBold": SemiBold(), "Schibsted 600": Heading(), "Schibsted 500": Display()} {
		s := Style{Font: f, Size: 64}
		for _, pair := range []string{"ıi", "Iİ", "sş", "SŞ", "gğ", "GĞ", "cç", "oö", "uü", "aâ"} {
			r := []rune(pair)
			a, _, err1 := s.Line(string(r[0]))
			b, _, err2 := s.Line(string(r[1]))
			if err1 != nil || err2 != nil {
				t.Errorf("%s: %s: %v %v", name, pair, err1, err2)
				continue
			}
			if d := ink(b) - ink(a); d < 8 {
				t.Errorf("%s: %s look the same (difference %.1f)", name, pair, d)
			}
		}
	}
	if _, _, err := (Style{Font: Text(), Size: 10}).Line("日"); err == nil {
		t.Error("a missing character was not reported")
	}
}

func ink(p draw.Path) (n float64) {
	m := draw.NewMask(120, 120)
	m.Fill(p.Transform(1, 20, 80))
	for _, v := range m.A {
		n += float64(v)
	}
	return n
}

func TestDamagedFiles(t *testing.T) {
	b, err := inter.ReadFile("fonts/Inter-Regular.ttf")
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{0, 3, 11, 40, 300, 5000, len(b) / 2, len(b) - 1} {
		if _, err := Open(b[:n]); err == nil {
			t.Errorf("a file of %d bytes was accepted", n)
		}
	}
}

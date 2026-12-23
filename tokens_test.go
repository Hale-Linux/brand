package brand

import (
	"math"
	"reflect"
	"testing"
)

func TestTokensAreComplete(t *testing.T) {
	tok := Load()
	for name, m := range map[string]Mood{"night": tok.Moods.Night, "day": tok.Moods.Day, "approval": tok.Moods.Approval} {
		v := reflect.ValueOf(m)
		for i := range v.NumField() {
			if what := v.Type().Field(i).Name; v.Field(i).Interface().(Color) == (Color{}) && what != "Shadow" {
				t.Errorf("%s has no %s", name, what)
			}
		}
	}
	if tok.Radius != 5 || tok.Ring.OpenAt != -40 || len(tok.Type.Heading) == 0 {
		t.Error("sizes were not read")
	}
}

// The README promises 4.5:1 for text and 3:1 for rings, in every palette and on every surface.
func TestContrast(t *testing.T) {
	tok := Load()
	for name, m := range map[string]Mood{"night": tok.Moods.Night, "day": tok.Moods.Day, "approval": tok.Moods.Approval} {
		for surface, back := range map[string]Color{"sky": m.Sky, "base": m.Base, "sheet": m.Sheet, "panel": m.Panel} {
			for what, c := range map[string]Color{"text": m.Text, "text2": m.Text2, "text3": m.Text3, "accentText": m.AccentText, "red": m.Red, "green": m.Green, "orange": m.Orange} {
				if r := Contrast(c.Over(back), back); r < 4.5 {
					t.Errorf("%s: %s on %s is %.2f:1, text needs 4.5:1", name, what, surface, r)
				}
			}
			if r := Contrast(m.Ring.Over(back), back); r < 3 {
				t.Errorf("%s: ring on %s is %.2f:1, needs 3:1", name, surface, r)
			}
		}
		if name == "day" {
			for _, back := range []Color{tok.Sky.Day.Top, tok.Sky.Day.Middle, tok.Sky.Day.Bottom} {
				for what, c := range map[string]Color{"text": m.Text, "text2": m.Text2, "text3": m.Text3, "accentText": m.AccentText} {
					if r := Contrast(c, back); r < 4.5 {
						t.Errorf("day: %s on the sky's %s is %.2f:1", what, back.Hex(), r)
					}
				}
			}
		}
		if r := Contrast(m.OnAction, m.Action); r < 4.5 {
			t.Errorf("%s: onAction is %.2f:1", name, r)
		}
		if r := Contrast(m.OnAccent, m.Accent); r < 4.5 {
			t.Errorf("%s: onAccent is %.2f:1", name, r)
		}
	}
}

func TestParseColor(t *testing.T) {
	if c, err := ParseColor("#B08D5742"); err != nil || c != (Color{0xB0, 0x8D, 0x57, 0x42}) {
		t.Errorf("got %v %v", c, err)
	}
	for _, s := range []string{"", "#", "B08D57", "#B08D5", "#GGGGGG", "#B08D57421", "#+08D57"} {
		if _, err := ParseColor(s); err == nil {
			t.Errorf("%q was accepted", s)
		}
	}
	if c := (Color{255, 255, 255, 128}).Over(Color{0, 0, 0, 255}); c.R != 128 {
		t.Errorf("half white on black is %v", c)
	}
	if v := FromLinear(ToLinear(0.42)); math.Abs(v-0.42) > 1e-9 {
		t.Errorf("round trip gave %v", v)
	}
}

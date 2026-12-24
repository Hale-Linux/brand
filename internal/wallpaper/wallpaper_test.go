package wallpaper

import (
	"bytes"
	"encoding/json"
	"image/png"
	"os"
	"testing"

	"github.com/Hale-Linux/brand/internal/output"
	"github.com/Hale-Linux/brand/sky"
)

const dir = "../../wallpapers"

func TestFilesAreUpToDate(t *testing.T) {
	m, err := output.ReadManifest(dir + "/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Check(dir, Samples(), .01); err != nil {
		t.Errorf("%v; run: make generate", err)
	}
}

// Plasma only offers the change between day and night when both directories hold the same sizes.
func TestPackages(t *testing.T) {
	for _, p := range Packages {
		b, err := os.ReadFile(dir + "/" + p.ID + "/metadata.json")
		if err != nil {
			t.Fatal(err)
		}
		var meta struct{ KPlugin struct{ Id, Name string } }
		if err := json.Unmarshal(b, &meta); err != nil || meta.KPlugin.Id != p.ID || meta.KPlugin.Name == "" {
			t.Errorf("%s: %v %+v", p.ID, err, meta)
		}
		for _, d := range []string{"images", "images_dark"} {
			e, err := os.ReadDir(dir + "/" + p.ID + "/contents/" + d)
			if err != nil || len(e) != len(p.Sizes()) {
				t.Errorf("%s/%s has %d pictures, wanted %d (%v)", p.ID, d, len(e), len(p.Sizes()), err)
			}
			limit := int64(200 << 10)
			if p.Look != "" {
				limit = 900 << 10
			}
			for _, f := range e {
				if i, err := f.Info(); err != nil || i.Size() > limit {
					t.Errorf("%s is too large (%v)", f.Name(), err)
				}
			}
		}
	}
}

func TestPlainSkies(t *testing.T) {
	for _, m := range []sky.Mood{sky.Night, sky.Day} {
		b, err := Plain(m)
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}
		if s := img.Bounds().Size(); s.X != 1920 || s.Y != 1080 {
			t.Errorf("the plain sky is %v", s)
		}
		if s := Steps(img); s < .2 {
			t.Errorf("mood %d: only %.0f%% of the neighbours differ, the sky will show steps", m, s*100)
		}
		if len(b) > 1<<20 {
			t.Errorf("mood %d: %d kB", m, len(b)>>10)
		}
	}
}

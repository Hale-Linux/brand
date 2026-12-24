package avatars

import (
	"bytes"
	"encoding/json"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

func TestTheOrderAndTheNamesAreThoseOfTheContract(t *testing.T) {
	if n := len(All); n < 12 || n > 16 {
		t.Fatalf("%d pictures", n)
	}
	seen := map[string]bool{}
	for _, a := range All {
		if !regexp.MustCompile(`^[a-z][a-z0-9-]{0,31}$`).MatchString(a.Name) || a.TR == "" || a.EN == "" || seen[a.Name] || seen[a.EN] {
			t.Errorf("%q cannot be used", a.Name)
		}
		seen[a.Name], seen[a.EN] = true, true
	}
}

// In the size of a list the circle has 48 pixels. Two pictures have to differ clearly there.
func TestNoTwoLookAlikeWhenTheyAreSmall(t *testing.T) {
	const n = 12
	var small [][n * n][3]float64
	for _, a := range All {
		var s [n * n][3]float64
		for i := range s {
			x, y := (float64(i%n)+.5)/n*2-1, (float64(i/n)+.5)/n*2-1
			for k := range 16 {
				c := a.paint(x+(float64(k%4)-1.5)/(2*n), y+(float64(k/4)-1.5)/(2*n))
				for j := range c {
					s[i][j] += c[j] / 16
				}
			}
		}
		small = append(small, s)
	}
	for i := range small {
		for j := range i {
			sum, count := 0.0, 0.0
			for k := range small[i] {
				if math.Hypot(float64(k%n)-5.5, float64(k/n)-5.5) > 6 {
					continue
				}
				a, b := small[i][k], small[j][k]
				sum += math.Sqrt(math.Pow(a[0]-b[0], 2) + math.Pow(a[1]-b[1], 2) + math.Pow(a[2]-b[2], 2))
				count++
			}
			if d := sum / count; d < 38 {
				t.Errorf("%s and %s differ by only %.0f", All[i].Name, All[j].Name, d)
			}
		}
	}
}

func TestWhatIsWrittenCanBeRead(t *testing.T) {
	dir := t.TempDir()
	if err := Generate(dir); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "index.json"))
	if err != nil {
		t.Fatal(err)
	}
	var index []struct{ Name, TR, EN string }
	if err := json.Unmarshal(data, &index); err != nil || len(index) != len(All) {
		t.Fatalf("%v: %s", err, data)
	}
	for _, a := range index {
		data, err := os.ReadFile(filepath.Join(dir, a.Name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		c, err := png.DecodeConfig(bytes.NewReader(data))
		if err != nil || c.Width != Size || c.Height != Size {
			t.Errorf("%s: %v %v", a.Name, c, err)
		}
		if len(data) > 400_000 {
			t.Errorf("%s has %d bytes", a.Name, len(data))
		}
	}
}

func TestSheet(t *testing.T) {
	out := os.Getenv("HALE_BRAND_OUT")
	if out == "" {
		t.Skip("only for looking: HALE_BRAND_OUT=folder")
	}
	f, err := os.Create(filepath.Join(out, "avatars.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, Sheet()); err != nil {
		t.Fatal(err)
	}
}

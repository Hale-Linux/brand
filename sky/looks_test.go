package sky

import "testing"

var looks = []Look{Eclipse, Sea, Ridges, Trails, Frost}

// The night must stay dark and the day light on wide and upright screens, or words on them get lost.
func TestLooks(t *testing.T) {
	for _, l := range looks {
		mean := map[Mood]float64{}
		for _, m := range []Mood{Night, Day} {
			for _, size := range [][2]int{{480, 270}, {270, 480}} {
				img := Scene{W: size[0], H: size[1], Mood: m, Look: l}.Paint()
				sum := 0.0
				for i := 0; i < len(img.Pix); i += 4 {
					sum += float64(img.Pix[i+1])
				}
				mean[m] = sum / float64(size[0]*size[1])
				if m == Night && mean[m] > 80 || m == Day && mean[m] < 150 {
					t.Errorf("%s, mood %d, %v: the average is %.0f", l, m, size, mean[m])
				}
			}
		}
	}
}

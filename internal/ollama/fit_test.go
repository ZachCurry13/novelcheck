package ollama

import "testing"

func TestFitOf(t *testing.T) {
	for _, c := range []struct {
		size, vram float64
		want       string
	}{{3.3, 6, "fits"}, {4.7, 6, "tight"}, {4.5, 6, "fits"}, {8.1, 6, "too_big"}, {1.9, 0, "too_big"}} {
		if got := FitOf(c.size, c.vram); got != c.want {
			t.Errorf("%.1f GB on %.1f GB = %s, want %s", c.size, c.vram, got, c.want)
		}
	}
}

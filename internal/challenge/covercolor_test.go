package challenge

import (
	"image"
	"image/color"
	"slices"
	"testing"
)

func fill(c ...color.RGBA) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, 100, 150))
	for y := 0; y < 150; y++ {
		for x := 0; x < 100; x++ {
			img.Set(x, y, c[x*len(c)/100])
		}
	}
	return img
}

func TestColors(t *testing.T) {
	pink, black, gold := color.RGBA{240, 120, 190, 255}, color.RGBA{15, 15, 20, 255}, color.RGBA{200, 160, 40, 255}
	if got := Colors(fill(pink)); !slices.Equal(got, []string{"pink"}) {
		t.Fatalf("pink cover: %v", got)
	}
	if got := Colors(fill(black, black, gold)); !slices.Equal(got, []string{"black", "gold"}) {
		t.Fatalf("mostly black with gold: %v", got)
	}
	rainbow := Colors(fill(color.RGBA{220, 30, 30, 255}, color.RGBA{240, 200, 30, 255}, color.RGBA{30, 180, 60, 255}, color.RGBA{30, 80, 220, 255}, color.RGBA{140, 40, 200, 255}))
	if !slices.Contains(rainbow, "colorful") {
		t.Fatalf("five hues: %v", rainbow)
	}
	if got := Colors(fill(color.RGBA{128, 128, 130, 255})); !slices.Equal(got, []string{"grey"}) {
		t.Fatalf("grey: %v", got)
	}
}

package challenge

import (
	"image"
	_ "image/jpeg" // covers are JPEG or PNG
	_ "image/png"
	"io"
	"math"
	"sort"
)

// CoverColors reads a cover image and names its main colors, most of the cover first: black, grey, white, red,
// orange, gold, green, blue, purple, pink; plus "colorful" when four or more hues each cover a fair part of it.
func CoverColors(r io.Reader) ([]string, error) {
	img, _, err := image.Decode(io.LimitReader(r, 20<<20))
	if err != nil {
		return nil, err
	}
	return Colors(img), nil
}

// Colors names the main colors of an image (see CoverColors).
func Colors(img image.Image) []string {
	b := img.Bounds()
	step := max(1, int(math.Sqrt(float64(b.Dx()*b.Dy())/3000))) // about 3,000 samples, whatever the size
	count, total := map[string]int{}, 0
	for y := b.Min.Y; y < b.Max.Y; y += step {
		for x := b.Min.X; x < b.Max.X; x += step {
			r, g, bl, _ := img.At(x, y).RGBA()
			count[colorName(float64(r)/65535, float64(g)/65535, float64(bl)/65535)]++
			total++
		}
	}
	if total == 0 {
		return nil
	}
	type kv struct {
		name string
		n    int
	}
	var list []kv
	hues := 0
	for name, n := range count {
		share := float64(n) / float64(total)
		if share >= 0.08 && name != "black" && name != "grey" && name != "white" {
			hues++
		}
		if share >= 0.15 {
			list = append(list, kv{name, n})
		}
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].n > list[j].n || list[i].n == list[j].n && list[i].name < list[j].name
	})
	out := make([]string, 0, len(list)+1)
	for _, c := range list {
		out = append(out, c.name)
	}
	if hues >= 4 {
		out = append(out, "colorful")
	}
	return out
}

// colorName puts one pixel (0..1 per channel) in a named bucket.
func colorName(r, g, b float64) string {
	hi, lo := math.Max(r, math.Max(g, b)), math.Min(r, math.Min(g, b))
	v, d := hi, hi-lo
	s := 0.0
	if hi > 0 {
		s = d / hi
	}
	switch {
	case v < 0.18:
		return "black"
	case s < 0.15 && v > 0.85:
		return "white"
	case s < 0.15:
		return "grey"
	}
	var h float64
	switch hi {
	case r:
		h = math.Mod((g-b)/d, 6)
	case g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}
	h *= 60
	if h < 0 {
		h += 360
	}
	switch {
	case (h < 15 || h >= 345) && s < 0.55 && v > 0.7:
		return "pink" // light, soft red reads as pink
	case h < 15 || h >= 345:
		return "red"
	case h < 40:
		return "orange"
	case h < 70:
		return "gold"
	case h < 170:
		return "green"
	case h < 255:
		return "blue"
	case h < 290:
		return "purple"
	default:
		return "pink"
	}
}

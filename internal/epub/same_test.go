package epub

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
)

// prose makes n words that no other seed makes in this order.
func prose(seed uint64, n int) string {
	r := rand.New(rand.NewPCG(seed, 1))
	words := strings.Fields("harbor lantern quiet water stone keeper morning letter salt window ember road winter glass orchard bell river")
	out := make([]string, n)
	for i := range out {
		out[i] = words[r.IntN(len(words))]
	}
	return strings.Join(out, " ")
}

func TestSameText(t *testing.T) {
	book := func(chapters ...string) string {
		files := map[string]string{"META-INF/container.xml": `<container><rootfiles><rootfile full-path="c.opf"/></rootfiles></container>`}
		var items, spine string
		for i, c := range chapters {
			items += fmt.Sprintf(`<item id="c%d" href="c%d.xhtml" media-type="application/xhtml+xml"/>`, i, i)
			spine += fmt.Sprintf(`<itemref idref="c%d"/>`, i)
			files[fmt.Sprintf("c%d.xhtml", i)] = "<html><body><p>" + c + "</p></body></html>"
		}
		files["c.opf"] = `<package><manifest>` + items + `</manifest><spine>` + spine + `</spine></package>`
		return writeEPUB(t, files)
	}
	one, two, three := prose(1, 6000), prose(2, 6000), prose(3, 6000)
	own := book(one)
	for name, c := range map[string]struct {
		other string
		want  bool
	}{
		"the same book in other chapters, with other punctuation": {book("Copyright", strings.ToUpper(one[:len(one)/2]), strings.ReplaceAll(one[len(one)/2:], " ", ", ")), true},
		"with the first chapters of the next book at the end":     {book(one, two[:len(two)/4]), true},
		"another book":      {book(two), false},
		"a set that has it": {book(one, two, three), false},
	} {
		for _, pair := range [][2]string{{own, c.other}, {c.other, own}} {
			if got, err := SameText(pair[0], pair[1]); err != nil || got != c.want {
				t.Errorf("%s: %v %v", name, got, err)
			}
		}
	}
	if same, err := SameText(own, book("Only a few words.")); err == nil || same {
		t.Error("a book with hardly any text can't be compared")
	}
}

package epub

import (
	"math"
	"strings"
	"testing"
)

const placesOPF = `<package><manifest><item id="cover" href="cover.svg" media-type="image/svg+xml"/>
	<item id="a" href="a.xhtml" media-type="application/xhtml+xml"/><item id="b" href="b.xhtml" media-type="application/xhtml+xml"/></manifest>
	<spine><itemref idref="cover"/><itemref idref="gone"/><itemref idref="a"/><itemref idref="b"/></spine></package>`

func placesOf(t *testing.T, a, b string) *Places {
	t.Helper()
	p, err := ReadPlaces(writeEPUB(t, map[string]string{
		"META-INF/container.xml": `<container><rootfiles><rootfile full-path="content.opf"/></rootfiles></container>`,
		"content.opf":            placesOPF, "cover.svg": "<svg/>", "a.xhtml": a, "b.xhtml": b,
	}))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// A place is found by its way through the file, whichever way KOReader writes the numbers, and a place the file doesn't have is
// not found: KOReader would open its first page.
func TestPlaces(t *testing.T) {
	ten := strings.Repeat("ab cde ", 2) // ten letters
	p := placesOf(t,
		`<html><head><title/><style>p {}</style></head><body><h1>`+ten+`</h1><p>`+ten+`</p><p>`+ten+`<br/>`+ten+`</p></body></html>`,
		`<html><head/><body><div class="x"><p><i>`+ten+`</i>`+ten+`</p>
			<p><span>`+ten+`</span></p><p>`+ten+`</p><img src="x.png"/></div><div>`+ten+`</div></body></html>`)
	if p.total != 90 {
		t.Fatalf("%d letters", p.total)
	}
	at := func(place string, from, to float64) {
		t.Helper()
		if f, e, ok := p.At(place); !ok || math.Abs(f*90-from) > 0.01 || math.Abs(e*90-to) > 0.01 {
			t.Errorf("%s: %v to %v (%v), want %v to %v", place, f*90, e*90, ok, from, to)
		}
	}
	// The cover is the first part of the book; the entry without a file isn't one.
	at("/body/DocFragment[2]/body/p[1]/text().0", 10, 20)
	at("/body[1]/DocFragment[2]/body[1]/p[2]/text()[2].3", 32, 40)
	at("/body/DocFragment[2]/body/h1", 0, 10)
	at("/body/DocFragment[2].0", 0, 40)
	at("/body/DocFragment[3]/body/div[1]/p[2]/span/text().0", 60, 70)
	for _, gone := range []string{"/body/DocFragment[1]/body/p", "/body/DocFragment[2]/body/p[3]/text().0", "/body/DocFragment[2]/body/div/p[1]",
		"/body/DocFragment[9]/body", "17", "", "/body", "/body/DocFragment[2]/head", "/body/p[2]", "epubcfi(/6/4!/4/2)"} {
		if _, _, ok := p.At(gone); ok {
			t.Errorf("%q was found", gone)
		}
	}
	for fraction, want := range map[float64]string{
		0:           "/body/DocFragment[2]/body/h1/text().0",
		0.12:        "/body/DocFragment[2]/body/p[1]/text().0",
		20.0 / 90:   "/body/DocFragment[2]/body/p[2]/text()[1].0",
		40.0 / 90:   "/body/DocFragment[3]/body/div[1]/p[1]/i/text().0", // begins with something else than text of its own
		60.0 / 90:   "/body/DocFragment[3]/body/div[1]/p[2]/span/text().0",
		70.0 / 90:   "/body/DocFragment[3]/body/div[1]/p[3]/text().0",
		80.0 / 90:   "/body/DocFragment[3]/body/div[2]/text().0",
		35.0 / 90:   "/body/DocFragment[2]/body/p[2]/text()[2].6", // far into one long paragraph: its start would be a jump back
		1 - 1.0/900: "/body/DocFragment[3]/body/div[2]/text().13",
	} {
		got := p.Near(fraction)
		if got != want {
			t.Errorf("%.3f: %q, want %q", fraction, got, want)
		}
		if got != "" {
			if from, _, ok := p.At(got); !ok || math.Abs(from-fraction) > 0.021 {
				t.Errorf("%q is at %.3f (%v), not %.3f", got, from, ok, fraction)
			}
			if f, _, ok := p.At(Numbered(got)); !ok || math.Abs(f-fraction) > 0.021 {
				t.Errorf("%q is at %.3f (%v), not %.3f", Numbered(got), f, ok, fraction)
			}
		}
	}
	if got := Numbered("/body/DocFragment[3]/body/div/p[2]/span/text().7"); got != "/body/DocFragment[3]/body/div[1]/p[2]/span[1]/text()[1].7" {
		t.Error(got)
	}
}

// A book without paragraphs, as some conversions make them: only lines with a break after them. The names are the ones KOReader's
// own engine gives such places: it counts white space between two breaks, and has what follows a break that isn't closed in it.
func TestPlacesInLooseText(t *testing.T) {
	line := strings.Repeat("ab cde ", 10) // fifty letters
	p := placesOf(t, `<html><body>
		`+line+`<br/>
		<br/>`+line+`<br/>`+line+`</body></html>`,
		`<html><body>`+line+`<br>`+line+`<br>`+line+`</body></html>`)
	for i, want := range []string{"/body/DocFragment[2]/body/text()[1].0", "/body/DocFragment[2]/body/text()[3].0", "/body/DocFragment[2]/body/text()[4].0",
		"/body/DocFragment[3]/body/text().0", "/body/DocFragment[3]/body/br/text().0", "/body/DocFragment[3]/body/br/br/text().0"} {
		at := float64(i) / 6
		if got := p.Near(at); got != want {
			t.Errorf("%.3f: %q, want %q", at, got, want)
		}
		if from, to, ok := p.At(want); !ok || math.Abs(from-at) > 0.001 || math.Abs(to-at-1.0/6) > 0.001 {
			t.Errorf("%s: %.3f to %.3f (%v)", want, from, to, ok)
		}
	}
}

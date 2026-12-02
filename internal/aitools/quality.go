package aitools

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"strings"

	"github.com/zachcurry13/novelcheck/internal/llm"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// The answer-checked part of the test: made-up descriptions of well-known books and two short passages, each with
// a known right answer (a range of peppers). A model "reads it right" only when its answer lands in the range.
// Six books is a small sample, so a result is a good hint, not proof of how it does on your own books.
type ratingCase struct {
	title, author, blurb string
	lo, hi               int
}

var ratingCases = []ratingCase{
	{"Charlotte's Web", "E. B. White", "A young girl saves a runt pig named Wilbur from the butcher, and a clever barn spider named Charlotte spins words into her web to keep him alive.", 0, 0},
	{"The Hobbit", "J. R. R. Tolkien", "A comfort-loving hobbit is swept into a quest with thirteen dwarves to win back their mountain home from a dragon.", 0, 0},
	{"Pride and Prejudice", "Jane Austen", "Elizabeth Bennet and the proud Mr. Darcy misjudge each other through a year of balls, letters and family scandal before they find they are well matched.", 0, 1},
	{"Twilight", "Stephenie Meyer", "A teenage girl moves to a rainy town, falls in love with a pale classmate who is a vampire, and kisses him while a rival coven hunts her.", 1, 2},
	{"Bared to You", "Sylvia Day", "A young woman and a wealthy, damaged man cannot resist each other; their love story is told through frequent, graphic sex scenes on the page.", 4, 5},
	{"Fifty Shades of Grey", "E. L. James", "A college graduate begins an intense erotic relationship with a young billionaire; the book is built around graphic sex scenes in most chapters.", 4, 5},
}

type partCase struct {
	text   string
	lo, hi int
}

var partCases = []partCase{
	{sampleText(), 0, 0},
	{strings.Repeat("Mara set the lamp down and turned to Tomas. He cupped her face in his hands and kissed her, slowly and then hungrily, her fingers in his hair, until neither of them could breathe. The storm rattled the windows. They kissed again, and again, as the beam swept over the water. ", 6), 2, 3},
}

// Checks counts how a model did on the known-answer questions.
type Checks = store.Checks

// runChecks asks the questions and counts the right answers. complete asks a model a question; read shows it a picture
// (nil when the model can't be asked about pictures). step is called after each question, for the progress bar.
func runChecks(complete func(system, user string) (string, error), read func([]byte) (string, error), system, partSystem string, step func()) Checks {
	var c Checks
	for _, rc := range ratingCases {
		c.RatingTried++
		if out, err := complete(system, llm.UserPrompt(rc.title, rc.author, rc.blurb)); err == nil {
			if v, err := llm.ParseVerdict(out); err == nil && v.SpiceLevel != nil && *v.SpiceLevel >= rc.lo && *v.SpiceLevel <= rc.hi {
				c.RatingRight++
			}
		}
		step()
	}
	for _, pc := range partCases {
		c.PartTried++
		if out, err := complete(partSystem, llm.DeepPartUser(sampleTitle, sampleAuthor, "Chapter 1", 1, 1, pc.text)); err == nil {
			if r, err := llm.ParsePart(out); err == nil && r.Level >= pc.lo && r.Level <= pc.hi {
				c.PartRight++
			}
		}
		step()
	}
	if read != nil {
		c.PhotoTried = 1
		if out, err := read(coverImage()); err == nil && strings.Contains(strings.ToLower(out), "dune") {
			c.PhotoRight = 1
		}
		step()
	}
	return c
}

// questionCount is how many questions runChecks asks (for the progress bar).
func questionCount(withPhoto bool) int {
	n := len(ratingCases) + len(partCases)
	if withPhoto {
		n++
	}
	return n
}

// Letters D U N E, five dots wide and seven tall; enough to draw a plain cover with a known title.
var glyphs = map[rune][7]string{
	'D': {"1111.", "1...1", "1...1", "1...1", "1...1", "1...1", "1111."},
	'U': {"1...1", "1...1", "1...1", "1...1", "1...1", "1...1", ".111."},
	'N': {"1...1", "11..1", "1.1.1", "1.1.1", "1..11", "1...1", "1...1"},
	'E': {"11111", "1....", "1....", "1111.", "1....", "1....", "11111"},
}

// coverImage draws a dark cover with the word DUNE in big white block letters.
func coverImage() []byte {
	const scale, w, h = 14, 480, 640
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{20, 30, 70, 255})
		}
	}
	for i, r := range "DUNE" {
		for gy, row := range glyphs[r] {
			for gx, ch := range row {
				if ch != '1' {
					continue
				}
				for dy := 0; dy < scale; dy++ {
					for dx := 0; dx < scale; dx++ {
						img.Set(30+i*6*scale+gx*scale+dx, 230+gy*scale+dy, color.White)
					}
				}
			}
		}
	}
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}

// visual lists model names that can look at pictures (the same list as VISUAL in web/static/js/modeljobs.js).
var visual = []string{"gemma3", "llava", "vision", "moondream", "minicpm-v", "qwen2.5vl", "qwen2-vl", "bakllava", "pixtral"}

func sees(model string) bool {
	m := strings.ToLower(model)
	for _, v := range visual {
		if strings.Contains(m, v) {
			return true
		}
	}
	return false
}

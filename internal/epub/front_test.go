package epub

import (
	"strings"
	"testing"
)

const container1 = `<?xml version="1.0"?><container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="OEBPS/c.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`

func TestFrontFindsTheTitleAndCopyrightPages(t *testing.T) {
	long := strings.Repeat("The road ran on through the dust. ", 20)
	p := writeEPUB(t, map[string]string{
		"META-INF/container.xml": container1,
		"OEBPS/c.opf": `<?xml version="1.0"?><package xmlns="http://www.idpf.org/2007/opf" xmlns:dc="http://purl.org/dc/elements/1.1/"><metadata>
			<dc:title>_OceanofPDF.com_junk</dc:title><dc:creator>Unknown</dc:creator><dc:publisher>Penguin</dc:publisher><dc:identifier>urn:isbn:9780141439518</dc:identifier></metadata>
			<manifest><item id="x1" href="Text/a.xhtml" media-type="application/xhtml+xml"/><item id="x2" href="Text/b.xhtml" media-type="application/xhtml+xml"/>
			<item id="x3" href="Text/c.xhtml" media-type="application/xhtml+xml"/></manifest>
			<spine><itemref idref="x1"/><itemref idref="x2"/><itemref idref="x3"/></spine>
			<guide><reference type="title-page" href="Text/b.xhtml"/><reference type="copyright-page" href="Text/a.xhtml"/></guide></package>`,
		"OEBPS/Text/a.xhtml": `<html><body><p>First published 1847. Copyright (c) the estate. All rights reserved. ISBN 978-0-14-143951-8 Penguin Classics</p></body></html>`,
		"OEBPS/Text/b.xhtml": `<html><body><h1>PRIDE AND PREJUDICE</h1><p>Jane Austen</p></body></html>`,
		"OEBPS/Text/c.xhtml": `<html><body><h1>Chapter 1</h1><p>` + long + `</p></body></html>`,
	})
	fm, err := Front(p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(fm.TitlePage, "PRIDE AND PREJUDICE") || !strings.Contains(fm.CopyrightPage, "All rights reserved") || !strings.Contains(fm.Opening, "The road ran on") {
		t.Fatalf("pages: %+v", fm)
	}
	if fm.Publisher != "Penguin" || len(fm.ISBNs) != 1 || fm.ISBNs[0] != "9780141439518" {
		t.Fatalf("metadata: %+v", fm)
	}
}

// With no guide, the pages are found by what the files are called, and the copyright page by its words.
func TestFrontFindsPagesByNameAndWords(t *testing.T) {
	p := writeEPUB(t, map[string]string{
		"META-INF/container.xml": container1,
		"OEBPS/c.opf": `<?xml version="1.0"?><package xmlns="http://www.idpf.org/2007/opf"><metadata/>
			<manifest><item id="cover" href="cover.xhtml" media-type="application/xhtml+xml"/><item id="tp" href="titlepage.xhtml" media-type="application/xhtml+xml"/>
			<item id="s3" href="section0003.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="cover"/><itemref idref="tp"/><itemref idref="s3"/></spine></package>`,
		"OEBPS/cover.xhtml":       `<html><body><p>Cover image</p></body></html>`,
		"OEBPS/titlepage.xhtml":   `<html><body><h1>Emma</h1><p>by Jane Austen</p></body></html>`,
		"OEBPS/section0003.xhtml": `<html><body><p>Copyright © 2011. All rights reserved. ISBN-10: 0-14-143951-3</p></body></html>`,
	})
	fm, err := Front(p)
	if err != nil || !strings.Contains(fm.TitlePage, "Emma") || !strings.Contains(fm.CopyrightPage, "All rights reserved") {
		t.Fatalf("%+v %v", fm, err)
	}
	if len(fm.ISBNs) != 1 || fm.ISBNs[0] != "0141439513" {
		t.Fatalf("isbn: %v", fm.ISBNs)
	}
}

func TestOnlyValidISBNsCount(t *testing.T) {
	for in, want := range map[string]string{"978-0-14-143951-8": "9780141439518", "0-14-143951-3": "0141439513", "978-0-14-143951-9": "", "12345": "", "urn:isbn:9780141439518": "9780141439518"} {
		if got := cleanISBN(in); got != want {
			t.Errorf("%q -> %q, want %q", in, got, want)
		}
	}
}

// Many publishers have a picture for a title page, which only its name tells of, and put the copyright page at the very end, after
// the preview of the next book. The name is worth nothing when it is only the file's own title again.
func TestFrontReadsAPictureAndTheLastPages(t *testing.T) {
	section := func(name, body string) string {
		return `<html><head><title>` + name + `</title></head><body>` + body + `</body></html>`
	}
	var marked, chapter string
	read := func(ownTitle, pageName string) FrontMatter {
		files := map[string]string{"META-INF/container.xml": container1}
		var manifest, spine strings.Builder
		add := func(id, text string) {
			files["OEBPS/"+id+".xhtml"] = text
			manifest.WriteString(`<item id="` + id + `" href="` + id + `.xhtml" media-type="application/xhtml+xml"/>`)
			spine.WriteString(`<itemref idref="` + id + `"/>`)
		}
		add("titlepage", section("Cover", `<img src="c.jpg"/>`)) // what calibre calls the cover it adds
		add("s_Titlepage", section(pageName, `<img src="t.jpg" alt="image"/>`))
		add("s_list", section(pageName, `<h1>Contents</h1><p>`+strings.Repeat("Chapter One. ", 20)+`</p>`))
		for i := range 20 {
			add("s_"+string(rune('a'+i)), section(pageName, `<p>`+chapter+`</p>`))
			if i == 15 {
				add("s_middle", section(pageName, `<p>An advertisement. All rights reserved. ISBN 978-0-306-40615-7</p>`))
			}
		}
		add("s_next_titlepage", section(pageName, `<p>Salt Letters. `+strings.Repeat("The first pages of the next book. ", 20)+`</p>`))
		add("s_next_copyright", section(pageName, `<p>Read on for Salt Letters. Copyright © 2020 by Mara Ellison. All rights reserved.</p>`))
		add("s_author", section(pageName, `<p>Photo © Tomas Reed</p>`))
		add("s_last", section(pageName, `<p>THE LOST LOGS: LOW WATER. Copyright © 2019 by Mara Ellison. All rights reserved. EPub Edition ISBN: 9780141439518 10 9 8 7 6 5 4 3 2 1</p>`))
		add("s_publisher", section(pageName, `<p>About the publisher</p>`))
		files["OEBPS/c.opf"] = `<?xml version="1.0"?><package xmlns="http://www.idpf.org/2007/opf" xmlns:dc="http://purl.org/dc/elements/1.1/"><metadata><dc:title>` + ownTitle +
			`</dc:title></metadata><manifest>` + manifest.String() + `</manifest><spine>` + spine.String() + `</spine><guide>` + marked + `</guide></package>`
		fm, err := Front(writeEPUB(t, files))
		if err != nil {
			t.Fatal(err)
		}
		return fm
	}
	chapter = strings.Repeat("The tide came in over the logs. ", 20)
	fm := read("The Lost Logs # 5", "Tidewater: The Lost Logs: Low Water")
	if fm.TitlePage != "Tidewater: The Lost Logs: Low Water" || !strings.HasPrefix(fm.CopyrightPage, "THE LOST LOGS: LOW WATER") || !strings.HasPrefix(fm.Opening, "The tide came in") {
		t.Fatalf("%+v", fm)
	}
	if len(fm.ISBNs) != 1 || fm.ISBNs[0] != "9780141439518" {
		t.Errorf("the ISBN before the number line: %v", fm.ISBNs)
	}
	chapter = "Nothing but pictures"
	if fm := read("The Far Shore", "The Far Shore"); fm.TitlePage != "" || fm.Opening != "" {
		t.Errorf("the file's own title taken for a title page, or the next book for this one: %+v", fm)
	}
	marked = `<reference type="copyright-page" href="s_middle.xhtml"/>`
	if fm := read("The Far Shore", ""); !strings.HasPrefix(fm.CopyrightPage, "An advertisement") {
		t.Errorf("where the book says it is, however far in: %q", fm.CopyrightPage)
	}
}

func TestISBNsBeforeTheNumberLine(t *testing.T) {
	for in, want := range map[string]string{"ISBN 0-14-143951-3 10 9 8 7 6": "0141439513", "978-0-14-143951-8 10 9 8 7 6": "9780141439518", "ISBN: 9780141439518 10 9 8": "9780141439518", "9780141439518 10 9 8 7 6": "9780141439518"} {
		if got := ISBNsIn(in); len(got) != 1 || got[0] != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}

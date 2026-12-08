package epub

import (
	"archive/zip"
	"errors"
	"strings"
)

// Meta is what the EPUB itself says it is: the title and first author in its package file (dc:title, dc:creator).
// Either may be "" (many files have none, or "Unknown").
func Meta(file string) (title, author string, err error) {
	zr, err := zip.OpenReader(file)
	if err != nil {
		return "", "", err
	}
	defer zr.Close()
	files := map[string]*zip.File{}
	for _, f := range zr.File {
		files[f.Name] = f
	}
	var c container
	if err := readXML(files["META-INF/container.xml"], &c); err != nil || len(c.Rootfiles) == 0 {
		return "", "", errors.New("the EPUB has no container.xml")
	}
	var m struct {
		Titles   []opfTitle  `xml:"metadata>title"`
		Metas    []opfRefine `xml:"metadata>meta"`
		Creators []string    `xml:"metadata>creator"`
	}
	if err := readXML(files[c.Rootfiles[0].FullPath], &m); err != nil {
		return "", "", err
	}
	title = mainTitle(m.Titles, m.Metas)
	if len(m.Creators) > 0 {
		author = strings.TrimSpace(m.Creators[0])
	}
	return title, author, nil
}

type opfTitle struct {
	ID   string `xml:"id,attr"`
	Text string `xml:",chardata"`
}

type opfRefine struct {
	Refines  string `xml:"refines,attr"`
	Property string `xml:"property,attr"`
	Value    string `xml:",chardata"`
}

// mainTitle is the title the package marks as "main" (EPUB 3 may list the subtitle first), else the first one.
func mainTitle(titles []opfTitle, metas []opfRefine) string {
	for _, m := range metas {
		if m.Property != "title-type" || strings.TrimSpace(m.Value) != "main" {
			continue
		}
		for _, t := range titles {
			if "#"+t.ID == m.Refines {
				return strings.TrimSpace(t.Text)
			}
		}
	}
	if len(titles) > 0 {
		return strings.TrimSpace(titles[0].Text)
	}
	return ""
}

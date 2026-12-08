package epub

import (
	"archive/zip"
	"strings"
)

// Subjects are the EPUB's own subject headings (dc:subject); none when it has none or can't be read.
func Subjects(file string) []string {
	zr, err := zip.OpenReader(file)
	if err != nil {
		return nil
	}
	defer zr.Close()
	files := map[string]*zip.File{}
	for _, f := range zr.File {
		files[f.Name] = f
	}
	var c container
	var m struct {
		Subjects []string `xml:"metadata>subject"`
	}
	if readXML(files["META-INF/container.xml"], &c) != nil || len(c.Rootfiles) == 0 || readXML(files[c.Rootfiles[0].FullPath], &m) != nil {
		return nil
	}
	var out []string
	for _, s := range m.Subjects {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

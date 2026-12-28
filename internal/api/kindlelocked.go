package api

import (
	"archive/zip"
	"encoding/binary"
	"io"
	"os"
	"strings"
)

// kindleLocked says whether a file is protected (DRM): Kindle formats that only open with the owner's account, an
// EPUB with encrypted content (fonts alone don't count) or a MOBI/AZW3 whose header says it is encrypted.
func kindleLocked(file string) bool {
	switch ext(file) {
	case ".kfx", ".azw", ".azw1":
		return true
	case ".epub", ".kepub":
		zr, err := zip.OpenReader(file)
		if err != nil {
			return false
		}
		defer zr.Close()
		for _, f := range zr.File {
			if f.Name != "META-INF/encryption.xml" {
				continue
			}
			rc, err := f.Open()
			if err != nil {
				return true
			}
			b, _ := io.ReadAll(io.LimitReader(rc, 1<<20))
			_ = rc.Close()
			s := strings.ToLower(string(b))
			return strings.Contains(s, "<enc:encrypteddata") && !(strings.Contains(s, "fontobfuscation") || strings.Contains(s, "2008/embedding")) ||
				strings.Contains(s, "adobe") || strings.Contains(s, "adept")
		}
	case ".mobi", ".azw3", ".prc":
		f, err := os.Open(file)
		if err != nil {
			return false
		}
		defer f.Close()
		head := make([]byte, 96)
		if _, err := io.ReadFull(f, head); err != nil {
			return false
		}
		rec0 := int64(binary.BigEndian.Uint32(head[78:82]))
		var enc [2]byte
		if _, err := f.ReadAt(enc[:], rec0+12); err != nil {
			return false
		}
		return binary.BigEndian.Uint16(enc[:]) != 0
	}
	return false
}

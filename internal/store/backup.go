package store

import (
	"archive/zip"
	"io"
	"os"
	"strings"
	"time"
)

// Backup writes a clean, consistent copy of the database to a new file while the app runs. In a file named .zip it is novelcheck.db,
// and takes about a quarter of the room.
func (s *Store) Backup(target string) error {
	part := target + ".part"
	_ = os.Remove(part) // left by one that was interrupted
	defer os.Remove(part)
	if _, err := s.DB.Exec(`VACUUM INTO ?`, part); err != nil {
		return err
	}
	if !strings.HasSuffix(target, ".zip") {
		return os.Rename(part, target)
	}
	defer os.Remove(target + ".new")
	if err := pack(target+".new", part); err != nil {
		return err
	}
	return os.Rename(target+".new", target)
}

// pack zips the copy and reads the zip back.
func pack(target, file string) error {
	in, err := os.Open(file)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(target)
	if err != nil {
		return err
	}
	defer out.Close()
	z := zip.NewWriter(out)
	w, err := z.CreateHeader(&zip.FileHeader{Name: "novelcheck.db", Method: zip.Deflate, Modified: time.Now()})
	if err == nil {
		_, err = io.Copy(w, in)
	}
	if err == nil {
		err = z.Close()
	}
	if err == nil {
		err = out.Sync()
	}
	if err != nil {
		return err
	}
	return readBack(target)
}

// readBack reads a zipped copy to its end, which fails when its length or checksum is wrong: a backup nobody can open is worse
// than none.
func readBack(target string) error {
	r, err := zip.OpenReader(target)
	if err != nil {
		return err
	}
	defer r.Close()
	f, err := r.File[0].Open()
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(io.Discard, f)
	return err
}

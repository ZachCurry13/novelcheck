package api

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// The Kindle backup folder: what it holds (Admin), and books moved on the Kindle.

// handleKindleBackup: GET /api/admin/kindle-backup lists what the Kindle copies hold: per person and device, the
// number of files, their size and the newest ones, and the folder they are in (so it can be opened on the NAS).
func (s *Server) handleKindleBackup(w http.ResponseWriter, r *http.Request) {
	root := filepath.Join(s.Cfg.DataDir, "kindle-backup")
	type dev struct {
		User   string   `json:"user"`
		Name   string   `json:"name"`
		Files  int      `json:"files"`
		Bytes  int64    `json:"bytes"`
		Shared int      `json:"library"` // books the library has too: noted, not copied
		Newest []string `json:"newest"`
		Kindle string   `json:"kindle"`          // the Kindle it belongs to: the plugin's and the app's copies of one Kindle share it
		Maybe  string   `json:"maybe,omitempty"` // an app copy that is not linked but looks like another copy of this person's
	}
	out := []dev{}
	users, _ := os.ReadDir(root)
	for _, u := range users {
		devs, _ := os.ReadDir(filepath.Join(root, u.Name()))
		uid, _ := strconv.ParseInt(u.Name(), 10, 64)
		links := s.Store.DeviceLinks(uid)
		shared := s.Store.BackupBookCounts(uid)
		first := len(out)
		for _, d := range devs {
			one := dev{User: u.Name(), Name: d.Name(), Kindle: d.Name(), Shared: shared[d.Name()]}
			if k := links[d.Name()]; k != "" {
				one.Kindle = k
			}
			type seen struct {
				name string
				mod  int64
			}
			var all []seen
			_ = filepath.WalkDir(filepath.Join(root, u.Name(), d.Name()), func(p string, e os.DirEntry, err error) error {
				if err != nil || e.IsDir() || strings.HasSuffix(p, ".part") {
					return nil
				}
				if fi, err := e.Info(); err == nil {
					one.Files++
					one.Bytes += fi.Size()
					all = append(all, seen{e.Name(), fi.ModTime().Unix()})
				}
				return nil
			})
			sort.Slice(all, func(i, j int) bool { return all[i].mod > all[j].mod })
			for i := 0; i < len(all) && i < 8; i++ {
				one.Newest = append(one.Newest, all[i].name)
			}
			out = append(out, one)
		}
		// exactly one app copy and one plugin copy that are not linked: most likely one Kindle (linking them lets Tidy backups drop the doubles)
		var apps, plugins []int
		for i := first; i < len(out); i++ {
			if out[i].Kindle != out[i].Name || links[out[i].Name] != "" {
				continue
			}
			if strings.HasSuffix(out[i].Name, store.AppDeviceSuffix) {
				apps = append(apps, i)
			} else if s.Store.KindOfDevice(uid, out[i].Name) == "plugin" {
				plugins = append(plugins, i)
			}
		}
		if len(apps) == 1 && len(plugins) == 1 {
			out[apps[0]].Maybe = out[plugins[0]].Name
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].User+"|"+out[i].Kindle < out[j].User+"|"+out[j].Kindle })
	writeJSON(w, http.StatusOK, map[string]any{"devices": out, "folder": "kindle-backup (in NovelCheck's data folder)"})
}

// handlePluginKindleMoved: POST /kosync/plugin/kindle/moved {"device", "moves": [{"from", "to"}]}. The plugin moved
// files on the Kindle (Tidy my Kindle's books), so the copy on the server moves the same way and the next backup
// does not send them again. Folders (a book's .sdr) move too. Nothing is overwritten or deleted.
func (s *Server) handlePluginKindleMoved(w http.ResponseWriter, r *http.Request) {
	u := s.kosyncUser(w, r)
	if u == nil {
		return
	}
	var body struct {
		Device string `json:"device"`
		Moves  []struct {
			From string `json:"from"`
			To   string `json:"to"`
		} `json:"moves"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20)).Decode(&body); err != nil || len(body.Moves) > 5000 {
		kosyncJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
		return
	}
	root := s.kindleDir(u.ID, body.Device)
	moved := 0
	for _, m := range body.Moves {
		from, to := kindleRel(m.From), kindleRel(m.To)
		if from == "" || to == "" {
			continue
		}
		src, dst := filepath.Join(root, filepath.FromSlash(from)), filepath.Join(root, filepath.FromSlash(to))
		noted := s.Store.MoveBackupBook(u.ID, body.Device, from, to) // a library book: there is only a note of it
		if _, err := os.Stat(src); err != nil {
			if noted {
				moved++
			}
			continue
		}
		if _, err := os.Stat(dst); err == nil {
			continue // never overwrite
		}
		if os.MkdirAll(filepath.Dir(dst), 0o755) == nil && os.Rename(src, dst) == nil {
			moved++
		}
	}
	kosyncJSON(w, http.StatusOK, map[string]int{"moved": moved})
}

// kindleBookOnNightstand puts a book file from an e-reader's backup on the Nightstand when NovelCheck already knows the book and
// this person lets their e-reader's books go there (Settings); a book they removed or hid from the Nightstand is not put back. A
// book the library doesn't have goes into Calibre (backupadd.go) or, when it can't by itself, is noted for an admin. It says
// whether the book was added to the Nightstand.
func (s *Server) kindleBookOnNightstand(u *store.User, device, rel string, size int64) bool {
	before := s.Store.DropBackupBook(u.ID, device, rel) // the library had it at an earlier backup
	name := path.Base(rel)
	if !kindleExts[ext(rel)] || ext(rel) == ".pdf" || strings.Contains(strings.ToLower("/"+rel), "/novelcheck/") || kindleStoreName.MatchString(name) {
		return false // not a book, a PDF (manuals and papers stay in the backup only), one NovelCheck put there itself, or a name made of a store code
	}
	id, ignored := s.readerBook(u, device, name)
	if ignored {
		return false // set aside by the person
	}
	why := s.keptOut(store.KindleUnknown{UserID: u.ID, Device: device, Path: rel})
	switch goesIn := why == "" && (id <= 0 || !s.Store.Owned(id)) && s.addsBackedUp(u); {
	case goesIn && before:
		s.Store.NoteKindleUnknown(u.ID, device, rel, name, size, 0, "it was in the library before")
	case goesIn:
		s.Store.NoteKindleUnknown(u.ID, device, rel, name, size, store.AddingItself, "")
		go s.addBackedUp(context.Background())
	case id <= 0:
		if why == "" && !u.MayUpload() {
			why = "this person may not add books"
		}
		s.Store.NoteKindleUnknown(u.ID, device, rel, name, size, 0, why)
	}
	return id > 0 && s.Store.KindleAutoAdd(u.ID) && s.Store.EnqueueAuto(u.ID, id, "queued")
}

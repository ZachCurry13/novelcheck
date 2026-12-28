package api

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/zachcurry13/novelcheck/internal/auth"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// Kindle tasks (Admin → Library → Kindle tasks): things the admin asks for in the app that a Kindle does at its next
// sync: back up, tidy the books, delete crash logs, delete books (only ones NovelCheck holds a copy of, and on an Xteink only
// ones it sent there), send library books, move books into a folder. The plugin asks for the waiting ones (GET /kosync/plugin/tasks), does them, and
// reports each (POST /kosync/plugin/tasks/result). Only these kinds exist; nothing else is ever run.

// kindleBackedUp says whether the server holds a copy of a file with this name and size anywhere in a Kindle's copy, or the
// library has the book.
func (s *Server) kindleBackedUp(u *store.User, device string) map[string]bool {
	have := map[string]bool{} // "name|size"
	for _, b := range s.Store.BackupBooks(u.ID, device) {
		if _, ok := s.libraryFile(u, b.BookID, ext(b.Path)); ok {
			have[filepath.Base(b.Path)+"|"+strconv.FormatInt(b.Size, 10)] = true
		}
	}
	root := s.kindleDir(u.ID, device)
	_ = filepath.WalkDir(root, func(p string, e os.DirEntry, err error) error {
		if err != nil || e.IsDir() || strings.HasSuffix(p, ".part") {
			return nil
		}
		if fi, err := e.Info(); err == nil {
			have[e.Name()+"|"+strconv.FormatInt(fi.Size(), 10)] = true
		}
		return nil
	})
	return have
}

// handleKindleTasks: GET /api/admin/kindle-tasks?device= lists the Kindles, the newest tasks and (for the chosen
// Kindle) its book files with whether the server holds a copy; POST creates a task; DELETE /{id} takes one back.
func (s *Server) handleKindleTasks(w http.ResponseWriter, r *http.Request) {
	u, ok := s.taskOwner(w, r)
	if !ok {
		return
	}
	if r.Method == http.MethodGet {
		devices := s.Store.Devices(u.ID)
		device := r.URL.Query().Get("device")
		if device == "" && len(devices) > 0 {
			device = devices[0].Name
		}
		type fileRow struct {
			Filename  string  `json:"filename"`
			Title     string  `json:"title"`
			Author    string  `json:"author"`
			Size      int64   `json:"size"`
			Percent   float64 `json:"percent"`
			BackedUp  bool    `json:"backed_up"`
			Store     bool    `json:"store"`     // a downloaded Amazon store book (the Kindle app), which stays in the Amazon cloud
			Removable bool    `json:"removable"` // an Xteink's: it came from NovelCheck, which still has it
		}
		files := []fileRow{}
		// the same book more than once on the Kindle: files that share the library book they match or any reading of
		// their names ("Fall of Five, The - Pittacus Lore (4006)", "Pittacus Lore - The Fall of Five", "The-Fall-of-Five")
		var all []store.DeviceFile
		have, removable := map[string]bool{}, map[string]bool{}
		kind := s.Store.KindOfDevice(u.ID, device)
		if device != "" {
			all = s.Store.DeviceFiles(u.ID, device)
			have = s.kindleBackedUp(u, device)
		}
		if kind == store.XteinkSource {
			removable = s.removable(all)
		}
		parent := make([]int, len(all))
		for i := range parent {
			parent[i] = i
		}
		find := func(i int) int {
			for parent[i] != i {
				parent[i] = parent[parent[i]]
				i = parent[i]
			}
			return i
		}
		owner := map[string]int{}
		authors := s.Store.AuthorNames()
		for i, b := range all {
			files = append(files, fileRow{b.Filename, b.Title, b.Author, b.Size, b.Percent, have[b.Filename+"|"+strconv.FormatInt(b.Size, 10)],
				strings.HasPrefix(b.MD5, "asin:") && b.Format != "cloud", removable[b.Filename]})
			id, keys := s.Store.DeviceKeys(b.Filename, b.Title, b.Author, authors)
			if id == 0 {
				id = b.BookID
			}
			if id > 0 {
				keys = append(keys, "id:"+strconv.FormatInt(id, 10))
			}
			for _, k := range keys {
				if j, ok := owner[k]; ok {
					parent[find(i)] = find(j)
				} else {
					owner[k] = i
				}
			}
		}
		groups := map[int][]fileRow{}
		var order []int
		for i := range all {
			r := find(i)
			if _, ok := groups[r]; !ok {
				order = append(order, r)
			}
			groups[r] = append(groups[r], files[i])
		}
		dups := [][]fileRow{}
		for _, k := range order {
			if g := groups[k]; len(g) > 1 {
				sort.SliceStable(g, func(i, j int) bool { return g[i].Percent > g[j].Percent }) // the furthest read first: the one to keep
				dups = append(dups, g)
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{"devices": devices, "device": device, "files": files, "duplicates": dups, "tasks": s.Store.KindleTasksOf(u.ID, 30),
			"kind": kind})
		return
	}
	var body struct {
		Device    string   `json:"device"`
		Kind      string   `json:"kind"`
		Filenames []string `json:"filenames"` // delete_books, move_books
		Folder    string   `json:"folder"`    // move_books
		BookIDs   []int64  `json:"book_ids"`  // download_books
		Keep      string   `json:"keep"`      // delete_books for duplicates: the copy that stays on the Kindle
		Switch    string   `json:"switch"`    // set_auto: one of store.KindleAutoSwitches
		On        bool     `json:"on"`        // set_auto
		Address   string   `json:"address"`   // set_home: the server's address on the home network ("" clears it)
	}
	if !readJSON(w, r, &body, 256<<10) {
		return
	}
	if !store.KindleTaskKinds[body.Kind] {
		writeErr(w, http.StatusBadRequest, "that isn't something a Kindle can be asked to do")
		return
	}
	args := map[string]any{}
	switch body.Kind {
	case "delete_books", "move_books":
		device := body.Device
		if device == "" {
			writeErr(w, http.StatusBadRequest, "pick a Kindle first")
			return
		}
		have := s.kindleBackedUp(u, device)
		sizes := map[string]int64{}
		files := s.Store.DeviceFiles(u.ID, device)
		for _, f := range files {
			sizes[f.Filename] = f.Size
		}
		var items []map[string]any
		if s.Store.KindOfDevice(u.ID, device) == store.XteinkSource {
			mine := s.removable(files)
			for _, name := range body.Filenames {
				if mine[name] {
					items = append(items, map[string]any{"filename": name, "size": sizes[name]})
				}
			}
			if body.Kind != "delete_books" || len(items) == 0 {
				writeErr(w, http.StatusBadRequest, "tick at least one book that came from NovelCheck; any other is deleted on the reader itself")
				return
			}
			args["items"] = items
			break
		}
		var notSafe []string
		for _, name := range body.Filenames {
			size, ok := sizes[name]
			if !ok {
				continue
			}
			// a copy of the same book stays on the Kindle (the duplicates list): no backup needed, nothing is lost
			keeping := body.Kind == "delete_books" && body.Keep != "" && body.Keep != name && sizes[body.Keep] > 0
			if !keeping && !have[name+"|"+strconv.FormatInt(size, 10)] {
				notSafe = append(notSafe, name)
				continue
			}
			items = append(items, map[string]any{"filename": name, "size": size})
		}
		if len(notSafe) > 0 {
			writeErr(w, http.StatusConflict, "NovelCheck holds no backup copy of: "+strings.Join(notSafe[:min(len(notSafe), 5)], ", ")+". Back the Kindle up first, then try again. Nothing was queued.")
			return
		}
		if len(items) == 0 {
			writeErr(w, http.StatusBadRequest, "tick at least one book on that Kindle")
			return
		}
		args["items"] = items
		if body.Keep != "" && sizes[body.Keep] > 0 {
			args["keep"] = map[string]any{"filename": body.Keep, "size": sizes[body.Keep]} // the Kindle checks it is still there first
		}
		if body.Kind == "move_books" {
			folder := strings.TrimSpace(strings.Map(func(r rune) rune {
				if r == '/' || r == '\\' || r == ':' || r < 32 {
					return ' '
				}
				return r
			}, body.Folder))
			if folder == "" || folder == "." || folder == ".." || len(folder) > 60 {
				writeErr(w, http.StatusBadRequest, "give a folder name (one folder under Books)")
				return
			}
			args["folder"] = folder
		}
	case "remove_store": // the Kindle app: downloaded Amazon store books, which stay in the Amazon cloud
		if s.Store.KindOfDevice(u.ID, body.Device) != "app" {
			writeErr(w, http.StatusBadRequest, "pick a Kindle that has the NovelCheck Kindle app")
			return
		}
		bought := map[string]bool{}
		for _, f := range s.Store.DeviceFiles(u.ID, body.Device) {
			if strings.HasPrefix(f.MD5, "asin:") && f.Format != "cloud" {
				bought[f.Filename] = true
			}
		}
		var names []string
		for _, n := range body.Filenames {
			if bought[n] {
				names = append(names, n)
			}
		}
		if len(names) == 0 {
			writeErr(w, http.StatusBadRequest, "tick at least one downloaded Amazon store book; other books need Delete books (NovelCheck keeps a backup first)")
			return
		}
		args["filenames"] = names
	case "set_home":
		a, ok := homeAddress(body.Address)
		if !ok {
			writeErr(w, http.StatusBadRequest, "give an address like http://192.168.1.20:8080 (or leave it empty to stop using one)")
			return
		}
		args["address"] = a
	case "set_auto":
		if !store.KindleAutoSwitches[body.Switch] {
			writeErr(w, http.StatusBadRequest, "that isn't one of the plugin's automatic switches")
			return
		}
		args["switch"], args["on"] = body.Switch, body.On
	case "download_books":
		var books []pluginBook
		for _, id := range body.BookIDs {
			if b, err := s.Store.BookByID(id, u); err == nil {
				if pb, ok := s.pluginBookFor(b); ok {
					books = append(books, pb)
				}
			}
		}
		if len(books) == 0 {
			writeErr(w, http.StatusBadRequest, "none of those books has a file NovelCheck can send")
			return
		}
		args["books"] = books
	}
	raw, _ := json.Marshal(args)
	id := s.Store.CreateKindleTask(u.ID, strings.TrimSpace(body.Device), body.Kind, string(raw))
	if id == 0 {
		writeErr(w, http.StatusInternalServerError, "couldn't save the task")
		return
	}
	writeJSON(w, http.StatusOK, map[string]int64{"id": id})
}

// handleKindleTaskCancel: DELETE /api/admin/kindle-tasks/{id}.
func (s *Server) handleKindleTaskCancel(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeErr(w, http.StatusBadRequest, "invalid id")
		return
	}
	u, allowed := s.taskOwner(w, r)
	if !allowed {
		return
	}
	if !s.Store.CancelKindleTask(u.ID, id) {
		writeErr(w, http.StatusNotFound, "that task was already done or taken back")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// handlePluginTasks: GET /kosync/plugin/tasks?device=[&kind=xteink] gives the Kindle its waiting tasks. An Xteink gets only the
// ones addressed to it: a task for whichever checks in first is meant for a Kindle.
func (s *Server) handlePluginTasks(w http.ResponseWriter, r *http.Request) {
	u := s.kosyncUser(w, r)
	if u == nil {
		return
	}
	type task struct {
		ID   int64           `json:"id"`
		Kind string          `json:"kind"`
		Args json.RawMessage `json:"args"`
	}
	out := []task{}
	for _, t := range s.Store.WaitingKindleTasks(u.ID, strings.TrimSpace(r.URL.Query().Get("device"))) {
		if t.Device != "" || r.URL.Query().Get("kind") != store.XteinkSource {
			out = append(out, task{t.ID, t.Kind, json.RawMessage(t.Args)})
		}
	}
	kosyncJSON(w, http.StatusOK, map[string]any{"tasks": out, "home": s.homeAddress()}) // the home address rides along, so a change reaches every Kindle at its next sync
}

// handlePluginTaskResult: POST /kosync/plugin/tasks/result {"id", "status": done|failed|skipped, "note"}.
func (s *Server) handlePluginTaskResult(w http.ResponseWriter, r *http.Request) {
	u := s.kosyncUser(w, r)
	if u == nil {
		return
	}
	var body struct {
		ID     int64  `json:"id"`
		Status string `json:"status"`
		Note   string `json:"note"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&body); err != nil || body.ID <= 0 {
		kosyncJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
		return
	}
	kosyncJSON(w, http.StatusOK, map[string]bool{"ok": s.Store.SetKindleTaskResult(u.ID, body.ID, body.Status, body.Note)})
}

// taskOwner is whose Kindles the remote works on: the person asking, or (?user=<id>) someone they manage, like a kid.
func (s *Server) taskOwner(w http.ResponseWriter, r *http.Request) (*store.User, bool) {
	u := auth.UserFrom(r)
	raw := r.URL.Query().Get("user")
	if raw == "" {
		return u, true
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	target, uerr := s.Store.UserByID(id)
	if err != nil || uerr != nil || target == nil || (target.ID != u.ID && !canManageUser(u, target)) {
		writeErr(w, http.StatusForbidden, "you can use the remote for your own Kindles and the ones of people you manage")
		return nil, false
	}
	return target, true
}

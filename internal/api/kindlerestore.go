package api

import "net/http"

// Restore from NovelCheck (the plugin's Kindle care menu): the plugin asks for what NovelCheck holds of this
// e-reader's backup and downloads the files that are missing on the e-reader, one at a time. Only the person's own
// backup; nothing on the e-reader is ever replaced (the plugin skips files that exist). The books the library has are not in the
// backup: they come from the library (backupbooks.go).

// handleRestoreList: GET /kosync/plugin/restore?device=, every file in this e-reader's backup with its size.
func (s *Server) handleRestoreList(w http.ResponseWriter, r *http.Request) {
	u := s.kosyncUser(w, r)
	if u == nil {
		return
	}
	type file struct {
		Path string `json:"path"`
		Size int64  `json:"size"`
	}
	out := []file{}
	for _, f := range s.readerBackup(u, r.URL.Query().Get("device")) {
		out = append(out, file{f.rel, f.size})
	}
	kosyncJSON(w, http.StatusOK, map[string]any{"files": out})
}

// handleRestoreFile: GET /kosync/plugin/restore/file?device=&path=, one file of this e-reader's backup.
func (s *Server) handleRestoreFile(w http.ResponseWriter, r *http.Request) {
	u := s.kosyncUser(w, r)
	if u == nil {
		return
	}
	p := s.readerBackupFile(u, r.URL.Query().Get("device"), kindleRel(r.URL.Query().Get("path")))
	if p == "" {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, p)
}

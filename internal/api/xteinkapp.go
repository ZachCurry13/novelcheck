package api

import (
	"net/http"
	"strings"

	"github.com/zachcurry13/novelcheck/internal/auth"
	"github.com/zachcurry13/novelcheck/internal/store"
	"github.com/zachcurry13/novelcheck/internal/version"
	xteinkapp "github.com/zachcurry13/novelcheck/xteink-app"
)

// The Xteink app (xteink-app/): one file for the reader's memory card, already signed in, and its newest version for the
// copy that is installed.

// serveXteinkApp sends the app set up for u. base is the address the app is to use.
func (s *Server) serveXteinkApp(w http.ResponseWriter, r *http.Request, u *store.User, base string) {
	code, err := s.Store.KosyncCode(u.ID, false)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	data, err := xteinkapp.Package(xteinkapp.NewSignIn(base, u.Username, code, r.URL.Query().Get("name")))
	if err != nil {
		setDetail(w, err)
		writeErr(w, http.StatusInternalServerError, "could not build the Xteink app")
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", `attachment; filename="`+xteinkapp.FileName()+`"`)
	w.Header().Set("Cache-Control", "no-store") // it holds the sign-in
	_, _ = w.Write(data)
}

func (s *Server) handleMyXteinkApp(w http.ResponseWriter, r *http.Request) {
	s.xteinkDownload(w, r, auth.UserFrom(r))
}

// handleUserXteinkApp is the app for someone else's reader (a kid, or the family a main admin manages).
func (s *Server) handleUserXteinkApp(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeErr(w, http.StatusBadRequest, "invalid id")
		return
	}
	target, err := s.Store.UserByID(id)
	if err != nil || target == nil {
		writeErr(w, http.StatusNotFound, "no such user")
		return
	}
	if !canManageUser(auth.UserFrom(r), target) {
		writeErr(w, http.StatusForbidden, "you can set up kids' devices; the main admin manages the other parents")
		return
	}
	s.xteinkDownload(w, r, target)
}

func (s *Server) xteinkDownload(w http.ResponseWriter, r *http.Request, u *store.User) {
	if !s.Store.SettingBool(store.KeyModuleKOReader) {
		writeErr(w, http.StatusForbidden, "e-reader delivery is turned off in NovelCheck")
		return
	}
	s.serveXteinkApp(w, r, u, s.baseURL(r))
}

// handleXteinkAppVersion: GET /kosync/plugin/xteink-app, the newest version, so the app can offer it.
func (s *Server) handleXteinkAppVersion(w http.ResponseWriter, r *http.Request) {
	if s.kosyncUser(w, r) == nil {
		return
	}
	kosyncJSON(w, http.StatusOK, map[string]string{"version": xteinkapp.Version, "file": xteinkapp.FileName(), "server": version.Version, "home": s.homeAddress()})
}

// handleXteinkAppFile: GET /kosync/plugin/xteink-app.xtapp?name=&server=, the app for the person asking. server is the main
// address the installed app uses, which is not always the one it reached NovelCheck at (the home address).
func (s *Server) handleXteinkAppFile(w http.ResponseWriter, r *http.Request) {
	u := s.kosyncUser(w, r)
	if u == nil {
		return
	}
	base := s.baseURL(r)
	if q := r.URL.Query().Get("server"); strings.HasPrefix(q, "http://") || strings.HasPrefix(q, "https://") {
		base = q
	}
	s.serveXteinkApp(w, r, u, base)
}

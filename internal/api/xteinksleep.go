package api

import (
	"net/http"
	"strings"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// handlePluginAsleep: POST /kosync/plugin/asleep {"device", "plugin_version", "book": {…}, "days": […], "highlights": […],
// "problem"}. An Xteink going to sleep with NovelCheck as its sleep screen: the place in the book being read, the reading time
// and the passages someone sent, in one request, as that screen has only some seconds. The parts are the ones of /device,
// /reading-days and /highlights; all are optional, and sending them again changes nothing.
func (s *Server) handlePluginAsleep(w http.ResponseWriter, r *http.Request) {
	u := s.kosyncUser(w, r)
	if u == nil {
		return
	}
	var body struct {
		Device     string            `json:"device"`
		Plugin     string            `json:"plugin_version"`
		Book       *store.DeviceBook `json:"book"`
		Days       []readingDay      `json:"days"`
		Highlights []bookHighlights  `json:"highlights"`
		Problem    string            `json:"problem"`
	}
	if !readSync(w, r, &body, 1<<20) {
		return
	}
	device := strings.TrimSpace(body.Device)
	if device == "" || len(device) > 60 {
		kosyncJSON(w, http.StatusBadRequest, map[string]string{"message": "a device name (up to 60 characters)"})
		return
	}
	s.Store.SaveDeviceInfo(u.ID, device, strings.TrimSpace(body.Plugin))
	matched := false
	var err error
	if body.Book != nil && body.Book.Title != "" {
		cleanDeviceBook(body.Book)
		matched, err = s.Store.SaveDevicePlace(u.ID, device, *body.Book)
	}
	s.saveReadingDays(u, device, body.Days)
	ok, _, err2 := s.saveBookHighlights(u, device, body.Highlights[:min(len(body.Highlights), 50)])
	if err == nil {
		err = err2
	}
	if body.Problem != "" && err == nil {
		err = s.Store.SaveDeviceLog(u, device, body.Plugin, "XTEINK APP LOG (the sleep screen)\nProblem: "+clipText(body.Problem, 4000))
	}
	if err != nil {
		setDetail(w, err)
		kosyncJSON(w, http.StatusInternalServerError, map[string]string{"message": "could not save"})
		return
	}
	unmatched := 0
	for _, one := range ok {
		if !one {
			unmatched++
		}
	}
	kosyncJSON(w, http.StatusOK, map[string]any{"matched": matched, "unmatched": unmatched})
}

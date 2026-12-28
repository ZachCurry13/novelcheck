package api

import (
	"context"
	"net/http"
	"strconv"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// Book files from the backups of the family's e-readers that the library doesn't have (Admin, E-readers & Delivery): the ones going
// into Calibre, and the ones that wait, with the reason. Tick those to add or to leave out.

// handleKindleUnknown: GET /api/admin/kindle-unknown lists them; POST {"add": [ids], "drop": [ids]} adds or drops, and {"auto"}
// switches adding by itself. A file Calibre can take goes into the library; any other only joins NovelCheck under its tidy title
// and author, and goes on the Nightstand of the person whose e-reader it is on.
func (s *Server) handleKindleUnknown(w http.ResponseWriter, r *http.Request) {
	calibre := s.Store.Setting(store.KeyCalibreSrvURL) != ""
	if r.Method == http.MethodGet {
		writeJSON(w, http.StatusOK, map[string]any{"books": s.Store.KindleUnknowns(), "auto": s.Store.Setting(KeyKindleToCalibre) != "false", "calibre": calibre})
		return
	}
	var body struct {
		Add  []int64 `json:"add"`
		Drop []int64 `json:"drop"`
		Auto *bool   `json:"auto"`
	}
	if !readJSON(w, r, &body, 256<<10) {
		return
	}
	if body.Auto != nil {
		if err := s.Store.SetSetting(KeyKindleToCalibre, strconv.FormatBool(*body.Auto)); err != nil {
			writeStoreErr(w, err)
			return
		}
	}
	library, added, onShelf := 0, 0, 0
	for _, one := range body.Add {
		k, ok := s.Store.KindleUnknown(one)
		if !ok {
			continue
		}
		if calibre && s.keptOut(k) == "" {
			s.Store.MarkKindleUnknown(k.ID, store.AddingChosen, "")
			library++
			continue
		}
		id, err := s.Store.AddDeviceBook(k.UserID, store.MatchRef{Filename: k.Filename, Title: k.Title, Authors: k.Author})
		if err != nil || id <= 0 {
			continue
		}
		s.Store.DropKindleUnknown(k.ID)
		added++
		if s.Store.KindleAutoAdd(k.UserID) && s.Store.EnqueueAuto(k.UserID, id, "queued") {
			onShelf++
		}
	}
	if library > 0 {
		go s.addBackedUp(context.Background())
	}
	for _, id := range body.Drop {
		s.Store.DropKindleUnknown(id)
	}
	writeJSON(w, http.StatusOK, map[string]int{"library": library, "added": added, "on_nightstand": onShelf})
}

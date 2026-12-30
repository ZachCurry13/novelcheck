package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// kosyncRoutes: KOReader progress sync and the plugin and Kindle app endpoints, all signed in with the NovelCheck name
// and a sync code (not a login).
func (s *Server) kosyncRoutes(r chi.Router) {
	r.Use(noStore, kosyncCORS, s.kosyncWrites)
	s.readerSyncRoutes(r)
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		kosyncJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	r.Post("/plugin/app-signin", s.handleAppSignin)
	// The KOReader plugin: the same sign-in, JSON, and downloads.
	r.Get("/plugin/up-next", s.handlePluginUpNext)
	r.Post("/plugin/device", s.handlePluginDevice)
	r.Post("/plugin/reading-days", s.handlePluginReadingDays) // the Xteink app
	r.Post("/plugin/asleep", s.handlePluginAsleep)            // … and its sleep screen
	r.Post("/plugin/debug", s.handlePluginDebug)
	r.Get("/plugin/book/{id}/{name}", s.handlePluginBook)
	r.Get("/plugin/version", s.handlePluginVersion)
	r.Get("/plugin/config.lua", s.handlePluginConfig)
	r.Get("/plugin/names", s.handlePluginNames)
	r.Post("/plugin/match", s.handlePluginMatch) // the Xteink app: which library book one of its books is
	r.Get("/plugin/search", s.handlePluginSearch)
	r.Get("/plugin/new", s.handlePluginNew)
	r.Get("/plugin/info/{id}", s.handlePluginInfo)
	r.Get("/plugin/series/{id}", s.handlePluginSeries)
	r.Get("/plugin/lookup", s.handlePluginLookup)
	r.Post("/plugin/check", s.handlePluginCheck)
	r.Post("/plugin/wish", s.handlePluginWish)
	r.Get("/plugin/free", s.handlePluginFree)
	r.Get("/plugin/free-search", s.handlePluginFreeSearch)
	r.Get("/plugin/want", s.handlePluginWant)
	r.Post("/plugin/free-add", s.handlePluginFreeAdd)
	r.Post("/plugin/access-request", s.handlePluginAccess)
	r.Post("/plugin/nightstand", s.handlePluginNightstand)
	r.Post("/plugin/nightstand/remove", s.handlePluginNightstandRemove) // the Kindle app: take a book off
	r.Post("/plugin/highlights", s.handlePluginHighlights)
	r.Post("/plugin/finish", s.handlePluginFinish)
	r.Post("/plugin/level", s.handlePluginLevel)
	r.Post("/plugin/kindle/check", s.handlePluginKindleCheck)
	r.Put("/plugin/kindle/file", s.handlePluginKindleFile)
	r.Put("/plugin/kindle/chunk", s.handlePluginKindleChunk)
	r.Post("/plugin/kindle/chunk", s.handlePluginKindleChunk) // the Xteink app: its firmware may never answer a PUT
	r.Post("/plugin/kindle/moved", s.handlePluginKindleMoved)
	r.Get("/plugin/tasks", s.handlePluginTasks)
	r.Post("/plugin/tasks/result", s.handlePluginTaskResult)
	r.Get("/plugin/file/{name}", s.handlePluginFile)
	r.Get("/plugin/kindle/{id}", s.handlePluginKindleBook) // the Kindle app (kindle-app/)
	r.Get("/plugin/cover/{id}", s.handlePluginCover)
	r.Get("/plugin/cover-options/{id}", s.handleKindleCoverOptions)
	r.Get("/plugin/cover-preview", s.handleKindleCoverPreview)
	r.Post("/plugin/cover", s.handleKindleCover)
	r.Get("/plugin/kindle-app", s.handleKindleAppVersion)
	r.Get("/plugin/kindle-mine", s.handleKindleMine)
	r.Get("/plugin/discover", s.handleKindleDiscover)
	r.Get("/plugin/collections", s.handleKindleCollections)
	r.Get("/plugin/collection/{id}", s.handleKindleCollection)
	r.Post("/plugin/kindle-words", s.handleKindleWords)
	r.Post("/plugin/left", s.handlePluginLeft)
	r.Get("/plugin/hidden", s.handlePluginHidden) // the Kindle app: books hidden from this person's lists, and Show again
	r.Post("/plugin/unhide", s.handlePluginUnhide)
	r.Get("/plugin/restore", s.handleRestoreList) // Restore from NovelCheck (plugin)
	r.Get("/plugin/restore/file", s.handleRestoreFile)
	r.Get("/plugin/kindle-app/{name}", s.handleKindleAppFile)
	r.Get("/plugin/xteink-app", s.handleXteinkAppVersion) // the Xteink app (xteink-app/)
	r.Get("/plugin/xteink-app.xtapp", s.handleXteinkAppFile)
}

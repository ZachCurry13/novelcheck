package api

import "github.com/zachcurry13/novelcheck/internal/store"

// removable are the files on an Xteink its app may be asked to delete: the ones it downloaded from NovelCheck, which carry the
// library file's fingerprint, as long as the library still has that book. Whose reader it is doesn't matter: a parent takes a
// book off a kid's reader that the kid isn't shown any more.
func (s *Server) removable(files []store.DeviceFile) map[string]bool {
	out := map[string]bool{}
	for _, f := range files {
		if f.MD5 == "" || f.BookID == 0 {
			continue
		}
		if b, err := s.Store.BookByID(f.BookID, nil); err == nil {
			_, out[f.Filename] = s.pluginBookFor(b)
		}
	}
	return out
}

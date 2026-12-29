package store

import "strings"

// What a person's readers are called, and what is on them. A Kindle has up to two names here: the KOReader plugin's and the
// Kindle app's (DeviceLinks joins them).

// SaveDeviceSign keeps the name a reader's own progress sync signs places with ("KindlePaperWhite5"), as its plugin says it.
func (s *Store) SaveDeviceSign(userID int64, device, name string) {
	_, _ = s.DB.Exec(`UPDATE device_info SET signs_as = ? WHERE user_id = ? AND device = ?`, name, userID, device)
}

// DeviceName is what the reader that signs places with d is called: the name its plugin or its app has for it.
func (s *Store) DeviceName(userID int64, d string) string { return s.deviceNames(userID)(d) }

// deviceNames is DeviceName for many places.
func (s *Store) deviceNames(userID int64) func(d string) string {
	var rows []struct {
		Device  string `db:"device"`
		Signs   string `db:"signs_as"`
		Version string `db:"plugin_version"`
	}
	_ = s.DB.Select(&rows, `SELECT device, signs_as, plugin_version FROM device_info WHERE user_id = ?`, userID)
	names := map[string][]string{}
	for _, r := range rows {
		if DeviceKind(r.Version) == XteinkSource {
			r.Signs = "GanCao"
		}
		sign := strings.ToLower(r.Signs)
		names[sign] = append(names[sign], r.Device)
	}
	return func(d string) string {
		d = strings.TrimSpace(d)
		if d == "" {
			return "KOReader"
		}
		if n := names[strings.ToLower(d)]; len(n) == 1 { // two of the same model can't be told apart
			return n[0]
		}
		if IsXteinkSync(d) {
			return "Xteink"
		}
		return d
	}
}

// SameReader is every name the reader reports under: device, and the other reading app's on the same Kindle.
func (s *Store) SameReader(userID int64, device string) []string {
	out, links := []string{device}, s.DeviceLinks(userID)
	for d, kindle := range links {
		if d != device && kindle == links[device] {
			out = append(out, d)
		}
	}
	return out
}

// OnDevice is the library books that are on a reader, with the name of the file (of two, the one that is further read). For the
// Kindle app those that KOReader has on the same Kindle count too: Amazon's reader doesn't list them. A book that is only in the
// Amazon account isn't on the Kindle.
func (s *Store) OnDevice(userID int64, device string) map[int64]string {
	names := []string{device}
	if s.KindOfDevice(userID, device) == "app" {
		names = s.SameReader(userID, device)
	}
	out := map[int64]string{}
	for _, n := range names {
		var rows []struct {
			BookID   int64  `db:"book_id"`
			Filename string `db:"filename"`
		}
		_ = s.DB.Select(&rows, `SELECT book_id, filename FROM device_books WHERE `+hasFileCond+` ORDER BY percent, filename`, userID, n)
		for _, r := range rows {
			out[r.BookID] = r.Filename
		}
	}
	return out
}

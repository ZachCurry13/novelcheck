package api

import (
	"fmt"
	"strconv"
	"time"
)

// A Kindle's backups arrive from the KOReader plugin and from the Kindle app, each under its own device name. The server
// notes when each name last sent a file (or showed that it had nothing new to send), so "when was this Kindle last backed
// up" does not need a walk through thousands of files.

func kindleLastKey(userID int64, device string) string {
	return fmt.Sprintf("kindle_last_backup_%d_%s", userID, device)
}

// noteKindleBackup records that this device's backup just moved (a file arrived, or nothing was missing).
func (s *Server) noteKindleBackup(userID int64, device string) {
	_ = s.Store.SetSetting(kindleLastKey(userID, device), strconv.FormatInt(time.Now().Unix(), 10))
}

// lastKindleBackup is the newest backup time (unix seconds, 0 = never seen) across this device and the one it is linked
// to (the plugin and the app of one Kindle).
func (s *Server) lastKindleBackup(userID int64, device string) int64 {
	links := s.Store.DeviceLinks(userID)
	group := links[device]
	best := int64(0)
	for d, l := range links {
		if d == device || (group != "" && l == group) {
			if t := int64(s.Store.SettingInt(kindleLastKey(userID, d))); t > best {
				best = t
			}
		}
	}
	if t := int64(s.Store.SettingInt(kindleLastKey(userID, device))); t > best {
		best = t
	}
	return best
}

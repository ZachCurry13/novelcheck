package api

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"time"
)

// A copy of NovelCheck's database every day (the first one a few minutes after start), kept for a week, in the data
// folder's backups. Ratings, Nightstands, settings and reading all live in that one file, so this is what a bad update or
// a failing disk can't take away.

const keepBackups = 7

// BackupLoop makes the daily copies until ctx ends.
func (s *Server) BackupLoop(ctx context.Context) {
	wait := 3 * time.Minute
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		if at, ok := s.lastBackup(); !ok || time.Since(at) > 22*time.Hour {
			if err := s.BackupNow(); err != nil {
				log.Printf("backup of the database failed: %v", err)
			}
		}
		wait = time.Hour
	}
}

// BackupNow writes today's copy (replacing one made earlier today) and removes the ones past the last week.
func (s *Server) BackupNow() error {
	dir := filepath.Join(s.Cfg.DataDir, "backups")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	today := filepath.Join(dir, "novelcheck-"+time.Now().UTC().Format("2006-01-02"))
	if err := s.Store.Backup(today + ".zip"); err != nil {
		return err
	}
	_ = os.Remove(today + ".db") // made earlier today, by a version that didn't zip them
	files := s.backupFiles()
	for _, f := range files[min(keepBackups, len(files)):] {
		_ = os.Remove(filepath.Join(dir, f.Name))
	}
	return nil
}

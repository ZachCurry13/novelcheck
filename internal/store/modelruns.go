package store

import (
	"strconv"
	"time"
)

const (
	// KeyKeepWarm: how long Ollama holds a model in memory after its last use: "" (Ollama's own 5 minutes), "1h" or "always".
	KeyKeepWarm = "ai_keep_warm"
	// KeyAutoUpdate: pull newer versions of the models in use overnight (off by default; rolls back if the new one fails).
	KeyAutoUpdate = "ai_auto_update"
)

func init() {
	Defaults[KeyKeepWarm] = ""
	Defaults[KeyAutoUpdate] = "false"
}

// RecordRun notes one try of a model: ok when its answer was usable, why when not.
func (s *Store) RecordRun(model string, ok bool, took time.Duration, why string) error {
	_, err := s.DB.Exec(`INSERT INTO model_runs (model, ok, seconds, why) VALUES (?, ?, ?, ?)`, model, ok, took.Seconds(), why)
	return err
}

// ModelStat is how one model did over a few days.
type ModelStat struct {
	Model      string  `db:"model" json:"model"`
	Runs       int     `db:"runs" json:"runs"`
	Failed     int     `db:"failed" json:"failed"`
	AvgSeconds float64 `db:"avg_seconds" json:"avg_seconds"`
	LastWhy    string  `db:"last_why" json:"last_why"` // the most recent reason it failed
}

// ModelStats is each model's tries over the last days, busiest first.
func (s *Store) ModelStats(days int) []ModelStat {
	out := []ModelStat{}
	_ = s.DB.Select(&out, `SELECT model, COUNT(*) AS runs, SUM(1 - ok) AS failed, COALESCE(AVG(seconds), 0) AS avg_seconds,
		COALESCE((SELECT why FROM model_runs r2 WHERE r2.model = r.model AND r2.ok = 0 ORDER BY id DESC LIMIT 1), '') AS last_why
		FROM model_runs r WHERE at >= datetime('now', ?) GROUP BY model ORDER BY runs DESC`, "-"+strconv.Itoa(max(days, 0))+" days")
	return out
}

// FailingModels are models that gave an unusable answer half the time or more, over at least 6 tries in 3 days.
func (s *Store) FailingModels() []ModelStat {
	var out []ModelStat
	for _, m := range s.ModelStats(3) {
		if m.Runs >= 6 && m.Failed*2 >= m.Runs {
			out = append(out, m)
		}
	}
	return out
}

// PruneRuns forgets tries older than 90 days.
func (s *Store) PruneRuns() {
	_, _ = s.DB.Exec(`DELETE FROM model_runs WHERE at < datetime('now', '-90 days')`)
}

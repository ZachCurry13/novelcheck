package analyzer_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/zachcurry13/novelcheck/internal/analyzer"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// A parent (or an AI app, or a Deep Scan) rates the book while the local AI is still thinking about it: the late answer,
// or the late failure, must not replace that rating.
func TestLateAnswerKeepsTheNewerRating(t *testing.T) {
	five := 5
	for _, answer := range []string{`{"classification": "No Spice", "summary_verdict": "Clean."}`, "I cannot answer that."} {
		for _, way := range []string{"queue", "now", "rerate", "bigger"} {
			st := newStore(t)
			var id int64
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = st.SaveAnalysis(id, store.Analysis{SpiceLevel: &five, Model: "manual: mom"})
				_ = json.NewEncoder(w).Encode(map[string]any{
					"choices": []any{map[string]any{"message": map[string]string{"role": "assistant", "content": answer}}}})
			}))
			for k, v := range map[string]string{store.KeyLLMBaseURL: srv.URL, store.KeyLLMModel: "m", store.KeyScanDelaySeconds: "0", store.KeyAutoRate: "off"} {
				_ = st.SetSetting(k, v)
			}
			id, _ = st.UpsertBook("A Book", "Author", "", "")
			_ = st.SetBlurb(id, "A long enough blurb so no enrichment lookup is needed for this book.")
			w := analyzer.New(st)
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			switch way {
			case "now":
				_ = w.RateNow(ctx, id)
			case "queue":
				go w.Run(ctx)
				w.Enqueue(true, id)
			default:
				two := 2
				_ = st.SaveAnalysis(id, store.Analysis{SpiceLevel: &two, Model: "small"})
				if way == "bigger" {
					_ = w.RateWith(ctx, id, st.AIConfigs()[0])
				} else {
					go w.Run(ctx)
					w.Rerate(id)
				}
			}
			for ctx.Err() == nil { // until the worker is done with it
				if b, _ := st.BookByID(id, nil); b.AnalysisModel == "manual: mom" && w.Status().QueueLength == 0 && (w.Status().State == "" || w.Status().State == "idle") {
					break
				}
				time.Sleep(5 * time.Millisecond)
			}
			b, _ := st.BookByID(id, nil)
			if b.Status != "analyzed" || b.AnalysisModel != "manual: mom" || b.SpiceLevel == nil || *b.SpiceLevel != 5 {
				t.Errorf("%s, answer %.20q: %s, rated by %q", way, answer, b.Status, b.AnalysisModel)
			}
			cancel()
			srv.Close()
		}
	}
}

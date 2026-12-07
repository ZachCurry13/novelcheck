package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/zachcurry13/novelcheck/internal/llm"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// Reading a challenge board off a photo: the squares' words, for a new board. Only a local AI is asked (the photo is
// someone's own picture and stays in the house); without one that can see, the squares are typed instead.

const boardPrompt = `This picture is a reading challenge board: a grid of squares, each asking for a kind of book ("A book with a map").
List the words of every square, exactly as written, in reading order (left to right, then top to bottom).
Leave out the board's title, decorations and any names printed under or beside the squares.
Reply with JSON only: {"squares": ["A book with a map", "..."]}`

// localVision is the local AI and model that can read pictures (ok false: none).
func (s *Server) localVision() (store.AIConfig, string, bool) {
	vm := strings.TrimSpace(s.Store.Setting(store.KeyVisionModel))
	for _, ai := range s.Store.AIConfigs() {
		if !llm.IsLocal(ai.BaseURL) {
			continue
		}
		if vm != "" {
			return ai, vm, true
		}
		for _, m := range ai.Models {
			if sees(m) {
				return ai, m, true
			}
		}
	}
	return store.AIConfig{}, "", false
}

func sees(model string) bool {
	m := strings.ToLower(model)
	for _, fam := range []string{"gemma3", "gemma4", "llava", "vision", "moondream", "minicpm-v", "qwen2.5vl", "qwen2-vl", "qwen3-vl", "qwen3.5", "bakllava", "pixtral"} {
		if strings.Contains(m, fam) {
			return true
		}
	}
	return false
}

// handleBoardPhoto: POST /api/challenges/read-photo {"image": data URL} → {"squares": [...]}, for the new-board form.
func (s *Server) handleBoardPhoto(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Image string `json:"image"`
	}
	if !readJSON(w, r, &b, maxPhoto*4/3+4096) {
		return
	}
	img, mediaType, ok := decodePhoto(b.Image)
	if !ok {
		writeErr(w, http.StatusBadRequest, "that photo couldn't be opened; please take it again")
		return
	}
	ai, model, ok := s.localVision()
	if !ok {
		writeErr(w, http.StatusConflict, "reading a board needs a local AI that can see pictures (Admin → AI & Scans: photo-reading model); type the squares instead")
		return
	}
	reader, ok := llm.New(ai.Provider, ai.BaseURL, ai.APIKey, ai.JSONMode).(llm.ImageReader)
	if !ok {
		writeErr(w, http.StatusConflict, "this AI can't read pictures; type the squares instead")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Minute)
	defer cancel()
	out, _, err := reader.ReadImage(ctx, model, boardPrompt, img, mediaType)
	if err != nil {
		writeErr(w, http.StatusBadGateway, "the AI couldn't read the board: "+err.Error())
		return
	}
	var got struct {
		Squares []string `json:"squares"`
	}
	if a, z := strings.Index(out, "{"), strings.LastIndex(out, "}"); a >= 0 && z > a {
		_ = json.Unmarshal([]byte(out[a:z+1]), &got)
	}
	clean := []string{}
	for _, q := range got.Squares {
		if q = strings.Join(strings.Fields(q), " "); q != "" && len(q) <= 200 && len(clean) < maxSquares {
			clean = append(clean, q)
		}
	}
	if len(clean) == 0 {
		writeErr(w, http.StatusUnprocessableEntity, "the AI couldn't find the squares on that photo; type them instead")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"squares": clean, "model": model})
}

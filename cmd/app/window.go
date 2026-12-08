package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type WindowSize struct{ Width, Height int }

func validWindowSize(s WindowSize) bool {
	return s.Width >= 320 && s.Height >= 240 && s.Width <= 16384 && s.Height <= 16384
}
func readWindowSize() WindowSize {
	var s WindowSize
	b, err := os.ReadFile(filepath.Join(dir, "window.json"))
	if err != nil || json.Unmarshal(b, &s) != nil || !validWindowSize(s) {
		return WindowSize{}
	}
	return s
}
func saveWindowSize(w, h int) error {
	s := WindowSize{w, h}
	if !validWindowSize(s) {
		return fmt.Errorf("Недопустимый размер окна")
	}
	if readWindowSize() == s {
		return nil
	}
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	p := filepath.Join(dir, "window.json")
	if err = os.WriteFile(p+".tmp", b, 0600); err != nil {
		return err
	}
	return os.Rename(p+".tmp", p)
}

// Migrate legacy configurations; only a registered build-time ID can replace one.
func applyEmbeddedTwitchLocked() {
	id := strings.TrimSpace(embeddedTwitchClientID)
	if id != "" && cfg.ClientID != id {
		cfg.ClientID = id
		cfg.Token, cfg.RefreshToken, cfg.RewardID = "", "", ""
	}
}

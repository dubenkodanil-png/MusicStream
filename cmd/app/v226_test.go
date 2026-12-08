package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOverlaySettings226(t *testing.T) {
	oc, od, oq, os := cfg, dir, queue, seen
	defer func() { cfg, dir, queue, seen = oc, od, oq, os }()
	dir = t.TempDir()
	cfg = Config{Accent: "#123456", HidePaused: false}
	queue = nil
	seen = map[string]bool{}
	v := overlaySettingsLocked()
	if v.Accent != "#123456" || v.HidePaused || !v.ShowCover {
		t.Fatal(v)
	}
	v.Opacity = 0
	v.ShowRequester = false
	v.TitleSize = 32
	if e := saveOverlayLocked(v); e != nil {
		t.Fatal(e)
	}
	cfg = Config{}
	load()
	if overlaySettingsLocked() != v {
		t.Fatal("not saved")
	}
	bad := v
	bad.Opacity = 101
	if saveOverlayLocked(bad) == nil || overlaySettingsLocked() != v {
		t.Fatal("invalid setting accepted")
	}
	w := httptest.NewRecorder()
	overlayData(w, httptest.NewRequest("GET", "/api/overlay?test=1", nil))
	if !strings.Contains(w.Body.String(), `"Opacity":0`) || !strings.Contains(w.Body.String(), `"ShowRequester":false`) {
		t.Fatal(w.Body.String())
	}
	if !strings.Contains(ui, "overlayPreview") || !strings.Contains(overlay, "draft||d.style") {
		t.Fatal("preview missing")
	}
}

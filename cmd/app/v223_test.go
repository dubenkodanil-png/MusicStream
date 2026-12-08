package main

import (
	"strings"
	"testing"
)

func TestManualPlayback223(t *testing.T) {
	if strings.Contains(ui, "autoStarted") || !strings.Contains(ui, "running=false,claiming=false") {
		t.Fatal("playback must start stopped")
	}
	a := strings.Index(ui, "function playerState(d)")
	b := strings.Index(ui, "function sendEvent(")
	if a < 0 || b <= a {
		t.Fatal("missing player state")
	}
	state := ui[a:b]
	if strings.Contains(state, "running=true") || !strings.Contains(state, "if(running&&") {
		t.Fatal("state refresh may start playback")
	}
	if !strings.Contains(ui, "running=true;controls();claim()") {
		t.Fatal("manual start missing")
	}
}
func TestAuthLayout223(t *testing.T) {
	top := strings.Index(ui, `<div class="auth-layout"`)
	player := strings.Index(ui, "<h2>Встроенный плеер</h2>")
	tw := strings.Index(ui, "<h2>Авторизация Twitch</h2>")
	ya := strings.Index(ui, "<h2>Авторизация Яндекс Музыки</h2>")
	if top < 0 || tw <= top || ya <= tw || player <= ya {
		t.Fatal("authentication blocks must precede player")
	}
	for _, id := range []string{"musicSetup", "musicAuth", "musicLogin", "connect", "disconnect", "deviceMusic", "browserMusic", "checkMusic", "clearMusic"} {
		if strings.Count(ui, `id="`+id+`"`) != 1 {
			t.Fatalf("auth control %s missing or duplicated", id)
		}
	}
}

package main

import (
	"strings"
	"testing"
)

func TestCompactLayout224(t *testing.T) {
	end := strings.Index(ui, "</header>")
	if end < 0 {
		t.Fatal("header missing")
	}
	h := ui[:end]
	for _, id := range []string{"version", "headerTwitch", "headerYandex"} {
		if strings.Count(h, `id="`+id+`"`) != 1 {
			t.Fatal("missing header control", id)
		}
	}
	for _, id := range []string{"twitchMenu", "yandexMenu", "connect", "deviceMusic"} {
        if strings.Count(ui, `id="`+id+`"`)!=1 || strings.Contains(h, `id="`+id+`"`) {t.Fatal("auth must be in sidebar",id)}
    }
	for _, id := range []string{"rewardPanel", "settingsPanel"} {
		if !strings.Contains(ui, `<details class="panel collapsible" id="`+id+`"><summary>`) {
			t.Fatal("section must start collapsed", id)
		}
	}
	// Playback can wait for YouTube orders without Yandex authorization.
	start := strings.Index(ui, "$('startPlayer').onclick=")
	if start < 0 {
		t.Fatal("start handler missing")
	}
	handler := strings.SplitN(ui[start:], "$('nextPlayer').onclick=", 2)[0]
	if !strings.Contains(handler, "running=true;controls();claim()") ||
		strings.Contains(handler, "!authorized") || strings.Contains(handler, "yandexMenu") {
		t.Fatal("manual playback must start without Yandex sign-in")
	}
}

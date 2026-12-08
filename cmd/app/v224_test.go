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
	for _, id := range []string{"version", "twitchMenu", "yandexMenu", "connect", "deviceMusic"} {
		if strings.Count(h, `id="`+id+`"`) != 1 {
			t.Fatal("missing header control", id)
		}
	}
	for _, id := range []string{"rewardPanel", "settingsPanel"} {
		if !strings.Contains(ui, `<details class="panel collapsible" id="`+id+`"><summary>`) {
			t.Fatal("section must start collapsed", id)
		}
	}
	if !strings.Contains(ui, "if(!hasWaiting&&!authorized){$('yandexMenu').open=true;") {
		t.Fatal("manual playback must open sign-in when required")
	}
}

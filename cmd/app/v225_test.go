package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestCover225(t *testing.T) {
	var tr musicTrack
	if e := json.Unmarshal([]byte(`{"coverUri":"avatars.yandex.net/get-music-content/12/abc/%%"}`), &tr); e != nil {
		t.Fatal(e)
	}
	if got := trackCover(tr); got != "https://avatars.yandex.net/get-music-content/12/abc/400x400" {
		t.Fatal(got)
	}
	for _, u := range []string{"https://evil.example/get-music/%%", "http://avatars.yandex.net/get-music/%%", "https://avatars.yandex.net.evil.example/get-music/%%", "https://user@avatars.yandex.net/get-music/%%", "https://avatars.yandex.net/get-music/%%?token=x"} {
		if coverURL(u) != "" {
			t.Fatal("unsafe", u)
		}
	}
	if e := json.Unmarshal([]byte(`{"coverUri":"","albums":[{"coverUri":"avatars.mds.yandex.net/get-music-content/1/a/%%"}]}`), &tr); e != nil || trackCover(tr) == "" {
		t.Fatal("album fallback", e)
	}
}
func TestPlayerLayout225(t *testing.T) {
	for _, id := range []string{"trackCover", "coverFallback", "seek", "elapsed", "totalTime", "startPlayer", "togglePlayer", "nextPlayer", "stopPlayer", "volumePlayer", "mutePlayer", "soundTest", "audio"} {
		if strings.Count(ui, "id=\""+id+"\"") != 1 {
			t.Fatal(id)
		}
	}
	if !strings.Contains(ui, "renderArtwork(d.track)") || !strings.Contains(ui, "audio.addEventListener('volumechange'") {
		t.Fatal("missing updates or saved sound")
	}
}

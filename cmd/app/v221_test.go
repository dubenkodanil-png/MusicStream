package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestMetadata221(t *testing.T) {
	oldHTTP, oldCfg, oldQueue, oldSeen, oldDir := musicHTTP, cfg, queue, seen, dir
	defer func() { musicHTTP, cfg, queue, seen, dir = oldHTTP, oldCfg, oldQueue, oldSeen, oldDir }()
	dir = t.TempDir()
	cfg = Config{MaxQueue: 10, YandexToken: "test-token"}
	queue = nil
	seen = map[string]bool{}
	const link = "https://music.yandex.ru/album/1/track/42?utm_source=x"
	if e := addLocked("q", link, "viewer"); e != nil {
		t.Fatal(e)
	}
	requests := 0
	musicHTTP = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		requests++
		if r.URL.Path != "/tracks/42" || r.Header.Get("Authorization") != "OAuth test-token" {
			t.Fatal(r.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"result":[{"id":"42","title":"Track","artists":[{"name":"Artist"},{"name":"Guest"}]}]}`)), Header: make(http.Header)}, nil
	})}
	retry := map[string]time.Time{}
	enrichOneOrder(retry, time.Now())
	enrichOneOrder(retry, time.Now())
	if requests != 1 || queue[0].Display != "Artist, Guest - Track" || queue[0].Query != link || queue[0].Status != statusWaiting {
		t.Fatal(requests, queue)
	}
	queue = nil
	load()
	if len(queue) != 1 || queue[0].Display != "Artist, Guest - Track" || queue[0].Query != link {
		t.Fatal("persistence", queue)
	}
}
func TestRequester221(t *testing.T) {
	oc, oq, os, od, op, ot, om, or := cfg, queue, seen, dir, playback, track, mediaStatus, playerResolve
	defer func() {
		cfg, queue, seen, dir, playback, track, mediaStatus, playerResolve = oc, oq, os, od, op, ot, om, or
	}()
	dir = t.TempDir()
	cfg = Config{MaxQueue: 10, YandexToken: "test-token"}
	queue = nil
	seen = map[string]bool{}
	playback = PlayerSession{}
	track = Track{}
	playerResolve = func(context.Context, string, string) (string, Track, error) {
		return "https://music.yandex.ru/song.mp3", Track{Title: "Song", Artist: "Artist"}, nil
	}
	if e := addLocked("viewer-order", "Song", "viewer_42"); e != nil {
		t.Fatal(e)
	}
	if e := addLocked("manual-order", "Song", "Стример"); e != nil {
		t.Fatal(e)
	}
	owner := "test-owner-1234567890"
	claim := func() {
		d := playerReq(t, map[string]any{"Action": "claim", "Owner": owner})
		if d["ok"] != true {
			t.Fatal(d)
		}
	}
	event := func(id, event string) {
		d := playerReq(t, map[string]any{"Action": "event", "Owner": owner, "ID": id, "Event": event})
		if d["ok"] != true {
			t.Fatal(d)
		}
	}
	claim()
	event("viewer-order", "playing")
	if track.Requester != "viewer_42" || queue[0].Display != "Artist - Song" {
		t.Fatal(track, queue)
	}
	w := httptest.NewRecorder()
	overlayData(w, httptest.NewRequest("GET", "/api/overlay", nil))
	if !strings.Contains(w.Body.String(), `"Requester":"viewer_42"`) {
		t.Fatal(w.Body.String())
	}
	event("viewer-order", "ended")
	if track.Requester != "" {
		t.Fatal("stale requester")
	}
	claim()
	event("manual-order", "playing")
	if track.Requester != "" {
		t.Fatal(track)
	}
	event("manual-order", "ended")
	if !strings.Contains(overlay, "requester.textContent") || !strings.Contains(overlay, "requester.hidden=!t.Requester") {
		t.Fatal("overlay missing requester display")
	}
}

package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWindowPersistence220(t *testing.T) {
	old := dir
	defer func() { dir = old }()
	dir = t.TempDir()
	if readWindowSize() != (WindowSize{}) {
		t.Fatal("default")
	}
	if e := saveWindowSize(1234, 876); e != nil {
		t.Fatal(e)
	}
	if readWindowSize() != (WindowSize{1234, 876}) {
		t.Fatal("size")
	}
	if saveWindowSize(0, 0) == nil || readWindowSize() != (WindowSize{1234, 876}) {
		t.Fatal("invalid size overwrote geometry")
	}
}
func TestWavePriority220(t *testing.T) {
	oc, oq, op, ot, os, od, ow, or, ou, ol, ose := cfg, queue, playback, track, mediaStatus, dir, waveResolve, playerResolve, updating, release, seen
	defer func() {
		cfg, queue, playback, track, mediaStatus, dir, waveResolve, playerResolve, updating, release, seen = oc, oq, op, ot, os, od, ow, or, ou, ol, ose
	}()
	dir = t.TempDir()
	cfg = Config{MyWave: true, YandexToken: "test", MaxQueue: 10}
	queue = nil
	seen = map[string]bool{}
	playback = PlayerSession{}
	updating = false
	release = Release{}
	waveResolve = func(context.Context, string) (string, Track, error) {
		return "https://music.yandex.ru/w.mp3", Track{Title: "Wave"}, nil
	}
	playerResolve = func(context.Context, string, string) (string, Track, error) {
		return "https://music.yandex.ru/q.mp3", Track{Title: "Order"}, nil
	}
	owner := "test-owner-1234567890"
	claim := func() map[string]any { return playerReq(t, map[string]any{"Action": "claim", "Owner": owner}) }
	end := func(id any) {
		d := playerReq(t, map[string]any{"Action": "event", "Owner": owner, "ID": id, "Event": "ended"})
		if d["ok"] != true {
			t.Fatal(d)
		}
	}
	d := claim()
	if d["wave"] != true {
		t.Fatal(d)
	}
	if e := addLocked("q", "Order", "viewer"); e != nil {
		t.Fatal(e)
	}
	end(d["id"])
	d = claim()
	if d["id"] != "q" || d["wave"] != false {
		t.Fatal(d)
	}
	end(d["id"])
	d = claim()
	if d["wave"] != true {
		t.Fatal(d)
	}
	end(d["id"])
	cfg.MyWave = false
	d = claim()
	if d["empty"] != true {
		t.Fatal(d)
	}
}
func TestTwitchIDHidden220(t *testing.T) {
	oc, oe, od := cfg, embeddedTwitchClientID, dir
	defer func() { cfg, embeddedTwitchClientID, dir = oc, oe, od }()
	dir = t.TempDir()
	cfg.ClientID = "legacy-id"
	embeddedTwitchClientID = ""
	applyEmbeddedTwitchLocked()
	if cfg.ClientID != "legacy-id" {
		t.Fatal("migration")
	}
	embeddedTwitchClientID = "registered-id"
	cfg.Token = "old"
	applyEmbeddedTwitchLocked()
	if cfg.ClientID != "registered-id" || cfg.Token != "" {
		t.Fatal("migration")
	}
	w := httptest.NewRecorder()
	state(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if strings.Contains(w.Body.String(), "registered-id") || strings.Contains(ui, "clientSetup") {
		t.Fatal("public UI contains ID")
	}
}

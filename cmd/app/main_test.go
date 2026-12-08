package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestVersion(t *testing.T) {
	old := version
	version = "1.1.0"
	defer func() { version = old }()
	for v, w := range map[string]bool{"v1.1.1": true, "v2.0.0": true, "v1.1.0": false, "v1.0.9": false, "v1.1.2-beta": false, "junk": false} {
		if newer(v) != w {
			t.Fatal(v)
		}
	}
}
func TestQueue(t *testing.T) {
	dir = t.TempDir()
	queue = []Order{}
	seen = map[string]bool{}
	cfg.MaxQueue = 2
	if addLocked("a", "  song ", "viewer") != nil || len(queue) != 1 || queue[0].Query != "song" {
		t.Fatal(queue)
	}
	if addLocked("a", "song", "viewer") != nil || len(queue) != 1 {
		t.Fatal("duplicate")
	}
	if addLocked("b", "two", "viewer") != nil || addLocked("c", "three", "viewer") == nil {
		t.Fatal("limit")
	}
	queue = nil
	load()
	if len(queue) != 2 {
		t.Fatal("persistence")
	}
}
func TestGuard(t *testing.T) {
	secret = "test-key"
	r := httptest.NewRequest("GET", "http://127.0.0.1:"+port+"/api/state", nil)
	w := httptest.NewRecorder()
	h := guard(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	h(w, r)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
	r.Header.Set("X-Local-Key", secret)
	w = httptest.NewRecorder()
	h(w, r)
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
}
func TestFrames(t *testing.T) {
	op, fin, b, e := readFrame(bytes.NewReader([]byte{0x81, 2, 'o', 'k'}))
	if e != nil || op != 1 || !fin || string(b) != "ok" {
		t.Fatal(op, fin, b, e)
	}
	var out bytes.Buffer
	if writeFrame(&out, 10, []byte("ok")) != nil || out.Bytes()[1] != 0x82 {
		t.Fatal("mask")
	}
	x := out.Bytes()
	if x[6]^x[2] != 'o' || x[7]^x[3] != 'k' {
		t.Fatal("mask data")
	}
}
func TestStateDoesNotExposeTokens(t *testing.T) {
	cfg.Token = "secret-token"
	cfg.RefreshToken = "refresh-secret"
	w := httptest.NewRecorder()
	state(w, httptest.NewRequest("GET", "/", nil))
	if bytes.Contains(w.Body.Bytes(), []byte("secret-token")) || bytes.Contains(w.Body.Bytes(), []byte("refresh-secret")) {
		t.Fatal("secret leaked")
	}
	var d map[string]any
	if json.Unmarshal(w.Body.Bytes(), &d) != nil {
		t.Fatal("invalid json")
	}
}
func TestLinks(t *testing.T) {
	if !linkRE.MatchString("https://music.yandex.ru/album/1/track/2") || linkRE.MatchString("https://evil.example/album/1/track/2") {
		t.Fatal("link validation")
	}
}

func TestNativeURI(t *testing.T) {
	u, e := nativeURI("https://music.yandex.ru/album/42/track/123?utm_source=x")
	if e != nil || u != "yandexmusic://album/42/track/123" {
		t.Fatal(u, e)
	}
	if _, e = nativeURI("https://evil.example/album/42/track/123"); e == nil {
		t.Fatal("bad url")
	}
}
func TestRewardBody(t *testing.T) {
	v := RewardSettings{Title: "Заказ музыки", Cost: 1000, Enabled: true, Cooldown: 30, PerUser: 2, Paused: true}
	b, e := rewardBody(v, true)
	if e != nil || b["is_user_input_required"] != true || b["global_cooldown_seconds"] != 30 || b["is_paused"] != true || b["max_per_user_per_stream"] != 2 {
		t.Fatal(b, e)
	}
	b, e = rewardBody(v, false)
	if e != nil || b["is_paused"] != nil {
		t.Fatal(b, e)
	}
	v.Cost = 0
	if _, e = rewardBody(v, true); e == nil {
		t.Fatal("invalid cost")
	}
}
func TestMatchingTrack(t *testing.T) {
	target := trackTarget{Title: "Song", Artist: "Artist"}
	if !matches(Track{Title: "song", Artist: "ARTIST", Source: "YandexMusic.exe"}, target) {
		t.Fatal("match failed")
	}
	if matches(Track{Title: "Song", Artist: "Other", Source: "YandexMusic.exe"}, target) {
		t.Fatal("wrong artist")
	}
}

func TestYandexSource(t *testing.T) {
	for _, s := range []string{"ru.yandex.desktop.music", "RU.YANDEX.DESKTOP.MUSIC", "Яндекс Музыка.exe", "YandexMusic.exe"} {
		if !isYandexSource(s) {
			t.Fatal(s)
		}
	}
	for _, s := range []string{"chrome.exe", "browser.exe", "YandexBrowser.exe", "ru.yandex.desktop.music.browser", "msedge.exe", ""} {
		if isYandexSource(s) {
			t.Fatal(s)
		}
	}
}
func TestFIFO(t *testing.T) {
	dir = t.TempDir()
	queue = []Order{}
	seen = map[string]bool{}
	cfg.MaxQueue = 10
	for _, id := range []string{"a", "b", "c"} {
		if e := addLocked(id, id, "user"); e != nil {
			t.Fatal(e)
		}
	}
	o, _, ok := takeNextLocked()
	if !ok || o.ID != "a" || o.Status != statusSending {
		t.Fatal(o)
	}
	orderStatus(o.ID, statusSent)
	o, _, ok = takeNextLocked()
	if !ok || o.ID != "b" {
		t.Fatal(o)
	}
	orderStatus(o.ID, "Не подтверждено")
	o, _, ok = takeNextLocked()
	if !ok || o.ID != "c" {
		t.Fatal(o)
	}
	if _, _, ok = takeNextLocked(); ok {
		t.Fatal("duplicate send")
	}
	load()
	if queue[2].Status == statusWaiting || queue[2].Status == statusSending {
		t.Fatal("unsafe retry after restart")
	}
}
func TestOverlayData(t *testing.T) {
	cfg.HidePaused = true
	for _, s := range []string{"ru.yandex.desktop.music", "chrome.exe"} {
		track = Track{Title: "Song", Source: s, Playing: true}
		w := httptest.NewRecorder()
		overlayData(w, httptest.NewRequest("GET", "/api/overlay", nil))
		if bytes.Contains(w.Body.Bytes(), []byte("Song")) != isYandexSource(s) {
			t.Fatal(w.Body.String())
		}
	}
	w := httptest.NewRecorder()
	overlayData(w, httptest.NewRequest("GET", "/api/overlay?test=1", nil))
	if !bytes.Contains(w.Body.Bytes(), []byte("Проверка виджета")) {
		t.Fatal(w.Body.String())
	}
}

func TestQueueDiagnostics(t *testing.T) {
	if !strings.Contains(queueError(15, "MENU_OPENED"), "Мою волну") {
		t.Fatal("missing wave hint")
	}
	if !strings.Contains(queueError(20, "INVOKING_QUEUE"), "Не подтверждено") {
		t.Fatal("unsafe retry")
	}
}

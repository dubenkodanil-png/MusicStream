package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func playerReq(t *testing.T, data map[string]any) map[string]any {
	t.Helper()
	b, _ := json.Marshal(data)
	w := httptest.NewRecorder()
	playerHandler(w, httptest.NewRequest("POST", "/api/player", bytes.NewReader(b)))
	var d map[string]any
	if e := json.Unmarshal(w.Body.Bytes(), &d); e != nil {
		t.Fatal(e, w.Body.String())
	}
	return d
}
func TestPlayerLifecycle(t *testing.T) {
	old := playerResolve
	defer func() { playerResolve = old; playback = PlayerSession{}; track = Track{}; cfg.YandexToken = "" }()
	dir = t.TempDir()
	queue = []Order{}
	seen = map[string]bool{}
	cfg.MaxQueue = 10
	cfg.YandexToken = "test-token"
	playback = PlayerSession{}
	playerResolve = func(ctx context.Context, q, tok string) (string, Track, error) {
		if tok != "test-token" {
			t.Fatal("wrong token")
		}
		return "https://music.yandex.ru/test.mp3", Track{Title: q, Artist: "Test", Duration: 4}, nil
	}
	for _, id := range []string{"first", "second"} {
		if e := addLocked(id, id, "viewer"); e != nil {
			t.Fatal(e)
		}
	}
	owner := "test-owner-1234567890"
	d := playerReq(t, map[string]any{"Action": "claim", "Owner": owner})
	if d["id"] != "first" || track.Playing {
		t.Fatal(d, track)
	}
	d = playerReq(t, map[string]any{"Action": "claim", "Owner": "other-owner-1234567890"})
	if d["ok"] != false {
		t.Fatal("duplicate player", d)
	}
	d = playerReq(t, map[string]any{"Action": "event", "Owner": owner, "ID": "first", "Event": "playing"})
	if d["ok"] != true || !track.Playing {
		t.Fatal(d, track)
	}
	w := httptest.NewRecorder()
	overlayData(w, httptest.NewRequest("GET", "/api/overlay", nil))
	if !strings.Contains(w.Body.String(), "first") {
		t.Fatal(w.Body.String())
	}
	d = playerReq(t, map[string]any{"Action": "event", "Owner": owner, "ID": "first", "Event": "ended"})
	if d["ok"] != true || len(queue) != 1 || queue[0].ID != "second" || track.Title != "" {
		t.Fatal(d, queue, track)
	}
	d = playerReq(t, map[string]any{"Action": "claim", "Owner": owner})
	if d["id"] != "second" {
		t.Fatal(d)
	}
	d = playerReq(t, map[string]any{"Action": "event", "Owner": owner, "ID": "first", "Event": "ended"})
	if d["ok"] != false || len(queue) != 1 {
		t.Fatal("stale event", d)
	}
	d = playerReq(t, map[string]any{"Action": "event", "Owner": owner, "ID": "second", "Event": "stop"})
	if queue[0].Status != statusWaiting {
		t.Fatal(d, queue)
	}
	d = playerReq(t, map[string]any{"Action": "claim", "Owner": owner})
	playback.Last = time.Now().Add(-time.Minute)
	playerExpiredLocked(time.Now())
	if playback.ID != "" || queue[0].Status != statusWaiting {
		t.Fatal("lease expiry")
	}
	w = httptest.NewRecorder()
	state(w, httptest.NewRequest("GET", "/", nil))
	if strings.Contains(w.Body.String(), "test-token") {
		t.Fatal("token leaked")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestMusicResolver(t *testing.T) {
	old := musicHTTP
	defer func() { musicHTTP = old }()
	musicHTTP = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		var b string
		switch r.URL.Path {
		case "/tracks/42":
			b = `{"result":[{"id":"42","title":"Track","available":true,"durationMs":3000,"artists":[{"name":"Artist"}]}]}`
		case "/tracks/42/download-info":
			b = `{"result":[{"codec":"mp3","bitrateInKbps":320,"preview":true,"direct":true,"downloadInfoUrl":"https://music.yandex.ru/preview.mp3"},{"codec":"mp3","bitrateInKbps":192,"preview":false,"direct":true,"downloadInfoUrl":"https://music.yandex.ru/full.mp3"}]}`
		default:
			t.Fatal("unexpected URL", r.URL)
		}
		if r.Header.Get("Authorization") != "OAuth my-token" {
			t.Fatal("missing auth")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(b)), Header: make(http.Header)}, nil
	})}
	u, tr, e := resolveAudio(context.Background(), "https://music.yandex.ru/album/1/track/42", "my-token")
	if e != nil || u != "https://music.yandex.ru/full.mp3" || tr.Title != "Track" || tr.Duration != 3 {
		t.Fatal(u, tr, e)
	}
	if _, e = bestVariant([]musicVariant{{Codec: "mp3", Preview: true, DownloadInfoURL: "https://music.yandex.ru/p.mp3"}, {Codec: "mp3", DownloadInfoURL: "https://evil.example/x"}}); e == nil {
		t.Fatal("accepted preview or unknown host")
	}
}

func TestManifestVariants(t *testing.T) {
	for _, tc := range []struct{ name, host, path, ts, s, want string }{
		{"decimal", "audio.yandex.net", "/test.mp3", "123456", "salt", ""},
		{"opaque hex and whitespace", " audio.yandex.net ", " /test.mp3?track=42 ", " 6aFF0123 ", " salt ", ""},
		{"missing timestamp", "audio.yandex.net", "/test.mp3", "", "salt", "отсутствует ts"},
		{"bad timestamp", "audio.yandex.net", "/test.mp3", "../bad", "salt", "формат ts"},
		{"foreign domain", "yandex.net.evil.example", "/test.mp3", "123", "salt", "домен"},
		{"missing path", "audio.yandex.net", "", "123", "salt", "отсутствует path"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src, e := manifestURL(audioManifest{Host: tc.host, Path: tc.path, TS: tc.ts, S: tc.s})
			if tc.want != "" {
				if e == nil || !strings.Contains(e.Error(), tc.want) {
					t.Fatal(src, e)
				}
				return
			}
			if e != nil || !allowedMusicURL(src) || !strings.HasSuffix(src, strings.TrimSpace(tc.ts)+strings.TrimSpace(tc.path)) {
				t.Fatal(src, e)
			}
		})
	}
}
func TestMusicResolverManifestFallback(t *testing.T) {
	old := musicHTTP
	defer func() { musicHTTP = old }()
	var requests []string
	musicHTTP = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		requests = append(requests, r.URL.Path)
		var b string
		switch r.URL.Path {
		case "/tracks/42":
			b = `{"result":[{"id":"42","title":"Track","available":true}]}`
		case "/tracks/42/download-info":
			b = `{"result":[{"codec":"mp3","bitrateInKbps":320,"downloadInfoUrl":"https://audio.yandex.net/bad"},{"codec":"mp3","bitrateInKbps":192,"downloadInfoUrl":"https://audio.yandex.net/good"}]}`
		case "/bad":
			b = `<download-info><host>audio.yandex.net</host><path>/test.mp3</path><s>salt</s></download-info>`
		case "/good":
			b = `<download-info><host>audio.yandex.net</host><path>/test.mp3</path><ts>6aFF0123</ts><s>salt</s></download-info>`
		default:
			t.Fatal("unexpected request", r.URL)
		}
		if r.URL.Host != "api.music.yandex.net" && r.Header.Get("Authorization") != "" {
			t.Fatal("token leaked")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(b)), Header: make(http.Header)}, nil
	})}
	src, _, e := resolveAudio(context.Background(), "https://music.yandex.ru/album/1/track/42", "my-token")
	if e != nil || !strings.HasSuffix(src, "/6aFF0123/test.mp3") || strings.Join(requests, ",") != "/tracks/42,/tracks/42/download-info,/bad,/good" {
		t.Fatal(src, e, requests)
	}
}

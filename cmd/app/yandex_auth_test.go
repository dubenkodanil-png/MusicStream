package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestYandexRedirect(t *testing.T) {
	for _, x := range []string{"https://evil.example/#access_token=abc&state=state1", "https://music.yandex.ru/#access_token=abc&state=other", "https://music.yandex.ru/#access_token=abc&access_token=def&state=state1", "https://music.yandex.ru/#access_token=a%20b&state=state1"} {
		if _, e := parseYandexRedirect(x, "state1"); e == nil {
			t.Fatal("accepted invalid redirect")
		}
	}
	a, e := parseYandexRedirect("https://music.yandex.ru/#access_token=abc-123&state=state1", "state1")
	if e != nil || a != "abc-123" {
		t.Fatal(a, e)
	}
}
func TestYandexAuthSave(t *testing.T) {
	old := yandexValidate
	oldOpen := yandexOpen
	oldCfg := cfg
	defer func() { yandexValidate = old; yandexOpen = oldOpen; cfg = oldCfg; cancelYandexLocked() }()
	dir = t.TempDir()
	cfg.YandexToken = "previous"
	cfg.YandexLogin = "previous-user"
	yandexOpen = func(string) {}
	yandexValidate = func(_ context.Context, t string) (string, error) {
		if t == "valid-test-token" {
			return "verified-user", nil
		}
		return "", errors.New("no access")
	}
	req := func(action, value string) map[string]any {
		b, _ := json.Marshal(map[string]string{"Action": action, "Value": value})
		w := httptest.NewRecorder()
		yandexAuthHandler(w, httptest.NewRequest("POST", "/api/yandex-auth", strings.NewReader(string(b))))
		var d map[string]any
		json.Unmarshal(w.Body.Bytes(), &d)
		return d
	}
	if d := req("token", "invalid"); d["ok"] != false || cfg.YandexToken != "previous" {
		t.Fatal(d)
	}
	req("browser", "")
	u, _ := url.Parse(yandexAuthLink)
	stateKey := u.Query().Get("state")
	if stateKey == "" {
		t.Fatal("missing state")
	}
	if d := req("redirect", "https://music.yandex.ru/#access_token=valid-test-token&state="+stateKey); d["ok"] != true || cfg.YandexLogin != "verified-user" {
		t.Fatal(d)
	}
	w := httptest.NewRecorder()
	state(w, httptest.NewRequest("GET", "/", nil))
	if strings.Contains(w.Body.String(), "valid-test-token") {
		t.Fatal("token leaked")
	}
	if d := req("logout", ""); d["ok"] != true || cfg.YandexToken != "" || cfg.YandexLogin != "" {
		t.Fatal(d)
	}
}
func TestYandexOAuthResponse(t *testing.T) {
	old := yandexAuthHTTP
	defer func() { yandexAuthHTTP = old }()
	yandexAuthHTTP = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "oauth.yandex.ru" || r.Method != "POST" {
			t.Fatal("wrong endpoint")
		}
		return &http.Response{StatusCode: 400, Body: io.NopCloser(strings.NewReader(`{"error":"authorization_pending"}`)), Header: make(http.Header)}, nil
	})}
	var v any
	s, e := yandexForm(context.Background(), "token", url.Values{}, &v)
	if s != "authorization_pending" || e != nil {
		t.Fatal(s, e)
	}
}

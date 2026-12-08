package main

import (
	"context"
	"net/url"
	"os"
	"testing"
)

func TestBrowserHarness(t *testing.T) {
	if os.Getenv("YMS_BROWSER_TEST") != "1" {
		t.Skip("manual Chromium smoke test")
	}
	cfg.AutoCheck = false
	playerResolve = func(ctx context.Context, q, tok string) (string, Track, error) {
		return "https://music.yandex.ru/test-" + url.PathEscape(q) + ".wav", Track{Title: q, Artist: "Synthetic test", Duration: 4}, nil
	}
	main()
}

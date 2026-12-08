package main

import (
	"net/url"
	"strings"
)

// Use only HTTPS artwork on the known Yandex image CDN; never attach account credentials.
func coverURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	raw = strings.ReplaceAll(raw, "%%", "400x400")
	u, e := url.Parse(raw)
	if e != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" || u.RawQuery != "" || u.Fragment != "" || !strings.HasPrefix(u.Path, "/get-") {
		return ""
	}
	switch strings.ToLower(u.Hostname()) {
	case "avatars.yandex.net", "avatars.mds.yandex.net", "avatars.mds.yandex.ru":
		return u.String()
	}
	return ""
}
func trackCover(t musicTrack) string {
	if s := coverURL(t.CoverURI); s != "" {
		return s
	}
	for _, a := range t.Albums {
		if s := coverURL(a.CoverURI); s != "" {
			return s
		}
	}
	return ""
}

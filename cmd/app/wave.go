package main

import (
	"context"
	"errors"
	"net/url"
	"sync"
)

var waveResolve = resolveWave
var waveMu sync.Mutex
var waveToken, waveCursor string
var wavePending []musicTrack

// Fetch personalized station recommendations for the signed-in user. No alternative
// catalogs or anonymous preview streams are used. Orders are chosen first in claim.
func resolveWave(ctx context.Context, token string) (string, Track, error) {
	waveMu.Lock()
	defer waveMu.Unlock()
	if token == "" {
		return "", Track{}, errors.New("Войдите в Яндекс Музыку")
	}
	if token != waveToken {
		waveToken = token
		waveCursor = ""
		wavePending = nil
	}
	var lastErr error
	for attempt := 0; attempt < 5; attempt++ {
		if ctx.Err() != nil {
			return "", Track{}, ctx.Err()
		}
		if len(wavePending) == 0 {
			q := url.Values{"settings2": {"true"}}
			if waveCursor != "" {
				q.Set("queue", waveCursor)
			}
			var d struct {
				Result struct{ Sequence []struct{ Track musicTrack } }
			}
			if e := musicGet(ctx, "https://api.music.yandex.net/rotor/station/user:onyourwave/tracks?"+q.Encode(), token, &d, false); e != nil {
				return "", Track{}, e
			}
			for _, item := range d.Result.Sequence {
				if item.Track.Available && item.Track.Title != "" && string(item.Track.ID) != waveCursor {
					wavePending = append(wavePending, item.Track)
				}
			}
			if len(wavePending) == 0 {
				return "", Track{}, errors.New("Моя волна не вернула доступных треков")
			}
		}
		t := wavePending[0]
		wavePending = wavePending[1:]
		waveCursor = string(t.ID)
		src, tr, e := resolveMusicTrack(ctx, t, token)
		if e == nil {
			return src, tr, nil
		}
		lastErr = e
	}
	if lastErr != nil {
		return "", Track{}, lastErr
	}
	return "", Track{}, errors.New("Моя волна недоступна")
}

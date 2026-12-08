package main

import (
	"context"
	"strings"
	"time"
)

func orderDisplay(artist, title string) string {
	title = strings.TrimSpace(title)
	artist = strings.TrimSpace(artist)
	if title == "" {
		return ""
	}
	if artist == "" {
		return title
	}
	return artist + " - " + title
}

// Metadata lookup is independent of audio resolution; no audio is downloaded here.
func lookupOrderDisplay(ctx context.Context, query, token string) (string, error) {
	if id:=youtubeID(query);id!="" { t:=resolveYouTube(ctx,id);return orderDisplay(t.Artist,t.Title),nil }
	m := linkRE.FindStringSubmatch(query)
	if m == nil {
		return "", nil
	}
	var d struct{ Result []musicTrack }
	if e := musicGet(ctx, "https://api.music.yandex.net/tracks/"+m[3], token, &d, false); e != nil {
		return "", e
	}
	for _, t := range d.Result {
		if string(t.ID) != m[3] || strings.TrimSpace(t.Title) == "" {
			continue
		}
		var artists []string
		for _, a := range t.Artists {
			if n := strings.TrimSpace(a.Name); n != "" {
				artists = append(artists, n)
			}
		}
		return orderDisplay(strings.Join(artists, ", "), t.Title), nil
	}
	return "", nil
}

// A single background worker resolves existing and newly added URLs, including restored
// queues. No network request is performed while holding mu. Failed lookups retry slowly.
func queueMetadataLoop() {
	retry := map[string]time.Time{}
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		enrichOneOrder(retry, time.Now())
		<-ticker.C
	}
}
func enrichOneOrder(retry map[string]time.Time, now time.Time) {
	mu.Lock()
	token := cfg.YandexToken
	live := map[string]bool{}
	var selected Order
	for _, o := range queue {
		if o.Display != "" || (!linkRE.MatchString(o.Query) && youtubeID(o.Query)=="") {
			continue
		}
		live[o.ID] = true
		if selected.ID == "" && !now.Before(retry[o.ID]) {
			selected = o
		}
	}
	for id := range retry {
		if !live[id] {
			delete(retry, id)
		}
	}
	mu.Unlock()
	if selected.ID == "" {
		return
	}
	retry[selected.ID] = now.Add(time.Minute)
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	display, e := lookupOrderDisplay(ctx, selected.Query, token)
	if e != nil || display == "" {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	if youtubeID(selected.Query)=="" && cfg.YandexToken != token {
		delete(retry, selected.ID)
		return
	}
	for i := range queue {
		if queue[i].ID == selected.ID && queue[i].Query == selected.Query && queue[i].Display == "" {
			queue[i].Display = display
			save()
			break
		}
	}
}

package main

import (
	"context"
 "net/url"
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
 if !linkRE.MatchString(query)&&youtubeID(query)==""&&!strings.HasPrefix(query,"yandex-track:"){return "",nil}
 t,e:=lookupOrderTrack(ctx,query,token);return orderDisplay(t.Artist,t.Title),e
}
func lookupOrderTrack(ctx context.Context,query,token string)(Track,error){
	if id:=youtubeID(query);id!="" {return resolveYouTube(ctx,id),nil}
	m := linkRE.FindStringSubmatch(query)
 id:=strings.TrimPrefix(query,"yandex-track:");if id==query||!libraryID(id){id=""};if m!=nil{id=m[3]}
	if id == "" {
		if token==""{return Track{},nil}
 var d struct{Result struct{Tracks struct{Results []musicTrack}}}
 if e:=musicGet(ctx,"https://api.music.yandex.net/search?"+url.Values{"text":{query},"type":{"track"},"page":{"0"}}.Encode(),token,&d,false);e!=nil{return Track{},e}
 for _,t:=range d.Result.Tracks.Results{if t.Available&&strings.TrimSpace(t.Title)!=""{return metadataTrack(t),nil}}
 return Track{},nil
	}
	var d struct{ Result []musicTrack }
	if e := musicGet(ctx, "https://api.music.yandex.net/tracks/"+id, token, &d, false); e != nil {
		return Track{}, e
	}
	for _, t := range d.Result {
		if string(t.ID) != id || strings.TrimSpace(t.Title) == "" {
			continue
		}
		var artists []string
		for _, a := range t.Artists {
			if n := strings.TrimSpace(a.Name); n != "" {
				artists = append(artists, n)
			}
		}
		return Track{MusicID:string(t.ID),Title:t.Title,Artist:strings.Join(artists,", "),CoverURL:trackCover(t)},nil
	}
	return Track{}, nil
}
func metadataTrack(t musicTrack)Track{v:=libraryTrack(t,nil);return Track{MusicID:v.ID,Title:v.Title,Artist:v.Artist,CoverURL:v.Cover}}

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
		if (o.Display!=""&&!strings.HasPrefix(o.Display,"Трек #")&&!strings.HasPrefix(o.Display,"Видео YouTube (название недоступно)")) || (youtubeID(o.Query)=="" && token=="") {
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
	retry[selected.ID] = now.Add(15*time.Second)
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	t, e := lookupOrderTrack(ctx, selected.Query, token)
 display:=orderDisplay(t.Artist,t.Title)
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
		if queue[i].ID == selected.ID && queue[i].Query == selected.Query && (queue[i].Display==""||strings.HasPrefix(queue[i].Display,"Трек #")||strings.HasPrefix(queue[i].Display,"Видео YouTube (название недоступно)")) {
			queue[i].Display = display
            queue[i].ResolvedKey=resolvedTrackKey(t,selected.Query)
            for j:=range orderAlerts{if orderAlerts[j].ID==selected.ID{orderAlerts[j].Title=t.Title;orderAlerts[j].Artist=t.Artist;orderAlerts[j].Cover=t.CoverURL;break}}
			save()
			break
		}
	}
}

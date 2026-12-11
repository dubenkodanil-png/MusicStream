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

func validOrderLabel(s string)bool{
 s=strings.TrimSpace(s);return s!=""&&s!="Название уточняется…"&&!strings.HasPrefix(s,"yandex-track:")&&!strings.HasPrefix(s,"youtube-id:")&&!strings.HasPrefix(s,"Трек #")&&!strings.HasPrefix(s,"Видео YouTube (название недоступно)")
}
func readableOrderLabel(display,query string)string{
 if validOrderLabel(display){return display};if orderTrackKey(query)!=""||strings.HasPrefix(query,"yandex-track:")||strings.HasPrefix(query,"youtube-id:"){return "Название уточняется…"};if strings.TrimSpace(query)==""{return "(пустой запрос)"};return query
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
		if validOrderLabel(o.Display) || (youtubeID(o.Query)=="" && token=="") {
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
    // Reuse already-known names for older journal entries without new requests.
    labels:=map[string]string{};for _,o:=range queue{if validOrderLabel(o.Display){labels[o.Query]=o.Display;if o.ResolvedKey!=""{labels[o.ResolvedKey]=o.Display}}};for _,h:=range listeningHistory{if validOrderLabel(h.Track.Title){labels[h.Query]=orderDisplay(h.Track.Artist,h.Track.Title)}}
    changed:=false;for i:=range orderLog{if !validOrderLabel(orderLog[i].Display){if name:=labels[orderLog[i].Query];validOrderLabel(name){orderLog[i].Display=name;changed=true}}};if changed{save()}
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
		if queue[i].ID == selected.ID && queue[i].Query == selected.Query && !validOrderLabel(queue[i].Display) {
            for j:=range orderLog{if orderLog[j].Query==selected.Query&&!validOrderLabel(orderLog[j].Display){orderLog[j].Display=display}}
			queue[i].Display = display
            queue[i].ResolvedKey=resolvedTrackKey(t,selected.Query)
            if queue[i].ID!=playback.ID&&queue[i].Status!=statusPlaying&&queue[i].Status!=statusResolving&&queue[i].Status!=statusSending&&blockedResolved(extraSettings(cfg.Extras),t,queue[i].Query,queue[i].User){
                old,oldLog:=queue,orderLog;v:=queue[i];kept:=append([]Order{},queue[:i]...);kept=append(kept,queue[i+1:]...);queue=kept;logOrderLocked(v,"Отклонён","Трек в чёрном списке",true);if err:=saveChecked();err!=nil{queue,orderLog=old,oldLog;queue[i].Display="";delete(retry,selected.ID)};return
            }
            for j:=range orderAlerts{if orderAlerts[j].ID==selected.ID{orderAlerts[j].Title=t.Title;orderAlerts[j].Artist=t.Artist;orderAlerts[j].Cover=t.CoverURL;break}}
			save()
			break
		}
	}
}

package main

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"
)

const playerSource = "MusicStream-player"
const statusPlaying = "В плеере"
const statusResolving = "Получение аудио"
const playerLease = 45 * time.Second

// Player state is independent of the desktop client's SMTC and UI Automation.
// A single live control window owns playback; late events cannot complete another order.
type PlayerSession struct {
	OBSClient, OBSGeneration, VideoID, OBSCommand string
	OBSSeq int
	OBSSeekSeq, OBSSeekPosition int
	ID, Owner, URL string
	Track          Track
	Last           time.Time
	Wave           bool
 waveToken string
 waveStarted bool
 historyRecorded bool
	Paused bool
}

var playback PlayerSession
var playerResolve = resolveAudio

func playerExpiredLocked(now time.Time) {
	if playback.OBSClient!="" && (!obsReadyLocked(now) || obsClient!=playback.OBSClient) { resetPlayerLocked(statusWaiting,false);mediaStatus="OBS: видеоплеер недоступен, заказ возвращён в очередь";return }
	if playback.ID != "" && now.Sub(playback.Last) > playerLease {
		for i := range queue {
			if queue[i].ID == playback.ID {
				queue[i].Status = statusWaiting
				break
			}
		}
		playback = PlayerSession{}
		track = Track{}
		mediaStatus = "Плеер отключён. Откройте панель и нажмите Старт"
		save()
	}
}
func resetPlayerLocked(status string, remove bool) {
	for i := range queue {
		if queue[i].ID == playback.ID {
            if !remove&&strings.HasPrefix(status,"Ошибка:")&&viewerOrder(queue[i])&&!playback.historyRecorded {
                logOrderLocked(queue[i],"Ошибка воспроизведения",status,true);remove=true
            }
			if remove {
				queue = append(queue[:i], queue[i+1:]...)
			} else {
				queue[i].Status = status
                if strings.HasPrefix(status,"Ошибка:"){logOrderLocked(queue[i],"Ошибка воспроизведения",status,false)}
			}
			break
		}
	}
	playback = PlayerSession{}
	track = Track{}
	mediaStatus = status
	save()
}
func playerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "POST required", 405)
		return
	}
	var a struct {
		Action, Owner, ID, Token, Event, ErrorReason string
		Position, Duration              int
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&a) != nil {
		http.Error(w, "Bad JSON", 400)
		return
	}
	ok := func(extra map[string]any) {
		if extra == nil {
			extra = map[string]any{}
		}
		extra["ok"] = true
		reply(w, extra)
	}
	fail := func(s string) { reply(w, map[string]any{"ok": false, "error": s}) }
	mu.Lock()
	playerExpiredLocked(time.Now())
	switch a.Action {
	case "token":
		t := strings.TrimSpace(a.Token)
		if len(t) > 2048 || strings.IndexFunc(t, unicode.IsSpace) >= 0 {
			mu.Unlock()
			fail("Неверный формат токена")
			return
		}
		cancelYandexLocked()
		cfg.YandexToken = t
		cfg.YandexLogin = ""
		yandexAuthStatus = "Токен изменён; требуется проверка"
		save()
		mu.Unlock()
		ok(nil)
		return
	case "claim":
		if startupCheckPending || updating {
			mu.Unlock()
			ok(map[string]any{"empty": true})
			return
		}
		if len(a.Owner) < 16 || len(a.Owner) > 100 {
			mu.Unlock()
			fail("Неверный идентификатор панели")
			return
		}
		if updating {
			mu.Unlock()
			ok(map[string]any{"empty": true})
			return
		}
		if playback.ID != "" {
			mu.Unlock()
			fail("Плеер уже занят другой активной сессией")
			return
		}
		var o Order
        if i:=nextPlayableOrderIndex(queue,cfg.YandexToken!="");i>=0 {queue[i].Status=statusResolving;o=queue[i]}
		wave := o.ID == ""
        if wave&&cfg.YandexToken==""&&nextOrderIndex(queue)>=0{mu.Unlock();ok(map[string]any{"empty":true,"yandexWaiting":true});return}
		if !wave && youtubeID(o.Query)!="" && cfg.YouTubeOBS && !obsReadyLocked(time.Now()) { for i:=range queue {if queue[i].ID==o.ID {queue[i].Status=statusWaiting;break}};mu.Unlock();ok(map[string]any{"empty":true,"obsWaiting":true});return }
        ytID:=youtubeID(o.Query)
        if !wave && ytID=="" && cfg.YandexToken=="" { for i:=range queue { if queue[i].ID==o.ID {queue[i].Status="Ошибка: нужна авторизация Яндекс Музыки";logOrderLocked(queue[i],"Ошибка воспроизведения",queue[i].Status,false);break} }; save();mu.Unlock();ok(map[string]any{"empty":true});return }
		if wave {
			if cfg.YandexToken=="" || !cfg.MyWave || (cfg.AutoCheck && cfg.AutoInstall && newer(release.Tag) && validUpdateAsset(release) && !time.Now().Before(updateRetryAfter)) {
				maybeAutoInstallLocked()
				mu.Unlock()
				ok(map[string]any{"empty": true})
				return
			}
			o.ID = "wave-" + randomID()
		}
		tok := cfg.YandexToken
		playback = PlayerSession{ID: o.ID, Owner: a.Owner, Last: time.Now(), Wave: wave, waveToken: tok}
		if ytID!="" && cfg.YouTubeOBS {playback.OBSClient=obsClient;playback.OBSGeneration=randomID();playback.VideoID=ytID}
		mediaStatus = "Получение аудио"
		save()
		mu.Unlock()
		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()
		var src string
		var t Track
		var e error
		if wave {
			src, t, e = waveResolve(ctx, tok)
		} else if ytID!="" { t=resolveYouTube(ctx,ytID); if t.Title=="" {t.Title=o.Display}; if t.Title=="" {t.Title="Видео YouTube (название недоступно)"};t.Service="YouTube" } else {
			src, t, e = playerResolve(ctx, o.Query, tok)
		}
		mu.Lock()
		defer mu.Unlock()
		if playback.ID != o.ID || playback.Owner != a.Owner {
            if moderatedPlayer.ID==o.ID&&moderatedPlayer.Owner==a.Owner{ok(map[string]any{"empty":true,"moderated":true});return}
			fail("Сессия плеера завершена")
			return
		}
		if e != nil {
			resetPlayerLocked("Ошибка: "+e.Error(), false)
			fail(e.Error())
			return
		}
        if blockedResolved(extraSettings(cfg.Extras),t,o.Query,o.User) {
            if err:=rejectModeratedPlaybackLocked(o,t);err!=nil{resetPlayerLocked(statusWaiting,false);fail(err.Error());return};ok(map[string]any{"empty":true,"moderated":true});return
        }
		// The synthetic wave order has no query or user. Manual streamer orders are not Twitch requests.
		if o.Query != "" && o.User != "Стример" {
			t.Requester = o.User
		}
		t.Source = playerSource
        if t.Service=="" { t.Service="Яндекс Музыка" }
		t.Playing = false
		playback.URL = src
		playback.Track = t
		playback.Last = time.Now()
		track = t
		mediaStatus = "Трек загружен, ожидание воспроизведения"
		for i := range queue {
			if queue[i].ID == o.ID {
				queue[i].Display = orderDisplay(t.Artist, t.Title)
                queue[i].ResolvedKey=resolvedTrackKey(t,o.Query)
				queue[i].Status = statusPlaying
				break
			}
		}
		save()
		ok(map[string]any{"id": o.ID, "url": src, "track": t, "wave": wave, "youtubeID":ytID,"obs":playback.OBSClient!=""})
		return
	case "event":
		defer mu.Unlock()
		if playback.ID == "" || playback.ID != a.ID || playback.Owner != a.Owner {
            if a.ID!=""&&moderatedPlayer.ID==a.ID&&moderatedPlayer.Owner==a.Owner{ok(map[string]any{"stale":true,"moderated":true});return}
			if a.Event=="progress" {ok(map[string]any{"stale":true});return}
			fail("Сессия плеера больше не активна")
			return
		}
		playback.Last = time.Now()
		if a.Event=="seek" {
		 if playback.OBSClient==""||updating||!obsReadyLocked(time.Now())||track.Duration<=0||a.Position<0||a.Position>track.Duration {fail("Перемотка YouTube недоступна");return}
		 playback.OBSSeekSeq++;playback.OBSSeekPosition=a.Position;ok(nil);return
		}
		if playback.OBSClient!="" && a.Event!="stop" && a.Event!="skip" {ok(nil);return}
		switch a.Event {
		case "playing":
			if updating {fail("Идёт обновление");return}
			playback.Paused = false
			track.Playing = true
            recordListeningLocked()
			mediaStatus = "Встроенный плеер · воспроизведение"
			if playback.Wave {
				mediaStatus = "Моя волна · воспроизведение"
                if !playback.waveStarted && playback.Track.waveIdentity.ID!="" {
                    playback.waveStarted=true
                    waveRecord(playback.Track.waveIdentity)
                    waveStartSession(playback.waveToken,playback.Track.waveIdentity,playback.Track.waveBatch)
                }
			}
		case "pause", "waiting":
			playback.Paused = a.Event == "pause"
			track.Playing = false
			mediaStatus = "Встроенный плеер · пауза / буферизация"
		case "progress":
		case "ended", "skip":
            if playback.Wave && playback.Track.waveIdentity.ID!="" && (playback.waveStarted || a.Event=="skip") {
                kind:="skip"; if a.Event=="ended" {kind="trackFinished"}
                seconds:=a.Position; if seconds<0 {seconds=track.Position}; if seconds<0 {seconds=0}; if track.Duration>0 && seconds>track.Duration {seconds=track.Duration}
                if !playback.waveStarted {waveRecord(playback.Track.waveIdentity)}
                queueWaveFeedback(playback.waveToken,kind,playback.Track.waveIdentity,playback.Track.waveBatch,seconds)
            }
			resetPlayerLocked("Ожидание следующего заказа", true)
			ok(nil)
			return
		case "youtubeError":
            if playback.Track.Service!="YouTube" { fail("Не тот источник");return };resetPlayerLocked(youtubeFailureReason(a.ErrorReason),false);ok(nil);return
        case "error":
			resetPlayerLocked("Ошибка: аудио не воспроизводится; проверьте доступ и сеть", false)
			ok(nil)
			return
		case "stop":
			resetPlayerLocked(statusWaiting, false)
			ok(nil)
			return
		default:
			fail("Неизвестное событие")
			return
		}
		if a.Position >= 0 {
			track.Position = a.Position
		}
		if a.Duration > 0 {
			track.Duration = a.Duration
		}
		ok(nil)
		return
	default:
		mu.Unlock()
		fail("Неизвестная команда")
	}
}

// Only use a supplied authorized account token and service-returned non-preview MP3 variants.
// No encrypted content, subscription/geographic checks or DRM are bypassed.
func musicHost(h string) bool {
	h = strings.ToLower(h)
	for _, s := range []string{"yandex.net", "yandex.ru", "yandex.com", "yandex.kz", "yandex.by"} {
		if h == s || strings.HasSuffix(h, "."+s) {
			return true
		}
	}
	return false
}
func allowedMusicURL(s string) bool {
	u, e := url.Parse(s)
	return e == nil && u.Scheme == "https" && u.User == nil && u.Port() == "" && musicHost(u.Hostname())
}

var musicHTTP = &http.Client{Timeout: 12 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
	if len(via) > 4 || !allowedMusicURL(r.URL.String()) {
		return errors.New("Недопустимый адрес Яндекс Музыки")
	}
	if r.URL.Host != "api.music.yandex.net" {
		r.Header.Del("Authorization")
	}
	return nil
}}

func musicGet(ctx context.Context, u, token string, out any, asXML bool) error {
	if !allowedMusicURL(u) {
		return errors.New("Недопустимый адрес Яндекс Музыки")
	}
	req, e := http.NewRequestWithContext(ctx, "GET", u, nil)
	if e != nil {
		return errors.New("Ошибка запроса Яндекс Музыки")
	}
	if req.URL.Host == "api.music.yandex.net" && token != "" {
		req.Header.Set("Authorization", "OAuth "+token)
	}
	req.Header.Set("User-Agent", "MusicStream/"+version)
	resp, e := musicHTTP.Do(req)
	if e != nil {
		return errors.New("Не удалось связаться с Яндекс Музыкой")
	}
	defer resp.Body.Close()
	if resp.StatusCode == 401 || resp.StatusCode == 403 {
		return fmt.Errorf("Яндекс Музыка: HTTP %d — доступ отклонён; проверьте авторизацию, подписку и регион",resp.StatusCode)
	}
	if resp.StatusCode != 200 {
		return fmt.Errorf("Яндекс Музыка: HTTP %d", resp.StatusCode)
	}
	if asXML {
		e = xml.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(out)
	} else {
		e = json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(out)
	}
	if e != nil {
		return errors.New("Не удалось прочитать ответ Яндекс Музыки")
	}
	return nil
}

type musicTrack struct {
	CoverURI string `json:"coverUri"`
	Albums   []struct {
		CoverURI string `json:"coverUri"`
	}
	ID         json.Number
	Title      string
	Available  bool
	DurationMs int
	Artists    []struct{ Name string }
}
type musicVariant struct {
	Codec           string
	BitrateInKbps   int
	Preview         bool
	Direct          bool
	DownloadInfoURL string `json:"downloadInfoUrl"`
}

func musicVariants(vs []musicVariant) []musicVariant {
	sort.SliceStable(vs, func(i, j int) bool { return vs[i].BitrateInKbps > vs[j].BitrateInKbps })
	var out []musicVariant
	for _, v := range vs {
		if strings.EqualFold(v.Codec, "mp3") && !v.Preview && allowedMusicURL(v.DownloadInfoURL) {
			out = append(out, v)
		}
	}
	return out
}
func bestVariant(vs []musicVariant) (musicVariant, error) {
	if v := musicVariants(vs); len(v) > 0 {
		return v[0], nil
	}
	return musicVariant{}, errors.New("Сервис не предоставил доступный полный MP3-поток; защищённые форматы и превью не используются")
}

type audioManifest struct {
	XMLName xml.Name `xml:"download-info"`
	Host    string   `xml:"host"`
	Path    string   `xml:"path"`
	TS      string   `xml:"ts"`
	S       string   `xml:"s"`
}

var manifestTS = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)

func manifestURL(x audioManifest) (string, error) {
	x.Host = strings.TrimSpace(x.Host)
	x.Path = strings.TrimSpace(x.Path)
	x.TS = strings.TrimSpace(x.TS)
	x.S = strings.TrimSpace(x.S)
	if x.Host == "" {
		return "", errors.New("XML: отсутствует host")
	}
	if !musicHost(x.Host) || !allowedMusicURL("https://"+x.Host) {
		return "", errors.New("XML: неподдерживаемый домен аудиосервера")
	}
	if x.Path == "" {
		return "", errors.New("XML: отсутствует path")
	}
	if !strings.HasPrefix(x.Path, "/") || strings.HasPrefix(x.Path, "//") || strings.ContainsAny(x.Path, "#\\\r\n\t") {
		return "", errors.New("XML: некорректный path")
	}
	if _, err := url.ParseRequestURI(x.Path); err != nil {
		return "", errors.New("XML: некорректный формат path")
	}
	if x.TS == "" {
		return "", errors.New("XML: отсутствует ts")
	}
	// The server's timestamp is an opaque URL segment, not necessarily a decimal number.
	if !manifestTS.MatchString(x.TS) {
		return "", errors.New("XML: некорректный формат ts")
	}
	if x.S == "" {
		return "", errors.New("XML: отсутствует s")
	}
	sum := md5.Sum([]byte("XGRlBW9FXlekgbPrRHuSiA" + strings.TrimPrefix(x.Path, "/") + x.S))
	src := "https://" + x.Host + "/get-mp3/" + hex.EncodeToString(sum[:]) + "/" + x.TS + x.Path
	if !allowedMusicURL(src) {
		return "", errors.New("Недопустимый адрес аудио")
	}
	return src, nil
}
func variantURL(ctx context.Context, v musicVariant) (string, error) {
	if v.Direct {
		return v.DownloadInfoURL, nil
	}
	var x audioManifest
	if e := musicGet(ctx, v.DownloadInfoURL, "", &x, true); e != nil {
		return "", fmt.Errorf("XML аудио: %w", e)
	}
	return manifestURL(x)
}
func resolveAudio(ctx context.Context, q, token string) (string, Track, error) {
	var t musicTrack
	if token == "" {
		return "", Track{}, errors.New("Нет авторизации Яндекс Музыки")
	}
	if id:=strings.TrimPrefix(q,"yandex-track:"); strings.HasPrefix(q,"yandex-track:") && libraryID(id) {
 var d struct{Result []musicTrack};if e:=musicGet(ctx,"https://api.music.yandex.net/tracks/"+id,token,&d,false);e!=nil{return "",Track{},e};if len(d.Result)>0{t=d.Result[0]}
 } else if m := linkRE.FindStringSubmatch(q); m != nil {
		var d struct{ Result []musicTrack }
		if e := musicGet(ctx, "https://api.music.yandex.net/tracks/"+m[3], token, &d, false); e != nil {
			return "", Track{}, e
		}
		if len(d.Result) > 0 {
			t = d.Result[0]
		}
	} else {
		if strings.Contains(q, "://") {
			return "", Track{}, errors.New("Нужна ссылка на трек Яндекс Музыки или название")
		}
		var d struct {
			Result struct {
				Tracks struct{ Results []musicTrack }
			}
		}
		if e := musicGet(ctx, "https://api.music.yandex.net/search?"+url.Values{"text": {q}, "type": {"track"}, "page": {"0"}}.Encode(), token, &d, false); e != nil {
			return "", Track{}, e
		}
		for _, x := range d.Result.Tracks.Results {
			if x.Available && x.Title != "" {
				t = x
				break
			}
		}
	}
	return resolveMusicTrack(ctx, t, token)
}
func resolveMusicTrack(ctx context.Context, t musicTrack, token string) (string, Track, error) {
	if !t.Available || t.Title == "" || string(t.ID) == "" || strings.IndexFunc(string(t.ID), func(r rune) bool { return r < '0' || r > '9' }) >= 0 {
		return "", Track{}, errors.New("Трек не найден или недоступен аккаунту")
	}
	var d struct{ Result []musicVariant }
	if e := musicGet(ctx, "https://api.music.yandex.net/tracks/"+string(t.ID)+"/download-info", token, &d, false); e != nil {
		return "", Track{}, e
	}
	variants := musicVariants(d.Result)
	if len(variants) == 0 {
		_, e := bestVariant(d.Result)
		return "", Track{}, e
	}
	var src string
	var failures []string
	// A malformed or unavailable high-bitrate manifest must not prevent use of another
	// full MP3 variant explicitly provided by the service for this account.
	for _, v := range variants {
		if ctx.Err() != nil {
			break
		}
		candidate, e := variantURL(ctx, v)
		if e == nil && allowedMusicURL(candidate) {
			src = candidate
			break
		}
		if e == nil {
			e = errors.New("Недопустимый адрес аудио")
		}
		failures = append(failures, fmt.Sprintf("%d кбит/с: %s", v.BitrateInKbps, e.Error()))
	}
	if src == "" {
		if ctx.Err() != nil {
			failures = append(failures, "истекло время запроса")
		}
		return "", Track{}, fmt.Errorf("Не удалось получить MP3: %s", strings.Join(failures, "; "))
	}
	names := []string{}
	for _, a := range t.Artists {
		names = append(names, a.Name)
	}
	return src, Track{MusicID:string(t.ID), Title: t.Title, Artist: strings.Join(names, ", "), Duration: t.DurationMs / 1000, CoverURL: trackCover(t)}, nil
}

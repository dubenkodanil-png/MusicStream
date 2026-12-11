package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

var version = "3.2.3"
var embeddedTwitchClientID string

const repo = "https://api.github.com/repos/dubenkodanil-png/YandexMusicStream/releases/latest"
const renamedRepo = "https://api.github.com/repos/dubenkodanil-png/MusicStream/releases/latest"

//go:embed media.ps1
var mediaScript string

//go:embed ui.html
var ui string

//go:embed overlay.html
var overlay string

//go:embed icon.png
var appIcon []byte
//go:embed icon.svg
var appSVG []byte
var client = &http.Client{Timeout: 20 * time.Second}
var mu sync.Mutex
var cfg = Config{Reward: "Заказ музыки", Accent: "#facc15", AutoCheck: true, AutoInstall: true, MyWave: true, HidePaused: true, MaxQueue: 50, AudioVolume: 1}
var queue = []Order{}
var seen = map[string]bool{}
var track Track
var twitchLogin, twitchUID string
var twitchStatus = "Не подключён"
var mediaStatus = "Встроенный плеер · ожидание запуска"
var updateStatus = "Не проверено"
var release Release
var dir, secret string
var authCancel context.CancelFunc
var twitchCancel context.CancelFunc
var authGeneration, twitchGeneration int
var updating bool
var checking bool
var startupCheckPending bool
var updateRetryAfter time.Time
var lastCheck time.Time
var port = "17843"

type Config struct {
 InterfaceMode string `json:",omitempty"`
 Extras *ExtraSettings `json:",omitempty"`
 OrderSources *OrderSourceSettings `json:",omitempty"`
 SourceAutoPause string `json:",omitempty"`
	YouTubeWidget *YouTubeWidgetSettings `json:",omitempty"`
	YouTubeOBS bool
	Overlay                                                                            *OverlaySettings `json:",omitempty"`
	AudioVolume                                                                        float64
	AudioMuted                                                                         bool
	ClientID                                                                           string `json:",omitempty"`
	Token, RefreshToken, Reward, RewardID, Accent, YandexExe, YandexToken, YandexLogin string
	AutoCheck, AutoInstall, HidePaused, AutoPlay, MyWave                               bool
	MaxQueue                                                                           int
}
type Track struct {
 MusicID string `json:",omitempty"`
 waveIdentity waveIdentity
 waveBatch string
 Service string `json:",omitempty"`
	CoverURL                     string `json:",omitempty"`
	Title, Artist, Source, Error string
	Requester                    string `json:",omitempty"`
	Playing                      bool
	Position, Duration           int
}
type Order struct {
 RewardCost int `json:",omitempty"`
 RewardID, BroadcasterID string `json:",omitempty"`
 ResolvedKey string `json:",omitempty"`
	ID, Query, User, Status string
	Display                 string `json:",omitempty"`
	Created                 time.Time
}
type Release struct {
	Tag    string `json:"tag_name"`
	Assets []struct {
		Name   string `json:"name"`
		URL    string `json:"browser_download_url"`
		Digest string `json:"digest"`
	} `json:"assets"`
}
type Disk struct {
	Config Config
	Queue  []Order
	Seen   map[string]bool
 OrderLog []OrderLogEntry `json:",omitempty"`
}

func randomID() string {
	b := make([]byte, 24)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b)
}
func save() { _ = saveChecked() }
func saveChecked() error {
	diskCfg := cfg
	var err error
	diskCfg.Token, err = protectToken(cfg.Token)
	if err != nil {
		return err
	}
	diskCfg.RefreshToken, err = protectToken(cfg.RefreshToken)
	if err != nil {
		return err
	}
	diskCfg.YandexToken, err = protectToken(cfg.YandexToken)
	if err != nil {
		return err
	}
	b, err := json.MarshalIndent(Disk{Config:diskCfg,Queue:queue,Seen:seen,OrderLog:orderLog}, "", "  ")
	if err != nil {
		return err
	}
	p := filepath.Join(dir, "state.json")
	if err = os.WriteFile(p+".tmp", b, 0600); err != nil {
		return err
	}
	return os.Rename(p+".tmp", p)
}
func load() {
	b, e := os.ReadFile(filepath.Join(dir, "state.json"))
	if e == nil {
		d := Disk{Config: cfg, Seen: map[string]bool{}}
		if json.Unmarshal(b, &d) == nil {
			cfg = d.Config
            orderLog=d.OrderLog
            for i:=range orderLog{if orderLog[i].Refund==refundFailed&&orderLog[i].Attempts==0&&transientTwitch(fmt.Errorf("%s",orderLog[i].RefundError)){orderLog[i].Refund=refundPending}}
			cfg.Token = unprotectToken(cfg.Token)
			cfg.RefreshToken = unprotectToken(cfg.RefreshToken)
			cfg.YandexToken = unprotectToken(cfg.YandexToken)
			if d.Queue != nil {
				queue = d.Queue
			}
			if d.Seen != nil {
				seen = d.Seen
			}
		}
	}
	cfg.InterfaceMode=interfaceMode(cfg.InterfaceMode)
	applyEmbeddedTwitchLocked()
	for i := range queue {
		if queue[i].Status == statusPlaying || queue[i].Status == statusResolving {
			queue[i].Status = statusWaiting
		}
		if queue[i].Status == statusSending || queue[i].Status == "Открывается" {
			queue[i].Status = "Не подтверждено: проверьте очередь ЯМ перед повтором"
		}
	}
}
func main() {
	base, e := os.UserConfigDir()
	if e != nil {
		panic(e)
	}
	dir = musicDataDir(base)
	os.MkdirAll(dir, 0700)
	load()
 loadListeningHistory()
	startupCheckPending = cfg.AutoCheck
	if startupCheckPending {
		updateStatus = "Проверка обновлений при запуске…"
	}
	if cfg.YandexToken != "" {
		if cfg.YandexLogin != "" {
			yandexAuthStatus = "Сохранённый аккаунт: " + cfg.YandexLogin
		} else {
			yandexAuthStatus = "Сохранённый токен; нажмите Проверить доступ"
		}
	}
	secret = randomID()
	obsPlayerKey = randomID()
 obsSession = randomID()
	if runtime.GOOS != "windows" {
		if p := os.Getenv("YMS_PORT"); p != "" {
			port = p
		}
	}
	ln, e := net.Listen("tcp", "127.0.0.1:"+port)
	if e != nil {
		if !showExistingTray() {
			openBrowser("http://127.0.0.1:" + port + "/")
		}
		return
	}
	youtubeOrigin = startYouTubeBridge()
 go refundWorker()
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		html(w, strings.ReplaceAll(strings.ReplaceAll(ui, "__CSRF__", secret), "__YT_ORIGIN__", youtubeOrigin))
	})
	mux.HandleFunc("/overlay", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("preview") == "1" && r.URL.Query().Get("test") == "1" {
			w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		}
		html(w, overlay)
	})
	mux.HandleFunc("/api/overlay", overlayData)
	mux.HandleFunc("/youtube-player", obsPlayerPage)
	mux.HandleFunc("/api/youtube-obs", obsPlayerAPI)
 mux.HandleFunc("/api/obs-session",obsSessionAPI)
	mux.HandleFunc("/api/state", guard(state))
	mux.HandleFunc("/api/action", guard(action))
	mux.HandleFunc("/api/rewards", guard(rewardsHandler))
	mux.HandleFunc("/api/player", guard(playerHandler))
 mux.HandleFunc("/api/library",guard(libraryHandler))
 mux.HandleFunc("/api/extras",guard(extrasHandler))
 mux.HandleFunc("/api/moderation",guard(moderationHandler))
 go moderationMetadataLoop()
 mux.HandleFunc("/api/order-log",guard(orderLogHandler))
 mux.HandleFunc("/api/stream-widgets",streamWidgetsData)
 mux.HandleFunc("/stream-widget",streamWidgetPage)
 mux.HandleFunc("/audio-stream",audioStreamHandler)
	mux.HandleFunc("/api/yandex-auth", guard(yandexAuthHandler))
	mux.HandleFunc("/icon.svg",func(w http.ResponseWriter,r *http.Request){w.Header().Set("Content-Type","image/svg+xml");w.Header().Set("Cache-Control","no-store");w.Write(appSVG)})
	mux.HandleFunc("/icon.png", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(appIcon)
	})
	go func() {
		for range time.NewTicker(5 * time.Second).C {
			mu.Lock()
			playerExpiredLocked(time.Now())
			mu.Unlock()
		}
	}()
	go func() {
		mu.Lock()
		startTwitchLocked()
		auto := cfg.AutoCheck
		mu.Unlock()
		if auto {
			checkUpdate()
		}
		for range time.NewTicker(15 * time.Minute).C {
			mu.Lock()
			auto = cfg.AutoCheck
			mu.Unlock()
			if auto {
				checkUpdate()
			}
		}
	}()
	go func() {
		for range time.NewTicker(15 * time.Second).C {
			mu.Lock()
			maybeAutoInstallLocked()
			mu.Unlock()
		}
	}()
	go queueMetadataLoop()
	go startTray()
	go func() {
        time.Sleep(350 * time.Millisecond)
        openBrowser("http://127.0.0.1:" + port + "/")
        if showAfterUpdate(os.Args){restorePanelAfterUpdate()}
    }()
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != "127.0.0.1:"+port {
			http.Error(w, "Forbidden", 403)
			return
		}
		mux.ServeHTTP(w, r)
	}), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second}
	_ = srv.Serve(ln)
}
func html(w http.ResponseWriter, s string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	if w.Header().Get("X-Frame-Options") == "" {
		w.Header().Set("X-Frame-Options", "DENY")
	}
	io.WriteString(w, s)
}
func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v)
}
func guard(f http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Host != "127.0.0.1:"+port || r.Header.Get("X-Local-Key") != secret {
			http.Error(w, "Forbidden", 403)
			return
		}
		f(w, r)
	}
}
func state(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	c := cfg
 if c.Extras!=nil{extras:=*c.Extras;extras.Bans=nil;extras.ModerationAudit=nil;c.Extras=&extras}
 c.InterfaceMode=interfaceMode(c.InterfaceMode)
	v := overlaySettingsLocked()
	c.Overlay = &v
	ystyle:=youtubeWidgetLocked();c.YouTubeWidget=&ystyle
	c.Token = ""
	c.RefreshToken = ""
	c.ClientID = ""
	c.YandexToken = ""
	playerExpiredLocked(time.Now())
	if !yandexAuthUntil.IsZero() && time.Now().After(yandexAuthUntil) {
		cancelYandexLocked()
		yandexAuthStatus = "Сеанс входа истёк. Начните заново."
	}
	reply(w, map[string]any{"musicAuthorized": cfg.YandexToken != "", "historyLast":historyLastLocked(), "orderLog":orderLog, "libraryAccount":yandexAuthGeneration, "yandexAuthStatus": yandexAuthStatus, "yandexAuthCode": yandexAuthCode, "yandexAuthLink": yandexAuthLink, "yandexLogin": cfg.YandexLogin, "playerID": playback.ID, "moderatedID":moderatedPlayer.ID, "obsReady":obsReadyLocked(time.Now()), "obsPlayback":playback.OBSClient!="", "manualUpdateAllowed":manualUpdateAllowedLocked(), "playerWave": playback.Wave, "twitchConfigured": cfg.ClientID != "", "config": c, "queue": queue, "track": track, "mediaStatus": mediaStatus, "twitchStatus": twitchStatus, "updateStatus": updateStatus, "version": version, "available": release.Tag, "updating": updating, "startupCheckPending": startupCheckPending, "trayAvailable": trayAvailable(), "connected": twitchUID != "", "twitchLogin": twitchLogin})
}
func addLocked(id,q,u string)error{return addOrderLocked(Order{ID:id,Query:q,User:u})}
func addOrderLocked(o Order) error {
 id,q,u:=o.ID,strings.TrimSpace(o.Query),o.User
 if seen[id] {return nil}
	if len(q) == 0 || len([]rune(q)) > 300 {
		return fmt.Errorf("Введите название или ссылку (до 300 символов)")
	}
	if strings.Contains(q, "://") && !linkRE.MatchString(q) && youtubeID(q)=="" { return fmt.Errorf("Нужна ссылка на трек Яндекс Музыки или видео YouTube") }
 if e:=checkOrderSource(cfg.OrderSources,q);e!=nil{return e}
 if blockedOrder(extraSettings(cfg.Extras),q,u){return errBlockedOrder}
	if countViewerOrders(queue) >= cfg.MaxQueue {
		return fmt.Errorf("Очередь заполнена")
	}
 o.Query=q;o.Status=statusWaiting;o.Created=time.Now()
 old:=queue
 queue=append(queue,o);seen[id]=true
 if err:=saveChecked();err!=nil{queue=old;delete(seen,id);return fmt.Errorf("Не удалось сохранить заказ: %w",err)}
 if u!="Стример" {recordOrderAlertLocked(id,q,u)}
	return nil
}
func action(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "POST required", 405)
		return
	}
	var a struct {
		Action, ID, Query, InterfaceMode string
		Config            Config
		Overlay           *OverlaySettings
		YouTubeWidget *YouTubeWidgetSettings
		Volume            *float64
		Muted             *bool
		Width, Height     int
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536)).Decode(&a) != nil {
		http.Error(w, "Bad JSON", 400)
		return
	}
	mu.Lock()
	defer mu.Unlock()
	var e error
	switch a.Action {
	case "updatePreferences":
        oldCheck,oldInstall:=cfg.AutoCheck,cfg.AutoInstall
        cfg.AutoCheck,cfg.AutoInstall=a.Config.AutoCheck,a.Config.AutoInstall
        if e=saveChecked();e!=nil{cfg.AutoCheck,cfg.AutoInstall=oldCheck,oldInstall}else if cfg.AutoCheck&&!oldCheck{go checkUpdate()}
	case "interfaceMode":
        e=saveInterfaceModeLocked(a.InterfaceMode)
	case "save":
		c := a.Config
        c.InterfaceMode=cfg.InterfaceMode
		c.Overlay, c.Accent, c.HidePaused = cfg.Overlay, cfg.Accent, cfg.HidePaused
		c.YouTubeWidget=cfg.YouTubeWidget
 c.OrderSources,c.SourceAutoPause=cfg.OrderSources,cfg.SourceAutoPause
 c.Extras=cfg.Extras
		c.ClientID = cfg.ClientID
		c.Reward = strings.TrimSpace(c.Reward)
		c.RewardID = strings.TrimSpace(c.RewardID)
		if c.MaxQueue < 1 || c.MaxQueue > 500 || !regexp.MustCompile(`^#[0-9a-fA-F]{6}$`).MatchString(c.Accent) {
			e = fmt.Errorf("Проверьте настройки")
			break
		}
		if c.ClientID == cfg.ClientID {
			c.Token = cfg.Token
			c.RefreshToken = cfg.RefreshToken
		} else {
			c.RewardID, c.Token, c.RefreshToken = "", "", ""
			authGeneration++
			if authCancel != nil {
				authCancel()
			}
		}
		reconnect := c.ClientID != cfg.ClientID || c.RewardID != cfg.RewardID || c.Reward != cfg.Reward
		c.AudioVolume, c.AudioMuted = cfg.AudioVolume, cfg.AudioMuted
		c.YandexToken = cfg.YandexToken
		c.YandexLogin = cfg.YandexLogin
		cfg = c
		save()
		if cfg.AutoCheck {
			go checkUpdate()
		}
		if reconnect {
			startTwitchLocked()
		}
	case "window":
		if !miniWindowActive() { e = saveWindowSize(a.Width, a.Height) }
	case "youtubeWidgetSave":
		if a.YouTubeWidget==nil { e=fmt.Errorf("Нет настроек виджета YouTube") } else {e=saveYouTubeWidgetLocked(*a.YouTubeWidget)}
	case "overlaySave":
		if a.Overlay == nil {
			e = fmt.Errorf("Нет настроек виджета")
		} else {
			e = saveOverlayLocked(*a.Overlay)
		}
	case "sound":
		if a.Volume == nil || a.Muted == nil {
			e = fmt.Errorf("Нет настроек звука")
		} else {
			e = saveAudioLocked(*a.Volume, *a.Muted)
		}
	case "miniOn":
		if playback.Track.Service != "YouTube" || playback.ID == "" { e = fmt.Errorf("Мини-плеер доступен во время заказа YouTube") } else { e = setMiniWindow(true) }
	case "miniOff":
		e = setMiniWindow(false)
	case "tray":
		e = hidePanelInTray()
	case "add":
        id:=randomID();e = addLocked(id, a.Query, "Стример")
        if e!=nil{logOrderLocked(Order{ID:id,Query:a.Query,User:"Стример"},"Не добавлен",e.Error(),false);save()}
	case "obsToggle":
		e = toggleOBSLocked()
	case "clearQueue":
        e = removeOrdersLocked("",true)
	case "remove":
        e=removeOrdersLocked(a.ID,false)
 case "up", "done", "open":
		for i, o := range queue {
			if o.ID != a.ID {
				continue
			}
			switch a.Action {
			case "done":
				if o.Status == statusSending || o.ID == playback.ID {
					e = fmt.Errorf("Остановите или пропустите текущий трек")
					break
				}
				queue = append(queue[:i], queue[i+1:]...)
			case "up":
				if i > 0 && o.Status == statusWaiting && queue[i-1].Status == statusWaiting {
					queue[i], queue[i-1] = queue[i-1], queue[i]
				}
			case "open":
                if blockedQueued(extraSettings(cfg.Extras),o){e=errBlockedOrder;break}
				if o.Status == statusSending || o.ID == playback.ID {
					e = fmt.Errorf("Трек уже загружается или воспроизводится")
				} else {
					o.Status = statusWaiting
					queue = append(append(queue[:i], queue[i+1:]...), o)
				}

			}
			save()
			break
		}
	case "connect":
		if cfg.ClientID == "" {
			e = fmt.Errorf("Вход Twitch не настроен в этой сборке. Обратитесь к разработчику.")
		} else {
			startAuthLocked()
		}
	case "disconnect":
		authGeneration++
		if authCancel != nil {
			authCancel()
		}
		cfg.Token = ""
		cfg.RefreshToken = ""
		save()
		startTwitchLocked()
	case "check":
		go checkUpdate()
	case "install":
		if updating || release.Tag == "" {
			e = fmt.Errorf("Нет доступного обновления или установка уже запущена")
		} else if !manualUpdateAllowedLocked() {
			e = fmt.Errorf("Поставьте трек на паузу или остановите плеер")
		} else if e = prepareManualUpdateLocked(); e == nil {
			manualUpdate = true
			startUpdateLocked(release)
		}
	case "exit":
		go func() { time.Sleep(300 * time.Millisecond); closeTrayPanel(); os.Exit(0) }()
	default:
		e = fmt.Errorf("Неизвестная команда")
	}
	if e != nil {
		reply(w, map[string]any{"ok": false, "error": e.Error()})
	} else {
		reply(w, map[string]any{"ok": true})
	}
}
// The compact overlay is exclusively for currently playing Yandex Music.
func yandexOverlayVisible(t Track) bool {
 return t.Playing && t.Service != "YouTube" && (isYandexSource(t.Source) || (t.Source == playerSource && (t.Service == "" || t.Service == "Яндекс Музыка")))
}
func overlayData(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	t := track
	playerExpiredLocked(time.Now())
	t = track
	if !yandexOverlayVisible(t) {
		t = Track{}
	}
	if r.URL.Query().Get("test") == "1" {
		t = Track{Title: "Проверка виджета", Artist: "MusicStream · тест OBS", Requester: "viewer_test", Playing: true, Position:83, Duration:214}
	}
	reply(w, map[string]any{"track": t, "accent": cfg.Accent, "style": overlaySettingsLocked()})
}

var yandexSourceRE = regexp.MustCompile(`(?i)^(ru\.yandex\.desktop\.music|ru\.yandex\.music|com\.yandex\.music|yandexmusic|yandex[ ._-]music|яндекс[ ._-]музыка)(\.exe|![a-z0-9._-]+)?$`)

func isYandexSource(s string) bool { return yandexSourceRE.MatchString(s) }
func mediaLoop() {
	if runtime.GOOS != "windows" {
		mu.Lock()
		mediaStatus = "SMTC доступен только на Windows"
		mu.Unlock()
		return
	}
	path := filepath.Join(dir, "media.ps1")
	if e := os.WriteFile(path, append([]byte{0xef, 0xbb, 0xbf}, []byte(mediaScript)...), 0600); e != nil {
		mu.Lock()
		mediaStatus = "Ошибка записи SMTC: " + e.Error()
		mu.Unlock()
		return
	}
	for {
		cmd := hiddenCmd("powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-File", path, strconv.Itoa(os.Getpid()))
		log, _ := os.OpenFile(filepath.Join(dir, "media-error.log"), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
		if log != nil {
			cmd.Stderr = log
		}
		out, e := cmd.StdoutPipe()
		if e == nil {
			e = cmd.Start()
		}
		if e == nil {
			sc := bufio.NewScanner(out)
			for sc.Scan() {
				var t Track
				if json.Unmarshal(sc.Bytes(), &t) != nil {
					continue
				}
				mu.Lock()
				mediaStatus = "Яндекс Музыка не обнаружена"
				if t.Source != "" && isYandexSource(t.Source) {
					track = t
					mediaStatus = "SMTC: " + t.Source
				} else {
					track = Track{}
				}
				if t.Error != "" {
					mediaStatus = t.Error
				}
				mu.Unlock()
			}
			e = cmd.Wait()
		}
		if log != nil {
			_ = log.Close()
		}
		mu.Lock()
		track = Track{}
		if e != nil {
			mediaStatus = "SMTC: " + e.Error() + "; см. media-error.log"
		}
		mu.Unlock()
		time.Sleep(5 * time.Second)
	}
}

var linkRE = regexp.MustCompile(`^https://music\.yandex\.(ru|com|kz|by)/album/([0-9]+)/track/([0-9]+)(\?[^\s]*)?$`)

func resolveQuery(q string) (string, string, error) {
	if linkRE.MatchString(q) {
		return strings.SplitN(q, "?", 2)[0], "", nil
	}
	if strings.Contains(q, "://") {
		return "", "", fmt.Errorf("Нужна ссылка на трек Яндекс Музыки")
	}
	var result struct {
		Result struct {
			Tracks struct {
				Results []struct {
					ID        json.Number
					Title     string
					Available bool
					Albums    []struct{ ID json.Number }
					Artists   []struct{ Name string }
				}
			}
		}
	}
	e := httpJSON(context.Background(), "GET", "https://api.music.yandex.net/search?"+url.Values{"text": {q}, "type": {"track"}, "page": {"0"}, "nocorrect": {"true"}}.Encode(), nil, nil, &result)
	if e != nil {
		return "", "", e
	}
	for _, t := range result.Result.Tracks.Results {
		if !t.Available || len(t.Albums) == 0 {
			continue
		}
		link := "https://music.yandex.ru/album/" + string(t.Albums[0].ID) + "/track/" + string(t.ID)
		if !linkRE.MatchString(link) {
			continue
		}
		names := []string{}
		for _, a := range t.Artists {
			names = append(names, a.Name)
		}
		return link, strings.Join(names, ", ") + " — " + t.Title, nil
	}
	return "", "", fmt.Errorf("Трек не найден")
}
func showAfterUpdate(args []string)bool{for i,arg:=range args{if i>0&&arg=="--show-after-update"{return true}};return false}
func openBrowser(u string) {
	if runtime.GOOS == "windows" {
		for _, root := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles")} {
			p := filepath.Join(root, "Microsoft", "Edge", "Application", "msedge.exe")
			if _, e := os.Stat(p); e == nil {
				args := []string{"--app=" + u}
				if u == "http://127.0.0.1:"+port+"/" {
					args = append(args, "--user-data-dir="+filepath.Join(dir, "edge-profile"), "--no-first-run", "--autoplay-policy=no-user-gesture-required", "--disable-background-timer-throttling", "--disable-renderer-backgrounding", "--disable-backgrounding-occluded-windows")
					if size := readWindowSize(); size.Width > 0 {
						args = append(args, fmt.Sprintf("--window-size=%d,%d", size.Width, size.Height))
					}
				}
				// Edge is the visible application window, not a background helper.
                if exec.Command(p, args...).Start() == nil {
					return
				}
			}
		}
		_ = exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", u).Start()
	}
}
func httpJSON(ctx context.Context, method, u string, body io.Reader, headers map[string]string, out any) error {
	r, e := http.NewRequestWithContext(ctx, method, u, body)
	if e != nil {
		return e
	}
	for k, v := range headers {
		r.Header.Set(k, v)
	}
	r.Header.Set("User-Agent", "MusicStream/"+version)
	resp, e := client.Do(r)
	if e != nil {
		return e
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(out)
}
func newer(tag string) bool {
	parse := func(s string) ([3]int, bool) {
		var a [3]int
		parts := strings.Split(strings.TrimPrefix(s, "v"), ".")
		if len(parts) != 3 {
			return a, false
		}
		for i, p := range parts {
			n, e := strconv.Atoi(p)
			if e != nil || n < 0 {
				return a, false
			}
			a[i] = n
		}
		return a, true
	}
	a, ok := parse(tag)
	b, _ := parse(version)
	if !ok {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
	}
	return false
}

// Update checks and install scheduling are serialized under mu. A pending update
// never restarts the server while a track is loading/playing or a request is waiting.
func updateIdleLocked() bool {
	if playback.ID != "" {
		return false
	}
	for _, o := range queue {
		if o.Status == statusWaiting || o.Status == statusResolving || o.Status == statusPlaying {
			return false
		}
	}
	return true
}
func maybeAutoInstallLocked() {
	if !cfg.AutoCheck || !cfg.AutoInstall || updating || checking || !newer(release.Tag) || !validUpdateAsset(release) || time.Now().Before(updateRetryAfter) {
		return
	}
	if !updateIdleLocked() {
		updateStatus = "Доступна " + release.Tag + " · установка после завершения очереди"
		return
	}
	manualUpdate = false
	startUpdateLocked(release)
}

var manualUpdate bool
var runUpdate = installUpdate

func startUpdateLocked(rel Release) {
	updating = true
	updateStatus = "Загрузка обновления " + rel.Tag
	go runUpdate(rel)
}
func validUpdateAsset(rel Release) bool { return updateAssetIndex(rel)>=0 }
// Prefer MusicStream, but accept the old asset name and either repository path.
func updateAssetIndex(rel Release) int {
 for _,name:=range []string{"MusicStream-Setup.exe","YandexMusicStream-Setup.exe"} {
  for i,a:=range rel.Assets {
   if a.Name!=name {continue}
   u,e:=url.Parse(a.URL)
   if e!=nil||u.Scheme!="https"||u.Host!="github.com"||u.User!=nil||u.RawQuery!=""||u.Fragment!=""||!regexp.MustCompile(`^sha256:[a-f0-9]{64}$`).MatchString(a.Digest){continue}
   for _,r:=range []string{"MusicStream","YandexMusicStream"}{if u.Path=="/dubenkodanil-png/"+r+"/releases/download/"+rel.Tag+"/"+name{return i}}
  }
 }
 return -1
}
func checkUpdate() {
	mu.Lock()
	if updating || checking {
		mu.Unlock()
		return
	}
	checking = true
	updateStatus = "Проверка обновлений…"
	mu.Unlock()
	var rel Release
	e := httpJSON(context.Background(), "GET", renamedRepo, nil, map[string]string{"Accept": "application/vnd.github+json", "X-GitHub-Api-Version": "2022-11-28"}, &rel)
	if e != nil {rel=Release{};e=httpJSON(context.Background(),"GET",repo,nil,map[string]string{"Accept":"application/vnd.github+json","X-GitHub-Api-Version":"2022-11-28"},&rel)}
	mu.Lock()
	defer mu.Unlock()
	checking = false
	startupCheckPending = false
	lastCheck = time.Now()
	if e != nil {
		updateStatus = "GitHub: " + e.Error()
		return
	}
	release = Release{}
	if newer(rel.Tag) {
		if validUpdateAsset(rel) {
			release = rel
			updateStatus = "Доступна " + rel.Tag
			maybeAutoInstallLocked()
		} else {
			updateStatus = "Релиз без корректного установщика или SHA-256"
		}
		return
	}
	updateStatus = "Установлена актуальная версия"
}
func installUpdate(rel Release) {
	fail := func(e error) {
		mu.Lock()
		updating = false
		manualUpdate = false
		updateRetryAfter = time.Now().Add(15 * time.Minute)
		updateStatus = "Ошибка обновления: " + e.Error()
		mu.Unlock()
	}
	if runtime.GOOS != "windows" {
		fail(fmt.Errorf("Только Windows"))
		return
	}
	if !newer(rel.Tag) || !validUpdateAsset(rel) {
		fail(fmt.Errorf("Недопустимый релиз"))
		return
	}
	for i, a := range rel.Assets {
		if i != updateAssetIndex(rel) {continue}
		// Separate client gives large downloads adequate time. Restrict redirects to GitHub's HTTPS asset hosts.
		downloader := &http.Client{Timeout: 5 * time.Minute, CheckRedirect: func(r *http.Request, via []*http.Request) error {
			host := r.URL.Hostname()
			if len(via) >= 5 || r.URL.Scheme != "https" || r.URL.User != nil || (host != "github.com" && host != "release-assets.githubusercontent.com" && host != "objects.githubusercontent.com") {
				return fmt.Errorf("Недопустимое перенаправление")
			}
			return nil
		}}
		r, e := downloader.Get(a.URL)
		if e != nil {
			fail(e)
			return
		}
		defer r.Body.Close()
		if r.StatusCode != 200 {
			fail(fmt.Errorf("HTTP %d", r.StatusCode))
			return
		}
		f, e := os.CreateTemp(dir, "update-*.exe")
		if e != nil {
			fail(e)
			return
		}
		h := sha256.New()
		n, e := io.Copy(io.MultiWriter(f, h), io.LimitReader(r.Body, 100<<20))
		closeErr := f.Close()
		if e != nil || closeErr != nil || n < 2 || n >= 100<<20 || "sha256:"+hex.EncodeToString(h.Sum(nil)) != a.Digest {
			os.Remove(f.Name())
			fail(fmt.Errorf("SHA-256 не совпадает или загрузка неполная"))
			return
		}
		mu.Lock()
		// New Twitch orders may arrive while downloading. Do not lose or interrupt them.
		if (!manualUpdate && !updateIdleLocked()) || (manualUpdate && playback.ID != "") {
			updating = false
			manualUpdate = false
			updateRetryAfter = time.Now().Add(time.Minute)
			updateStatus = "Новые заказы · обновление отложено"
			mu.Unlock()
			os.Remove(f.Name())
			return
		}
		if e = saveChecked(); e != nil {
			mu.Unlock()
			os.Remove(f.Name())
			fail(fmt.Errorf("Не удалось сохранить настройки и очередь: %w", e))
			return
		}
		updateStatus = "Установка и перезапуск " + rel.Tag
		if e = hiddenCmd(f.Name(), "--update", strconv.Itoa(os.Getpid())).Start(); e != nil {
			mu.Unlock()
			os.Remove(f.Name())
			fail(e)
			return
		}
		// Keep the lock held until exit to prevent accepting unsaved requests.
		closeTrayPanel()
		os.Exit(0)
	}
	fail(fmt.Errorf("Установщик отсутствует"))
}

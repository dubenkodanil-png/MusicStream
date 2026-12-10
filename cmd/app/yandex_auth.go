package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"strings"
	"time"
	"unicode"
)

// Public installed-client identifier documented by the community. No third-party
// client secret is embedded. The music API is not an official public integration.
const yandexPublicID = "23cabbbdc6cd418abb4b39c32c41195d"
const yandexDevicePage = "https://oauth.yandex.ru/device"

var yandexAuthStatus = "Не подключена"
var yandexAuthCode, yandexAuthLink, yandexState string
var yandexAuthUntil time.Time
var yandexAuthGeneration int
var yandexAuthCancel context.CancelFunc
var yandexAuthHTTP = &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
var yandexValidate = validateYandex
var yandexOpen = openAuthBrowser

func openAuthBrowser(u string) {
	if runtime.GOOS == "windows" {
		_ = hiddenCmd("rundll32.exe", "url.dll,FileProtocolHandler", u).Start()
	}
}
func cancelYandexLocked() {
	yandexAuthGeneration++
	if yandexAuthCancel != nil {
		yandexAuthCancel()
		yandexAuthCancel = nil
	}
	yandexAuthCode, yandexAuthLink, yandexState = "", "", ""
	yandexAuthUntil = time.Time{}
}
func startYandexBrowserLocked() string {
	cancelYandexLocked()
	yandexState = randomID()
	yandexAuthUntil = time.Now().Add(20 * time.Minute)
	q := url.Values{"response_type": {"token"}, "client_id": {yandexPublicID}, "state": {yandexState}}
	yandexAuthLink = "https://oauth.yandex.ru/authorize?" + q.Encode()
	yandexAuthStatus = "Войдите на странице Яндекса. Если откроется адрес с access_token, скопируйте его целиком в поле ниже."
	return yandexAuthLink
}
func parseYandexRedirect(s, state string) (string, error) {
	u, e := url.Parse(strings.TrimSpace(s))
	if e != nil || u.Scheme != "https" || (u.Host != "music.yandex.ru" && u.Host != "music.yandex.com") || u.User != nil || (u.Path != "" && u.Path != "/") {
		return "", errors.New("Нужен полный адрес перенаправления https://music.yandex.ru/#...")
	}
	q, e := url.ParseQuery(u.Fragment)
	if e != nil || state == "" || len(q["state"]) != 1 || q.Get("state") != state {
		return "", errors.New("Ссылка относится к другому сеансу. Начните вход заново.")
	}
	if q.Get("error") != "" {
		return "", errors.New("Яндекс отклонил авторизацию")
	}
	t := q.Get("access_token")
	if len(q["access_token"]) != 1 || !validYandexToken(t) {
		return "", errors.New("В адресе нет действительного токена. Попробуйте код устройства или резервный токен.")
	}
	return t, nil
}
func validYandexToken(s string) bool {
	return len(s) > 0 && len(s) <= 2048 && strings.IndexFunc(s, unicode.IsSpace) < 0 && strings.IndexFunc(s, unicode.IsControl) < 0
}
func validateYandex(ctx context.Context, t string) (string, error) {
	if !validYandexToken(t) {
		return "", errors.New("Неверный формат токена")
	}
	var a struct {
		Result struct {
			Account struct {
				Login, DisplayName string
				UID                json.Number `json:"uid"`
			}
		}
	}
	if e := musicGet(ctx, "https://api.music.yandex.net/account/status", t, &a, false); e != nil {
		return "", e
	}
	if a.Result.Account.UID == "" && a.Result.Account.Login == "" {
		return "", errors.New("Яндекс Музыка не подтвердила аккаунт")
	}
	if a.Result.Account.Login != "" {
		return a.Result.Account.Login, nil
	}
	if a.Result.Account.DisplayName != "" {
		return a.Result.Account.DisplayName, nil
	}
	return "UID " + string(a.Result.Account.UID), nil
}
func yandexForm(ctx context.Context, path string, v url.Values, out any) (string, error) {
	r, e := http.NewRequestWithContext(ctx, "POST", "https://oauth.yandex.ru/"+path, strings.NewReader(v.Encode()))
	if e != nil {
		return "", e
	}
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("User-Agent", "MusicStream/"+version)
	resp, e := yandexAuthHTTP.Do(r)
	if e != nil {
		return "", errors.New("Не удалось связаться с Яндекс OAuth")
	}
	defer resp.Body.Close()
	b, e := io.ReadAll(io.LimitReader(resp.Body, 65536))
	if e != nil {
		return "", errors.New("Ошибка ответа Яндекс OAuth")
	}
	var status struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(b, &status) != nil {
		return "", fmt.Errorf("Яндекс OAuth: HTTP %d", resp.StatusCode)
	}
	if status.Error != "" {
		switch status.Error {
		case "authorization_pending", "slow_down", "invalid_client", "unauthorized_client", "invalid_grant", "access_denied", "expired_token", "invalid_request":
			return status.Error, nil
		default:
			return "", errors.New("Яндекс OAuth отклонил запрос")
		}
	}
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("Яндекс OAuth: HTTP %d", resp.StatusCode)
	}
	if json.Unmarshal(b, out) != nil {
		return "", errors.New("Некорректный ответ Яндекс OAuth")
	}
	return "", nil
}
func startYandexDeviceLocked() {
	cancelYandexLocked()
	gen := yandexAuthGeneration
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	yandexAuthCancel = cancel
	id := strings.TrimSpace(os.Getenv("YMS_YANDEX_CLIENT_ID"))
	secret := strings.TrimSpace(os.Getenv("YMS_YANDEX_CLIENT_SECRET"))
	if id == "" {
		id = yandexPublicID
		secret = ""
	} // never send a secret with the community identifier
	yandexAuthStatus = "Запрашиваю код устройства…"
	go func() {
		defer cancel()
		set := func(s string) {
			mu.Lock()
			defer mu.Unlock()
			if gen == yandexAuthGeneration {
				yandexAuthStatus = s
				yandexAuthCode = ""
				yandexAuthLink = ""
			}
		}
		var d struct {
			Device   string `json:"device_code"`
			Code     string `json:"user_code"`
			Interval int    `json:"interval"`
			Expires  int    `json:"expires_in"`
		}
		status, e := yandexForm(ctx, "device/code", url.Values{"client_id": {id}, "device_id": {randomID()}, "device_name": {"MusicStream"}}, &d)
		if e != nil || status != "" || d.Device == "" || d.Code == "" || d.Expires <= 0 {
            reason:=status;if e!=nil{reason=e.Error()};if reason==""{reason="неполный ответ"}
			set("Код устройства недоступен ("+reason+"). Используйте «Вход через браузер».")
			return
		}
		if d.Interval < 5 {
			d.Interval = 5
		}
		if d.Expires > 600 {
			d.Expires = 600
		}
		until := time.Now().Add(time.Duration(d.Expires) * time.Second)
		mu.Lock()
		if gen != yandexAuthGeneration {
			mu.Unlock()
			return
		}
		yandexAuthCode = d.Code
		yandexAuthLink = yandexDevicePage
		yandexAuthUntil = until
		yandexAuthStatus = "Введите код на странице Яндекса и подтвердите доступ."
		mu.Unlock()
		yandexOpen(yandexDevicePage)
		for time.Now().Before(until) {
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Duration(d.Interval) * time.Second):
			}
			if time.Now().After(until) {
				break
			}
			var token struct {
				Access string `json:"access_token"`
			}
			v := url.Values{"grant_type": {"device_code"}, "code": {d.Device}, "client_id": {id}}
			if secret != "" {
				v.Set("client_secret", secret)
			}
			st, e := yandexForm(ctx, "token", v, &token)
			if e != nil {
                // A temporary transport failure must not discard the device code.
                if ctx.Err()!=nil{return};d.Interval+=5;if d.Interval>30{d.Interval=30};continue
			}
			switch st {
			case "authorization_pending":
				continue
			case "slow_down":
				d.Interval += 5
				continue
			case "":
			default:
				set("Яндекс OAuth не выдал токен (" + st + "). Используйте вход через браузер.")
				return
			}
			login, e := yandexValidate(ctx, token.Access)
			if e != nil {
				set("Вход не подтверждён Яндекс Музыкой: " + e.Error())
				return
			}
			mu.Lock()
			if gen == yandexAuthGeneration {
                if err:=saveVerifiedYandexLocked(token.Access,login);err!=nil{yandexAuthStatus=err.Error()}else{cancelYandexLocked();yandexAuthStatus="Подключено: "+login}
			}
			mu.Unlock()
			return
		}
		set("Код истёк. Начните вход снова.")
	}()
}
func saveVerifiedYandexLocked(token,login string)error{
 oldToken,oldLogin:=cfg.YandexToken,cfg.YandexLogin;cfg.YandexToken,cfg.YandexLogin=token,login
 if err:=saveChecked();err!=nil{cfg.YandexToken,cfg.YandexLogin=oldToken,oldLogin;return errors.New("Не удалось сохранить вход Яндекс Музыки")};return nil
}
func yandexAuthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "POST required", 405)
		return
	}
	var a struct{ Action, Value string }
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&a) != nil {
		http.Error(w, "Bad JSON", 400)
		return
	}
	fail := func(s string) { reply(w, map[string]any{"ok": false, "error": s}) }
	ok := func() { reply(w, map[string]any{"ok": true}) }
	mu.Lock()
	switch a.Action {
	case "device":
        if strings.TrimSpace(os.Getenv("YMS_YANDEX_CLIENT_ID"))==""||strings.TrimSpace(os.Getenv("YMS_YANDEX_CLIENT_SECRET"))==""{link:=startYandexBrowserLocked();mu.Unlock();yandexOpen(link);ok();return}
		startYandexDeviceLocked()
		mu.Unlock()
		ok()
	case "browser":
		link := startYandexBrowserLocked()
		mu.Unlock()
		yandexOpen(link)
		ok()
	case "cancel":
		cancelYandexLocked()
		yandexAuthStatus = "Вход отменён"
		mu.Unlock()
		ok()
	case "logout":
		cancelYandexLocked()
		cfg.YandexToken = ""
		cfg.YandexLogin = ""
		yandexAuthStatus = "Не подключена"
		if playback.ID != "" && playback.Track.Service!="YouTube" && playback.VideoID=="" {
			resetPlayerLocked(statusWaiting, false)
		}
		save()
		mu.Unlock()
		ok()
	case "redirect", "token", "check":
		var t string
		var e error
		switch a.Action {
		case "redirect":
			if time.Now().After(yandexAuthUntil) {
				e = errors.New("Сеанс входа истёк. Начните заново.")
			} else {
				t, e = parseYandexRedirect(a.Value, yandexState)
			}
		case "check":
			t = cfg.YandexToken
		case "token":
			t = strings.TrimSpace(a.Value)
		}
		if e != nil || !validYandexToken(t) {
			mu.Unlock()
			if e != nil {
				fail(e.Error())
			} else {
				fail("Нет действительного токена")
			}
			return
		}
        // Keep the browser session on transient validation errors so the same
        // redirect can be retried without another login. Generation still guards cancellation.
        if a.Action!="redirect"{cancelYandexLocked()}
		gen := yandexAuthGeneration
		yandexAuthStatus = "Проверяю доступ к Яндекс Музыке…"
		mu.Unlock()
		ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
		defer cancel()
		login, e := yandexValidate(ctx, t)
		mu.Lock()
		defer mu.Unlock()
		if gen != yandexAuthGeneration {
			fail("Сеанс отменён")
			return
		}
		if e != nil {
            if a.Action=="check"&&strings.Contains(e.Error(),"HTTP 401")&&cfg.YandexToken==t{oldToken,oldLogin:=cfg.YandexToken,cfg.YandexLogin;cfg.YandexToken,cfg.YandexLogin="","";if err:=saveChecked();err!=nil{cfg.YandexToken,cfg.YandexLogin=oldToken,oldLogin}}
			yandexAuthStatus = "Вход не подтверждён: " + e.Error()
			fail(e.Error())
			return
		}
        if err:=saveVerifiedYandexLocked(t,login);err!=nil{yandexAuthStatus=err.Error();fail(err.Error());return}
        cancelYandexLocked()
		yandexAuthStatus = "Подключено: " + login
		ok()
	default:
		mu.Unlock()
		fail("Неизвестная команда")
	}
}

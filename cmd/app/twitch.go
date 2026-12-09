package main

import (
	"context"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const scope = "channel:manage:redemptions"

func form(ctx context.Context, path string, v url.Values, out any) error {
	return httpJSON(ctx, "POST", "https://id.twitch.tv/oauth2/"+path, strings.NewReader(v.Encode()), map[string]string{"Content-Type": "application/x-www-form-urlencoded"}, out)
}
func startAuthLocked() {
	if authCancel != nil {
		authCancel()
	}
	authGeneration++
	gen := authGeneration
	ctx, cancel := context.WithCancel(context.Background())
	authCancel = cancel
	id := cfg.ClientID
	twitchStatus = "Запрос авторизации…"
	go func() {
		set := func(s string) {
			mu.Lock()
			if gen == authGeneration {
				twitchStatus = s
			}
			mu.Unlock()
		}
		var d struct {
			Device   string `json:"device_code"`
			Code     string `json:"user_code"`
			URI      string `json:"verification_uri"`
			Interval int    `json:"interval"`
			Expires  int    `json:"expires_in"`
		}
		if e := form(ctx, "device", url.Values{"client_id": {id}, "scopes": {scope}}, &d); e != nil {
			set("Авторизация: " + e.Error())
			return
		}
		set("Откройте twitch.tv/activate и введите код: " + d.Code)
		activation := "https://www.twitch.tv/activate?public=true&device-code=" + url.QueryEscape(d.Code)
		openBrowser(activation)
		if d.Interval < 5 {
			d.Interval = 5
		}
		deadline := time.Now().Add(time.Duration(d.Expires) * time.Second)
		for time.Now().Before(deadline) {
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Duration(d.Interval) * time.Second):
			}
			var t tokenResponse
			e := form(ctx, "token", url.Values{"client_id": {id}, "device_code": {d.Device}, "scopes": {scope}, "grant_type": {"urn:ietf:params:oauth:grant-type:device_code"}}, &t)
			if e != nil {
				continue
			}
			if t.Access == "" {
				continue
			}
			mu.Lock()
			if gen == authGeneration && cfg.ClientID == id {
				cfg.Token = t.Access
				cfg.RefreshToken = t.Refresh
				save()
				startTwitchLocked()
			}
			mu.Unlock()
			return
		}
		set("Код истёк; подключитесь снова")
	}()
}

type tokenResponse struct {
	Access  string `json:"access_token"`
	Refresh string `json:"refresh_token"`
}

func startTwitchLocked() {
	if twitchCancel != nil {
		twitchCancel()
	}
	twitchGeneration++
	twitchLogin, twitchUID = "", ""
	gen := twitchGeneration
	if cfg.ClientID == "" || cfg.Token == "" {
		twitchStatus = "Не подключён"
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	twitchCancel = cancel
	c := cfg
	twitchStatus = "Подключение Twitch…"
	go twitchLoop(ctx, gen, c)
}
func twitchLoop(ctx context.Context, gen int, c Config) {
	set := func(s string) {
		mu.Lock()
		if gen == twitchGeneration {
			twitchStatus = s
		}
		mu.Unlock()
	}
	for ctx.Err() == nil {
		var v struct {
			User   string   `json:"user_id"`
			Login  string   `json:"login"`
			Client string   `json:"client_id"`
			Scopes []string `json:"scopes"`
		}
		e := httpJSON(ctx, "GET", "https://id.twitch.tv/oauth2/validate", nil, map[string]string{"Authorization": "OAuth " + c.Token}, &v)
		if e != nil && strings.Contains(e.Error(), "HTTP 401") && c.RefreshToken != "" {
			var t tokenResponse
			e = form(ctx, "token", url.Values{"client_id": {c.ClientID}, "grant_type": {"refresh_token"}, "refresh_token": {c.RefreshToken}}, &t)
			if e == nil && t.Access != "" {
				c.Token = t.Access
				c.RefreshToken = t.Refresh
				mu.Lock()
				if gen == twitchGeneration {
					cfg.Token = c.Token
					cfg.RefreshToken = c.RefreshToken
					save()
				}
				mu.Unlock()
				continue
			}
		}
		if e != nil {
			set("Twitch: " + e.Error() + "; при 401 переподключитесь")
		} else if v.Client != c.ClientID || v.User == "" {
			set("Авторизация относится к другой версии приложения. Войдите заново.")
			return
		} else if !hasScope(v.Scopes, scope) {
			set("Нужно заново войти в Twitch для управления наградами")
			return
		} else {
			mu.Lock()
			if gen == twitchGeneration {
				twitchLogin, twitchUID = v.Login, v.User
			}
			mu.Unlock()
			e = eventSession(ctx, gen, c, v.User, v.Login, set)
			if e != nil && ctx.Err() == nil {
				set("Twitch: " + e.Error() + "; повтор подключения")
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(8 * time.Second):
		}
	}
}
func eventSession(ctx context.Context, gen int, c Config, uid, login string, set func(string)) error {
	endpoint := "https://eventsub.wss.twitch.tv/ws"
	subscribe := true
	for {
		next, e := eventSocket(ctx, gen, c, uid, login, set, endpoint, subscribe)
		if e != nil {
			return e
		}
		if next == "" {
			return fmt.Errorf("Соединение завершено")
		}
		u, e := url.Parse(next)
		if e != nil || u.Scheme != "wss" || u.Host != "eventsub.wss.twitch.tv" {
			return fmt.Errorf("Неверный reconnect URL")
		}
		u.Scheme = "https"
		endpoint = u.String()
		subscribe = false
	}
}
func eventSocket(ctx context.Context, gen int, c Config, uid, login string, set func(string), endpoint string, subscribe bool) (string, error) {
	key := make([]byte, 16)
	rand.Read(key)
	k := base64.StdEncoding.EncodeToString(key)
	r, e := http.NewRequestWithContext(ctx, "GET", endpoint, nil)
	if e != nil {
		return "", e
	}
	r.Header.Set("Connection", "Upgrade")
	r.Header.Set("Upgrade", "websocket")
	r.Header.Set("Sec-WebSocket-Version", "13")
	r.Header.Set("Sec-WebSocket-Key", k)
	r.Header.Set("User-Agent", "MusicStream/"+version)
	hc := &http.Client{Transport: &http.Transport{ForceAttemptHTTP2: false, TLSHandshakeTimeout: 10 * time.Second, ResponseHeaderTimeout: 15 * time.Second}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, e := hc.Do(r)
	if e != nil {
		return "", e
	}
	defer resp.Body.Close()
	hash := sha1.Sum([]byte(k + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	if resp.StatusCode != 101 || resp.Header.Get("Sec-WebSocket-Accept") != base64.StdEncoding.EncodeToString(hash[:]) {
		return "", fmt.Errorf("WebSocket HTTP %d", resp.StatusCode)
	}
	rw, ok := resp.Body.(io.ReadWriteCloser)
	if !ok {
		return "", fmt.Errorf("WebSocket недоступен")
	}
	done := make(chan struct{})
	defer close(done)
	activity := make(chan struct{}, 1)
	go func() {
		timer := time.NewTimer(45 * time.Second)
		defer timer.Stop()
		for {
			select {
			case <-ctx.Done():
				rw.Close()
				return
			case <-done:
				return
			case <-timer.C:
				rw.Close()
				return
			case <-activity:
				timer.Reset(45 * time.Second)
			}
		}
	}()
	var message []byte
	for {
		op, fin, b, e := readFrame(rw)
		if e != nil {
			return "", e
		}
		select {
		case activity <- struct{}{}:
		default:
		}
		switch op {
		case 8:
			return "", fmt.Errorf("WebSocket закрыт")
		case 9:
			if e = writeFrame(rw, 10, b); e != nil {
				return "", e
			}
			continue
		case 10:
			continue
		case 1:
			message = b
		case 0:
			message = append(message, b...)
		default:
			continue
		}
		if len(message) > 2<<20 {
			return "", fmt.Errorf("Слишком большое сообщение")
		}
		if !fin {
			continue
		}
		var ev struct {
			Metadata struct {
				Type string `json:"message_type"`
			}
			Payload struct {
				Session struct {
					ID        string `json:"id"`
					Reconnect string `json:"reconnect_url"`
				}
				Event struct {
					ID     string `json:"id"`
					Input  string `json:"user_input"`
					User   string `json:"user_name"`
					Reward struct{ ID, Title string }
				}
			}
		}
		if json.Unmarshal(message, &ev) != nil {
			continue
		}
		switch ev.Metadata.Type {
		case "session_welcome":
			if subscribe {
				cond := map[string]string{"broadcaster_user_id": uid}
				if c.RewardID != "" {
					cond["reward_id"] = c.RewardID
				}
				body, _ := json.Marshal(map[string]any{"type": "channel.channel_points_custom_reward_redemption.add", "version": "1", "condition": cond, "transport": map[string]string{"method": "websocket", "session_id": ev.Payload.Session.ID}})
				var out any
				e = httpJSON(ctx, "POST", "https://api.twitch.tv/helix/eventsub/subscriptions", strings.NewReader(string(body)), map[string]string{"Authorization": "Bearer " + c.Token, "Client-Id": c.ClientID, "Content-Type": "application/json"}, &out)
				if e != nil {
					return "", e
				}
			}
			set("Подключён: " + login)
		case "session_reconnect":
			return ev.Payload.Session.Reconnect, nil
		case "revocation":
			return "", fmt.Errorf("Подписка отозвана")
		case "notification":
			v := ev.Payload.Event
			if v.ID == "" || ((c.RewardID != "" && v.Reward.ID != c.RewardID) || (c.RewardID == "" && !strings.EqualFold(v.Reward.Title, c.Reward))) {
				continue
			}
            refund:=false
			mu.Lock()
			if gen == twitchGeneration {
				if e := addLocked(v.ID, v.Input, v.User); e != nil {
					twitchStatus = "Заказ не принят: " + e.Error()
                    refund=e==errYandexOrdersOff || e==errYouTubeOrdersOff || e==errBlockedOrder
				}
			}
            refundConfig:=cfg
			mu.Unlock()
            if refund {
                e:=refundDisabledOrder(ctx,refundConfig,uid,v.Reward.ID,v.ID)
                mu.Lock()
                if gen==twitchGeneration {
                    if e!=nil {twitchStatus="Заказ отклонён; автоматический возврат баллов не удался: "+e.Error()} else {twitchStatus="Заказ отклонён; баллы возвращены"}
                }
                mu.Unlock()
            }
		}
	}
}
func readFrame(r io.Reader) (byte, bool, []byte, error) {
	var h [2]byte
	if _, e := io.ReadFull(r, h[:]); e != nil {
		return 0, false, nil, e
	}
	n := uint64(h[1] & 127)
	if n == 126 {
		var x [2]byte
		if _, e := io.ReadFull(r, x[:]); e != nil {
			return 0, false, nil, e
		}
		n = uint64(binary.BigEndian.Uint16(x[:]))
	} else if n == 127 {
		var x [8]byte
		if _, e := io.ReadFull(r, x[:]); e != nil {
			return 0, false, nil, e
		}
		n = binary.BigEndian.Uint64(x[:])
	}
	if n > 2<<20 || h[1]&128 != 0 {
		return 0, false, nil, fmt.Errorf("Недопустимый кадр")
	}
	b := make([]byte, int(n))
	_, e := io.ReadFull(r, b)
	return h[0] & 15, h[0]&128 != 0, b, e
}
func writeFrame(w io.Writer, op byte, b []byte) error {
	if len(b) > 125 {
		return fmt.Errorf("Большой control frame")
	}
	var mask [4]byte
	rand.Read(mask[:])
	buf := append([]byte{0x80 | op, 0x80 | byte(len(b))}, mask[:]...)
	for i, x := range b {
		buf = append(buf, x^mask[i%4])
	}
	_, e := w.Write(buf)
	return e
}

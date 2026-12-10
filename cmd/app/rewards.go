package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
 "time"
)

func hasScope(scopes []string, target string) bool {
	for _, s := range scopes {
		if s == target {
			return true
		}
	}
	return false
}

type RewardSettings struct {
	ID         string `json:"id,omitempty"`
	Title      string `json:"title"`
	Prompt     string `json:"prompt"`
	Cost       int    `json:"cost"`
	Background string `json:"background_color"`
	Enabled    bool   `json:"is_enabled"`
	Paused     bool   `json:"is_paused"`
	Cooldown   int    `json:"cooldown"`
	PerUser    int    `json:"per_user"`
	PerStream  int    `json:"per_stream"`
}
type helixReward struct {
	RewardSettings
	CooldownSetting struct {
		Enabled bool `json:"is_enabled"`
		Seconds int  `json:"global_cooldown_seconds"`
	} `json:"global_cooldown_setting"`
	UserSetting struct {
		Enabled bool `json:"is_enabled"`
		Max     int  `json:"max_per_user_per_stream"`
	} `json:"max_per_user_per_stream_setting"`
	StreamSetting struct {
		Enabled bool `json:"is_enabled"`
		Max     int  `json:"max_per_stream"`
	} `json:"max_per_stream_setting"`
}

func (r helixReward) settings() RewardSettings {
	v := r.RewardSettings
	if r.CooldownSetting.Enabled {
		v.Cooldown = r.CooldownSetting.Seconds
	}
	if r.UserSetting.Enabled {
		v.PerUser = r.UserSetting.Max
	}
	if r.StreamSetting.Enabled {
		v.PerStream = r.StreamSetting.Max
	}
	return v
}
func rewardBody(v RewardSettings, update bool) (map[string]any, error) {
	v.Title = strings.TrimSpace(v.Title)
	if len([]rune(v.Title)) < 1 || len([]rune(v.Title)) > 45 || len([]rune(v.Prompt)) > 200 || v.Cost < 1 || v.Cost > 1000000000 || v.Cooldown < 0 || v.Cooldown > 604800 || v.PerUser < 0 || v.PerStream < 0 {
		return nil, fmt.Errorf("Проверьте название, описание, цену и ограничения награды")
	}
	if v.Background != "" && !regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`).MatchString(v.Background) {
		return nil, fmt.Errorf("Неверный цвет")
	}
	b := map[string]any{"title": v.Title, "prompt": v.Prompt, "cost": v.Cost, "is_enabled": v.Enabled, "is_user_input_required": true, "should_redemptions_skip_request_queue": false, "is_global_cooldown_enabled": v.Cooldown > 0, "is_max_per_user_per_stream_enabled": v.PerUser > 0, "is_max_per_stream_enabled": v.PerStream > 0}
	if v.Background != "" {
		b["background_color"] = v.Background
	}
	if v.Cooldown > 0 {
		b["global_cooldown_seconds"] = v.Cooldown
	}
	if v.PerUser > 0 {
		b["max_per_user_per_stream"] = v.PerUser
	}
	if v.PerStream > 0 {
		b["max_per_stream"] = v.PerStream
	}
	if update {
		b["is_paused"] = v.Paused
	}
	return b, nil
}
func rewardsHandler(w http.ResponseWriter, r *http.Request) {
 rewardWriteMu.Lock();defer rewardWriteMu.Unlock()
	fail := func(e error) { reply(w, map[string]any{"ok": false, "error": e.Error()}) }
	mu.Lock()
	c, uid, gen := cfg, twitchUID, twitchGeneration
	mu.Unlock()
	var req struct {
		Action string
		Reward RewardSettings
 Sources *OrderSourceSettings
	}
	if r.Method == "GET" {
		req.Action = "list"
	} else if r.Method != "POST" || json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&req) != nil {
		http.Error(w, "Bad request", 400)
		return
	}
 if req.Action=="sources" {
  _=http.NewResponseController(w).SetWriteDeadline(time.Now().Add(75*time.Second))
  result,err:=saveOrderSources(r.Context(),req.Sources)
  if err!=nil {fail(err);return}; reply(w,result);return
 }
 if uid==""||c.Token=="" {fail(fmt.Errorf("Сначала войдите в Twitch с правом управления наградами"));return}
	q := url.Values{"broadcaster_id": {uid}}
	method := "GET"
	var body string
 autoPauseOnUpdate:=false
	switch req.Action {
	case "list":
		q.Set("only_manageable_rewards", "true")
	case "create", "update":
		method = "POST"
		if req.Action == "update" {
			if req.Reward.ID == "" {
				fail(fmt.Errorf("Выберите награду"))
				return
			}
			method = "PATCH"
			q.Set("id", req.Reward.ID)
		}
  req.Reward.Prompt=orderSourcePrompt(c.OrderSources)
  if orderSourcesOff(c.OrderSources) {
   if req.Action=="create" {fail(fmt.Errorf("Включите хотя бы один источник перед созданием награды"));return}
   autoPauseOnUpdate=!req.Reward.Paused
   req.Reward.Paused=true
  }
		b, e := rewardBody(req.Reward, method == "PATCH")
		if e != nil {
			fail(e)
			return
		}
		raw, _ := json.Marshal(b)
		body = string(raw)
	default:
		fail(fmt.Errorf("Неизвестная команда"))
		return
	}
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(80*time.Second))
 ctx,cancel:=context.WithTimeout(r.Context(),70*time.Second);defer cancel()
	var out struct {
		Data []helixReward `json:"data"`
	}
	e := twitchRewardJSON(ctx, method, "https://api.twitch.tv/helix/channel_points/custom_rewards?"+q.Encode(), strings.NewReader(body), map[string]string{"Authorization": "Bearer " + c.Token, "Client-Id": c.ClientID, "Content-Type": "application/json"}, &out)
	if e != nil {
		if transientTwitch(e){fail(fmt.Errorf("Twitch: %w. Временная ошибка связи или авторизации. Обновите список наград перед повтором",e))}else{fail(fmt.Errorf("Twitch: %w. Проверьте права управления наградой",e))}
		return
	}
	result := []RewardSettings{}
	for _, v := range out.Data {
		result = append(result, v.settings())
	}
	if req.Action != "list" {
		if len(result) != 1 {
			fail(fmt.Errorf("Twitch не вернул созданную награду"))
			return
		}
		mu.Lock()
		if gen != twitchGeneration {
			mu.Unlock()
			fail(fmt.Errorf("Аккаунт изменился, обновите список наград"))
			return
		}
  if autoPauseOnUpdate {cfg.SourceAutoPause=result[0].ID} else if !orderSourcesOff(cfg.OrderSources) && cfg.SourceAutoPause==result[0].ID {cfg.SourceAutoPause=""}
		cfg.RewardID = result[0].ID
		cfg.Reward = result[0].Title
		save()
		startTwitchLocked()
		mu.Unlock()
	}
	reply(w, map[string]any{"ok": true, "rewards": result})
}

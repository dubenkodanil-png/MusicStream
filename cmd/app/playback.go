package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

//go:embed play.ps1
var playScript string

const (
	statusWaiting = "Ожидает"
	statusSending = "Добавляется в очередь ЯМ"
	statusSent    = "Отправлено в очередь ЯМ (проверьте в клиенте)"
)

type trackTarget struct {
	Title, Artist, Album string
	ArtistNames          []string
}

func nativeURI(link string) (string, error) {
	m := linkRE.FindStringSubmatch(link)
	if m == nil {
		return "", fmt.Errorf("Неверная ссылка на трек")
	}
	return "yandexmusic://album/" + m[2] + "/track/" + m[3], nil
}
func metadata(link string) (trackTarget, error) {
	m := linkRE.FindStringSubmatch(link)
	if m == nil {
		return trackTarget{}, fmt.Errorf("Неверная ссылка")
	}
	var out struct {
		Result []struct {
			Title   string
			Artists []struct{ Name string }
			Albums  []struct {
				ID    json.Number
				Title string
			}
		}
	}
	e := httpJSON(context.Background(), "GET", "https://api.music.yandex.net/tracks/"+m[3], nil, nil, &out)
	if e != nil {
		return trackTarget{}, e
	}
	if len(out.Result) == 0 || out.Result[0].Title == "" {
		return trackTarget{}, fmt.Errorf("Нет метаданных трека")
	}
	names := []string{}
	for _, a := range out.Result[0].Artists {
		names = append(names, a.Name)
	}
	t := trackTarget{Title: out.Result[0].Title, Artist: strings.Join(names, ", "), ArtistNames: names}
	for _, a := range out.Result[0].Albums {
		if string(a.ID) == m[2] {
			t.Album = a.Title
			break
		}
	}
	return t, nil
}
func normalized(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }
func matches(t Track, target trackTarget) bool {
	if target.Title == "" || target.Artist == "" || t.Source == "" || normalized(t.Title) != normalized(target.Title) {
		return false
	}
	return normalized(t.Artist) == normalized(target.Artist)
}
func orderStatus(id, status string) {
	mu.Lock()
	defer mu.Unlock()
	for i := range queue {
		if queue[i].ID == id {
			queue[i].Status = status
			save()
			break
		}
	}
}
func findYandex(path string) (string, error) {
	if path != "" {
		path = strings.Trim(strings.TrimSpace(path), "\"")
		if s, e := os.Stat(path); e == nil && !s.IsDir() && validYandexExe(path) {
			return path, nil
		}
		return "", fmt.Errorf("Укажите исполняемый файл Яндекс Музыки (YandexMusic.exe)")
	}
	for _, root := range []string{os.Getenv("LOCALAPPDATA"), os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)")} {
		if root == "" {
			continue
		}
		for _, folder := range []string{"YandexMusic", "Yandex Music", "Яндекс Музыка", filepath.Join("Programs", "YandexMusic"), filepath.Join("Programs", "Yandex Music"), filepath.Join("Programs", "Яндекс Музыка")} {
			for _, name := range []string{"YandexMusic.exe", "Yandex Music.exe", "Яндекс Музыка.exe"} {
				p := filepath.Join(root, folder, name)
				if _, e := os.Stat(p); e == nil {
					return p, nil
				}
			}
		}
	}
	// Resolve the registered native protocol rather than falling back to a browser.
	for _, key := range []string{`HKCU\Software\Classes\yandexmusic\shell\open\command`, `HKCR\yandexmusic\shell\open\command`} {
		b, e := hiddenCmd("reg.exe", "query", key, "/ve").Output()
		if e != nil {
			continue
		}
		line := string(b)
		a := strings.Index(line, "\"")
		if a >= 0 {
			z := strings.Index(line[a+1:], "\"")
			if z >= 0 {
				p := line[a+1 : a+1+z]
				if validYandexExe(p) {
					if _, e := os.Stat(p); e == nil {
						return p, nil
					}
				}
			}
		}
	}
	return "", fmt.Errorf("Яндекс Музыка не найдена. Укажите путь к EXE в настройках")
}
func validYandexExe(path string) bool {
	switch strings.ToLower(filepath.Base(path)) {
	case "yandexmusic.exe", "yandex music.exe", "яндекс музыка.exe":
		return true
	}
	return false
}

// A single FIFO worker is used by both Twitch redemptions and manual orders.
// Never automatically retry a partially completed UI action: it may duplicate a track.
func takeNextLocked() (Order, string, bool) {
	for i := range queue {
		if queue[i].Status == statusWaiting {
			queue[i].Status = statusSending
			save()
			return queue[i], cfg.YandexExe, true
		}
	}
	return Order{}, "", false
}
func queueLoop() {
	if runtime.GOOS != "windows" {
		return
	}
	for {
		mu.Lock()
		o, path, ok := takeNextLocked()
		mu.Unlock()
		if ok {
			enqueueOrder(o, path)
		} else {
			time.Sleep(time.Second)
		}
	}
}
func enqueueOrder(o Order, path string) {
	exe, e := findYandex(path)
	if e != nil {
		orderStatus(o.ID, "Ошибка: "+e.Error())
		return
	}
	link, match, e := resolveQuery(o.Query)
	if e != nil {
		orderStatus(o.ID, "Ошибка поиска: "+e.Error())
		return
	}
	target, e := metadata(link)
	if e != nil && match != "" {
		parts := strings.SplitN(match, " — ", 2)
		if len(parts) == 2 {
			target = trackTarget{Title: parts[1], Artist: parts[0], ArtistNames: strings.Split(parts[0], ", ")}
		}
	}
	if target.Title == "" || target.Artist == "" {
		orderStatus(o.ID, "Ошибка: не получены название и исполнитель")
		return
	}
	// Open album only, not track playback. The script selects a matching track's menu.
	m := linkRE.FindStringSubmatch(link)
	if m == nil {
		orderStatus(o.ID, "Ошибка: неверная ссылка")
		return
	}
	cmd := hiddenCmd(exe, "yandexmusic://album/"+m[2])
	if e = cmd.Start(); e != nil {
		orderStatus(o.ID, "Ошибка открытия альбома: "+e.Error())
		return
	}
	go cmd.Wait()
	script := filepath.Join(dir, "queue.ps1")
	if e = os.WriteFile(script, append([]byte{0xef, 0xbb, 0xbf}, []byte(playScript)...), 0600); e != nil {
		orderStatus(o.ID, "Ошибка: "+e.Error())
		return
	}
	raw, _ := json.Marshal(struct {
		trackTarget
		Exe string
	}{target, exe})
	ctx, cancel := context.WithTimeout(context.Background(), 65*time.Second)
	defer cancel()
	p := hiddenCmd("powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-File", script, base64.StdEncoding.EncodeToString(raw))
	var output bytes.Buffer
	p.Stdout = &output
	p.Stderr = &output
	if e = p.Start(); e != nil {
		orderStatus(o.ID, "Ошибка: "+e.Error())
		return
	}
	done := make(chan error, 1)
	go func() { done <- p.Wait() }()
	select {
	case e = <-done:
	case <-ctx.Done():
		_ = p.Process.Kill()
		<-done
		_ = os.WriteFile(filepath.Join(dir, "queue-last.log"), output.Bytes(), 0600)
		orderStatus(o.ID, "Не подтверждено: тайм-аут; проверьте очередь ЯМ перед повтором")
		return
	}
	_ = os.WriteFile(filepath.Join(dir, "queue-last.log"), output.Bytes(), 0600)
	if e == nil && strings.Contains(output.String(), "ACTION_SENT") {
		orderStatus(o.ID, statusSent)
		return
	}
	if p.ProcessState != nil {
		orderStatus(o.ID, queueError(p.ProcessState.ExitCode(), output.String()))
		return
	}
	orderStatus(o.ID, queueError(-1, output.String()))
}
func queueError(code int, output string) string {
	if strings.Contains(output, "INVOKING_QUEUE") {
		return "Не подтверждено: действие могло выполниться; проверьте очередь ЯМ перед повтором"
	}
	switch code {
	case 10:
		return "Ошибка: окно Яндекс Музыки не найдено; откройте клиент"
	case 11:
		return "Ошибка: интерфейс ЯМ недоступен; разверните окно клиента"
	case 12:
		return "Ошибка: трек не найден в открытом альбоме; проверьте, открылся ли альбом"
	case 13:
		return "Ошибка: найдено несколько подходящих треков; используйте точную ссылку"
	case 14:
		return "Ошибка: не найдено контекстное меню нужного трека"
	case 15, 16:
		return "Ошибка: пункт добавления недоступен; выключите Мою волну, запустите обычный плейлист"
	default:
		return "Не подтверждено: ошибка UI Automation; журнал queue-last.log"
	}
}

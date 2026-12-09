package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func sampleUpdate(t *testing.T) Release {
	t.Helper()
	var rel Release
	err := json.Unmarshal([]byte(`{"tag_name":"v99.0.0","assets":[{"name":"YandexMusicStream-Setup.exe","browser_download_url":"https://github.com/dubenkodanil-png/YandexMusicStream/releases/download/v99.0.0/YandexMusicStream-Setup.exe","digest":"sha256:`+strings.Repeat("a", 64)+`"}]}`), &rel)
	if err != nil {
		t.Fatal(err)
	}
	return rel
}
func TestUpdateAssetValidation(t *testing.T) {
	rel := sampleUpdate(t)
	if !validUpdateAsset(rel) {
		t.Fatal("valid release rejected")
	}
	for _, bad := range []string{"http://github.com/dubenkodanil-png/YandexMusicStream/releases/download/v99.0.0/YandexMusicStream-Setup.exe", "https://evil.example/a.exe", "https://github.com/dubenkodanil-png/YandexMusicStream/releases/download/v98.0.0/YandexMusicStream-Setup.exe", "https://github.com/dubenkodanil-png/YandexMusicStream/releases/download/v99.0.0/YandexMusicStream-Setup.exe?x=1"} {
		r := sampleUpdate(t)
		r.Assets[0].URL = bad
		if validUpdateAsset(r) {
			t.Fatal("accepted", bad)
		}
	}
	rel.Assets[0].Digest = "sha256:wrong"
	if validUpdateAsset(rel) {
		t.Fatal("invalid hash accepted")
	}
}
func TestAutoUpdateScheduling(t *testing.T) {
	oldCfg, oldQueue, oldPlayback, oldRelease, oldUpdating, oldChecking, oldRetry, oldStatus, oldRun := cfg, queue, playback, release, updating, checking, updateRetryAfter, updateStatus, runUpdate
	defer func() {
		cfg, queue, playback, release, updating, checking, updateRetryAfter, updateStatus, runUpdate = oldCfg, oldQueue, oldPlayback, oldRelease, oldUpdating, oldChecking, oldRetry, oldStatus, oldRun
	}()
	called := make(chan Release, 1)
	runUpdate = func(r Release) { called <- r }
	cfg.AutoCheck = true
	cfg.AutoInstall = true
	updating = false
	checking = false
	updateRetryAfter = time.Time{}
	release = sampleUpdate(t)
	playback = PlayerSession{ID: "current"}
	queue = nil
	maybeAutoInstallLocked()
	if updating {
		t.Fatal("interrupted player")
	}
	playback = PlayerSession{}
	queue = []Order{{ID: "next", Status: statusWaiting}}
	maybeAutoInstallLocked()
	if updating {
		t.Fatal("interrupted queue")
	}
	queue = nil
	cfg.AutoInstall = false
	maybeAutoInstallLocked()
	if updating {
		t.Fatal("ignored settings")
	}
	cfg.AutoInstall = true
	updateRetryAfter = time.Now().Add(time.Hour)
	maybeAutoInstallLocked()
	if updating {
		t.Fatal("ignored retry delay")
	}
	updateRetryAfter = time.Time{}
	maybeAutoInstallLocked()
	if !updating {
		t.Fatal("did not schedule idle update")
	}
	select {
	case r := <-called:
		if r.Tag != release.Tag {
			t.Fatal(r.Tag)
		}
	case <-time.After(time.Second):
		t.Fatal("no installer")
	}
}
func TestAutoInstallMigration(t *testing.T) {
	c := Config{AutoCheck: true, AutoInstall: true}
	if err := json.Unmarshal([]byte(`{"AutoCheck":true}`), &c); err != nil || !c.AutoInstall {
		t.Fatal("legacy settings")
	}
	if err := json.Unmarshal([]byte(`{"AutoInstall":false}`), &c); err != nil || c.AutoInstall {
		t.Fatal("opt out")
	}
}

func TestOneClickUpdate311(t *testing.T) {
 if !strings.Contains(ui, `id="install" disabled>Обновить</button>`) {t.Fatal("update button label")}
 i:=strings.Index(ui,"$('install').onclick="); j:=strings.Index(ui,"$('clearQueue').onclick=")
 if i<0||j<=i{t.Fatal("update handler missing")}
 handler:=ui[i:j]
 if strings.Contains(handler,"confirm(")||!strings.Contains(handler,"await act('install')")||!strings.Contains(handler,"updateRequested=true"){t.Fatal("update must start directly and block repeated clicks")}
}

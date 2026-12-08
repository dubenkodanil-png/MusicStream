package main

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
)

func TestAudioSettings222(t *testing.T) {
	oc, od, oq, os := cfg, dir, queue, seen
	defer func() { cfg, dir, queue, seen = oc, od, oq, os }()
	dir = t.TempDir()
	cfg = Config{AudioVolume: 1}
	queue = nil
	seen = map[string]bool{}
	if e := saveAudioLocked(0.37, true); e != nil {
		t.Fatal(e)
	}
	cfg = Config{AudioVolume: 1}
	load()
	if cfg.AudioVolume != 0.37 || !cfg.AudioMuted {
		t.Fatal("volume/mute not restored")
	}
	if saveAudioLocked(math.NaN(), false) == nil || saveAudioLocked(2, false) == nil {
		t.Fatal("invalid volume")
	}
	if cfg.AudioVolume != 0.37 || !cfg.AudioMuted {
		t.Fatal("invalid setting changed sound")
	}
	legacy := Config{AudioVolume: 1}
	if e := json.Unmarshal([]byte(`{"AutoCheck":true}`), &legacy); e != nil || legacy.AudioVolume != 1 {
		t.Fatal("legacy volume")
	}
	if !strings.Contains(ui, "restoreAudio(d.config)") {
		t.Fatal("UI restore missing")
	}
}
func TestStartupCheckGate222(t *testing.T) {
	old := startupCheckPending
	defer func() { startupCheckPending = old }()
	startupCheckPending = true
	d := playerReq(t, map[string]any{"Action": "claim", "Owner": "test-owner-1234567890"})
	if d["empty"] != true {
		t.Fatal(d)
	}
}

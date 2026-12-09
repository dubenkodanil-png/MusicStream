package main

import (
	"fmt"
	"encoding/json"
	"regexp"
)

type OverlaySettings struct {
 Layout WidgetLayout
	ProgressSettings
 WidgetExtras
 YandexExtras
	Accent, Background, TitleColor, SecondaryColor              string
	Opacity, Radius, TitleSize, SecondarySize, CoverSize        int
	ShowCover, ShowLabel, ShowArtist, ShowRequester, HidePaused bool
}

var overlayHex = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func defaultOverlay() OverlaySettings {
	return OverlaySettings{ProgressSettings:defaultProgress("#facc15"),WidgetExtras:defaultWidgetExtras(),YandexExtras:defaultYandexExtras(),Accent: "#facc15", Background: "#111218", TitleColor: "#ffffff", SecondaryColor: "#c4c6cf", Opacity: 94, Radius: 22, TitleSize: 27, SecondarySize: 18, CoverSize: 76, ShowCover: true, ShowLabel: true, ShowArtist: true, ShowRequester: true, HidePaused: true}
}
func(v *OverlaySettings)UnmarshalJSON(data []byte)error{type plain OverlaySettings;s:=plain{ProgressSettings:defaultProgress("#facc15"),WidgetExtras:defaultWidgetExtras(),YandexExtras:defaultYandexExtras()};if e:=json.Unmarshal(data,&s);e!=nil{return e};*v=OverlaySettings(s);return nil}
func validOverlay(v OverlaySettings) bool {
	return validWidgetLayout(v.Layout,false)&&validWidgetExtras(v.WidgetExtras)&&validYandexExtras(v.YandexExtras)&&validProgress(v.ProgressSettings) && overlayHex.MatchString(v.Accent) && overlayHex.MatchString(v.Background) && overlayHex.MatchString(v.TitleColor) && overlayHex.MatchString(v.SecondaryColor) && v.Opacity >= 0 && v.Opacity <= 100 && v.Radius >= 0 && v.Radius <= 40 && v.TitleSize >= 12 && v.TitleSize <= 44 && v.SecondarySize >= 10 && v.SecondarySize <= 28 && v.CoverSize >= 32 && v.CoverSize <= 110
}
func overlaySettingsLocked() OverlaySettings {
	if cfg.Overlay != nil && validOverlay(*cfg.Overlay) {
		return *cfg.Overlay
	}
	v := defaultOverlay()
	if overlayHex.MatchString(cfg.Accent) {
		v.Accent = cfg.Accent
	}
	v.HidePaused = cfg.HidePaused
	return v
}
func saveOverlayLocked(v OverlaySettings) error {
	if !validOverlay(v) {
		return fmt.Errorf("Проверьте параметры виджета")
	}
	old, a, h := cfg.Overlay, cfg.Accent, cfg.HidePaused
	cfg.Overlay = &v
	cfg.Accent = v.Accent
	cfg.HidePaused = v.HidePaused
	if err := saveChecked(); err != nil {
		cfg.Overlay, cfg.Accent, cfg.HidePaused = old, a, h
		return err
	}
	return nil
}

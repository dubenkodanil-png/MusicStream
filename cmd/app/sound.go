package main

import "fmt"

// Caller holds mu. Roll back changes when disk persistence fails.
func saveAudioLocked(volume float64, muted bool) error {
	if !(volume >= 0 && volume <= 1) {
		return fmt.Errorf("Недопустимая громкость")
	}
	oldVolume, oldMuted := cfg.AudioVolume, cfg.AudioMuted
	if oldVolume == volume && oldMuted == muted {
		return nil
	}
	cfg.AudioVolume, cfg.AudioMuted = volume, muted
	if err := saveChecked(); err != nil {
		cfg.AudioVolume, cfg.AudioMuted = oldVolume, oldMuted
		return err
	}
	return nil
}

//go:build !windows

package main

import "fmt"

func startTray()             {}
func trayAvailable() bool    { return false }
func showExistingTray() bool { return false }
func hidePanelInTray() error {
	return fmt.Errorf("Системный трей доступен только на Windows")
}
func closeTrayPanel() {}

func restorePanelAfterUpdate() {}

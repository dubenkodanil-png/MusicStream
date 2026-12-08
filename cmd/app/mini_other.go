//go:build !windows

package main

import "fmt"

func miniWindowActive() bool {return false}
func setMiniWindow(on bool)error{if on{return fmt.Errorf("Мини-плеер доступен в Windows")};return nil}

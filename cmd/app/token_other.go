//go:build !windows

package main

func protectToken(s string) (string, error) { return s, nil }
func unprotectToken(s string) string        { return s }

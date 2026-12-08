package main

import (
	"encoding/base64"
	"fmt"
	"strings"
	"syscall"
	"unsafe"
)

type dataBlob struct {
	size uint32
	data *byte
}

var crypt32 = syscall.NewLazyDLL("crypt32.dll")
var kernel32 = syscall.NewLazyDLL("kernel32.dll")

func cryptToken(input []byte, decrypt bool) ([]byte, error) {
	if len(input) == 0 {
		return nil, nil
	}
	in := dataBlob{uint32(len(input)), &input[0]}
	out := dataBlob{}
	name := "CryptProtectData"
	if decrypt {
		name = "CryptUnprotectData"
	}
	r, _, e := crypt32.NewProc(name).Call(uintptr(unsafe.Pointer(&in)), 0, 0, 0, 0, 1, uintptr(unsafe.Pointer(&out)))
	if r == 0 {
		return nil, fmt.Errorf("DPAPI: %v", e)
	}
	defer kernel32.NewProc("LocalFree").Call(uintptr(unsafe.Pointer(out.data)))
	return append([]byte(nil), unsafe.Slice(out.data, int(out.size))...), nil
}
func protectToken(s string) (string, error) {
	if s == "" {
		return "", nil
	}
	b, e := cryptToken([]byte(s), false)
	if e != nil {
		return "", e
	}
	return "dpapi:" + base64.StdEncoding.EncodeToString(b), nil
}
func unprotectToken(s string) string {
	if !strings.HasPrefix(s, "dpapi:") {
		return s
	}
	b, e := base64.StdEncoding.DecodeString(strings.TrimPrefix(s, "dpapi:"))
	if e != nil {
		return ""
	}
	b, e = cryptToken(b, true)
	if e != nil {
		return ""
	}
	return string(b)
}

package main

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"time"
	"unicode/utf8"
)

type qrTimeout time.Time

func wgDisplay(file string, w, h int) (string, error) {
	f, e := os.Open(file)
	if e != nil {
		return "", e
	}
	defer f.Close()
	cmd := exec.Command("/usr/bin/qrencode", "-t", "UTF8", "-m", "4", "-o", "-")
	cmd.Stdin = f
	out, e := cmd.Output()
	if e != nil {
		return "", errors.New("cannot encode QR")
	}
	lines := strings.Split(strings.TrimRight(string(out), "\n"), "\n")
	if len(lines)+2 > h || utf8.RuneCountInString(lines[0]) >= w {
		return "", errors.New("enlarge terminal or scan linka.png")
	}
	return "PRIVATE | WireGuard | Any key closes | 45s\n\x1b[97;40m" + strings.Join(lines, "\n") + "\x1b[0m", nil
}

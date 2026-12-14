package main

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"fmt"
	"github.com/charmbracelet/x/term"
	"golang.org/x/sys/unix"
	"image"
	"image/png"
	"os"
	"regexp"
	"strings"
	"time"
)

//go:embed flags.zip
var assets []byte
var icons = map[string]string{}
var da = regexp.MustCompile("\x1b" + `\[\?([0-9;]+)c`)

func detect(reply string) string {
	if strings.Contains(strings.ToLower(reply), "wezterm") {
		return "emoji"
	}
	if parts := da.FindStringSubmatch(reply); len(parts) > 1 {
		for _, v := range strings.Split(parts[1], ";")[1:] {
			if v == "4" {
				return "sixel"
			}
		}
	}
	if strings.Contains(strings.ToLower(reply), "mobaxterm") {
		return "text"
	}
	return "emoji"
}
func flagMode() string {
	switch v := os.Getenv("LINKA_FLAGS"); v {
	case "emoji", "sixel", "text":
		return v
	}
	if os.Getenv("WEZTERM_PANE") != "" {
		return "emoji"
	}
	prev, e := term.MakeRaw(0)
	if e != nil {
		return "emoji"
	}
	defer term.Restore(0, prev)
	fmt.Print("\x1b[>0q\x1b[c")
	until := time.Now().Add(320 * time.Millisecond)
	var reply string
	for time.Now().Before(until) && len(reply) < 1024 {
		fds := []unix.PollFd{{Fd: 0, Events: unix.POLLIN}}
		if n, _ := unix.Poll(fds, max(1, int(time.Until(until).Milliseconds()))); n < 1 {
			break
		}
		var b [512]byte
		n, _ := os.Stdin.Read(b[:])
		if n == 0 {
			break
		}
		reply += string(b[:n])
		if da.MatchString(reply) {
			break
		}
	}
	return detect(reply)
}
func loadIcons() {
	z, e := zip.NewReader(bytes.NewReader(assets), int64(len(assets)))
	if e != nil {
		return
	}
	for _, f := range z.File {
		if !strings.HasSuffix(f.Name, ".png") {
			continue
		}
		r, e := f.Open()
		if e != nil {
			continue
		}
		im, e := png.Decode(r)
		r.Close()
		if e == nil {
			icons[strings.TrimSuffix(f.Name, ".png")] = encodeIcon(im)
		}
	}
}
func encodeIcon(im image.Image) string {
	var b strings.Builder
	b.WriteString("\x1bP0;1;q\"1;1;16;12")
	palette := map[[3]int]int{}
	var pixels [12][16]int
	for y := 0; y < 12; y++ {
		for x := 0; x < 16; x++ {
			r, g, bl, _ := im.At(2*x+1, 2*y+1).RGBA()
			rgb := [3]int{int(r * 100 / 65535), int(g * 100 / 65535), int(bl * 100 / 65535)}
			id, ok := palette[rgb]
			if !ok {
				id = len(palette)
				palette[rgb] = id
				fmt.Fprintf(&b, "#%d;2;%d;%d;%d", id, rgb[0], rgb[1], rgb[2])
			}
			pixels[y][x] = id
		}
	}
	for band := 0; band < 12; band += 6 {
		if band > 0 {
			b.WriteByte('-')
		}
		for id := 0; id < len(palette); id++ {
			var line [16]byte
			used := false
			for x := range line {
				line[x] = 63
				for bit := 0; bit < 6; bit++ {
					if pixels[band+bit][x] == id {
						line[x] += 1 << bit
						used = true
					}
				}
			}
			if used {
				fmt.Fprintf(&b, "#%d%s$", id, line[:])
			}
		}
	}
	return b.String() + "\x1b\\"
}

type flagWriter struct{ *os.File }

func (w *flagWriter) Write(p []byte) (int, error) {
	if !bytes.Contains(p, []byte{0xee}) {
		return w.File.Write(p)
	}
	var out strings.Builder
	for _, r := range string(p) {
		if n := r - 0xe000; n >= 0 && n < 676 {
			key := string([]rune{'A' + n/26, 'A' + n%26})
			if img := icons[key]; img != "" {
				out.WriteString("\x1b7\x1b[2D" + img + "\x1b8\x1b[C")
				continue
			}
		}
		out.WriteRune(r)
	}
	_, err := w.File.WriteString(out.String())
	if err != nil {
		return 0, err
	}
	return len(p), nil
}
func (w *flagWriter) WriteString(s string) (int, error) { return w.Write([]byte(s)) }

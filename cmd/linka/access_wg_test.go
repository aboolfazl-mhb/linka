package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestAccessWGKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "peer")
	if _, _, e := accessWGKey(path, false); e == nil {
		t.Fatal("created on read")
	}
	key, pub, e := accessWGKey(path, true)
	if e != nil {
		t.Fatal(e)
	}
	key2, pub2, e := accessWGKey(path, true)
	if e != nil || key != key2 || pub != pub2 || pub == key {
		t.Fatal("unstable key")
	}
	info, e := os.Stat(path)
	if e != nil || info.Mode().Perm() != 0600 {
		t.Fatal("key permissions")
	}
}
func TestAccessWGQR(t *testing.T) {
	if _, e := os.Stat("/usr/bin/qrencode"); e != nil {
		t.Skip("qrencode missing")
	}
	data := []byte("[Interface]\nAddress = 10.90.0.2/32\n")
	file, e := wgAccessExport(t.TempDir(), data)
	if e != nil {
		t.Fatal(e)
	}
	png := filepath.Join(filepath.Dir(file), "linka.png")
	for _, path := range []string{file, png} {
		info, e := os.Stat(path)
		if e != nil || info.Mode().Perm() != 0600 {
			t.Fatal("export permissions")
		}
	}
	if _, e = wgDisplay(file, 10, 10); e == nil {
		t.Fatal("clipped QR")
	}
	if _, e = wgDisplay(file, 120, 60); e != nil {
		t.Fatal(e)
	}
	if _, e = exec.LookPath("zbarimg"); e == nil {
		out, e := exec.Command("zbarimg", "--quiet", "--raw", png).Output()
		if e != nil || !bytes.Equal(out, append(data, '\n')) {
			t.Fatal("QR mismatch")
		}
	}
}

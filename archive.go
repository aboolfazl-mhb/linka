package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/charmbracelet/x/term"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func portableRoute() obj {
	var v struct{ Route obj }
	if readJSON(uplink, &v) == nil && v.Route != nil {
		return v.Route
	}
	return obj{}
}
func archiveCLI(dir string, args []string) error {
	if args[0] == "check-update" {
		if e := exec.Command("dpkg-query", "-W", "linka").Run(); e != nil {
			return errors.New("local build: no APT source configured; linka version shows installed version")
		}
		out, e := exec.Command("apt-cache", "policy", "linka").CombinedOutput()
		fmt.Print(string(out))
		return e
	}
	if len(args) != 2 {
		return errors.New("backup FILE or restore FILE")
	}
	if !term.IsTerminal(0) {
		return errors.New("interactive password required")
	}
	fmt.Fprint(os.Stderr, "Backup passphrase: ")
	pass, e := term.ReadPassword(0)
	fmt.Fprintln(os.Stderr)
	if e != nil || len(pass) < 10 {
		return errors.New("minimum 10 characters")
	}
	root := filepath.Dir(dir)
	paths := map[string][]byte{}
	allowed := func(p string) bool {
		if p == "appearance.json" || p == "subscriptions.json" {
			return true
		}
		return filepath.Dir(p) == "profiles" && validName.MatchString(strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))) && (filepath.Ext(p) == ".json" || filepath.Ext(p) == ".title")
	}
	backup := args[0] == "backup"
	salt := make([]byte, 16)
	var buf []byte
	if backup {
		fmt.Fprint(os.Stderr, "Confirm passphrase: ")
		again, e := term.ReadPassword(0)
		fmt.Fprintln(os.Stderr)
		if e != nil || string(again) != string(pass) {
			return errors.New("password mismatch")
		}
		if _, e = rand.Read(salt); e != nil {
			return e
		}
	} else {
		buf, e = os.ReadFile(args[1])
		if e != nil {
			return e
		}
		if len(buf) < 44 {
			return errors.New("invalid archive")
		}
		salt = buf[:16]
	}
	key, e := pbkdf2.Key(sha256.New, string(pass), salt, 600000, 32)
	if e != nil {
		return e
	}
	block, _ := aes.NewCipher(key)
	g, _ := cipher.NewGCMWithRandomNonce(block)
	if backup {
		files, e := os.ReadDir(dir)
		if e != nil {
			return e
		}
		names := []string{"appearance.json", "subscriptions.json"}
		for _, f := range files {
			if f.Type().IsRegular() {
				names = append(names, "profiles/"+f.Name())
			}
		}
		for _, p := range names {
			if allowed(p) {
				data, e := os.ReadFile(filepath.Join(root, p))
				if os.IsNotExist(e) {
					continue
				}
				if e != nil {
					return e
				}
				paths[p] = data
			}
		}
		data, e := json.Marshal(paths)
		if e != nil {
			return e
		}
		f, e := os.OpenFile(args[1], os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			return e
		}
		_, e = f.Write(g.Seal(salt, nil, data, nil))
		ce := f.Close()
		if e != nil {
			return e
		}
		return ce
	}
	data, e := g.Open(nil, nil, buf[16:], nil)
	if e != nil {
		return errors.New("wrong password or corrupt archive")
	}
	if e = json.Unmarshal(data, &paths); e != nil {
		return e
	}
	for p, b := range paths {
		if !allowed(p) || filepath.Clean(p) != p {
			return errors.New("invalid archive path")
		}
		if old, e := os.ReadFile(filepath.Join(root, p)); e == nil && string(old) != string(b) {
			return fmt.Errorf("conflict: %s; restore into a clean profile directory", p)
		} else if e != nil && !os.IsNotExist(e) {
			return e
		}
	}
	for p, b := range paths {
		f, e := os.OpenFile(filepath.Join(root, p), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if os.IsExist(e) {
			continue
		}
		if e != nil {
			return e
		}
		_, e = f.Write(b)
		ce := f.Close()
		if e != nil {
			return e
		}
		if ce != nil {
			return ce
		}
	}
	fmt.Println("Restored", len(paths), "files")
	return nil
}

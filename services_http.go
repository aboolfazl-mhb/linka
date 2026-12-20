package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"

	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type webBinding struct {
	VIP, Target string
	Allowed     map[string]bool
}
type webRuntime struct {
	Device string
	Index  int
	Sites  []webBinding
}

func (b webBinding) handler() http.Handler {
	dest := &url.URL{Scheme: "http", Host: b.Target}
	proxy := &httputil.ReverseProxy{
		Transport: &http.Transport{DialContext: (&net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second}).DialContext, ResponseHeaderTimeout: 15 * time.Second, IdleConnTimeout: 45 * time.Second, MaxIdleConnsPerHost: 12},
		Rewrite: func(p *httputil.ProxyRequest) {
			p.SetURL(dest)
			p.Out.Header.Del("X-Real-IP")
			p.Out.Header.Del("X-Forwarded-Port")
			p.SetXForwarded()
		},
		ModifyResponse: func(r *http.Response) error {
			if loc, e := url.Parse(r.Header.Get("Location")); e == nil && loc.Host == b.Target && loc.Scheme == "http" {
				loc.Host = b.VIP
				r.Header.Set("Location", loc.String())
			}
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, _ error) {
			http.Error(w, "Internal site unavailable", http.StatusBadGateway)
		},
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, e := net.SplitHostPort(r.RemoteAddr)
		if e != nil || !b.Allowed[ip] || r.Host != b.VIP && r.Host != b.VIP+":80" || r.URL.IsAbs() || r.Method == "CONNECT" || strings.EqualFold(r.Header.Get("Upgrade"), "h2c") {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		proxy.ServeHTTP(w, r)
	})
}

func (j tcpJob) startWeb(dev string) error {
	if len(j.Services) == 0 {
		return nil
	}
	iface, e := net.InterfaceByName(dev)
	if e != nil {
		return e
	}
	cfg := webRuntime{Device: dev, Index: iface.Index}
	var files []*os.File
	defer func() {
		for _, f := range files {
			f.Close()
		}
	}()
	for _, s := range j.Services {
		if e = ovRun("", "ip", "-4", "addr", "add", s.VIP+"/32", "dev", dev); e != nil {
			return e
		}
		lc := net.ListenConfig{Control: func(network, address string, c syscall.RawConn) error {
			var bind error
			if err := c.Control(func(fd uintptr) {
				bind = syscall.SetsockoptString(int(fd), syscall.SOL_SOCKET, syscall.SO_BINDTODEVICE, dev)
			}); err != nil {
				return err
			}
			return bind
		}}
		ln, e := lc.Listen(context.Background(), "tcp4", s.VIP+":80")
		if e != nil {
			return e
		}
		file, e := ln.(*net.TCPListener).File()
		ln.Close()
		if e != nil {
			return e
		}
		files = append(files, file)
		b := webBinding{s.VIP, s.Target, map[string]bool{}}
		for _, c := range j.Clients {
			if s.allow(c) {
				b.Allowed[c.IP] = true
			}
		}
		cfg.Sites = append(cfg.Sites, b)
	}
	data, e := json.Marshal(cfg)
	if e != nil {
		return e
	}
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	cmd := exec.Command(exe, "private-http")
	uid, _ := strconv.ParseUint(os.Getenv("SUDO_UID"), 10, 32)
	gid, _ := strconv.ParseUint(os.Getenv("SUDO_GID"), 10, 32)
	if uid == 0 {
		uid = 65534
	}
	if gid == 0 {
		gid = 65534
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Credential: &syscall.Credential{Uid: uint32(uid), Gid: uint32(gid)}}
	cmd.Env = []string{"PATH=/usr/bin:/bin"}
	cmd.Dir = "/"
	cmd.Stdin = bytes.NewReader(data)
	reader, writer, e := os.Pipe()
	if e != nil {
		return e
	}
	defer reader.Close()
	cmd.ExtraFiles = append(files, writer)
	e = cmd.Start()
	writer.Close()
	if e != nil {
		return e
	}
	reader.SetReadDeadline(time.Now().Add(5 * time.Second))
	var ready [1]byte
	if _, e = io.ReadFull(reader, ready[:]); e != nil || ready[0] != 1 {
		cmd.Process.Kill()
		cmd.Wait()
		return errors.New("HTTP listener failed to start")
	}
	return cmd.Process.Release()
}
func serveWeb() error {
	var cfg webRuntime
	if os.Geteuid() == 0 || json.NewDecoder(os.Stdin).Decode(&cfg) != nil || len(cfg.Sites) == 0 {
		return errors.New("invalid web runtime")
	}
	for i, s := range cfg.Sites {
		f := os.NewFile(uintptr(i+3), "listener")
		ln, e := net.FileListener(f)
		f.Close()
		if e != nil {
			return e
		}
		srv := &http.Server{Handler: s.handler(), ReadHeaderTimeout: 8 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 65536}
		go func() {
			if srv.Serve(ln) != nil {
				os.Exit(1)
			}
		}()
	}
	ready := os.NewFile(uintptr(len(cfg.Sites)+3), "ready")
	if _, e := ready.Write([]byte{1}); e != nil {
		return e
	}
	ready.Close()
	for range time.Tick(time.Second) {
		iface, e := net.InterfaceByName(cfg.Device)
		if e != nil || iface.Index != cfg.Index {
			return nil
		}
	}
	return nil
}

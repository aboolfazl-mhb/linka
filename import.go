package main

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"
)

type obj map[string]any

func decode64(s string) (string, error) {
	s = strings.TrimRight(strings.NewReplacer("-", "+", "_", "/", " ", "", "\r", "", "\n", "").Replace(s), "=")
	b, e := base64.RawStdEncoding.DecodeString(s)
	return string(b), e
}

// Webshare plaintext rows have no protocol marker. Escape credentials before
// parsing them as URLs so punctuation in the password stays private.
func proxyRow(raw, protocol string) (string, bool) {
	host, rest, ok := strings.Cut(raw, ":")
	if strings.HasPrefix(raw, "[") {
		host, rest, ok = strings.Cut(raw[1:], "]:")
		if net.ParseIP(host) == nil {
			return "", false
		}
	}
	if !ok || host == "" || strings.ContainsAny(host, "/@?# \\") {
		return "", false
	}
	p := strings.SplitN(rest, ":", 3)
	if len(p) != 3 || p[1] == "" || p[2] == "" {
		return "", false
	}
	if _, err := strconv.ParseUint(p[0], 10, 16); err != nil {
		return "", false
	}
	u := url.URL{Scheme: protocol, Host: net.JoinHostPort(host, p[0]), User: url.UserPassword(p[1], p[2])}
	return u.String(), true
}

func proxyURL(raw string) (*url.URL, bool) {
	u, err := url.Parse(raw)
	return u, err == nil && (u.Scheme == "http" || u.Scheme == "socks5") &&
		u.Hostname() != "" && u.Port() != "" && (u.Path == "" || u.Path == "/") && u.RawQuery == ""
}

func convert(raw string) ([]byte, error) {
	bad := errors.New("invalid or unsupported link")
	scheme, rest, _ := strings.Cut(raw, "://")
	var host, port, key string
	q := url.Values{}
	if scheme == "http" || scheme == "socks5" {
		u, ok := proxyURL(raw)
		if !ok {
			return nil, bad
		}
		port, err := strconv.ParseUint(u.Port(), 10, 16)
		if err != nil || port == 0 {
			return nil, bad
		}
		o := obj{"type": scheme, "server": u.Hostname(), "server_port": port, "tag": "proxy"}
		if scheme == "socks5" {
			o["type"], o["version"] = "socks", "5"
		}
		if u.User != nil {
			password, ok := u.User.Password()
			if !ok || password == "" || u.User.Username() == "" {
				return nil, bad
			}
			o["username"], o["password"] = u.User.Username(), password
		}
		return proxyConfig(o)
	}
	if scheme == "vmess" {
		data, e := decode64(strings.Split(rest, "#")[0])
		if e != nil {
			return nil, bad
		}
		var v obj
		if json.Unmarshal([]byte(data), &v) != nil {
			return nil, bad
		}
		get := func(k string) string {
			if v[k] == nil {
				return ""
			}
			return fmt.Sprint(v[k])
		}
		host, port, key = get("add"), get("port"), get("id")
		for _, k := range []string{"host", "path", "sni", "fp", "alpn", "aid", "scy"} {
			q.Set(k, get(k))
		}
		q.Set("type", get("net"))
		q.Set("security", get("tls"))
		q.Set("serviceName", get("path"))
		if get("type") != "" && get("type") != "none" {
			return nil, bad
		}
	} else {
		if scheme == "ss" && !strings.Contains(strings.Split(rest, "#")[0], "@") {
			d, e := decode64(strings.Split(rest, "#")[0])
			if e != nil {
				return nil, bad
			}
			raw = "ss://" + d
		}
		u, e := url.Parse(raw)
		if e != nil || u.User == nil {
			return nil, bad
		}
		host, port, key = u.Hostname(), u.Port(), u.User.Username()
		q, e = url.ParseQuery(u.RawQuery)
		if e != nil {
			return nil, bad
		}
		if pass, ok := u.User.Password(); ok {
			key += ":" + pass
		}
	}
	n, e := strconv.Atoi(port)
	if e != nil || n < 1 || n > 65535 || host == "" || key == "" {
		return nil, bad
	}
	o := obj{"type": scheme, "server": host, "server_port": n, "tag": "proxy"}
	g := q.Get
	switch scheme {
	case "vless":
		if g("encryption") != "" && g("encryption") != "none" {
			return nil, bad
		}
		o["uuid"] = key
		if g("flow") != "" {
			o["flow"] = g("flow")
		}
	case "vmess":
		o["uuid"] = key
		o["security"] = "auto"
		if g("scy") != "" {
			o["security"] = g("scy")
		}
		if g("aid") != "" {
			id, e := strconv.Atoi(g("aid"))
			if e != nil {
				return nil, bad
			}
			o["alter_id"] = id
		}
	case "trojan":
		o["password"] = key
		if g("security") == "" {
			q.Set("security", "tls")
		}
	case "ss":
		if g("plugin") != "" {
			return nil, bad
		}
		if !strings.Contains(key, ":") {
			key, _ = decode64(key)
		}
		method, pwd, ok := strings.Cut(key, ":")
		if !ok || pwd == "" {
			return nil, bad
		}
		o["type"] = "shadowsocks"
		o["method"] = method
		o["password"] = pwd
	default:
		return nil, bad
	}
	switch g("security") {
	case "tls", "reality":
		t := obj{"enabled": true}
		if g("sni") != "" {
			t["server_name"] = g("sni")
		} else if g("host") != "" {
			t["server_name"] = g("host")
		}
		if g("alpn") != "" {
			t["alpn"] = strings.Split(g("alpn"), ",")
		}
		fp := g("fp")
		if g("security") == "reality" {
			if g("pbk") == "" {
				return nil, bad
			}
			t["reality"] = obj{"enabled": true, "public_key": g("pbk"), "short_id": g("sid")}
			if fp == "" {
				fp = "chrome"
			}
		}
		if fp != "" {
			t["utls"] = obj{"enabled": true, "fingerprint": fp}
		}
		o["tls"] = t
	case "", "none":
	default:
		return nil, bad
	}
	switch g("type") {
	case "", "tcp", "raw":
		if g("headerType") != "" && g("headerType") != "none" {
			return nil, bad
		}
	case "ws":
		t := obj{"type": "ws", "path": g("path")}
		if g("host") != "" {
			t["headers"] = obj{"Host": g("host")}
		}
		o["transport"] = t
	case "grpc":
		o["transport"] = obj{"type": "grpc", "service_name": g("serviceName")}
	default:
		return nil, bad
	}
	return proxyConfig(o)
}
func proxyConfig(o obj) ([]byte, error) {
	return json.MarshalIndent(obj{"inbounds": []obj{{"type": "mixed", "listen": "127.0.0.1", "listen_port": 17890}}, "outbounds": []obj{o}}, "", "  ")
}
func subscription(src string, header *string) ([]string, error) {
	protocol := "http"
	if strings.HasPrefix(src, "socks5+https://") {
		src = strings.TrimPrefix(src, "socks5+")
		protocol = "socks5"
	}
	client := http.Client{Timeout: 20 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) > 5 || via[0].URL.Scheme == "https" && r.URL.Scheme != "https" {
			return http.ErrUseLastResponse
		}
		return nil
	}}
	req, e := http.NewRequest("GET", src, nil)
	if e != nil {
		return nil, errors.New("invalid subscription URL")
	}
	req.Header.Set("User-Agent", "Linka/0.3")
	res, e := client.Do(req)
	if e != nil {
		return nil, errors.New("subscription fetch failed")
	}
	defer res.Body.Close()
	*header = res.Header.Get("Subscription-Userinfo")
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("subscription HTTP %d", res.StatusCode)
	}
	b, e := io.ReadAll(io.LimitReader(res.Body, 4<<20+1))
	if e != nil || len(b) > 4<<20 {
		return nil, errors.New("invalid subscription or over 4 MiB")
	}
	data := strings.TrimSpace(strings.TrimPrefix(string(b), "\ufeff"))
	if !strings.Contains(data, ":") {
		if decoded, err := decode64(data); err == nil {
			data = decoded
		}
	}
	var links []string
	for _, s := range strings.Split(data, "\n") {
		s = strings.TrimSpace(s)
		if s != "" && !strings.HasPrefix(s, "#") {
			if uri, ok := proxyRow(s, protocol); ok {
				s = uri
			}
			links = append(links, s)
		}
	}
	if len(links) == 0 || len(links) > 500 {
		return nil, errors.New("expected 1–500 plain or Base64 links")
	}
	return links, nil
}
func saveProfile(dir, name string, b []byte) error {
	f, e := os.CreateTemp(dir, ".check-*.tmp")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	if e = exec.Command("sing-box", "check", "-c", f.Name()).Run(); e != nil {
		return errors.New("sing-box rejected config")
	}
	return os.Link(f.Name(), filepath.Join(dir, name+".json"))
}
func importSource(dir, name, src string) error {
	if src == "-" {
		b, e := io.ReadAll(io.LimitReader(os.Stdin, 4<<20))
		if e != nil {
			return e
		}
		src = strings.TrimSpace(string(b))
	}
	if src == "" {
		return errors.New("empty source")
	}
	if _, e := exec.LookPath("sing-box"); e != nil {
		return e
	}
	if uri, ok := proxyRow(src, "http"); ok {
		src = uri
	}
	endpoint, proxy := proxyURL(src)
	// A bare HTTP URL can also be a subscription endpoint.
	if proxy && endpoint.Scheme == "http" && endpoint.User == nil {
		proxy = false
	}
	sub := strings.HasPrefix(src, "https://") || strings.HasPrefix(src, "socks5+https://") || strings.HasPrefix(src, "http://") && !proxy
	if sub {
		if len(name) > 60 {
			return errors.New("subscription name too long")
		}
		return manage(dir, []string{"add", name}, src)
	}
	var data []byte
	var e error
	title := ""
	if strings.Contains(src, "://") {
		data, e = convert(src)
		title = displayTitle(src)
	} else if strings.Count(src, ":") >= 2 {
		return errors.New("invalid proxy row")
	} else {
		data, e = os.ReadFile(src)
		if e == nil && !json.Valid(data) {
			return errors.New("invalid JSON file")
		}
	}
	if e != nil {
		return e
	}
	if e = saveProfile(dir, name, data); e != nil {
		return e
	}
	if e = putTitle(dir, name, title); e != nil {
		return e
	}
	fmt.Println("Imported", name)
	return nil
}
func displayTitle(link string) string {
	head, fragment, _ := strings.Cut(link, "#")
	title, _ := url.PathUnescape(fragment)
	if u, ok := proxyURL(link); ok && title == "" {
		title = u.Host
	}
	if strings.HasPrefix(head, "vmess://") {
		raw, _ := decode64(strings.TrimPrefix(head, "vmess://"))
		var v struct{ PS string }
		if json.Unmarshal([]byte(raw), &v) == nil && v.PS != "" {
			title = v.PS
		}
	}
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			return -1
		}
		return r
	}, strings.ToValidUTF8(title, "")))
}
func titleFor(dir, id string) string {
	b, _ := os.ReadFile(filepath.Join(dir, id+".title"))
	if len(b) == 0 {
		return id
	}
	return clean(string(b))
}
func putTitle(dir, id, title string) error {
	if title == "" {
		return nil
	}
	f, e := os.CreateTemp(dir, ".title-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.WriteString(title)
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return os.Rename(f.Name(), filepath.Join(dir, id+".title"))
}

package main

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProxyRows(t *testing.T) {
	for _, protocol := range []string{"http", "socks5"} {
		uri, ok := proxyRow("[::1]:8080:user:p@ss:#?%", protocol)
		if !ok || displayTitle(uri) != "[::1]:8080" {
			t.Fatal("title")
		}
		b, e := convert(uri)
		var cfg struct{ Outbounds []obj }
		if e != nil || json.Unmarshal(b, &cfg) != nil || len(cfg.Outbounds) != 1 {
			t.Fatal("config")
		}
		o := cfg.Outbounds[0]
		if o["username"] != "user" || o["password"] != "p@ss:#?%" || o["server"] != "::1" || o["server_port"] != float64(8080) {
			t.Fatal("credentials or endpoint")
		}
		if protocol == "socks5" && (o["type"] != "socks" || o["version"] != "5") || protocol == "http" && o["type"] != "http" {
			t.Fatal("type")
		}
	}
	for _, v := range []string{"http://user:secret@host:0", "socks5://user@host:80", "http://host:99999", "socks5://host:80/path"} {
		if _, e := convert(v); e == nil || strings.Contains(e.Error(), "secret") {
			t.Fatal("invalid proxy")
		}
	}
}
func TestProxySubscription(t *testing.T) {
	const data = "# comment\r\n127.0.0.1:8080:u:p#q\r\nsocks5://u:p@localhost:8000#Local\n"
	for _, body := range []string{data, base64.StdEncoding.EncodeToString([]byte(data))} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(body)) }))
		var header string
		links, e := subscription(server.URL, &header)
		server.Close()
		if e != nil || len(links) != 2 || displayTitle(links[0]) != "127.0.0.1:8080" || displayTitle(links[1]) != "Local" {
			t.Fatal("feed")
		}
		for _, v := range links {
			if _, e := convert(v); e != nil {
				t.Fatal(e)
			}
		}
	}
}

package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strings"
	"time"
)

const uplink = "/etc/linka/uplink.json"

func tunOn() bool { _, e := net.InterfaceByName("linka0"); return e == nil }
func tunnel(action string) error {
	switch action {
	case "status":
		fmt.Println("TUN", tunOn())
		return nil
	case "off":
		if e := command("systemctl", "--no-ask-password", "stop", "linka-tun.service"); e != nil {
			return e
		}
		fmt.Println("Local proxy mode")
		return nil
	case "on":
		if routes, e := loadRoutes(); e == nil {
			for _, r := range routes {
				if r.present() {
					return errors.New("stop virtual IP routes before enabling TUN")
				}
			}
		}
		if tunOn() {
			fmt.Println("TUN active")
			return nil
		}
		pid, _ := exec.Command("systemctl", "--user", "show", "linka.service", "-p", "MainPID", "--value").Output()
		cmd, _ := os.ReadFile("/proc/" + strings.TrimSpace(string(pid)) + "/cmdline")
		if !strings.Contains(string(cmd), uplink) {
			return errors.New("connect a Linka profile first")
		}
		if request("127.0.0.1:17890") == 0 {
			return errors.New("proxy HTTPS test failed")
		}
		if e := command("systemctl", "--no-ask-password", "start", "linka-tun.service"); e != nil {
			return e
		}
		time.Sleep(time.Second)
		if tunOn() && exec.Command("curl", "-4", "--noproxy", "*", "-fsS", "--max-time", "8", "-o", "/dev/null", "https://www.gstatic.com/generate_204").Run() == nil {
			fmt.Println("TUN active")
			return nil
		}
		if e := tunnel("off"); e != nil {
			return e
		}
		return errors.New("TUN health check failed; local mode restored")
	}
	return errors.New("use on, off or status")
}

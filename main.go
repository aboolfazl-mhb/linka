package main

import (
	"app/linka/internal/mesh"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
)

//go:embed maintenance.py
var maintenanceScript string

var validName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,63}$`)

func command(name string, args ...string) error {
	c := exec.Command(name, args...)
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	return c.Run()
}
func main() {
	if len(os.Args) == 2 && os.Args[1] == "private-http" {
		if serveWeb() != nil {
			os.Exit(1)
		}
		return
	}
	if len(os.Args) == 3 && os.Args[1] == "access-meter" {
		var j tcpJob
		if os.Geteuid() != 0 || json.NewDecoder(os.Stdin).Decode(&j) != nil || j.Token == "" || !validName.MatchString(os.Args[2]) {
			os.Exit(1)
		}
		lock, e := os.Open(".")
		if e != nil {
			os.Exit(1)
		}
		if j.watchMeter(os.Args[2], lock) != nil {
			os.Exit(1)
		}
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "access-worker" {
		var j tcpJob
		e := json.NewDecoder(os.Stdin).Decode(&j)
		if e == nil {
			e = j.worker()
		}
		if e != nil {
			fmt.Fprintln(os.Stderr, e)
			os.Exit(1)
		}
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "mesh-worker" {
		os.Setenv("PATH", "/usr/sbin:/usr/bin")
		if e := mesh.Worker(); e != nil {
			fmt.Fprintln(os.Stderr, e)
			os.Exit(1)
		}
		return
	}
	if home, e := os.UserHomeDir(); e == nil {
		os.Setenv("PATH", filepath.Join(home, ".local", "bin")+":"+os.Getenv("PATH"))
	}
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
func run(args []string) error {
	if len(args) > 0 && (args[0] == "--help" || args[0] == "help") {
		fmt.Println("linka maintenance | linka security | linka access list | routing list | mesh help | import NAME FILE|LINK|URL|- | sub list/update/interval/rename/delete | speed | compare A B | mini | doctor | notifications | backup FILE | restore FILE | check-update | version | list | connect NAME | disconnect | smart | manual | test [NAME] | history NAME | tun on/off/status | apps [YYYY-MM-DD] | report day/month/year | find TEXT | stats | status | logs")
		return nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	root := filepath.Join(home, ".config", "linka")
	if len(args) > 0 && (args[0] == "maintenance" || args[0] == "check-update") {
		if args[0] == "check-update" {
			args = []string{"maintenance", "check"}
		}
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		cmd := exec.Command("/usr/bin/python3", append([]string{"-I", "-", exe, version}, args[1:]...)...)
		cmd.Stdin = strings.NewReader(maintenanceScript)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		return cmd.Run()
	}
	if err := os.MkdirAll(filepath.Dir(root), 0700); err != nil {
		return err
	}
	use, err := os.OpenFile(filepath.Join(filepath.Dir(root), ".linka-use.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer use.Close()
	if err = syscall.Flock(int(use.Fd()), syscall.LOCK_SH|syscall.LOCK_NB); err != nil {
		return errors.New("recovery in progress")
	}
	if len(args) > 0 && args[0] == "mesh" {
		return mesh.CLI(root, args[1:])
	}
	profiles := filepath.Join(root, "profiles")
	if e := openStore(profiles); e != nil {
		return e
	}
	defer db.Close()
	if len(args) > 0 {
		switch args[0] {
		case "web":
			return webCLI(profiles, args[1:])
		case "security":
			return securityCLI(args[1:])
		case "access":
			return accessCLI(args[1:])
		case "routing":
			return routingCLI(profiles, args[1:])
		case "apps":
			return appsCLI(args)
		case "ingest":
			return ingest()
		case "find", "report":
			return reports(profiles, args)
		}
	}
	hidden := catalogFor(profiles).Hidden
	if len(args) == 0 {
		engine := "unavailable"
		if out, e := exec.Command("sing-box", "version").Output(); e == nil {
			engine = strings.SplitN(string(out), "\n", 2)[0]
		}
		state := "unknown"
		out, _ := exec.Command("systemctl", "--user", "is-active", "linka.service").Output()
		if s := strings.TrimSpace(string(out)); s != "" {
			state = s
		}
		profile := "-"
		if state == "active" {
			profile = "unknown"
			pid, _ := exec.Command("systemctl", "--user", "show", "linka.service", "-p", "MainPID", "--value").Output()
			cmd, _ := os.ReadFile(filepath.Join("/proc", strings.TrimSpace(string(pid)), "cmdline"))
			for _, arg := range strings.Split(string(cmd), "\x00") {
				if filepath.Dir(arg) == profiles && strings.HasSuffix(arg, ".json") {
					profile = strings.TrimSuffix(filepath.Base(arg), ".json")
				}
			}
		}
		files, e := os.ReadDir(profiles)
		if e != nil && !os.IsNotExist(e) {
			return e
		}
		var names []string
		for _, f := range files {
			if !hidden[strings.TrimSuffix(f.Name(), ".json")] && !f.IsDir() && strings.HasSuffix(f.Name(), ".json") {
				names = append(names, strings.TrimSuffix(f.Name(), ".json"))
			}
		}
		var after []string
		if dashboard(engine, state, profile, names, &after) {
			if len(after) > 0 {
				if err := db.Close(); err != nil {
					return err
				}
				if err := use.Close(); err != nil {
					return err
				}
				return run(after)
			}
			return nil
		}
		fmt.Printf("Linka  v"+version+"  |  VPN & proxy manager\n\n  Engine     %s\n  Service    %s\n  Profile    %s\n  Saved      %d  %s\n\n", engine, state, profile, len(names), strings.Join(names, ", "))
		fmt.Println("  linka mesh help | import NAME FILE|LINK|URL|-     linka list\n  linka connect NAME         linka disconnect\n  linka status               linka logs")
		return nil
	}
	if err = os.MkdirAll(profiles, 0700); err != nil {
		return err
	}
	unitDir := filepath.Join(home, ".config", "systemd", "user")
	switch args[0] {
	case "doctor", "speed", "compare", "mini", "notifications", "version", "backup", "restore", "check-update":
		return toolCLI(profiles, args)
	case "tun":
		if len(args) != 2 {
			return fmt.Errorf("usage: linka tun on|off|status")
		}
		return tunnel(args[1])
	case "stats":
		return printStats(profiles)
	case "meter":
		return meter(profiles)
	case "sub":
		return manage(profiles, args[1:], "")
	case "import":
		if len(args) != 3 || !validName.MatchString(args[1]) {
			return errors.New("usage: linka mesh help | import NAME FILE|LINK|URL|- (name: letters, digits, _ or -)")
		}
		return importSource(profiles, args[1], args[2])
	case "list":
		entries, e := os.ReadDir(profiles)
		if e != nil {
			return e
		}
		for _, f := range entries {
			if !hidden[strings.TrimSuffix(f.Name(), ".json")] && !f.IsDir() && strings.HasSuffix(f.Name(), ".json") {
				id := strings.TrimSuffix(f.Name(), ".json")
				if t := titleFor(profiles, id); t != id {
					fmt.Println(id, " ", t)
				} else {
					fmt.Println(id)
				}
			}
		}
		return nil
	case "test", "history":
		return healthCommand(profiles, args)
	case "smart":
		return startSmart()
	case "manual":
		stopSmart()
		return nil
	case "watch":
		return watch(profiles)
	case "connect", "auto-connect":
		if len(args) != 2 || !validName.MatchString(args[1]) {
			return errors.New("usage: linka connect NAME")
		}
		config := filepath.Join(profiles, args[1]+".json")
		if e := command("sing-box", "check", "-c", config); e != nil {
			return e
		}
		bin, e := exec.LookPath("sing-box")
		if e != nil {
			return e
		}
		bin, e = filepath.Abs(bin)
		if e != nil {
			return e
		}
		if e = os.MkdirAll(unitDir, 0700); e != nil {
			return e
		}
		// systemd performs percent expansion, even within quotes.
		quote := func(s string) string {
			s = strings.ReplaceAll(s, "%", "%%")
			s = strings.ReplaceAll(s, "\\", "\\\\")
			s = strings.ReplaceAll(s, "\"", "\\\"")
			return "\"" + s + "\""
		}
		if args[0] == "connect" {
			stopSmart()
		}
		api, e := prepare(profiles)
		if e != nil {
			return e
		}
		extra := ""
		checks := []string{"check", "-c", config, "-c", api}
		if _, err := os.Stat(uplink); err == nil {
			extra = " -c " + quote(uplink)
			checks = append(checks, "-c", uplink)
		}
		if e = command(bin, checks...); e != nil {
			return e
		}
		exe, e := os.Executable()
		if e != nil {
			return e
		}
		meterUnit := "[Unit]\nDescription=Linka traffic statistics\nPartOf=linka.service\nBindsTo=linka.service\nAfter=linka.service\n[Service]\nExecStart=" + quote(exe) + " meter\nRestart=on-failure\nUMask=0077\n"
		if e = os.WriteFile(filepath.Join(unitDir, "linka-meter.service"), []byte(meterUnit), 0600); e != nil {
			return e
		}
		unit := "[Unit]\nDescription=Linka sing-box connection\nWants=linka-meter.service\n[Service]\nType=exec\nExecStart=" + quote(bin) + " run -c " + quote(config) + " -c " + quote(api) + extra + "\nRestart=no\nUMask=0077\n"
		if e = os.WriteFile(filepath.Join(unitDir, "linka.service"), []byte(unit), 0600); e != nil {
			return e
		}
		if e = command("systemctl", "--user", "daemon-reload"); e != nil {
			return e
		}
		if e = command("systemctl", "--user", "restart", "linka.service"); e != nil {
			return e
		}
		fmt.Println("Started profile", args[1], "(use status/logs to verify; traffic depends on your configuration)")
		return nil
	case "disconnect":
		if tunOn() {
			if e := tunnel("off"); e != nil {
				return e
			}
		}
		stopSmart()
		return command("systemctl", "--user", "stop", "linka.service")
	case "status":
		return command("systemctl", "--user", "status", "linka.service", "--no-pager")
	case "logs":
		return command("journalctl", "--user", "-u", "linka.service", "-n", "50", "--no-pager")
	default:
		return errors.New("unknown command; run linka for help")
	}
}

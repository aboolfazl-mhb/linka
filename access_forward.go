package main

import (
	"bytes"
	"os"
	"os/exec"
)

// Keep Docker's forwarding policy intact. LINKA's earlier nftables chain
// already enforces the per-client destination, quota and isolation rules.
func profileForwardRules(dev, subnet string) [][]string {
	tag := []string{"-m", "comment", "--comment", "linka-profile-" + dev, "-j", "ACCEPT"}
	return [][]string{
		append([]string{"-i", dev, "-o", exitDev(dev), "-s", subnet, "-m", "mark", "--mark", exitTable(dev)}, tag...),
		append([]string{"-i", exitDev(dev), "-o", dev, "-d", subnet, "-m", "conntrack", "--ctstate", "ESTABLISHED,RELATED"}, tag...),
	}
}
func dockerRule(op string, r []string) error {
	return ovRun("", "iptables", append([]string{"-w", "4", op, "DOCKER-USER"}, r...)...)
}
func removeProfileForward(dev string) error {
	subnet := ovRead("exit.forward")
	if subnet == "" {
		return nil
	}
	if _, err := accessPrefix(subnet); err != nil {
		return err
	}
	for _, r := range profileForwardRules(dev, subnet) {
		if dockerRule("-C", r) == nil {
			if err := dockerRule("-D", r); err != nil {
				return err
			}
		}
	}
	return os.Remove("exit.forward")
}
func addProfileForward(dev, subnet string) error {
	rules, err := exec.Command("iptables", "-w", "4", "-S", "FORWARD").Output()
	if err != nil || !bytes.Contains(rules, []byte("-P FORWARD DROP\n")) || !bytes.Contains(rules, []byte("-A FORWARD -j DOCKER-USER\n")) {
		return nil
	}
	if err = ovWrite("exit.forward", subnet); err != nil {
		return err
	}
	for _, r := range profileForwardRules(dev, subnet) {
		if dockerRule("-C", r) == nil {
			continue
		}
		if err = dockerRule("-A", r); err != nil {
			return err
		}
	}
	return nil
}

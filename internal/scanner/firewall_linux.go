//go:build linux

package scanner

import (
	"os/exec"
	"strconv"
	"strings"
)

func runCmd(name string, args ...string) (string, error) {
	out, err := exec.Command(name, args...).Output()
	return string(out), err
}

func unitActive(unit string) bool {
	out, err := runCmd("systemctl", "is-active", unit)
	return err == nil && strings.HasPrefix(strings.TrimSpace(out), "active")
}

func checkFirewall() *FirewallStatus {
	st := &FirewallStatus{Name: "Linux firewall", State: "unknown", Profiles: []FirewallProfile{}, Details: []string{}}
	if path, _ := exec.LookPath("ufw"); path != "" {
		out, err := runCmd("ufw", "status", "verbose")
		if err == nil {
			st.Name = "UFW"
			st.Raw = out
			low := strings.ToLower(out)
			switch {
			case strings.Contains(low, "status: active"):
				st.State = "enabled"
			case strings.Contains(low, "status: inactive"):
				st.State = "disabled"
			}
			for _, line := range strings.Split(out, "\n") {
				if strings.HasPrefix(strings.TrimSpace(line), "Default:") {
					st.Details = append(st.Details, strings.TrimSpace(line))
				}
			}
			return st
		}
		st.Details = append(st.Details, "ufw status requires root")
	}
	if path, _ := exec.LookPath("firewall-cmd"); path != "" {
		out, err := runCmd("firewall-cmd", "--state")
		if err == nil && strings.Contains(strings.ToLower(out), "running") {
			st.Name = "firewalld"
			st.State = "enabled"
			st.Raw = out
			if all, err := runCmd("firewall-cmd", "--list-all"); err == nil {
				st.Raw += all
				for _, line := range strings.Split(all, "\n") {
					t := strings.TrimSpace(line)
					if strings.HasPrefix(t, "target:") || strings.HasPrefix(t, "services:") || strings.HasPrefix(t, "ports:") {
						st.Details = append(st.Details, t)
					}
				}
			}
			return st
		}
	}
	if path, _ := exec.LookPath("nft"); path != "" {
		out, err := runCmd("nft", "list", "ruleset")
		if err == nil {
			st.Name = "nftables"
			st.Raw = out
			if strings.TrimSpace(out) == "" {
				st.State = "disabled"
				st.Details = append(st.Details, "no rules loaded in nftables")
			} else {
				st.State = "enabled"
				st.Details = append(st.Details, "nftables ruleset loaded")
			}
			if unitActive("nftables") {
				st.Details = append(st.Details, "nftables.service: active")
			}
			return st
		}
		st.Details = append(st.Details, "nft list ruleset requires root")
	}
	if path, _ := exec.LookPath("iptables"); path != "" {
		out, err := runCmd("iptables", "-S")
		if err == nil {
			st.Name = "iptables"
			st.Raw = out
			rules := 0
			for _, line := range strings.Split(out, "\n") {
				t := strings.TrimSpace(line)
				if t != "" && !strings.HasPrefix(t, "-P") && !strings.HasPrefix(t, ":") {
					rules++
				}
			}
			if rules == 0 {
				st.State = "disabled"
				st.Details = append(st.Details, "no filter rules loaded (default policies only)")
			} else {
				st.State = "enabled"
				st.Details = append(st.Details, strconv.Itoa(rules)+" iptables rules loaded")
			}
			return st
		}
		st.Details = append(st.Details, "iptables -S requires root")
	}
	for _, unit := range []string{"nftables", "ufw", "firewalld", "iptables"} {
		if unitActive(unit) {
			st.Details = append(st.Details, unit+".service: active")
		}
	}
	if len(st.Details) == 0 {
		st.Error = "no supported firewall manager detected"
	}
	return st
}


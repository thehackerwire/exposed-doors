//go:build darwin

package scanner

import (
	"os/exec"
	"regexp"
	"strings"
)

const socketFilterFW = "/usr/libexec/ApplicationFirewall/socketfilterfw"

var reGlobalState = regexp.MustCompile(`State = (\d)`)
var reStealth = regexp.MustCompile(`stealth mode is (on|off)`)

func checkFirewall() *FirewallStatus {
	st := &FirewallStatus{Name: "macOS Application Firewall", State: "unknown", HasStealth: true, Profiles: []FirewallProfile{}, Details: []string{}}
	if _, err := exec.LookPath(socketFilterFW); err != nil {
		st.Error = "socketfilterfw not found"
		return st
	}
	if out, err := exec.Command(socketFilterFW, "--getglobalstate").Output(); err == nil {
		st.Raw += string(out)
		if m := reGlobalState.FindStringSubmatch(string(out)); m != nil {
			if m[1] == "1" {
				st.State = "enabled"
			} else {
				st.State = "disabled"
			}
		}
	} else {
		st.Error = err.Error()
	}
	if out, err := exec.Command(socketFilterFW, "--getblockall").Output(); err == nil {
		st.BlockAll = strings.Contains(strings.ToLower(string(out)), "enabled")
	}
	if out, err := exec.Command(socketFilterFW, "--getstealthmode").Output(); err == nil {
		if m := reStealth.FindStringSubmatch(strings.ToLower(string(out))); m != nil {
			st.Stealth = m[1] == "on"
		}
	}
	if out, err := exec.Command(socketFilterFW, "--listapps").Output(); err == nil {
		st.AllowedApps = strings.Count(string(out), "(Allow incoming connections)")
		st.BlockedApps = strings.Count(string(out), "(Block incoming connections)")
	}
	if out, err := exec.Command("pfctl", "-s", "info").Output(); err == nil {
		if strings.Contains(string(out), "Status: Enabled") {
			st.Details = append(st.Details, "PF packet filter: enabled")
		} else {
			st.Details = append(st.Details, "PF packet filter: disabled")
		}
	} else {
		st.Details = append(st.Details, "PF packet filter: status requires root")
	}
	if st.BlockAll {
		st.Details = append(st.Details, "Block all incoming connections is ON")
	}
	return st
}

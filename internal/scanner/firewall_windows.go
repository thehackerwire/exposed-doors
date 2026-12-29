//go:build windows

package scanner

import (
	"encoding/json"
	"os/exec"
	"strings"
	"syscall"
)

// prepare hides the console window for child processes spawned from the GUI.
func prepare(c *exec.Cmd) *exec.Cmd {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return c
}

type winProfile struct {
	Name    string `json:"Name"`
	Enabled bool   `json:"Enabled"`
	Inbound string `json:"Inbound"`
}

func checkFirewall() *FirewallStatus {
	st := &FirewallStatus{Name: "Windows Defender Firewall", State: "unknown", Profiles: []FirewallProfile{}, Details: []string{}}
	script := `$ErrorActionPreference='SilentlyContinue';[Console]::OutputEncoding=[Text.Encoding]::UTF8;` +
		`'PROFILES=' + (ConvertTo-Json -Compress -InputObject @(Get-NetFirewallProfile | ForEach-Object { @{Name=$_.Name;Enabled=$_.Enabled;Inbound=[string]$_.DefaultInboundAction} }));` +
		`'PRODUCTS=' + (ConvertTo-Json -Compress -InputObject @(Get-CimInstance -Namespace root/SecurityCenter2 -ClassName FirewallProduct | ForEach-Object { $_.displayName }))`
	out, err := prepare(exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", script)).Output()
	if err != nil {
		st.Error = err.Error()
		return netshFirewall(st)
	}
	on, total := 0, 0
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "PROFILES="):
			var profiles []winProfile
			if json.Unmarshal([]byte(strings.TrimPrefix(line, "PROFILES=")), &profiles) != nil {
				continue
			}
			for _, p := range profiles {
				total++
				if p.Enabled {
					on++
				}
				st.Profiles = append(st.Profiles, FirewallProfile{Name: p.Name, State: map[bool]string{true: "on", false: "off"}[p.Enabled], Policy: "inbound " + strings.ToLower(p.Inbound), Enabled: p.Enabled})
			}
		case strings.HasPrefix(line, "PRODUCTS="):
			var products []string
			if json.Unmarshal([]byte(strings.TrimPrefix(line, "PRODUCTS=")), &products) == nil {
				for _, p := range products {
					if strings.EqualFold(p, "Windows Firewall") || strings.EqualFold(p, "Windows Defender Firewall") {
						continue
					}
					st.Details = append(st.Details, "Third-party firewall registered: "+p)
				}
			}
		}
	}
	if total == 0 {
		st.Error = "no firewall profiles returned"
		return netshFirewall(st)
	}
	switch on {
	case total:
		st.State = "enabled"
	case 0:
		st.State = "disabled"
	default:
		st.State = "disabled"
		st.Details = append(st.Details, "Some firewall profiles are turned off")
	}
	st.Raw = string(out)
	return st
}

func netshFirewall(st *FirewallStatus) *FirewallStatus {
	out, err := prepare(exec.Command("netsh", "advfirewall", "show", "allprofiles", "state")).Output()
	if err != nil {
		return st
	}
	st.Raw += string(out)
	current := ""
	on, total := 0, 0
	for _, line := range strings.Split(string(out), "\n") {
		t := strings.TrimSpace(line)
		if strings.HasSuffix(t, "Profile Settings:") {
			current = strings.TrimSuffix(t, " Profile Settings:")
			continue
		}
		if current != "" && strings.HasPrefix(t, "State") {
			f := strings.Fields(t)
			if len(f) >= 2 {
				enabled := strings.EqualFold(f[len(f)-1], "ON")
				if enabled {
					on++
				}
				total++
				st.Profiles = append(st.Profiles, FirewallProfile{Name: current, State: strings.ToLower(f[len(f)-1]), Enabled: enabled})
				current = ""
			}
		}
	}
	if total > 0 {
		if on == total {
			st.State = "enabled"
		} else {
			st.State = "disabled"
		}
	}
	return st
}

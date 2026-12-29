//go:build linux

package scanner

import (
	"errors"
	"os"
	"strings"
)

func checkShares() ([]Share, error) {
	shares := []Share{}
	var errs []string
	if b, err := os.ReadFile("/etc/exports"); err == nil {
		for _, line := range strings.Split(string(b), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			fields := strings.Fields(line)
			path := fields[0]
			ro := false
			for _, opt := range strings.Split(line, ",") {
				if strings.TrimSpace(opt) == "ro" {
					ro = true
				}
			}
			shares = append(shares, Share{Name: path, Path: path, Protocol: "nfs", Enabled: unitActive("nfs-server"), ReadOnly: ro,
				Note: strings.Join(fields[1:], " ")})
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		errs = append(errs, "/etc/exports: "+err.Error())
	}
	smbRunning := unitActive("smbd") || unitActive("smb")
	if b, err := os.ReadFile("/etc/samba/smb.conf"); err == nil {
		section, path := "", ""
		flush := func() {
			if section == "" || section == "global" || section == "printers" || section == "print$" {
				return
			}
			s := Share{Name: section, Path: path, Protocol: "smb", Enabled: smbRunning}
			if section == "homes" {
				s.Path = "home directories"
			}
			shares = append(shares, s)
		}
		for _, raw := range strings.Split(string(b), "\n") {
			t := strings.TrimSpace(raw)
			if t == "" || strings.HasPrefix(t, "#") || strings.HasPrefix(t, ";") {
				continue
			}
			if strings.HasPrefix(t, "[") && strings.HasSuffix(t, "]") {
				flush()
				section, path = t[1:len(t)-1], ""
				continue
			}
			if strings.HasPrefix(t, "path") && strings.Contains(t, "=") {
				path = strings.TrimSpace(t[strings.Index(t, "=")+1:])
			}
		}
		flush()
	} else if !errors.Is(err, os.ErrNotExist) {
		errs = append(errs, "smb.conf: "+err.Error())
	}
	var err error
	if len(errs) > 0 {
		err = errors.New(strings.Join(errs, "; "))
	}
	return shares, err
}

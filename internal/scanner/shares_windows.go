//go:build windows

package scanner

import (
	"os/exec"
	"strings"
)

func checkShares() ([]Share, error) {
	out, err := prepare(exec.Command("net", "share")).Output()
	if err != nil {
		return nil, err
	}
	shares := []Share{}
	inTable := false
	for _, raw := range strings.Split(string(out), "\n") {
		t := strings.TrimSpace(raw)
		if strings.HasPrefix(t, "-----") {
			inTable = true
			continue
		}
		if !inTable || t == "" {
			continue
		}
		if strings.HasPrefix(t, "The command completed") {
			break
		}
		f := strings.Fields(t)
		if len(f) == 0 {
			continue
		}
		s := Share{Name: f[0], Protocol: "smb", Enabled: true, Default: strings.HasSuffix(f[0], "$")}
		if len(f) > 1 {
			s.Path = f[1]
		}
		if len(f) > 2 {
			s.Note = strings.Join(f[2:], " ")
		}
		shares = append(shares, s)
	}
	return shares, nil
}

//go:build darwin

package scanner

import (
	"os/exec"
	"strings"
)

func splitKV(line string) (string, string, bool) {
	idx := strings.Index(line, ":")
	if idx <= 0 {
		return "", "", false
	}
	return strings.TrimSpace(line[:idx]), strings.TrimSpace(line[idx+1:]), true
}

func checkShares() ([]Share, error) {
	out, err := exec.Command("sharing", "-l").Output()
	if err != nil {
		return nil, err
	}
	shares := []Share{}
	var cur *Share
	enabled := map[string]bool{}
	guest := map[string]bool{}
	readonly := map[string]bool{}
	protoOrder := []string{}
	curProto := ""
	flush := func() {
		if cur == nil {
			return
		}
		any := false
		for _, p := range protoOrder {
			if enabled[p] {
				shares = append(shares, Share{Name: cur.Name, Path: cur.Path, Protocol: p, Enabled: true, Guest: guest[p], ReadOnly: readonly[p]})
				any = true
			}
		}
		if !any && len(protoOrder) > 0 {
			p := protoOrder[0]
			shares = append(shares, Share{Name: cur.Name, Path: cur.Path, Protocol: p, Enabled: false, Guest: guest[p], ReadOnly: readonly[p]})
		}
	}
	for _, raw := range strings.Split(string(out), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "List of") {
			continue
		}
		if line == "}" {
			curProto = ""
			continue
		}
		key, val, ok := splitKV(line)
		if !ok {
			continue
		}
		switch {
		case key == "name" && curProto == "":
			flush()
			cur = &Share{Name: val}
			enabled = map[string]bool{}
			guest = map[string]bool{}
			readonly = map[string]bool{}
			protoOrder = []string{}
		case cur == nil:
			continue
		case key == "path":
			cur.Path = val
		case val == "{":
			curProto = key
			protoOrder = append(protoOrder, key)
		case curProto != "":
			switch key {
			case "shared":
				enabled[curProto] = val == "1"
			case "guest access":
				guest[curProto] = val == "1"
			case "read-only":
				readonly[curProto] = val == "1"
			case "name":
				if cur.Name == "" {
					cur.Name = val
				}
			}
		}
	}
	flush()
	return shares, nil
}

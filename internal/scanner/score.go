package scanner

import (
	"fmt"
	"strings"
)

type sensitiveService struct {
	name     string
	severity string
}

var sensitiveTCP = map[uint32]sensitiveService{
	23:     {"Telnet", "critical"},
	512:    {"rlogin", "critical"},
	513:    {"rsh", "critical"},
	514:    {"rshell", "critical"},
	873:    {"rsync", "high"},
	161:    {"SNMP", "high"},
	2375:   {"Docker API (unauthenticated)", "critical"},
	2379:   {"etcd", "high"},
	3306:   {"MySQL", "high"},
	3389:   {"RDP", "medium"},
	445:    {"SMB", "medium"},
	139:    {"NetBIOS session", "medium"},
	5432:   {"PostgreSQL", "high"},
	5900:   {"VNC", "high"},
	5984:   {"CouchDB", "high"},
	5985:   {"WinRM", "high"},
	5986:   {"WinRM over TLS", "medium"},
	6379:   {"Redis", "high"},
	6443:   {"Kubernetes API", "high"},
	9100:   {"Raw printer port", "medium"},
	9200:   {"Elasticsearch", "high"},
	11211: {"Memcached", "high"},
	15672: {"RabbitMQ management", "medium"},
	27017: {"MongoDB", "high"},
}

var sensitiveUDP = map[uint32]sensitiveService{
	69:  {"TFTP", "high"},
	161: {"SNMP", "high"},
}

var devServerPorts = map[uint32]bool{3000: true, 8000: true, 8080: true, 8081: true, 8888: true}

func analyse(r *Report) {
	score := 0
	add := func(sev, title, detail string) {
		r.Findings = append(r.Findings, Finding{Severity: sev, Title: title, Detail: detail})
	}

	if r.Firewall != nil {
		switch r.Firewall.State {
		case "disabled":
			score += 35
			add("critical", "Firewall is disabled", fmt.Sprintf("%s is turned off, so every listening service is reachable from the network.", r.Firewall.Name))
		case "unknown":
			score += 5
			add("medium", "Firewall state could not be verified", "Run an elevated scan to read the firewall configuration.")
		case "enabled":
			if r.Firewall.HasStealth && !r.Firewall.Stealth {
				score += 3
				add("low", "Stealth mode is off", "The host answers pings and port probes from the network. Enable stealth mode to drop unsolicited probes.")
			}
		}
	}

	type portKey struct {
		proto string
		port  uint32
	}
	groups := map[portKey][]Listener{}
	for _, l := range r.Listeners {
		if l.Exposure != "loopback" {
			k := portKey{l.Proto, l.Port}
			groups[k] = append(groups[k], l)
		}
	}
	portScore := 0
	portFindings := 0
	for k, ls := range groups {
		pts := 6
		sev := "medium"
		title := fmt.Sprintf("%s listening on %s", ls[0].Process, endpoint(ls[0]))
		detail := fmt.Sprintf("%d listener(s) bound to a non-loopback address.", len(ls))
		if ls[0].Service != "" {
			title = fmt.Sprintf("%s (%s) listening on %s", ls[0].Process, ls[0].Service, endpoint(ls[0]))
		}
		if k.port < 1024 {
			pts += 4
			sev = "high"
		}
		var svc sensitiveService
		if k.proto == "tcp" {
			svc = sensitiveTCP[k.port]
		} else if k.proto == "udp" {
			svc = sensitiveUDP[k.port]
		}
		if svc.name != "" {
			pts += 10
			sev = svc.severity
			detail = fmt.Sprintf("%s is a sensitive service. Restrict it to localhost or protect it with the firewall.", svc.name)
		} else if k.proto == "tcp" && devServerPorts[k.port] {
			sev = "low"
			detail = "Development servers bound to all interfaces are a common accidental exposure."
		}
		portScore += pts
		if portFindings < 12 {
			add(sev, title, detail)
		}
		portFindings++
	}
	if portFindings > 12 {
		rest := portFindings - 12
		add("info", fmt.Sprintf("%d more exposed port(s)", rest), fmt.Sprintf("%d additional listening ports are reachable from the network; see the Listening Ports table.", rest))
	}
	if portScore > 40 {
		portScore = 40
	}
	score += portScore

	shareScore := 0
	for _, s := range r.Shares {
		if !s.Enabled {
			continue
		}
		shareScore += 8
		if s.Guest {
			shareScore += 4
			add("high", fmt.Sprintf("Share \"%s\" allows guest access", s.Name), fmt.Sprintf("%s is shared over %s without requiring an account.", s.Path, strings.ToUpper(s.Protocol)))
		} else if !s.Default {
			add("low", fmt.Sprintf("Share \"%s\" is enabled", s.Name), fmt.Sprintf("%s is shared over %s.", s.Path, strings.ToUpper(s.Protocol)))
		}
	}
	if shareScore > 24 {
		shareScore = 24
	}
	score += shareScore

	if len(r.UPnP) > 0 {
		score += 10
		add("medium", "UPnP devices discovered on the network", fmt.Sprintf("%d device(s) answered SSDP discovery. UPnP lets applications open router ports automatically.", len(r.UPnP)))
		for i, d := range r.UPnP {
			if i >= 5 {
				break
			}
			add("info", "UPnP: "+describeUPnP(d), d.Location)
		}
	}

	if !r.Elevated && !r.Host.IsAdmin {
		add("info", "Running without elevated privileges", "Listeners owned by other users and some firewall details are hidden. Use \"Rescan as administrator\" for full visibility.")
	}
	if r.TCPSystemCount > r.TCPAttributed {
		add("medium", "Process attribution incomplete", fmt.Sprintf("The system reports %d listening TCP sockets but only %d could be mapped to a process. An elevated scan will attribute the rest.", r.TCPSystemCount, r.TCPAttributed))
	}

	if score > 100 {
		score = 100
	}
	r.Exposure = score
	r.Grade = grade(score)
}

func grade(score int) string {
	switch {
	case score < 10:
		return "LOCKED"
	case score < 30:
		return "LOW"
	case score < 55:
		return "MODERATE"
	case score < 75:
		return "HIGH"
	default:
		return "CRITICAL"
	}
}

func (r *Report) EnabledShares() int {
	n := 0
	for _, s := range r.Shares {
		if s.Enabled {
			n++
		}
	}
	return n
}

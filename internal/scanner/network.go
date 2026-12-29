package scanner

import (
	"fmt"
	"net"
	"sort"
	"strconv"
	"strings"

	gnet "github.com/shirou/gopsutil/v3/net"
)

func classifyAddr(ip string) string {
	if ip == "" {
		return "unknown"
	}
	if ip == "*" || ip == "0.0.0.0" || ip == "::" || ip == "[::]" {
		return "wildcard"
	}
	parsed := net.ParseIP(strings.Trim(ip, "[]"))
	if parsed == nil {
		if strings.HasPrefix(ip, "*") || strings.HasPrefix(ip, "0.0.0.0") {
			return "wildcard"
		}
		return "unknown"
	}
	switch {
	case parsed.IsLoopback():
		return "loopback"
	case parsed.IsUnspecified():
		return "wildcard"
	case parsed.IsLinkLocalUnicast():
		return "link-local"
	case parsed.IsMulticast():
		return "multicast"
	default:
		return "network"
	}
}

func (s *Scanner) collectInterfaces(r *Report) error {
	ifaces, err := net.Interfaces()
	if err != nil {
		return err
	}
	for i := range ifaces {
		ifi := &ifaces[i]
		ii := InterfaceInfo{Name: ifi.Name, MAC: ifi.HardwareAddr.String(), Up: ifi.Flags&net.FlagUp != 0,
			Loopback: ifi.Flags&net.FlagLoopback != 0, IPs: []string{}}
		if ii.MAC == "" {
			ii.MAC = "-"
		}
		addrs, err := ifi.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			var ip net.IP
			switch v := a.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			if ip == nil {
				continue
			}
			if ip.IsLinkLocalUnicast() && ip.To4() == nil {
				continue
			}
			ii.IPs = append(ii.IPs, ip.String())
		}
		if len(ii.IPs) == 0 {
			continue
		}
		r.Interfaces = append(r.Interfaces, ii)
	}
	sort.SliceStable(r.Interfaces, func(i, j int) bool {
		if r.Interfaces[i].Loopback != r.Interfaces[j].Loopback {
			return r.Interfaces[j].Loopback
		}
		return r.Interfaces[i].Name < r.Interfaces[j].Name
	})
	return nil
}

func (s *Scanner) collectListeners(r *Report) {
	ctx := s.ctx
	conns, err := gnet.ConnectionsWithContext(ctx, "inet")
	if err != nil {
		s.addError(r, "ports: "+err.Error())
		return
	}
	seen := map[string]bool{}
	tcpCount := 0
	for _, c := range conns {
		if c.Status != "LISTEN" {
			continue
		}
		ip := c.Laddr.IP
		isV6 := strings.Contains(ip, ":")
		proto := "tcp"
		switch c.Type {
		case 2:
			proto = "udp"
		case 1:
			proto = "tcp"
		default:
			proto = fmt.Sprintf("sock%d", c.Type)
		}
		key := fmt.Sprintf("%s/%s/%d/%d", proto, ip, c.Laddr.Port, c.Pid)
		if seen[key] {
			continue
		}
		seen[key] = true
		if proto == "tcp" {
			tcpCount++
		}
		if isV6 && !s.Options.IncludeIPv6 {
			continue
		}
		exposure := classifyAddr(ip)
		if exposure == "loopback" && !s.Options.IncludeLoopback {
			r.HiddenLoopback++
			continue
		}
		if c.Pid == 0 && !s.Options.IncludeKernel {
			continue
		}

		li := Listener{Proto: proto, Addr: ip, Port: c.Laddr.Port, PID: c.Pid, Exposure: exposure, Service: serviceName(proto, c.Laddr.Port)}
		if c.Pid == 0 {
			li.Process = "-"
			li.Note = "kernel / unowned socket"
		} else {
			p := s.lookupProcess(c.Pid)
			li.Process = p.Name
			li.Path = p.Exe
			li.Cmdline = p.Cmdline
			li.User = p.User
			if p.Name == fmt.Sprintf("pid %d", c.Pid) {
				li.Note = "process details unavailable (run elevated)"
			}
		}
		if exposure == "loopback" {
			r.LoopbackCount++
		} else {
			r.ExposedCount++
		}
		r.Listeners = append(r.Listeners, li)
	}
	r.TCPAttributed = tcpCount
	r.TCPSystemCount = systemTCPListenCount()
	sort.SliceStable(r.Listeners, func(i, j int) bool {
		a, b := r.Listeners[i], r.Listeners[j]
		if a.Exposure == "loopback" && b.Exposure != "loopback" {
			return false
		}
		if b.Exposure == "loopback" && a.Exposure != "loopback" {
			return true
		}
		if a.Port != b.Port {
			return a.Port < b.Port
		}
		return a.Proto < b.Proto
	})
}

var serviceNames = map[uint32]string{
	21: "FTP", 22: "SSH", 23: "Telnet", 25: "SMTP", 53: "DNS", 69: "TFTP", 80: "HTTP", 110: "POP3",
	111: "RPC bind", 119: "NNTP", 123: "NTP", 135: "MSRPC", 137: "NetBIOS NS", 138: "NetBIOS DG", 139: "NetBIOS",
	143: "IMAP", 161: "SNMP", 162: "SNMP trap", 389: "LDAP", 443: "HTTPS", 445: "SMB", 465: "SMTPS",
	513: "rlogin", 514: "syslog", 515: "IPP", 548: "AFP", 554: "RTSP", 587: "Submission", 631: "IPP/CUPS",
	636: "LDAPS", 873: "rsync", 902: "VMware", 912: "VMware", 993: "IMAPS", 995: "POP3S", 1080: "SOCKS",
	1194: "OpenVPN", 1337: "Alt HTTP", 1433: "MSSQL", 1521: "Oracle", 1883: "MQTT", 2049: "NFS", 2375: "Docker API",
	2376: "Docker TLS", 2379: "etcd", 3000: "Node.js", 3128: "Squid", 3306: "MySQL", 3389: "RDP", 4040: "Alt HTTP",
	4443: "Alt HTTPS", 5353: "mDNS", 5432: "PostgreSQL", 5000: "AirPlay/Alt HTTP", 5601: "Kibana", 5672: "AMQP",
	5900: "VNC", 5984: "CouchDB", 5985: "WinRM", 5986: "WinRM TLS", 6379: "Redis", 6443: "Kubernetes API",
	6667: "IRC", 8000: "Dev server", 8008: "Alt HTTP", 8080: "HTTP proxy", 8081: "Alt HTTP", 8088: "Alt HTTP",
	8443: "Alt HTTPS", 8888: "Alt HTTP", 9000: "PHP-FPM", 9090: "Prometheus", 9092: "Kafka", 9100: "Printer",
	9200: "Elasticsearch", 9300: "ES transport", 9418: "KTorrent", 11211: "Memcached", 27017: "MongoDB",
	50070: "Hadoop", 61616: "ActiveMQ",
}

var udpNames = map[uint32]string{
	53: "DNS", 67: "DHCP", 68: "DHCP", 69: "TFTP", 123: "NTP", 137: "NetBIOS NS", 138: "NetBIOS DG",
	161: "SNMP", 162: "SNMP trap", 500: "IKE", 514: "syslog", 1194: "OpenVPN", 1900: "SSDP", 4500: "IKE NAT",
	5353: "mDNS", 5355: "LLMNR", 11211: "Memcached",
}

func serviceName(proto string, port uint32) string {
	var m map[uint32]string
	switch proto {
	case "tcp":
		m = serviceNames
	case "udp":
		m = udpNames
	default:
		m = serviceNames
	}
	if n, ok := m[port]; ok {
		return n
	}
	return ""
}

// endpoint renders "addr:port" in the compact form used by the report.
func endpoint(l Listener) string {
	addr := l.Addr
	if addr == "" {
		addr = "*"
	}
	if strings.Contains(addr, ":") {
		return "[" + addr + "]:" + strconv.Itoa(int(l.Port))
	}
	return addr + ":" + strconv.Itoa(int(l.Port))
}

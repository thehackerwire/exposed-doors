package scanner

import (
	"context"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
)

const ssdpMessage = "M-SEARCH * HTTP/1.1\r\nHost: 239.255.255.250:1900\r\nMan: \"ssdp:discover\"\r\nMX: 1\r\nST: ssdp:all\r\n\r\n"

var reFriendlyName = regexp.MustCompile(`(?s)<friendlyName>(.*?)</friendlyName>`)

func ssdpTargets() []*net.UDPAddr {
	targets := []*net.UDPAddr{{IP: net.ParseIP("239.255.255.250"), Port: 1900}}
	ifaces, err := net.Interfaces()
	if err != nil {
		return targets
	}
	seen := map[string]bool{}
	for _, ifi := range ifaces {
		if ifi.Flags&net.FlagUp == 0 || ifi.Flags&net.FlagLoopback != 0 || ifi.Flags&net.FlagBroadcast == 0 {
			continue
		}
		addrs, err := ifi.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			ipn, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ip4 := ipn.IP.To4()
			mask := ipn.Mask
			if ip4 == nil || len(mask) != 4 {
				continue
			}
			b := make(net.IP, 4)
			for i := range b {
				b[i] = ip4[i] | ^mask[i]
			}
			if seen[b.String()] {
				continue
			}
			seen[b.String()] = true
			targets = append(targets, &net.UDPAddr{IP: b, Port: 1900})
		}
	}
	return targets
}

func parseSSDP(resp string, from string) (UPnPDevice, bool) {
	dev := UPnPDevice{From: from}
	for _, line := range strings.Split(resp, "\n") {
		idx := strings.Index(line, ":")
		if idx <= 0 {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(line[:idx]))
		val := strings.TrimSpace(line[idx+1:])
		switch key {
		case "usn":
			dev.USN = val
		case "st":
			dev.ST = val
		case "location":
			dev.Location = val
		case "server":
			dev.Server = val
		}
	}
	if dev.USN == "" {
		dev.USN = dev.Location
	}
	if dev.USN == "" {
		return dev, false
	}
	return dev, true
}

func fetchFriendlyName(ctx context.Context, location string, timeout time.Duration) string {
	if location == "" {
		return ""
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, location, nil)
	if err != nil {
		return ""
	}
	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	if err != nil {
		return ""
	}
	if m := reFriendlyName.FindSubmatch(body); m != nil {
		return html.UnescapeString(strings.TrimSpace(string(m[1])))
	}
	return ""
}

func discoverUPnP(ctx context.Context, timeoutMs int) ([]UPnPDevice, error) {
	if timeoutMs <= 0 {
		timeoutMs = 2500
	}
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4zero, Port: 0})
	if err != nil {
		return []UPnPDevice{}, err
	}
	defer conn.Close()

	targets := ssdpTargets()
	for _, t := range targets {
		_, _ = conn.WriteToUDP([]byte(ssdpMessage), t)
	}

	deadline := time.Now().Add(time.Duration(timeoutMs) * time.Millisecond)
	_ = conn.SetReadDeadline(deadline)
	devices := map[string]UPnPDevice{}
	var mu sync.Mutex
	buf := make([]byte, 65507)
	for {
		n, from, err := conn.ReadFromUDP(buf)
		if err != nil {
			break
		}
		dev, ok := parseSSDP(string(buf[:n]), from.IP.String())
		if !ok {
			continue
		}
		mu.Lock()
		if _, exists := devices[dev.USN]; !exists {
			devices[dev.USN] = dev
		}
		mu.Unlock()
	}

	var wg sync.WaitGroup
	sem := make(chan struct{}, 8)
	for key, dev := range devices {
		if dev.Location == "" {
			continue
		}
		wg.Add(1)
		go func(key string, dev UPnPDevice) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			if ctx.Err() != nil {
				return
			}
			if name := fetchFriendlyName(ctx, dev.Location, 1500*time.Millisecond); name != "" {
				mu.Lock()
				d := devices[key]
				d.FriendlyName = name
				devices[key] = d
				mu.Unlock()
			}
		}(key, dev)
	}
	wg.Wait()

	out := make([]UPnPDevice, 0, len(devices))
	for _, d := range devices {
		out = append(out, d)
	}
	return out, nil
}

func describeUPnP(d UPnPDevice) string {
	if d.FriendlyName != "" {
		return fmt.Sprintf("%s (%s)", d.FriendlyName, d.From)
	}
	return fmt.Sprintf("%s (%s)", d.USN, d.From)
}

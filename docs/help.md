# Exposed Doors — Help & Reference

**Exposed Doors** answers one question: *what does this machine expose?* Every listening port is a door. The tool maps those doors, names the process behind each one, checks the firewall, lists file shares and UPnP devices, and scores how open the host is.

It ships as a **desktop application** (macOS, Linux, Windows) and the **same binary doubles as a CLI** for scripts, CI and SSH sessions. It reads local system tables only, makes no outbound connections and uploads nothing.

- Project: <https://github.com/thehackerwire/exposed-doors>
- Website: <https://thehackerwire.com>
- Licence: MIT

---

## Contents

1. [Quick start](#1-quick-start)
2. [Running the desktop app](#2-running-the-desktop-app)
3. [Scanning](#3-scanning)
4. [Supported data and where it comes from](#4-supported-data-and-where-it-comes-from)
5. [Port and service knowledge base](#5-port-and-service-knowledge-base)
6. [Exposure score model](#6-exposure-score-model)
7. [Findings reference](#7-findings-reference)
8. [Reports, export and clipboard](#8-reports-export-and-clipboard)
9. [Settings and data files](#9-settings-and-data-files)
10. [CLI reference](#10-cli-reference)
11. [Privacy and security](#11-privacy-and-security)
12. [Troubleshooting](#12-troubleshooting)
13. [Building and developing](#13-building-and-developing)
14. [FAQ](#14-faq)

---

## 1. Quick start

### UI + CLI (recommended)

Install with Go 1.26+ (no Node.js, Wails, or WebKit needed):

```bash
go install github.com/thehackerwire/exposed-doors@latest
```

Launch the graphical UI in your browser:

```bash
exposed-doors
```

Or run the CLI directly:

```bash
exposed-doors --scan                      # text report on stdout
exposed-doors --scan -format json         # machine-readable
exposed-doors --scan -format html -out report.html
exposed-doors --scan -q -format csv >> audit.csv   # append to a file, no progress noise
```

To build the optional standalone native desktop window instead, run `wails build` (see [section 13](#13-building-and-developing)) and open the app from `build/bin/`.

---

## 2. Running the desktop app

### System requirements

| Platform | Requirement |
|---|---|
| macOS | 10.13 or newer. Built from source with Xcode Command Line Tools (Apple Silicon and Intel both supported; use `-platform darwin/universal` for a universal bundle). |
| Linux | Any modern distribution with WebKitGTK 4.0 (Debian/Ubuntu: `libgtk-3-dev libwebkit2gtk-4.0-dev`; Fedora: `gtk3-devel webkit2gtk4.0-devel`), glibc. Built from source with Wails. |
| Windows | Windows 10 or 11 with the WebView2 runtime (pre-installed on current Windows 10/11; otherwise install it from Microsoft). Built from source with Wails. |

Disk footprint is roughly 15-25 MB. Memory use is that of the system webview.

### First launch notes

- **macOS — Local Network permission.** The first time UPnP/SSDP discovery runs, macOS asks *"Allow exposed-doors to find devices on local networks?"*. This is the standard privacy prompt for anything that talks to the LAN. **Allow** to get UPnP device discovery; **Don't Allow** is fine too, the rest of the audit works and the UPnP section simply stays empty. You can change the answer later in *System Settings > Privacy & Security > Local Network*.

### Window layout

```
┌──────────────────────────────────────────────────────────────────────────┐
│ Menu  Home  About  Export  Light/Dark        Audit Ports Firewall ...   │  Toolbar
├───────────────┬──────────────────────────────────────────────────────────┤
│ ▼ host        │ Report           Search: [___________]   ▲  ▼  ✕       │
│   Summary     │ ┌──────────────────────────────────────────────────────┐ │
│ ▼ Network     │ │  EXPOSED DOORS (banner)                            │ │
│   Interfaces  │ │  ✔ Audit completed · host · OS · user · IPs         │ │
│   Listening.. │ │  ⚠ Limited visibility ... [Rescan as administrator]  │ │
│ ▼ Security    │ │  Exposure Score ...                                 │ │
│   Firewall    │ │  ...report sections...                              │ │
│   File Shares │ └──────────────────────────────────────────────────────┘ │
│ ▼ Detection   │                                                          │
│   UPnP / SSDP │                                                          │
│   Findings    │                                                          │
│   Events      │                                                          │
├───────────────┴──────────────────────────────────────────────────────────┤
│ ▸ Console / Logs                                                      clear │
├──────────────────────────────────────────────────────────────────────────┤
│ hostname                         browser preview  v1.0.0 · darwin/arm64 │  Status bar
└──────────────────────────────────────────────────────────────────────────┘
```

The window opens at 1200 x 840 (minimum 960 x 640). Its size and maximised state are remembered between launches.

### Toolbar reference

| Button | What it does |
|---|---|
| **Menu** | Copy summary, copy full text report, open the website or the GitHub repository |
| **Home** | Scroll the report back to the top |
| **About** | Version, feature summary, links |
| **Export** | Save the current report as JSON, CSV, HTML or TXT (a save dialog opens; the last folder used is remembered) |
| **Light / Dark** | Switch the colour theme (remembered) |
| **Audit** (`F5`) | Run a new scan with the current options |
| **Ports**, **Firewall**, **Shares**, **UPnP** | Jump straight to that report section |
| **Admin** | Rescan with administrator rights (see [Elevated scans](#elevated-scans)) |
| **Settings** | Open the settings dialog |

### Navigation tree

The tree on the left mirrors the report. Clicking an item scrolls the report to that section and highlights the item. Groups (Network, Security, Detection) fold and unfold. **Events** toggles the Console / Logs panel.

### Report header

- **Search** (`Cmd`/`Ctrl` + `F`) filters the listening-ports table as you type; matching rows stay, the rest are hidden. Clear the box to restore the full table.
- **▲ / ▼** scroll to the top / bottom of the report.
- **✕** clears the current report (it is also removed from disk, so the next launch starts fresh and runs a new scan).

### Report sections

| Section | Content |
|---|---|
| Banner and header | Audit status, duration, timestamp, hostname, OS, uptime, user, IP addresses |
| Visibility notice | Shown when the scan ran without administrator rights or some sockets could not be attributed, with a **Rescan as administrator** button |
| Exposure Score | Score, grade, counts of exposed and loopback listeners, firewall state, shares, UPnP devices, findings by severity, score basis |
| Operating System | ASCII bars for CPU, memory and the root volume, kernel string |
| Network Interfaces | Name, MAC, addresses, up/down, loopback flag |
| Listening Ports | Sortable table; click a row to expand the full executable path and command line |
| Firewall | Product, state, stealth mode, block-all, application rules, per-profile state and raw details |
| File Shares | Protocol, path, name, enabled, access (guest / authenticated), read-only flag |
| UPnP / SSDP Devices | Device type, friendly name, location URL, answering address |
| Findings | Severity-coded list with a one-line title and a remediation hint |
| Footer | Version, link to the source, link to the website |

### Keyboard shortcuts

| Key | Action |
|---|---|
| `F5` | Run a scan |
| `Cmd`/`Ctrl` + `F` | Focus the report search box |
| `Esc` | Close the open dialog |
| Click column header | Sort the ports table by that column (click again to reverse) |
| Click a port row | Toggle the row's path / command line detail |

### Dialogs

**Settings** — see [section 9](#9-settings-and-data-files) for every field.

**About** — version, a short description, the feature list, links to thehackerwire.com and the repository, licence.

**Rescan as administrator** — explains what an elevated scan does before asking the operating system for credentials.

### Themes

Two themes are built in: **Dark** (charcoal panels, blue accents) and **Light** (white panels, same layout). Switch with the toolbar button; the choice is saved and restored on the next launch.

### Auto-refresh

Settings > Auto-refresh can re-run the scan every 15 s, 30 s, 1 min or 5 min. Refresh is skipped while a scan is already running and while the window is hidden (minimised or on another desktop), so the app does not burn CPU in the background.

### Console / Logs panel

Every scan, export, settings change and warning is timestamped here. Open it with **Events** in the tree or **Menu > Toggle console**; the **clear** button empties the view. Up to 400 lines are kept. The panel's open/closed state is remembered.

### Browser preview mode

The frontend can run without the Go backend (for UI development) with a bundled sample report. In that mode the status bar shows a **browser preview** pill and exports simply return a fake path. Users never see this mode; it only appears when the UI is served by `npm run dev`.

---

## 3. Scanning

### What a scan does, in order

| Step | Activity | Progress |
|---|---|---|
| 1 | Enumerate network interfaces and addresses | 5 % |
| 2 | Collect host information (hostname, OS, kernel, uptime, user, addresses, admin status) | 15 % |
| 3 | Collect listening TCP/UDP sockets, attribute each to a process, classify the bind address, apply option filters | 30 % |
| 4 | Read firewall posture | 50 % |
| 5 | Enumerate file shares | 62 % |
| 6 | Sample CPU (700 ms), memory and disk | 74 % |
| 7 | UPnP / SSDP discovery (runs concurrently; waits up to the configured timeout) | 84 % |
| 8 | Score the report and build the findings list | 94 % → 100 % |

A typical scan takes 2-4 seconds with UPnP enabled and well under 1 second with UPnP disabled.

### Scan options

| Option | Default | Effect |
|---|---|---|
| Show loopback-only listeners | on | List sockets bound to `127.0.0.1` / `::1`. They are **not reachable from the network** and never add to the score. Turn off to see only the doors that matter from outside. |
| Include IPv6 listeners | on | List sockets bound to IPv6 addresses. |
| Show kernel / unowned sockets | off | Include listeners with PID 0 (sockets owned by the kernel or by another user when not elevated). These appear without a process name. |
| Check firewall posture | on | Read the host firewall state during the scan. |
| Check file shares | on | List SMB / NFS / AFP share points. |
| UPnP / SSDP discovery | on | Send SSDP M-SEARCH probes on the local network so UPnP devices identify themselves. Adds up to the timeout below. |
| Sample CPU, memory and disk | on | Show the ASCII usage bars in the Operating System section. |
| UPnP discovery timeout (ms) | 2500 | How long to wait for SSDP answers. 1000 ms is usually enough on a quiet home LAN; 5000 ms on a large network. |

Options are saved with the settings and used by every scan, including auto-refresh.

### Address exposure classes

Every listener gets one of these labels:

| Class | Meaning | Counts toward the score? |
|---|---|---|
| `loopback` | Bound to 127.0.0.1, ::1 or another loopback address | No |
| `wildcard` | Bound to `*`, `0.0.0.0`, `::` or `[::]`, i.e. every interface | Yes |
| `network` | Bound to a specific routable address of this host | Yes |
| `link-local` | Bound to a link-local address (169.254.x.x, fe80::) | Yes |
| `multicast` | Bound to a multicast address | Yes |
| `unknown` | The address could not be parsed | Yes |

In the report header, **Exposed listeners** counts everything that is not `loopback`.

### Elevated scans

Without administrator rights the operating system hides processes owned by other users and some firewall configuration. The report then shows a **Limited visibility** notice. Two things are different when you run **Rescan as administrator**:

1. Every listening socket can be mapped to a process, so the ports table is complete and the *Process attribution incomplete* finding disappears.
2. Firewall details that require root (PF status on macOS, full iptables/nftables rule sets on Linux, all Windows Firewall profiles) are read.

How the prompt appears on each platform:

| Platform | Mechanism | What you see |
|---|---|---|
| macOS | `osascript` asks the system to run the helper `with administrator privileges` | Standard macOS dialog asking for an administrator name and password |
| Linux | `pkexec` (PolicyKit) | The desktop's authentication dialog. On a system without polkit (e.g. a minimal server) use `sudo exposed-doors --scan` in a terminal instead. |
| Windows | PowerShell `Start-Process -Verb RunAs` | A UAC prompt |

The elevated run executes the same binary in a hidden helper mode (`--scan-json <file> --options <file>`), writes the result to a temporary JSON file in your temp directory, and the app reads it back. The temporary files are deleted immediately afterwards. **Nothing is installed, no service is registered and no system setting is changed.**

If you cancel the prompt the console shows `Elevated scan cancelled at the system prompt` and the previous report stays on screen.

---

## 4. Supported data and where it comes from

### Host information

| Field | Source |
|---|---|
| Hostname | Operating system (`hostname`) |
| Platform, OS, kernel, architecture, uptime, user | `gopsutil` host package; macOS version via `sw_vers` |
| Administrator flag | Process token / user ID check per platform |
| IPv4 / IPv6 addresses | All non-loopback interface addresses |

### Network interfaces

Read from the system interface list: name, MAC (or `-` for virtual interfaces), all assigned addresses (IPv6 link-local entries are omitted), up/down state and loopback flag.

### Listening ports

Collected with `gopsutil` (which reads the operating system's socket tables: `procfs`/netlink on Linux, `sysctl` on macOS, the IPv4/IPv6 tables on Windows). On macOS and Windows the total number of listening TCP sockets is cross-checked with `netstat` to detect sockets the process table could not attribute.

| Field | Description |
|---|---|
| `proto` | `tcp` or `udp` |
| `addr` | Bind address as reported by the OS |
| `port` | TCP/UDP port |
| `pid` | Owning process ID, `0` when unknown |
| `process` | Process name |
| `path` | Full executable path (when the OS exposes it) |
| `cmdline` | Full command line (when the OS exposes it) |
| `user` | Process owner |
| `exposure` | Address class (see above) |
| `service` | Service hint from the knowledge base in section 5 |
| `note` | Reserved for extra remarks |

Duplicate entries (the same socket reported on IPv4 and IPv6) are merged.

### Firewall posture

| Platform | Sources, in order of preference | Fields filled |
|---|---|---|
| macOS | `/usr/libexec/socketfilterfw` (Application Firewall): global state, block-all, stealth mode, application list; `pfctl -s info` (needs root) | Name, state, block-all, stealth, allowed/blocked app counts, PF details |
| Linux | `ufw status verbose` > `firewall-cmd --state` + `--list-all` > `nft list ruleset` > `iptables -S`; `systemctl is-active` for the `nftables`, `ufw`, `firewalld`, `iptables` units | Name of the manager detected, state, default policy / open ports / services, rule counts |
| Windows | PowerShell `Get-NetFirewallProfile` (JSON) and `netsh advfirewall show allprofiles state` | Per-profile (Domain, Private, Public) enabled state and default inbound/outbound policy, block-all, allowed/blocked app counts |

When no supported firewall manager is detected the state is `unknown` and the report says why.

### File shares

| Platform | Source |
|---|---|
| macOS | `sharing -l` (SMB, AFP and other share points, guest flag, read-only flag) |
| Linux | `/etc/exports` (NFS, enabled when `nfs-server` is active, `ro` option) and `/etc/samba/smb.conf` (SMB, enabled when `smbd` is active) |
| Windows | `net share` |

Administrative shares ( `C$`, `ADMIN$`, `IPC$`, macOS `Automatic` / default shares) are flagged as *default* and do not generate a finding; user-created shares do.

### UPnP / SSDP devices

An SSDP `M-SEARCH` for `ssdp:all` is sent to `239.255.255.250:1900` and, as a fallback for networks without multicast, to the broadcast address of each active interface. Every answer yields the device type (`ST`), unique name (`USN`), location URL, server header and the answering IP. If the device's description document is reachable, the **friendly name** is fetched from it.

### Resources

CPU load sampled over 700 ms, memory used/total, and the used/total of the volume that holds the operating system (labelled `Data` on macOS, `/` on Linux, the system drive on Windows).

---

## 5. Port and service knowledge base

### TCP service names

| Port | Service | Port | Service | Port | Service |
|---|---|---|---|---|---|---|
| 21 | FTP | 548 | AFP | 3000 | Node.js |
| 22 | SSH | 554 | RTSP | 3128 | Squid |
| 23 | Telnet | 587 | Submission | 3306 | MySQL |
| 25 | SMTP | 631 | IPP/CUPS | 3389 | RDP |
| 53 | DNS | 636 | LDAPS | 4040 | Alt HTTP |
| 69 | TFTP | 873 | rsync | 4443 | Alt HTTPS |
| 80 | HTTP | 902 / 912 | VMware | 5000 | AirPlay/Alt HTTP |
| 110 | POP3 | 993 | IMAPS | 5353 | mDNS |
| 111 | RPC bind | 995 | POP3S | 5432 | PostgreSQL |
| 119 | NNTP | 1080 | SOCKS | 5601 | Kibana |
| 123 | NTP | 1194 | OpenVPN | 5672 | AMQP |
| 135 | MSRPC | 1337 | Alt HTTP | 5900 | VNC |
| 137 / 138 / 139 | NetBIOS | 1433 | MSSQL | 5984 | CouchDB |
| 143 | IMAP | 1521 | Oracle | 5985 / 5986 | WinRM |
| 161 / 162 | SNMP | 1883 | MQTT | 6379 | Redis |
| 389 | LDAP | 2049 | NFS | 6443 | Kubernetes API |
| 443 | HTTPS | 2375 / 2376 | Docker API / TLS | 6667 | IRC |
| 445 | SMB | 2379 | etcd | 8000 | Dev server |
| 465 | SMTPS | 8008 / 8081 / 8088 / 8888 | Alt HTTP | 8080 | HTTP proxy |
| 513 | rlogin | 8443 | Alt HTTPS | 9000 | PHP-FPM |
| 514 | syslog | 9090 | Prometheus | 9092 | Kafka |
| 515 | IPP | 9100 | Printer | 9200 / 9300 | Elasticsearch |
| 9418 | KTorrent | 11211 | Memcached | 27017 | MongoDB |
| 50070 | Hadoop | 61616 | ActiveMQ | | |

### UDP service names

53 DNS · 67 / 68 DHCP · 69 TFTP · 123 NTP · 137 / 138 NetBIOS · 161 / 162 SNMP · 500 IKE · 514 syslog · 1194 OpenVPN · 1900 SSDP · 4500 IKE NAT · 5353 mDNS · 5355 LLMNR · 11211 Memcached

### Sensitive services

These ports raise the severity of a finding and add points regardless of the process name:

| Severity | TCP | UDP |
|---|---|---|
| critical | 23 Telnet, 512 rlogin, 513 rsh, 514 rshell, 2375 Docker API (unauthenticated) | — |
| high | 161 SNMP, 873 rsync, 2379 etcd, 3306 MySQL, 5432 PostgreSQL, 5900 VNC, 5984 CouchDB, 5985 WinRM, 6379 Redis, 6443 Kubernetes API, 9200 Elasticsearch, 11211 Memcached, 27017 MongoDB | 69 TFTP, 161 SNMP |
| medium | 139 NetBIOS session, 445 SMB, 3389 RDP, 5986 WinRM over TLS, 9100 raw printer port, 15672 RabbitMQ management | — |

### Development server ports

3000, 8000, 8080, 8081 and 8888 bound to a non-loopback address are reported as **low** severity with the note that development servers bound to all interfaces are a common accidental exposure.

---

## 6. Exposure score model

The score starts at **0** (sealed) and climbs to **100** (wide open). Every point is backed by a finding, so you can see exactly why the number is what it is.

| Signal | Points | Severity of the finding |
|---|---|---|
| Firewall is **disabled** | +35 | critical |
| Firewall state **unknown** | +5 | medium |
| Firewall enabled but **stealth mode off** (where the OS offers it) | +3 | low |
| Each distinct exposed TCP/UDP **port** (listeners grouped by protocol + port) | +6 | medium |
| ... and the port is **privileged** (< 1024) | +4 | high |
| ... and the port is a **sensitive service** (section 5) | +10 | per the sensitive-services table |
| Port subtotal | capped at **40** | at most 12 port findings, then one "*N more exposed port(s)*" info line |
| Each **enabled share** | +8 | low (unless it is a default/administrative share) |
| ... and the share allows **guest access** | +4 | high |
| Share subtotal | capped at **24** | |
| **Any** UPnP device answered discovery | +10 (flat) | medium, plus one info line per device (first 5) |
| Total | capped at **100** | |

Loopback-only listeners, disabled shares and kernel sockets add nothing.

### Grades

| Grade | Score |
|---|---|
| LOCKED | 0 - 9 |
| LOW | 10 - 29 |
| MODERATE | 30 - 54 |
| HIGH | 55 - 74 |
| CRITICAL | 75 - 100 |

### Worked example

A developer laptop with the firewall off, SSH and MySQL on all interfaces, one guest-writable share and a UPnP router:

| Signal | Points |
|---|---|
| Firewall disabled | 35 |
| Port 22 (privileged) | 6 + 4 = 10 |
| Port 3306 (sensitive) | 6 + 10 = 16 |
| Port subtotal (26, below the 40 cap) | 26 |
| One guest share | 8 + 4 = 12 |
| UPnP present | 10 |
| **Total** | **83 - CRITICAL** |

---

## 7. Findings reference

Severities, in order of importance: **critical**, **high**, **medium**, **low**, **info**.

| Finding | Severity | Meaning |
|---|---|---|
| Firewall is disabled | critical | The host firewall is off; every listening service is reachable from the network. |
| *Process* (*service*) listening on *addr:port* | medium / high / per service | A listener is bound to a non-loopback address. Privileged ports are high, sensitive services take the severity from the table in section 5, development server ports are low. |
| N more exposed port(s) | info | More than 12 exposed ports; the rest are in the ports table. |
| Share "name" allows guest access | high | The share can be read without an account. |
| Share "name" is enabled | low | A user-created share is active. |
| UPnP devices discovered on the network | medium | Something answered SSDP; UPnP lets applications open router ports automatically. |
| UPnP: *device* | info | One line per discovered device (first five). |
| Firewall state could not be verified | medium | No supported firewall manager could be read; an elevated scan may help. |
| Stealth mode is off | low | The host answers pings and port probes. |
| Process attribution incomplete | medium | The OS reports more listening TCP sockets than could be mapped to a process; an elevated scan attributes the rest. |
| Running without elevated privileges | info | Reminder that the scan ran as a standard user. |

---

## 8. Reports, export and clipboard

### Formats

| Format | Content | Use |
|---|---|---|
| **JSON** | The complete `Report` object (schema below) | SIEM ingestion, `jq`, diffing scans |
| **CSV** | Listening ports only. Columns: `proto,address,port,pid,process,user,path,exposure,service,cmdline`. UTF-8 with BOM so Excel opens it correctly. | Spreadsheets |
| **HTML** | Self-contained styled page: Host, Findings, Listening Ports, Firewall, File Shares, UPnP / SSDP Devices, Resources, Network Interfaces, footer with links | Sharing with non-technical readers |
| **TXT** | Plain monospace report: header, Exposure Score, System Resources, Findings, Listening Ports, Firewall, File Shares, UPnP / SSDP Devices, Network Interfaces, Errors | Terminal, tickets, e-mail |

### Exporting from the app

**Export** (toolbar or Menu) opens a save dialog with the name `exposed-doors-<host>-<YYYYMMDD-HHMMSS>.<ext>` pre-filled, in the last folder you exported to. The folder is remembered (you can also pin one in Settings > Default export folder). The console logs the path.

### Clipboard

| Menu item | Copies |
|---|---|
| Copy summary | One line: `Exposed Doors v1.0.0 | host | exposure 83/100 (CRITICAL) | 4 exposed listeners | firewall disabled | https://thehackerwire.com` |
| Copy full text report | The TXT report |

### Last report

The most recent report is saved to disk and restored when the app starts, so you can close the app and come back to the same findings. A new scan replaces it. **Clear** (✕) deletes it.

### JSON schema

```jsonc
{
  "version": "1.0.0",
  "timestamp": "2026-12-30T00:29:10+02:00",   // RFC 3339, local offset
  "durationMs": 2541,
  "elevated": false,
  "options": { "includeLoopback": true, "includeIpv6": true, "includeKernel": false,
               "checkFirewall": true, "checkShares": true, "checkUpnp": true,
               "checkResources": true, "upnpTimeoutMs": 2500 },
  "host": { "hostname": "laptop", "platform": "darwin", "os": "macOS 26.7.3", "kernel": "25.6.0",
            "arch": "arm64", "uptime": "18h 14m", "user": "alice", "isAdmin": false,
            "ipv4": ["192.168.1.9"], "ipv6": ["fe80::1"] },
  "exposure": 83, "grade": "CRITICAL",
  "exposedCount": 4, "loopbackCount": 7, "hiddenLoopback": 0,
  "tcpSystemCount": 18, "tcpAttributed": 11,
  "listeners": [ { "proto": "tcp", "addr": "*", "port": 5000, "pid": 946,
                   "process": "ControlCenter", "path": "/System/.../ControlCenter",
                   "cmdline": "...", "user": "alice", "exposure": "wildcard",
                   "service": "AirPlay/Alt HTTP", "note": "" } ],
  "interfaces": [ { "name": "en0", "mac": "aa:bb:cc:dd:ee:ff", "ips": ["192.168.1.9"], "up": true, "loopback": false } ],
  "firewall": { "name": "macOS Application Firewall", "state": "disabled", "blockAll": false,
                "stealth": false, "hasStealth": true, "allowedApps": 7, "blockedApps": 0,
                "profiles": [], "details": ["PF packet filter: status requires root"], "raw": "", "error": "" },
  "shares": [ { "name": "Public", "path": "/Users/alice/Public", "protocol": "smb",
                "enabled": true, "guest": true, "readOnly": false, "default": false, "note": "" } ],
  "upnp": [ { "usn": "uuid:...", "st": "urn:schemas-upnp-org:device:InternetGatewayDevice:1",
              "location": "http://192.168.1.1:49152/...", "server": "...", "friendlyName": "Router", "from": "192.168.1.1" } ],
  "resources": { "cpuPercent": 11.2, "memUsed": 22660000000, "memTotal": 38654705664, "memPercent": 58.5,
                 "diskPath": "/", "diskUsed": 329600000000, "diskTotal": 494400000000, "diskPercent": 66.6 },
  "findings": [ { "severity": "critical", "title": "Firewall is disabled", "detail": "..." } ],
  "errors": []
}
```

`firewall` and `resources` are `null` when the corresponding check is disabled. `errors` lists non-fatal problems encountered during the scan (for example a share configuration file that could not be read).

---

## 9. Settings and data files

### Where files live

Everything is stored in a single per-user directory:

| Platform | Path |
|---|---|
| macOS | `~/Library/Application Support/exposed-doors/` |
| Linux | `$XDG_CONFIG_HOME/exposed-doors/` (default `~/.config/exposed-doors/`) |
| Windows | `%AppData%\exposed-doors\` |

| File | Purpose |
|---|---|
| `settings.json` | Preferences (below) |
| `last-scan.json` | The most recent report, restored on launch |

Both files are written atomically (write to a temporary file, then rename), so a crash cannot leave a half-written file. Deleting the directory resets the app to its defaults.

### `settings.json`

| Field | Default | Description |
|---|---|---|
| `theme` | `dark` | `dark` or `light` |
| `options` | see [Scan options](#scan-options) | Scan switches and the UPnP timeout |
| `autoRefreshSec` | `0` | Auto-refresh interval in seconds: 0 (off), 15, 30, 60 or 300 |
| `lastExportDir` | `""` | Folder offered by the export dialog |
| `showConsole` | `false` | Whether the Console / Logs panel is open |
| `windowWidth`, `windowHeight` | `1200`, `840` | Last window size (clamped to the minimum 960 x 640) |
| `windowMaximised` | `false` | Whether the window was maximised |

### Settings dialog

- **Theme**: Light / Dark radio buttons.
- **Auto-refresh**: Off / 15 s / 30 s / 1 min / 5 min.
- **Scan options**: the seven switches listed in section 3.
- **UPnP discovery timeout (ms)**: numeric field.
- **Default export folder**: *Ask every time* or a pinned folder chosen with **Browse...**.
- **Reset defaults** restores every setting above.
- **Save** applies and writes `settings.json`; **Cancel** discards changes.

---

## 10. CLI reference

```
exposed-doors                 Launch the UI in your browser (or native window if built with Wails)
exposed-doors --web [flags]   Launch the local web UI with custom options
exposed-doors --scan [flags]  Audit this host and print the report
exposed-doors --version       Print the version and exit
exposed-doors --help          Show this help

Web flags:
  -addr string     listen address (default "127.0.0.1:0")
  -no-open         do not open the browser automatically

Scan flags:
  -format string   output format: txt, json, csv or html (default "txt")
  -out string      write the report to this file instead of stdout
  -loopback        include loopback-only listeners (default true)
  -6               include IPv6 listeners (default true)
  -no-upnp         skip UPnP/SSDP discovery
  -q               suppress progress output
```

Go's `flag` package accepts both `-format` and `--format`. Boolean flags are turned off with `-loopback=false` / `-6=false`.

### Exit codes

| Code | Meaning |
|---|---|
| 0 | Success (a scan completes with 0 even when the exposure grade is CRITICAL; the score is in the report, not the exit code) |
| 1 | The report could not be produced or written |
| 2 | Unknown flag or flag usage error |

### Examples

```bash
# Only the doors reachable from the network
exposed-doors --scan -loopback=false

# Fastest possible scan for a cron job
exposed-doors --scan -q -no-upnp -format json -out /var/log/exposure-$(date +%F).json

# Everything bound to all interfaces
exposed-doors --scan -format json -q | jq -r '.listeners[] | select(.exposure=="wildcard") | "\(.proto) \(.port) \(.process)"'

# Sensitive services exposed
exposed-doors --scan -q | grep -E 'CRITICAL|HIGH'

# Guests welcome?
exposed-doors --scan -format json -q | jq '.shares[] | select(.enabled and .guest) | .path'
```

### Helper mode

`exposed-doors --scan-json <output.json> [--options <file>]` is used internally by the desktop app for elevated scans. It runs a scan with the options from the JSON file, writes the full report to `<output.json>` and exits. You can call it from your own scripts, but `--scan -format json -out` is the supported way to get the same result.

---

## 11. Privacy and security

**What is read.** Socket tables, process lists, interface addresses, firewall configuration, share configuration, uptime and resource counters, all through the operating system's own APIs. No files outside the configuration directory are written, apart from the temporary helper files of an elevated scan (deleted immediately).

**What is sent.** SSDP M-SEARCH probes to `239.255.255.250:1900` and to the broadcast address of each active interface, only when UPnP discovery is enabled. Each probe asks "is there a UPnP device here?" and contains nothing about this host beyond its network address. If a device answers, its description URL is fetched from the LAN. That is the only traffic the tool ever generates, and it never leaves the local network segment.

**What is not sent.** There is no telemetry, no update check, no analytics and no remote API. The only outbound links are the ones you click, and they are restricted to an allow-list: `thehackerwire.com`, `github.com`, `*.github.com` and `wails.io`, over HTTPS only.

**Elevation.** An elevated scan runs *the same binary* with the *same options*; it is only ever triggered by an explicit click, the operating system performs the authentication, and the result is a JSON file. The app never stores credentials.

---

## 12. Troubleshooting

| Symptom | Cause | Fix |
|---|---|---|
| `exposed-doors: command not found` after `go install` | Go's bin directory is not on your `PATH` | Add `$(go env GOPATH)/bin` (usually `~/go/bin`) to your shell `PATH`. |
| Running `exposed-doors` opens a browser tab instead of a standalone window | Installed via `go install`, which launches the embedded local web UI | This is the default for `go install` (no Node/Wails/WebKit required). For a standalone native window, build with `wails build` (see [section 13](#13-building-and-developing)). |
| macOS: *"Allow exposed-doors to find devices on local networks?"* | Standard macOS privacy prompt triggered by SSDP discovery | Allow it for UPnP discovery, or decline; everything else works either way. Change later under System Settings > Privacy & Security > Local Network. |
| Console: `Elevated scan failed: ... syntax error ... (-2741)` | Fixed in this version; earlier builds passed the command to AppleScript with the wrong quoting | Update to the current build. |
| Console: `Elevated scan cancelled at the system prompt` | You dismissed the password / UAC / polkit dialog | Nothing went wrong; the previous report is still shown. Click **Admin** again to retry. |
| Linux: `pkexec is not available` | No PolicyKit on the machine (common on servers) | Run `sudo exposed-doors --scan` in a terminal, or run the whole app with `sudo`. |
| Report says *Limited visibility* / *Process attribution incomplete* | Standard-user scan; sockets owned by root or other users are visible but unnamed | Click **Rescan as administrator**. |
| Firewall state is *unknown* | No supported firewall manager was found or reading it needs root | Linux: install/enable ufw, firewalld, nftables or iptables so the state is defined; otherwise run an elevated scan. |
| UPnP devices: 0 | No device answered within the timeout, SSDP is blocked on the network, or Local Network permission was declined on macOS | Raise the timeout in Settings, or check the macOS privacy setting. 0 is a legitimate result on networks without UPnP devices. |
| Scan takes several seconds | UPnP discovery waits for the timeout when nothing answers | Lower the timeout or disable UPnP discovery. |
| Export dialog does not appear / export fails | No report yet, or the chosen folder is not writable | Run a scan first; pick a writable folder. The console shows the exact error. |
| Ports table shows fewer sockets than `sudo netstat -tlnp` | Non-elevated scans hide kernel / unowned sockets by default and cannot see other users' processes | Enable *Show kernel / unowned sockets* or run an elevated scan. |
| App opens with the old report, not a new scan | By design: the last report is restored on launch | Press `F5` or **Audit** for a fresh scan. |
| Linux: app does not start, missing `libwebkit2gtk` | WebKitGTK runtime not installed | `sudo apt install libwebkit2gtk-4.0-0` (Debian/Ubuntu) or `webkit2gtk4.0` (Fedora). |
| Window size looks wrong after a display change | Remembered size from a larger screen | Maximise the window once; the clamped size is saved on exit, or delete `settings.json`. |

---

## 13. Building and developing

Exposed Doors is currently distributed as source code (signed prebuilt releases are planned for a future version).

### Install the UI + CLI (Go)

Requires only [Go 1.26+](https://go.dev/dl) (no Node.js, Wails, or WebKit dependencies):

```bash
go install github.com/thehackerwire/exposed-doors@latest
```

Then run:

```bash
exposed-doors                # opens the graphical UI in your browser
exposed-doors --scan         # runs the CLI report directly in the terminal
exposed-doors --web -no-open # starts the UI server without opening a browser (e.g. SSH)
```

If you get `command not found: exposed-doors`, add Go's bin directory to your `PATH`:

```bash
# macOS (zsh)
echo 'export PATH="$(go env GOPATH)/bin:$PATH"' >> ~/.zshrc && source ~/.zshrc

# Linux (bash)
echo 'export PATH="$(go env GOPATH)/bin:$PATH"' >> ~/.bashrc && source ~/.bashrc
```

```powershell
# Windows (PowerShell, then open a new terminal)
[Environment]::SetEnvironmentVariable("Path", $env:Path + ";" + (go env GOPATH) + "\bin", "User")
```

You can also run it directly without changing `PATH` via `~/go/bin/exposed-doors`.

Running `exposed-doors` with no flags starts a loopback-only (`127.0.0.1`), token-protected local HTTP+SSE server serving the embedded `frontend/dist` Svelte UI and opens it in your default browser.

**Update & uninstall:**

Re-run `go install github.com/thehackerwire/exposed-doors@latest` at any time to update — it overwrites the previous binary automatically.

To uninstall completely:

```bash
# macOS / Linux
rm "$(go env GOPATH)/bin/exposed-doors"
```

```powershell
# Windows (PowerShell)
Remove-Item "$(go env GOPATH)\bin\exposed-doors.exe"
```

To also remove saved settings and the last report, delete the config directory listed in [section 9](#9-settings-and-data-files).

### Build the native desktop window (optional, Wails)

Requirements:

- [Go 1.26+](https://go.dev/dl)
- [Node.js 20+](https://nodejs.org)
- [Wails v2 CLI](https://wails.io/docs/gettingstarted/installation): `go install github.com/wailsapp/wails/v2/cmd/wails@latest`
- Platform webview toolchain:
  - **macOS:** Xcode Command Line Tools (`xcode-select --install`)
  - **Linux (Debian/Ubuntu):** `sudo apt install libgtk-3-dev libwebkit2gtk-4.0-dev`
  - **Linux (Fedora):** `sudo dnf install gtk3-devel webkit2gtk4.0-devel`
  - **Windows:** [WebView2 Runtime](https://developer.microsoft.com/en-us/microsoft-edge/webview2/) (pre-installed on current Windows 10/11)

Clone and build:

```bash
git clone https://github.com/thehackerwire/exposed-doors.git
cd exposed-doors

wails build                        # production build -> build/bin/ (also creates frontend/dist)
wails build -platform darwin/universal
wails dev                          # hot-reload development (Go + frontend)
```

Outputs:

| Platform | Path |
|---|---|
| macOS | `build/bin/exposed-doors.app` |
| Linux | `build/bin/exposed-doors` |
| Windows | `build/bin/exposed-doors.exe` |

The desktop binary also includes the full CLI (`--scan`, `--version`, etc.).

### Checks and tests

```bash
go vet ./... && go test ./...      # default build (web UI + CLI)
go vet -tags desktop,production ./... && go test -tags desktop,production ./...  # desktop build (after wails build; on macOS prefix with CGO_LDFLAGS="-framework UniformTypeIdentifiers")
GOOS=linux go vet ./internal/... && GOOS=windows go vet ./internal/...

cd frontend && npm ci && npm run check   # svelte-check (0 errors expected)
cd frontend && npm run build             # rebuild committed frontend/dist after UI changes
cd frontend && npm run dev               # UI with mock backend at http://127.0.0.1:5173
```

### Code map

| Path | Contents |
|---|---|
| `main.go` | Entry point, `--web` / `--scan` CLI flag handling, helper mode |
| `core.go` | Shared backend logic (settings, scan orchestration, elevation, export, copy, URL allow-list) |
| `webui.go` | Loopback-only, token-authenticated local HTTP + SSE server for the embedded Svelte UI |
| `assets.go` | `//go:embed all:frontend/dist` bundle used by both the local web UI and Wails |
| `desktop.go`, `desktop_cli.go` | Wails native window launcher (build-tagged) and default local web UI launcher |
| `app.go` | Wails-bound wrapper delegating to `Core` |
| `elevate_*.go` | Platform and quoting helpers for the elevated helper (window hiding on Windows) |
| `internal/scanner/scanner.go` | Scan orchestration, host collection, process lookup |
| `internal/scanner/network.go` | Interfaces, listeners, address classification, service names |
| `internal/scanner/firewall_*.go`, `shares_*.go`, `platform_*.go` | Per-OS data sources (build tags `darwin`, `linux`, `windows`) |
| `internal/scanner/upnp.go` | SSDP discovery and friendly-name fetch |
| `internal/scanner/resources.go` | CPU / memory / disk sampling |
| `internal/scanner/score.go` | Exposure model and findings |
| `internal/scanner/export.go` | JSON, CSV, HTML and text renderers |
| `internal/settings/settings.go` | Settings and last-report persistence |
| `frontend/src/App.svelte` | Window layout, actions, shortcuts, auto-refresh |
| `frontend/src/lib/components/` | Toolbar, Sidebar, Banner, Report, Console, dialogs, toasts |
| `frontend/src/lib/` | Types, backend abstraction (real / mock), stores, formatting, banner glyphs |

---

## 14. FAQ

**Does it scan other machines?**
No. It audits the machine it runs on. For a remote host, copy the binary there and run `exposed-doors --scan -format json` over SSH, or wait for the SSH target feature on the roadmap.

**Does it send any traffic to the Internet?**
No. Only SSDP probes on the local network when UPnP discovery is enabled.

**Is a CRITICAL score a problem?**
It means the host is wide open: typically the firewall is off and services listen on all interfaces. Read the findings top-down; the critical and high items are the ones to fix first.

**Why is a loopback port not counted?**
Services bound to 127.0.0.1 cannot be reached from another machine. They are listed for completeness but are not exposure.

**Why does a port show no process?**
The socket belongs to another user or to the kernel, and the scan was not elevated. Run **Rescan as administrator**.

**Can I use it in CI or on a server without a display?**
Yes: the CLI needs no display. Build with `wails build -platform linux/amd64` and copy the binary; `--scan` never opens a window.

**Where is the data stored?**
In `exposed-doors/` under your user configuration directory; see section 9. Delete that directory to reset everything.

**How is this different from `netstat` / `ss` / `lsof`?**
Those list sockets. Exposed Doors adds process attribution, bind-address classification, firewall and share posture, UPnP discovery, a score with explanations, and exportable reports, on three operating systems, from one binary.

---

*Exposed Doors is open source under the MIT licence. Issues, ideas and pull requests are welcome at <https://github.com/thehackerwire/exposed-doors>.*

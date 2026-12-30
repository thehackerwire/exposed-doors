<div align="center">

<img src="build/appicon.png" alt="Exposed Doors" width="128" height="128">

# Exposed Doors

**What does this machine expose?** Every listening port is a door. Exposed Doors maps them, names the process behind each one, checks the firewall, lists file shares and UPnP devices, and scores how open the host is.

Desktop app **and** CLI for macOS, Linux and Windows. No agents, no cloud, no telemetry.

[![CI](https://github.com/thehackerwire/exposed-doors/actions/workflows/ci.yml/badge.svg)](https://github.com/thehackerwire/exposed-doors/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Wails](https://img.shields.io/badge/Wails-v2-DF0000?logo=wails)](https://wails.io)
[![The Hacker Wire](https://img.shields.io/badge/by-The%20Hacker%20Wire-1e8adb)](https://thehackerwire.com)

</div>

![Exposed Doors dark theme](docs/screenshots/dark-summary.png)

## Why

`netstat`, `ss` and `lsof` tell you *what* is listening. They do not tell you whether it matters. Exposed Doors turns a wall of sockets into a one-page answer:

- which listeners are **reachable from the network** versus bound to loopback only
- whether the **firewall** is actually on, in stealth mode, and how many apps are allowed through it
- which **folders are shared**, over which protocol, and whether **guests** can read them
- which **UPnP / SSDP devices** answer on the local network
- a single **exposure score** (0 = sealed, 100 = wide open) with plain-language findings

Built for sysadmins hardening a laptop, auditors who need an exportable snapshot, and pentesters who want a quick read on a box they just landed on.

## Features

| Area | Details |
|---|---|
| Listening ports | TCP/UDP, IPv4/IPv6, PID, process name, path and full command line, user, loopback / wildcard / network classification, service hints (SSH, SMB, RDP, databases, dev servers...) |
| Firewall | macOS Application Firewall and PF, Linux ufw / firewalld / nftables / iptables, Windows Firewall profiles; stealth mode, block-all, app rules |
| File shares | macOS `sharing`, Linux `/etc/exports` + `smb.conf`, Windows `net share`; guest and read-only flags |
| UPnP / SSDP | Multicast and per-interface broadcast M-SEARCH, device type, friendly name and location |
| Exposure score | Weighted model with LOCKED / LOW / MODERATE / HIGH / CRITICAL grades; every point is explained by a finding |
| Reports | Export JSON, CSV, HTML or plain text; copy summary or full text report to the clipboard; restore the last report on launch |
| Desktop UI | Retro monospace panel layout, dark and light themes, sortable port table, live search, navigation tree, console log |
| CLI | Same binary: `exposed-doors --scan -format json` for scripts, CI and SSH sessions |
| Settings | Theme, scan options, auto-refresh interval, default export folder and window size are remembered |
| Privilege aware | Runs as a standard user with clear "limited visibility" notices; optional in-app **Rescan as administrator** (osascript / pkexec / UAC) |

<p float="left">
<img src="docs/screenshots/dark-ports.png" width="49%" alt="Listening ports, firewall and shares">
<img src="docs/screenshots/dark-findings.png" width="49%" alt="Findings">
</p>

<img src="docs/screenshots/light-summary.png" alt="Exposed Doors light theme" width="70%">

## Install

Exposed Doors is currently distributed as **source code** (signed prebuilt releases are planned for a future version).

### UI + CLI (Go — recommended)

Install both the graphical UI and CLI with a single command. Only [Go 1.26+](https://go.dev/dl) is required — no Node.js, Wails, or WebKit dependencies:

```bash
go install github.com/thehackerwire/exposed-doors@latest
```

Then run:

```bash
exposed-doors                # opens the graphical UI in your browser
exposed-doors --scan         # runs the CLI report directly in the terminal
exposed-doors --web -no-open # starts the UI server without opening a browser (e.g. SSH)
```

The UI server binds to `127.0.0.1` on a random port and requires a per-launch random session token (exchanged for an `HttpOnly`, `SameSite=Strict` cookie), so other browser tabs and hosts on the network cannot access it.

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

Optionally delete your saved settings and last report from `~/Library/Application Support/exposed-doors` (macOS), `~/.config/exposed-doors` (Linux), or `%AppData%\exposed-doors` (Windows).

### Native desktop window (optional, Wails)

If you prefer a standalone native window (`.app` / `.exe`) instead of a browser tab, build with Wails:

**Prerequisites:**

- [Go 1.26+](https://go.dev/dl)
- [Node.js 20+](https://nodejs.org)
- [Wails v2 CLI](https://wails.io/docs/gettingstarted/installation): `go install github.com/wailsapp/wails/v2/cmd/wails@latest`
- Platform webview toolchain:
  - **macOS:** Xcode Command Line Tools (`xcode-select --install`)
  - **Linux (Debian/Ubuntu):** `sudo apt install libgtk-3-dev libwebkit2gtk-4.0-dev`
  - **Linux (Fedora):** `sudo dnf install gtk3-devel webkit2gtk4.0-devel`
  - **Windows:** [WebView2 Runtime](https://developer.microsoft.com/en-us/microsoft-edge/webview2/) (pre-installed on current Windows 10/11)

**Build and run:**

```bash
git clone https://github.com/thehackerwire/exposed-doors.git
cd exposed-doors
wails build
```

This creates the native app in `build/bin/`:

| Platform | Output |
|---|---|
| macOS | `build/bin/exposed-doors.app` |
| Linux | `build/bin/exposed-doors` |
| Windows | `build/bin/exposed-doors.exe` |

The desktop binary also includes the full CLI (`--scan`, `--version`, etc.).

> **macOS note:** the first scan asks for permission to discover devices on your local network. That prompt comes from SSDP discovery; nothing leaves your LAN.

## CLI usage

```
exposed-doors                 Launch the UI in your browser
exposed-doors --web [flags]   Launch the UI with custom server options
exposed-doors --scan [flags]  Audit this host and print the report
exposed-doors --version       Print the version and exit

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

```console
$ exposed-doors --scan
================================================================================
 EXPOSED DOORS v1.0.0 - Exposure Report
================================================================================
 Host        : Ms-Mac-Studio.local
 OS          : macOS 26.7.3 (arm64)
 Privileges  : user (limited)

EXPOSURE SCORE: 83/100 (CRITICAL)
--------------------------------------------------------------------------------
 [██████████████████░░░░]  83/100
 Exposed listeners  - 4
 Firewall           - DISABLED
 Shares enabled     - 2

FINDINGS
--------------------------------------------------------------------------------
 [CRITICAL] Firewall is disabled
 [HIGH    ] Share "Public" allows guest access
 [MEDIUM  ] ControlCenter (AirPlay/Alt HTTP) listening on *:5000
```

Pipe it anywhere a socket can:

```bash
exposed-doors --scan -format json | jq '.listeners[] | select(.exposure=="wildcard") | .port'
exposed-doors --scan -format html -out report.html
exposed-doors --scan -format csv -q >> audit.csv
```

## How the score works

The score starts at 0 (sealed) and climbs toward 100 (wide open):

| Signal | Points |
|---|---|
| Firewall disabled | +35 (CRITICAL) |
| Firewall state unknown | +5 |
| Stealth mode off (where the OS offers it) | +3 |
| Each listener bound to a non-loopback address | +6, privileged ports (<1024) +4, sensitive services (databases, RDP, SMB, dev servers) +10, capped at 40 |
| Each enabled share, +8 (+4 more if guests are welcome) | capped at 24 |
| Any UPnP device that answers | +10 |

Grades: **LOCKED** 0-9, **LOW** 10-29, **MODERATE** 30-54, **HIGH** 55-74, **CRITICAL** 75+. Every point is backed by a finding in the report, so you can argue with the model instead of trusting a black box. The complete reference, including every data source, option, export field and troubleshooting entry, is in [docs/help.md](docs/help.md).

## Desktop app

| Shortcut | Action |
|---|---|
| `F5` or **Audit** | Run a scan |
| `Cmd`/`Ctrl` + `F` | Focus the report search |
| `Esc` | Close the active dialog |
| Click a port row | Show the full path and command line |
| Click a column header | Sort the port table |
| **Admin** | Rescan with administrator rights for full process attribution |

Settings and the last report live in `exposed-doors/` under your user config directory (`~/Library/Application Support` on macOS, `~/.config` on Linux, `%AppData%` on Windows). Nothing is written anywhere else.

## Privacy

Exposed Doors reads local system tables (`procfs`, `netstat`, `sysctl`, WMI) and sends SSDP M-SEARCH probes to your own subnet. It makes **no outbound connections**, uploads nothing, and the only links it opens are to this repository and [thehackerwire.com](https://thehackerwire.com).

## Development

```bash
wails dev              # hot-reload development (Go + frontend)
go test ./...          # run CLI tests (no frontend/dist required)
```

Build a universal macOS binary (Apple Silicon + Intel):

```bash
wails build -platform darwin/universal
```

The frontend runs without the Go backend too, with a bundled mock report, for UI work in a plain browser: `cd frontend && npm run dev`.

See [docs/help.md](docs/help.md#13-building-and-developing) for full build and test commands.

## Roadmap

- [ ] Signed prebuilt releases (macOS, Linux, Windows)
- [ ] Remote targets over SSH (run the CLI on a host, render the JSON locally)
- [ ] Diff two scans to show what changed since last time
- [ ] Homebrew tap and AUR package
- [ ] Baseline profiles ("laptop", "server", "developer workstation")
- [ ] Plugin hooks for custom service hints and finding rules

Contributions and ideas are welcome in [Discussions](https://github.com/thehackerwire/exposed-doors/discussions). If Exposed Doors helped you close a door, a star is appreciated.

## License

[MIT](LICENSE) © 2026 - 2027 [The Hacker Wire](https://thehackerwire.com)

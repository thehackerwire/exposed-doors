package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/thehackerwire/exposed-doors/internal/scanner"
)

const version = "1.0.2"

const usage = `exposed-doors %s - what does this machine expose?

Usage:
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

Examples:
  exposed-doors
  exposed-doors --web -no-open
  exposed-doors --scan
  exposed-doors --scan -format json -out report.json
  exposed-doors --scan -format html -q > report.html
`

func printUsage(w *os.File) {
	fmt.Fprintf(w, usage, version)
}

func main() {
	if len(os.Args) > 1 && !strings.HasPrefix(os.Args[1], "-psn") {
		if handleCLI(os.Args[1:]) {
			return
		}
	}

	runDesktop()
}

// handleCLI runs the command-line interface when the binary is invoked with
// CLI flags. It reports whether the arguments were handled.
func handleCLI(args []string) bool {
	switch args[0] {
	case "--scan-json":
		runElevatedHelper(args[1:])
		return true
	case "--version", "-v", "version":
		fmt.Printf("exposed-doors %s (%s/%s)\n", version, runtime.GOOS, runtime.GOARCH)
		return true
	case "--help", "-h", "-help", "help":
		printUsage(os.Stdout)
		return true
	}

	hasWeb := false
	hasScan := false
	for _, a := range args {
		if a == "--web" || a == "-web" {
			hasWeb = true
		}
		if a == "--scan" || a == "-scan" {
			hasScan = true
		}
	}
	if hasWeb {
		fs := flag.NewFlagSet("exposed-doors", flag.ContinueOnError)
		fs.Usage = func() { printUsage(os.Stderr) }
		_ = fs.Bool("web", true, "launch the local web UI")
		addr := fs.String("addr", "127.0.0.1:0", "listen address")
		noOpen := fs.Bool("no-open", false, "do not open the browser automatically")
		if err := fs.Parse(args); err != nil {
			os.Exit(2)
		}
		runWebUI(*addr, !*noOpen)
		return true
	}
	if !hasScan {
		if strings.HasPrefix(args[0], "-") {
			fmt.Fprintf(os.Stderr, "unknown flag %q\n\n", args[0])
			printUsage(os.Stderr)
			os.Exit(2)
		}
		return false
	}

	fs := flag.NewFlagSet("exposed-doors", flag.ContinueOnError)
	fs.Usage = func() { printUsage(os.Stderr) }
	_ = fs.Bool("scan", true, "run a scan and print the report")
	format := fs.String("format", "txt", "output format: txt, json, csv or html")
	out := fs.String("out", "", "write the report to this file instead of stdout")
	loopback := fs.Bool("loopback", true, "include loopback-only listeners")
	ipv6 := fs.Bool("6", true, "include IPv6 listeners")
	noUpnp := fs.Bool("no-upnp", false, "skip UPnP/SSDP discovery")
	quiet := fs.Bool("q", false, "suppress progress output")
	if err := fs.Parse(args); err != nil {
		os.Exit(2)
	}

	opts := scanner.DefaultOptions()
	opts.IncludeLoopback = *loopback
	opts.IncludeIPv6 = *ipv6
	opts.CheckUPnP = !*noUpnp
	var progress func(scanner.Progress)
	if !*quiet {
		progress = func(p scanner.Progress) {
			fmt.Fprintf(os.Stderr, "\r  [%3d%%] %-44s", p.Percent, p.Message)
			if p.Percent >= 100 {
				fmt.Fprint(os.Stderr, "\n")
			}
		}
	}
	sc := scanner.New(opts, version, progress)
	r := sc.Run(nil)
	r.Elevated = isAdminCLI()

	data, ext, err := r.Export(strings.ToLower(*format))
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	if *out == "" {
		os.Stdout.Write(data)
		return true
	}
	if err := os.WriteFile(*out, data, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "Wrote %s report to %s\n", strings.ToUpper(ext), *out)
	return true
}

// runElevatedHelper is the mode used by the GUI after a privilege prompt:
// --scan-json <output> [--options <file>]
func runElevatedHelper(args []string) {
	if len(args) == 0 || args[0] == "" {
		fmt.Fprintln(os.Stderr, "usage: exposed-doors --scan-json <output.json> [--options <file>]")
		os.Exit(2)
	}
	out := args[0]
	opts := scanner.DefaultOptions()
	for i := 1; i+1 < len(args); i++ {
		if args[i] == "--options" {
			if b, err := os.ReadFile(args[i+1]); err == nil {
				_ = json.Unmarshal(b, &opts)
			}
		}
	}
	sc := scanner.New(opts, version, nil)
	r := sc.Run(nil)
	r.Elevated = isAdminCLI()
	b, err := json.Marshal(r)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(out, b, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

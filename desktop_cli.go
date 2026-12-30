//go:build !desktop && !dev && !production && !bindings

package main

import (
	"fmt"
	"os"
)

func runDesktop() {
	fmt.Fprintln(os.Stderr, "exposed-doors was built without the desktop UI (CLI-only build).")
	fmt.Fprintln(os.Stderr, "Run `exposed-doors --scan` to audit this host, or download/build the desktop app with `wails build`.")
	fmt.Fprintln(os.Stderr)
	printUsage(os.Stderr)
	os.Exit(2)
}

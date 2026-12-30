package main

import (
	"fmt"
	"strings"
)

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func darwinElevateScript(exe, out, optsPath string) string {
	shellCmd := exe + " --scan-json " + shellQuote(out) + " --options " + shellQuote(optsPath)
	return fmt.Sprintf("do shell script %s with administrator privileges", appleScriptString(shellCmd))
}

func appleScriptString(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	return `"` + strings.ReplaceAll(s, `"`, `\"`) + `"`
}

func psQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func TestAppleScriptString(t *testing.T) {
	got := appleScriptString(`say "hi" \ bye`)
	want := `"say \"hi\" \\ bye"`
	if got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestDarwinElevateScriptCompiles(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("AppleScript only exists on macOS")
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	script := darwinElevateScript(exe, filepath.Join(dir, "out file.json"), filepath.Join(dir, "opts.json"))

	out, err := exec.Command("osacompile", "-e", script, "-o", filepath.Join(dir, "test.scpt")).CombinedOutput()
	if err != nil {
		t.Fatalf("osacompile rejected script %q: %v\n%s", script, err, out)
	}
}

//go:build !desktop && !dev && !production && !bindings

package main

func runDesktop() {
	runWebUI("127.0.0.1:0", true)
}

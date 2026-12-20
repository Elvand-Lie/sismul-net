//go:build !windows

// sismulnet-desktop is a Windows app; on other systems use the official WireGuard app
// with a configuration from the web dashboard.
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "sismulnet-desktop only runs on Windows")
	os.Exit(1)
}

//go:build !windows

package main

import (
	"fmt"
	"os"
)

func tryAcquireWidgetSingleton() (acquired, available bool) {
	return false, false
}

// runWidget is only implemented on Windows (pure Win32, no cgo).
func runWidget(args []string) {
	fmt.Fprintln(os.Stderr, "widget: perintah widget hanya tersedia di Windows")
	os.Exit(1)
}

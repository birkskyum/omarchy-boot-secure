//go:build !linux

package main

import "os"

func defaultKernelRelease() string { return "" }

func isTTY(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func acquireLock(_ string) (func(), error) {
	return func() {}, nil
}

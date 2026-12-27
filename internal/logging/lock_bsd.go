//go:build darwin || dragonfly || freebsd || netbsd || openbsd || solaris

package logging

import "os"

func probeWriter(string) error   { return nil }
func lockRecords(*os.File) error { return nil }

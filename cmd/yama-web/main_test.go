package main

import (
	"testing"

	"github.com/bazaruzero/yama/cmd/internal/cmdtest"
)

func TestVersionCommand(t *testing.T) {
	cmdtest.CheckVersionCommand(t, "yama-web", "--graphs", "system")
}

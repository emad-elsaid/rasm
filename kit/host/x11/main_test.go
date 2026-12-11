//go:build linux

// Live pixel tests force software; GPU tests set their own renderer.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package x11

import (
	"os"
	"testing"

	"github.com/emad-elsaid/bui-go/kit/host/internal/livelock"
)

func TestMain(m *testing.M) {
	_ = os.Setenv("BUI_GPU", "software")
	release := livelock.Acquire()
	code := m.Run()
	release()
	os.Exit(code)
}

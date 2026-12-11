//go:build linux

// Live pixel tests force software; GPU tests set their own renderer.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package x11

import (
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	_ = os.Setenv("BUI_GPU", "software")
	os.Exit(m.Run())
}

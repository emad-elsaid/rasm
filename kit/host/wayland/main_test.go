//go:build linux && !js

// Live pixel tests force software; the Vulkan test sets its own renderer.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package wayland

import (
	"os"
	"testing"
)

// TestMain forces the software renderer so tests never touch a GPU.
func TestMain(m *testing.M) {
	_ = os.Setenv("BUI_GPU", "software")
	os.Exit(m.Run())
}

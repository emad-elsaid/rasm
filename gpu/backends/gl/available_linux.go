//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// A cheap availability probe: the EGL and GLES2 libraries load.

package gl

import "github.com/emad-elsaid/rasm/gpu/backends/internal/dl"

// Available reports whether the EGL and GLES2 shared libraries load.
func Available() bool {
	return dl.Available("libEGL.so.1", "libGLESv2.so.2")
}

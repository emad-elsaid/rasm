//go:build linux && !js

// A cheap availability probe: the EGL and GLES2 libraries load.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package gl

import "github.com/ebitengine/purego"

// Available reports whether the EGL and GLES2 shared libraries load.
func Available() bool {
	if !libraryAvailable("libEGL.so.1") {
		return false
	}
	return libraryAvailable("libGLESv2.so.2")
}

func libraryAvailable(name string) bool {
	lib, err := purego.Dlopen(name, purego.RTLD_NOW)
	if err != nil {
		return false
	}
	purego.Dlclose(lib)
	return true
}

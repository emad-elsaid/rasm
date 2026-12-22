//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Library probes shared by the native backends.

package dl

import "github.com/ebitengine/purego"

// Available reports whether every named shared library loads.
func Available(names ...string) bool {
	for _, name := range names {
		lib, err := purego.Dlopen(name, purego.RTLD_NOW)
		if err != nil {
			return false
		}

		_ = purego.Dlclose(lib)
	}

	return true
}

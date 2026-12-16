// SPDX-License-Identifier: GPL-3.0-or-later

//go:build !js || !wasm

package example

import "os"

func alternate() bool {
	return os.Getenv("BUI_EXAMPLE_VARIANT") == "alternate"
}

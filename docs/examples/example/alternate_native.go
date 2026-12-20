// SPDX-License-Identifier: GPL-3.0-or-later

//go:build !js || !wasm

package example

import "os"

func alternateRequested() bool {
	return os.Getenv("RASM_EXAMPLE_VARIANT") == "alternate"
}

// SPDX-License-Identifier: GPL-3.0-or-later

//go:build js && wasm

package example

import "syscall/js"

func alternateRequested() bool {
	canvas := js.Global().Get("__rasm_canvas")

	return canvas.Truthy() && canvas.Get("dataset").Get("variant").String() == "alternate"
}

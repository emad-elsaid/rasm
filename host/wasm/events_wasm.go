//go:build js && wasm

// SPDX-License-Identifier: GPL-3.0-or-later

package wasm

import (
	"syscall/js"

	"github.com/emad-elsaid/rasm/input"
)

func keyMods(e js.Value) int {
	return modsFor(e.Get("shiftKey").Truthy(), e.Get("ctrlKey").Truthy(),
		e.Get("altKey").Truthy(), e.Get("metaKey").Truthy())
}

func mouseMods(e js.Value) int {
	mods := keyMods(e)
	if e.Get("buttons").Int()&1 != 0 {
		mods |= input.Button1
	}

	return mods
}

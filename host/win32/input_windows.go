// SPDX-License-Identifier: GPL-3.0-or-later

package win32

import (
	"strconv"
	"strings"
)

type point struct{ x, y int32 }

type mouseTrack struct {
	size, flags uint32
	hwnd        uintptr
	hover       uint32
}

func signedWord(v uintptr) int32 {
	return int32(v&0x7fff) - int32(v&0x8000)
}

func keyName(vk, lp uintptr) string {
	if vk == 13 && lp&(1<<24) != 0 {
		return "KP_Enter"
	}

	if vk >= 0x70 && vk <= 0x87 {
		return "F" + strconv.Itoa(int(vk)-0x6f)
	}

	if vk >= '0' && vk <= '9' || vk >= 'A' && vk <= 'Z' {
		return strings.ToLower(string(rune(vk)))
	}

	names := [...]string{
		8: "BackSpace", 9: "Tab", 13: "Return", 16: "Shift_L", 17: "Control_L", 18: "Alt_L", 27: "Escape",
		32: "space", 33: "Prior", 34: "Next", 35: "End", 36: "Home", 37: "Left", 38: "Up", 39: "Right", 40: "Down",
		45: "Insert", 46: "Delete", 0xba: ";", 0xbb: "=", 0xbc: ",", 0xbd: "-", 0xbe: ".", 0xbf: "/", 0xc0: "`",
		0xdb: "[", 0xdc: "\\", 0xdd: "]", 0xde: "'",
	}
	if vk < uintptr(len(names)) {
		return names[vk]
	}

	return ""
}

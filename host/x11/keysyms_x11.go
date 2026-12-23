//go:build linux

// SPDX-License-Identifier: GPL-3.0-or-later

// Keysym names, legacy keysyms and keysym to text.

package x11

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/emad-elsaid/rasm/input"
	"github.com/jezek/xgb/xproto"
	"github.com/unxed/xkb-go"
)

func keysymUnicode(ks xproto.Keysym) rune {
	if ks >= 0x20 && ks <= 0x7e || ks >= 0xa0 && ks <= 0xff {
		return rune(ks)
	}

	row := keysymRow(ks)
	if row == "" || row[37:41] == "0000" {
		return 0
	}

	r, _ := strconv.ParseUint(row[37:41], 16, 16)

	return rune(r)
}

// keysymName is XKeysymToString for the core keysyms the toolkit uses.
func keysymName(ks xproto.Keysym) string {
	if ks>>8 == 5 { // XKB names match X11 for the Arabic block.
		return xkb.KeysymGetName(xkb.Keysym(ks))
	}

	if row := keysymRow(ks); row != "" && row[9] != ' ' {
		name, _, _ := strings.Cut(row[9:36], " ")

		return name
	}

	if ks&0xff000000 == 0x01000000 { // X's unnamed Unicode keysyms
		return fmt.Sprintf("U%04X", ks&0x00ffffff)
	}

	return ""
}

func keysymRune(ks xproto.Keysym) rune {
	if r := keysymUnicode(ks); r != 0 {
		return r
	}

	switch ks {
	case 0xff08: // BackSpace
		return '\b'
	case 0xff09:
		return '\t'
	case 0xff0d, 0xff8d: // Return, KP_Enter
		return '\r'
	case 0xff80:
		return ' '
	case 0xffaa:
		return '*'
	case 0xffab:
		return '+'
	case 0xffac:
		return ','
	case 0xffad:
		return '-'
	case 0xffae:
		return '.'
	case 0xffaf:
		return '/'
	case 0xffbd:
		return '='
	}

	switch {
	case ks >= 0xffb0 && ks <= 0xffb9: // keypad digits
		return rune('0' + (ks - 0xffb0))
	case ks&0xff000000 == 0x01000000:
		return rune(ks & 0x00ffffff)
	}

	return -1
}

// keysymText is XLookupString's text: printable characters only, no Ctrl.
func keysymText(ks xproto.Keysym, mods int) string {
	if mods&input.Ctrl != 0 {
		return ""
	}

	r := keysymRune(ks)
	if r < 0x20 || r == 0x7f {
		return ""
	}

	return string(r)
}

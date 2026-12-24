// SPDX-License-Identifier: GPL-3.0-or-later

package text

import (
	"runtime"
	"strings"
)

// Action identifies an editing command shared by keyboard and touch menus.
type Action string

// Editing commands use their menu labels as values.
const (
	Undo      Action = "Undo"
	Redo      Action = "Redo"
	Cut       Action = "Cut"
	Copy      Action = "Copy"
	Paste     Action = "Paste"
	Delete    Action = "Delete"
	SelectAll Action = "Select All"
)

// Key returns the keysym for this action.
func (a Action) Key() string {
	switch a {
	case Undo:
		return "z"
	case Redo:
		return "y"
	case Cut:
		return "x"
	case Copy:
		return "c"
	case Paste:
		return "v"
	case SelectAll:
		return "a"
	case Delete:
		return "Delete"
	default:
		return ""
	}
}

// Shortcut returns the platform shortcut label.
func (a Action) Shortcut() string {
	if a == Delete {
		return "Del"
	}

	if runtime.GOOS == "darwin" {
		if a == Redo {
			return "Cmd Shift Z"
		}

		return "Cmd " + strings.ToUpper(a.Key())
	}

	return "Ctrl " + strings.ToUpper(a.Key())
}

// TouchActions returns the floating toolbar commands in display order.
func TouchActions() [4]Action {
	return [...]Action{Cut, Copy, Paste, SelectAll}
}

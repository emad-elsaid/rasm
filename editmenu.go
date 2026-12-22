// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"runtime"
	"strings"
)

type editAction string

const (
	editUndo      editAction = "Undo"
	editRedo      editAction = "Redo"
	editCut       editAction = "Cut"
	editCopy      editAction = "Copy"
	editPaste     editAction = "Paste"
	editDelete    editAction = "Delete"
	editSelectAll editAction = "Select All"
)

func (a editAction) key() string {
	switch a {
	case editUndo:
		return "z"
	case editRedo:
		return "y"
	case editCut:
		return "x"
	case editCopy:
		return "c"
	case editPaste:
		return "v"
	case editSelectAll:
		return "a"
	case editDelete:
		return "Delete"
	default:
		return ""
	}
}

func (a editAction) shortcut() string {
	if a == editDelete {
		return "Del"
	}

	if runtime.GOOS == "darwin" {
		if a == editRedo {
			return "Cmd Shift Z"
		}

		return "Cmd " + strings.ToUpper(a.key())
	}

	return "Ctrl " + strings.ToUpper(a.key())
}

func textMenuTarget(n *Base) bool {
	if n == nil || !n.Enabled() || !n.Has(CapTextInput|CapMultilineInput) {
		return false
	}

	return !n.Has(CapNoIme) || activeEdit(n) != nil
}

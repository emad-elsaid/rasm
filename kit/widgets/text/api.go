// SPDX-License-Identifier: GPL-3.0-or-later

package text

import "github.com/emad-elsaid/bui-go/kit"

// TextClass returns the Text class.
func TextClass() *kit.Class { return textClass }

// NewText creates a Text node.
func NewText() *kit.Node { return kit.NewNode(textClass) }

// SearchClass returns the Search class.
func SearchClass() *kit.Class { return searchClass }

// NewSearch creates a Search node.
func NewSearch() *kit.Node { return kit.NewNode(searchClass) }

// HotkeyClass returns the Hotkey class.
func HotkeyClass() *kit.Class { return hotkeyClass }

// NewHotkey creates a Hotkey node.
func NewHotkey() *kit.Node { return kit.NewNode(hotkeyClass) }

// TextareaClass returns the Textarea class.
func TextareaClass() *kit.Class { return textareaClass }

// NewTextarea creates a Textarea node.
func NewTextarea() *kit.Node { return kit.NewNode(textareaClass) }

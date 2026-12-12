// The value shortcuts shared by number, slider, text and booleans:
// Ctrl+C/V, Backspace reset, minus negate, Return activate, Ctrl+wheel
// step, and the context menu. Faithful port of bk_value_key/
// bk_value_wheel/bk_value_context_items/bk_node_key.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import "strings"

func valueCopy(n *Node) {
	if !n.Class.CanToText() {
		return
	}
	if s, ok := n.Class.ToText(n); ok {
		if ctx := n.Ctx(); ctx != nil {
			ctx.clipboardSet(s)
		}
	}
}

func valuePaste(n *Node) {
	ctx := n.Ctx()
	if ctx == nil || !n.Class.CanFromText() {
		return
	}
	s := strings.Trim(ctx.clipboardGet(), " \t\n\v\f\r") // C isspace, ASCII only
	if n.Class.FromText != nil {
		n.Class.FromText(n, s)
	}
}

func valueReset(n *Node) {
	if n.Class.CanReset() {
		n.Class.Reset(n)
	}
}

// ValueContextItems is bk_value_context_items.
func ValueContextItems(n *Node) []MenuItem {
	return []MenuItem{
		{Text: "Copy Value", Icon: IconsLookup("COPYDOWN"), Shortcut: "Ctrl C", Checked: -1, Enabled: 1,
			Fn: func(any) { valueCopy(n) }},
		{Text: "Paste Value", Icon: IconsLookup("PASTEDOWN"), Shortcut: "Ctrl V", Checked: -1, Enabled: 1,
			Fn: func(any) { valuePaste(n) }},
		{Text: "-"},
		{Text: "Reset to Default Value", Icon: IconsLookup("LOOP_BACK"), Shortcut: "Backspace",
			Checked: -1, Enabled: 1, Fn: func(any) { valueReset(n) }},
	}
}

// ValueKey is bk_value_key.
func ValueKey(n *Node, e *InputEvent) bool {
	c := n.Class
	if e.Mods&Ctrl != 0 && e.Mods&Alt != 0 {
		return false // Ctrl+Alt+C/V: the whole vector, handled by the parent
	}
	if e.Mods&Ctrl != 0 && KeysymIs(e.Keysym, "c") {
		valueCopy(n)
		return true
	}
	if e.Mods&Ctrl != 0 && KeysymIs(e.Keysym, "v") {
		valuePaste(n)
		return true
	}
	if KeysymIs(e.Keysym, "BackSpace") {
		if c.CanReset() {
			c.Reset(n)
		}
		return true
	}
	if KeysymIs(e.Keysym, "minus") || KeysymIs(e.Keysym, "KP_Subtract") {
		if c.CanNegate() {
			c.Negate(n)
			return true
		}
		return false
	}
	if KeysymIs(e.Keysym, "Return") || KeysymIs(e.Keysym, "KP_Enter") {
		if c.CanActivate() {
			c.Activate(n)
		}
		return true
	}
	return false
}

// NodeKey is bk_node_key.
func NodeKey(n *Node, e *InputEvent) bool {
	if n.Class.CanKey() {
		return n.Class.Key(n, e) != 0
	}
	return n.Class.Flags&ClsValue != 0 && ValueKey(n, e)
}

// ValueWheel is bk_value_wheel.
func ValueWheel(n *Node, e *InputEvent) int {
	if e.Mods&Ctrl != 0 && n.Class.CanStep() {
		dir := -1
		if e.Delta > 0 {
			dir = 1
		}
		if n.Class.Step != nil {
			n.Class.Step(n, dir)
		}
		return 1
	}
	return 0
}

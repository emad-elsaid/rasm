// The value shortcuts shared by number, slider, text and booleans:
// Ctrl+C/V, Backspace reset, minus negate, Return activate, Ctrl+wheel
// step, and the context menu. Faithful port of bk_value_key/
// bk_value_wheel/bk_value_context_items/bk_node_key.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import "strings"

func valueCopy(n *Base) {
	if provider, ok := n.Widget.(TextProvider); ok {
		s, ok := provider.ToText()
		if !ok {
			return
		}
		if ctx := n.Ctx(); ctx != nil {
			ctx.ClipboardSet(s)
		}
	}
}

func valuePaste(n *Base) {
	ctx := n.Ctx()
	parser, ok := n.Widget.(TextParser)
	if ctx == nil || !ok {
		return
	}
	s := strings.Trim(ctx.ClipboardGet(), " \t\n\v\f\r") // C isspace, ASCII only
	parser.FromText(s)
}

func valueReset(n *Base) {
	if resetter, ok := n.Widget.(Resetter); ok {
		resetter.Reset()
	}
}

// ValueContextItems is bk_value_context_items.
func ValueContextItems(widget Widget) []MenuItem {
	n := BaseOf(widget)

	return []MenuItem{
		{
			Text: "Copy Value", Icon: IconsLookup("COPYDOWN"), Shortcut: "Ctrl C", Checked: -1, Enabled: 1,
			Fn: func(any) { valueCopy(n) },
		},
		{
			Text: "Paste Value", Icon: IconsLookup("PASTEDOWN"), Shortcut: "Ctrl V", Checked: -1, Enabled: 1,
			Fn: func(any) { valuePaste(n) },
		},
		{Text: "-"},
		{
			Text: "Reset to Default Value", Icon: IconsLookup("LOOP_BACK"), Shortcut: "Backspace",
			Checked: -1, Enabled: 1, Fn: func(any) { valueReset(n) },
		},
	}
}

// ValueKey is bk_value_key.
func ValueKey(widget Widget, e *InputEvent) bool {
	n := BaseOf(widget)
	c := n.Widget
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
		if resetter, ok := c.(Resetter); ok {
			resetter.Reset()
		}

		return true
	}
	if KeysymIs(e.Keysym, "minus") || KeysymIs(e.Keysym, "KP_Subtract") {
		if negater, ok := c.(Negater); ok {
			negater.Negate()

			return true
		}

		return false
	}
	if KeysymIs(e.Keysym, "Return") || KeysymIs(e.Keysym, "KP_Enter") {
		if activator, ok := c.(Activator); ok {
			activator.Activate()
		}

		return true
	}

	return false
}

// NodeKey is bk_node_key.
func NodeKey(widget Widget, e *InputEvent) bool {
	n := BaseOf(widget)
	if handler, ok := n.Widget.(KeyHandler); ok {
		return handler.Key(e) != 0
	}

	return n.Meta.Flags&ClsValue != 0 && ValueKey(n, e)
}

// ValueWheel is bk_value_wheel.
func ValueWheel(widget Widget, e *InputEvent) int {
	n := BaseOf(widget)
	if stepper, ok := n.Widget.(Stepper); e.Mods&Ctrl != 0 && ok {
		dir := -1
		if e.Delta > 0 {
			dir = 1
		}
		stepper.StepBy(dir)

		return 1
	}

	return 0
}

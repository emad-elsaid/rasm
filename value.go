// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"strings"

	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
)

func valueCopy(n *Base) {
	if provider, ok := n.Widget.(TextProvider); ok {
		s, ok := provider.ToText()
		if !ok {
			return
		}

		if ctx := n.Ctx(); ctx != nil {
			ctx.Clipboard.Set(s)
		}
	}
}

func valuePaste(n *Base) {
	ctx := n.Ctx()
	parser, ok := n.Widget.(TextParser)

	if ctx == nil || !ok {
		return
	}

	s := strings.Trim(ctx.Clipboard.Get(), " \t\n\v\f\r") // Trim ASCII whitespace only.
	parser.FromText(s)
}

func valueReset(n *Base) {
	if resetter, ok := n.Widget.(Resetter); ok {
		resetter.Reset()
	}
}

// ValueContextItems builds the context menu for a value widget.
func ValueContextItems(widget Widget) []MenuItem {
	n := BaseOf(widget)

	return []MenuItem{
		{
			Text: "Copy Value", Icon: icons.Copydown(), Shortcut: "Ctrl C", Checked: -1, Enabled: 1,
			Fn: func(any) { valueCopy(n) },
		},
		{
			Text: "Paste Value", Icon: icons.Pastedown(), Shortcut: "Ctrl V", Checked: -1, Enabled: 1,
			Fn: func(any) { valuePaste(n) },
		},
		{Text: "-"},
		{
			Text: "Reset to Default Value", Icon: icons.LoopBack(), Shortcut: "Backspace",
			Checked: -1, Enabled: 1, Fn: func(any) { valueReset(n) },
		},
	}
}

// ValueKey handles shared value shortcuts and reports whether it consumed the key.
func ValueKey(widget Widget, e *input.Event) bool {
	n := BaseOf(widget)
	c := n.Widget

	if e.Mods&input.Ctrl != 0 && e.Mods&input.Alt != 0 {
		return false // Ctrl+Alt+C/V: the whole vector, handled by the parent
	}

	if e.Mods&input.Ctrl != 0 && input.KeysymIs(e.Keysym, "c") {
		valueCopy(n)

		return true
	}

	if e.Mods&input.Ctrl != 0 && input.KeysymIs(e.Keysym, "v") {
		valuePaste(n)

		return true
	}

	if input.KeysymIs(e.Keysym, "BackSpace") {
		if resetter, ok := c.(Resetter); ok {
			resetter.Reset()
		}

		return true
	}

	if input.KeysymIs(e.Keysym, "minus") || input.KeysymIs(e.Keysym, "KP_Subtract") {
		if negater, ok := c.(Negater); ok {
			negater.Negate()

			return true
		}

		return false
	}

	if input.KeysymIs(e.Keysym, "Return") || input.KeysymIs(e.Keysym, "KP_Enter") {
		if activator, ok := c.(Activator); ok {
			activator.Activate()
		}

		return true
	}

	return false
}

// NodeKey dispatches to the widget's key handler or uses shared value shortcuts if absent.
func NodeKey(widget Widget, e *input.Event) bool {
	n := BaseOf(widget)
	if handler, ok := n.Widget.(KeyHandler); ok {
		return handler.Key(e) != 0
	}

	return n.Meta.Flags&ClsValue != 0 && ValueKey(n, e)
}

// ValueWheel steps the value on Ctrl+wheel and returns one if handled.
func ValueWheel(widget Widget, e *input.Event) int {
	n := BaseOf(widget)
	if stepper, ok := n.Widget.(Stepper); e.Mods&input.Ctrl != 0 && ok {
		dir := -1
		if e.Delta > 0 {
			dir = 1
		}

		stepper.StepBy(dir)

		return 1
	}

	return 0
}

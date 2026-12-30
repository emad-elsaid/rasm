// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"github.com/emad-elsaid/rasm/input"
)

// CopyValue reports whether a formatted value was copied.
func CopyValue(n *Base) bool {
	provider, ok := n.widget.(TextProvider)
	ctx := n.Ctx()

	if !ok || ctx == nil {
		return false
	}

	s, ok := provider.ToText()
	if !ok || n.Ctx() != ctx {
		return false
	}

	ctx.Clipboard.Set(s)

	return true
}

// PasteValue delivers the original clipboard text to a supported recipient.
func PasteValue(n *Base) bool {
	ctx := n.Ctx()
	parser, ok := n.widget.(TextParser)

	if !ok || ctx == nil || !ctx.canInteract(n) || !n.AnimationVisible() {
		return false
	}

	if s, available := ctx.Clipboard.PasteText(); available && ctx.canInteract(n) && n.AnimationVisible() {
		parser.FromText(s)
	}

	return true
}

// ValueKey handles shared value shortcuts and reports whether it consumed the key.
func ValueKey(widget Widget, e *input.Event) bool {
	n := BaseOf(widget)
	c := n.widget

	if input.Matches("Ctrl+C", e.Mods, e.Keysym) {
		return CopyValue(n)
	}

	if input.Matches("Ctrl+V", e.Mods, e.Keysym) {
		return PasteValue(n)
	}

	if e.Mods&(input.Ctrl|input.Alt|input.Shift) != 0 {
		return false
	}

	if input.KeysymIs(e.Keysym, "BackSpace") {
		return ResetValue(n)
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

			return true
		}
	}

	return false
}

// NodeKey dispatches to the widget's key handler or uses shared value shortcuts if absent.
func NodeKey(widget Widget, e *input.Event) bool {
	n := BaseOf(widget)
	if handler, ok := n.widget.(KeyHandler); ok {
		return handler.Key(e) != 0
	}

	return ValueKey(n, e)
}

// ValueWheel steps the value on Ctrl+wheel and returns one if handled.
func ValueWheel(widget Widget, e *input.Event) int {
	n := BaseOf(widget)
	if stepper, ok := n.widget.(Stepper); e.Mods&input.Ctrl != 0 && ok {
		dir := -1
		if e.Delta > 0 {
			dir = 1
		}

		stepper.StepBy(dir)

		return 1
	}

	return 0
}

// ResetValue invokes the widget's reset action if it has one.
func ResetValue(w Widget) bool {
	n := BaseOf(w)
	if n == nil {
		return false
	}

	if resetter, ok := n.widget.(Resetter); ok {
		resetter.Reset()

		return true
	}

	return false
}

// SPDX-License-Identifier: GPL-3.0-or-later

// Package autocomplete completes whitespace-delimited mentions and slash commands in a textarea.
package autocomplete

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/menu"
	"github.com/emad-elsaid/bui-go/kit/widgets/textarea"
)

// Autocomplete edits multiline text with a keyboard- and pointer-selectable suggestion popup.
type Autocomplete struct {
	textarea.Textarea
	suggest func(rune, string) []string
	onPick  func(rune, string)
	popup   *menu.Menu
}

// New creates an editor that requests suggestions as the active token changes.
func New(value string, o Opt) *Autocomplete {
	w := &Autocomplete{suggest: o.Suggest, onPick: o.OnPick}
	kit.InitBase(w)
	w.Init(value, o.Opt)

	return w
}

// WidgetInfo preserves multiline input and accessibility behavior.
func (w *Autocomplete) WidgetInfo() kit.Metadata {
	m := w.Textarea.WidgetInfo()
	m.Name = "autocomplete"

	return m
}

// Key accepts a highlighted suggestion with Tab or Return before handling submission.
func (w *Autocomplete) Key(e *kit.InputEvent) int {
	ctx := w.Ctx()
	if ctx == nil || ctx.Focus != &w.Base || !w.Enabled() {
		return 0
	}
	if w.popup != nil && ctx.PopupIndex(w.popup) >= 0 && !ctx.ImeComposing() {
		if e.Mods == 0 && w.popupKey(e) {
			return 1
		}
	}
	w.dismiss(ctx)
	text, caret := w.TextValue(), textarea.TextareaCaret(&w.Textarea)
	handled := w.Textarea.Key(e)
	if handled == 0 || w.Ctx() != ctx || ctx.Focus != &w.Base {
		return handled
	}
	if text != w.TextValue() || caret != textarea.TextareaCaret(&w.Textarea) {
		w.Suggest()
	}

	return handled
}

// Suggest refreshes the popup for the current caret, including after programmatic edits.
func (w *Autocomplete) Suggest() {
	ctx := w.Ctx()
	if ctx == nil || ctx.Focus != &w.Base || w.suggest == nil {
		return
	}
	w.dismiss(ctx)
	if ctx.ImeComposing() || w.HasSelection() || ctx.PopupCount() != 0 {
		return
	}
	end := textarea.TextareaCaret(&w.Textarea)
	text := w.TextValue()
	start := 0
	if i := strings.LastIndexFunc(text[:end], unicode.IsSpace); i >= 0 {
		_, size := utf8.DecodeRuneInString(text[i:end])
		start = i + size
	}
	if start == end || (text[start] != '@' && text[start] != '/') {
		return
	}
	trigger := rune(text[start])
	names := w.suggest(trigger, text[start+1:end])
	if w.Ctx() != ctx || ctx.Focus != &w.Base || ctx.PopupCount() != 0 {
		return
	}
	items := make([]kit.MenuItem, 0, len(names))

	for _, name := range names {
		if name == "" {
			continue
		}
		items = append(items, kit.MenuItem{
			Text: string(trigger) + name, Enabled: 1, Checked: -1,
			Fn: func(any) {
				if w.Ctx() != ctx || !w.Enabled() || w.TextValue() != text ||
					textarea.TextareaCaret(&w.Textarea) != end {
					return
				}
				ctx.FocusNode(w)
				textarea.TextareaSetSelection(&w.Textarea, start, end)
				w.Textarea.Key(&kit.InputEvent{Keysym: "Paste", Text: string(trigger) + name + " "})
				if w.onPick != nil {
					w.onPick(trigger, name)
				}
			},
		})
	}
	if len(items) == 0 {
		return
	}
	w.popup = menu.New(items, menu.Opt{})
	w.popup.Hot = 0
	r := w.CaretRect()
	p := w.popup.Placement()
	p.AtX, p.AtY = r.Xmin, r.Ymax
	ctx.OpenPopup(w.popup, w, nil)
}

func (w *Autocomplete) dismiss(ctx *kit.Context) {
	if w.popup == nil {
		return
	}
	if i := ctx.PopupIndex(w.popup); i >= 0 {
		ctx.ClosePopupsAfter(ctx.Popup(i - 1))
	}
	w.popup = nil
}

func (w *Autocomplete) popupKey(e *kit.InputEvent) bool {
	switch {
	case kit.KeysymIs(e.Keysym, "Escape"):
		w.dismiss(w.Ctx())
	case kit.KeysymIs(e.Keysym, "Up"), kit.KeysymIs(e.Keysym, "Down"):
		w.popup.Key(e)
	case kit.KeysymIs(e.Keysym, "Tab"), kit.KeysymIs(e.Keysym, "Return"), kit.KeysymIs(e.Keysym, "KP_Enter"):
		w.popup.Key(&kit.InputEvent{Keysym: "Return"})
	default:
		return false
	}

	return true
}

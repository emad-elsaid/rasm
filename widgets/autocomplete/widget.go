// SPDX-License-Identifier: GPL-3.0-or-later

// Package autocomplete completes whitespace-delimited mentions and slash commands in a textarea.
package autocomplete

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/textarea"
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
	rasm.InitBase(w, &w.Tooltip)
	w.Init(value, textarea.Opt{
		Opt: o.Opt, Tooltip: o.Tooltip, Rows: o.Rows, OnChange: o.OnChange, OnSubmit: o.OnSubmit,
		SubmitMods: o.SubmitMods, OnPasteImage: o.OnPasteImage, OnDropFiles: o.OnDropFiles,
	})

	return w
}

// WidgetInfo preserves multiline input and accessibility behavior.
func (w *Autocomplete) WidgetInfo() rasm.Metadata {
	m := w.Textarea.WidgetInfo()

	m.Name = "autocomplete"

	return m
}

// Key accepts a highlighted suggestion with Tab or Return before handling submission.
func (w *Autocomplete) Key(e *input.Event) int {
	ctx := w.Ctx()
	if ctx == nil || ctx.Focus != &w.Base || !w.Enabled() {
		return 0
	}

	if w.popup != nil && ctx.Popups.Index(w.popup) >= 0 && !ctx.IME.Composing() {
		if e.Mods == 0 && w.popupKey(e) {
			return 1
		}
	}

	w.dismiss(ctx)

	text, caret := w.TextValue(), textarea.Caret(&w.Textarea)
	handled := w.Textarea.Key(e)

	if handled == 0 || w.Ctx() != ctx || ctx.Focus != &w.Base {
		return handled
	}

	if text != w.TextValue() || caret != textarea.Caret(&w.Textarea) {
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

	if ctx.IME.Composing() || w.HasSelection() || ctx.Popups.Len() != 0 {
		return
	}

	end := textarea.Caret(&w.Textarea)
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

	if w.Ctx() != ctx || ctx.Focus != &w.Base || ctx.Popups.Len() != 0 {
		return
	}

	items := make([]rasm.MenuItem, 0, len(names))

	for _, name := range names {
		if name == "" {
			continue
		}

		items = append(items, rasm.MenuItem{
			Text: string(trigger) + name, Enabled: 1, Checked: -1,
			Fn: func(any) {
				if w.Ctx() != ctx || !w.Enabled() || w.TextValue() != text ||
					textarea.Caret(&w.Textarea) != end {
					return
				}

				ctx.FocusNode(w)
				textarea.SetSelection(&w.Textarea, start, end)
				w.Textarea.Key(&input.Event{Keysym: "Paste", Text: string(trigger) + name + " "})

				if w.onPick != nil {
					w.onPick(trigger, name)
				}
			},
		})
	}

	w.openSuggestions(ctx, items)
}

func (w *Autocomplete) openSuggestions(ctx *rasm.Context, items []rasm.MenuItem) {
	if len(items) == 0 {
		return
	}

	w.popup = menu.New(items, menu.Opt{})
	w.popup.Hot = 0

	r := w.CaretRect()
	p := w.popup.Placement()

	p.AtX, p.AtY = r.Min.X, r.Max.Y

	ctx.Popups.Open(w.popup, w, nil)
}

func (w *Autocomplete) dismiss(ctx *rasm.Context) {
	if w.popup == nil {
		return
	}

	if i := ctx.Popups.Index(w.popup); i >= 0 {
		ctx.Popups.CloseAfter(ctx.Popups.At(i - 1))
	}

	w.popup = nil
}

func (w *Autocomplete) popupKey(e *input.Event) bool {
	switch {
	case input.KeysymIs(e.Keysym, "Escape"):
		w.dismiss(w.Ctx())
	case input.KeysymIs(e.Keysym, "Up"), input.KeysymIs(e.Keysym, "Down"):
		w.popup.Key(e)
	case input.KeysymIs(e.Keysym, "Tab"), input.KeysymIs(e.Keysym, "Return"), input.KeysymIs(e.Keysym, "KP_Enter"):
		w.popup.Key(&input.Event{Keysym: "Return"})
	default:
		return false
	}

	return true
}

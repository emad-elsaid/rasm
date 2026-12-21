// SPDX-License-Identifier: GPL-3.0-or-later

package android

import (
	"time"
	"unicode/utf16"

	"github.com/emad-elsaid/rasm"
)

func (w *Window) syncKeyboard() {
	state, _ := w.ctx.ImeState()
	if state.Enabled == 0 {
		w.stopKeyboard()

		return
	}

	if w.ime && state.Restart == 0 {
		return
	}

	if w.imeTimer != nil {
		w.imeTimer.Stop()
	}

	w.ime = true
	w.editor = w.ctx.Focus
	w.previousText = nil
	w.generation = (w.generation + 1) & 0xffffff
	keyboard.Store(w.generation<<8 | 1)
	notify(wake, []byte{1, 0, 0, 0, 0, 0, 0, 0})

	w.imeTimer = w.After(32*time.Millisecond, w.readEditor)
}

func (w *Window) stopKeyboard() {
	if !w.ime {
		return
	}

	w.ime = false
	w.editor = nil
	w.imeTimer.Stop()

	w.previousText = nil

	keyboard.Store(2)
	notify(wake, []byte{1, 0, 0, 0, 0, 0, 0, 0})
}

func (w *Window) readEditor() {
	if keyboard.CompareAndSwap(0, 3) {
		notify(wake, []byte{1, 0, 0, 0, 0, 0, 0, 0})
	}

	w.imeTimer = w.After(32*time.Millisecond, w.readEditor)
}

func (w *Window) edit(n int, generation uint32) {
	if editorBusy.Load() == 0 {
		return
	}

	defer editorBusy.Store(0)

	if generation != w.generation || w.editor != w.ctx.Focus || !w.ime || !w.ctx.ImeTextFocus() {
		return
	}

	if n > len(editorText) {
		editorText = make([]uint16, max(128, 2*n))

		return
	}

	next := utf16.Decode(editorText[:n])

	i := 0
	for i < len(next) && i < len(w.previousText) && next[i] == w.previousText[i] {
		i++
	}

	for range w.previousText[i:] {
		w.ctx.Key("", "BackSpace", 0)
	}

	if i < len(next) {
		w.ctx.ImeEvent(rasm.ImeComposition, &rasm.ImeEvent{Result: string(next[i:])})
	}

	w.previousText = next
}

// SPDX-License-Identifier: GPL-3.0-or-later

package android

import (
	"encoding/binary"
	"time"
	"unicode/utf16"
)

const clipLimit = 1 << 19

// ClipGet reads plain text from Android's first clipboard item.
func (w *Window) ClipGet() (string, bool) {
	if !w.clip(1, nil) {
		return "", false
	}

	return string(decodeText(w.clipText, int(w.clipLength))), true
}

// ClipSet publishes plain text within Android's Binder transaction limit.
func (w *Window) ClipSet(text string) {
	if len(text) > 3*clipLimit {
		return
	}

	w.clip(2, utf16.Encode([]rune(text)))
}

func (w *Window) clip(command uint32, text []uint16) bool {
	n := len(text)
	if !w.active || w.clipCommand.Load() != 0 || n > clipLimit {
		return false
	}

	if w.clipText == nil {
		if err := resizeBuffer(&w.clipText, 2*clipLimit); err != nil {
			return false
		}
	}

	for i, unit := range text {
		binary.LittleEndian.PutUint16(w.clipText[2*i:], unit)
	}

	w.clipLength = int32(n)

	w.clipCommand.Store(command)
	w.notify(w.wake, []byte{1, 0, 0, 0, 0, 0, 0, 0})

	deadline := time.Now().Add(500 * time.Millisecond)
	for w.clipCommand.Load() != 0 {
		if time.Now().After(deadline) {
			return false
		}

		time.Sleep(time.Millisecond)
	}

	return w.clipLength >= 0
}

// SPDX-License-Identifier: GPL-3.0-or-later

package android

import (
	"sync/atomic"
	"time"
	"unicode/utf16"
)

// shared: only the Activity looper accesses the buffer while clipCommand is nonzero.
var (
	clipCommand atomic.Uint32
	clipLength  int32
	clipText    [1 << 19]uint16
)

// ClipGet reads plain text from Android's first clipboard item.
func (w *Window) ClipGet() (string, bool) {
	if !w.clip(1, nil) {
		return "", false
	}

	return string(utf16.Decode(clipText[:clipLength])), true
}

// ClipSet publishes plain text within Android's Binder transaction limit.
func (w *Window) ClipSet(text string) {
	if len(text) > 3*len(clipText) {
		return
	}

	w.clip(2, utf16.Encode([]rune(text)))
}

func (w *Window) clip(command uint32, text []uint16) bool {
	n := len(text)
	if !w.active || clipCommand.Load() != 0 || n > len(clipText) {
		return false
	}

	copy(clipText[:], text)

	clipLength = int32(n)

	clipCommand.Store(command)
	notify(wake, []byte{1, 0, 0, 0, 0, 0, 0, 0})

	deadline := time.Now().Add(500 * time.Millisecond)
	for clipCommand.Load() != 0 {
		if time.Now().After(deadline) {
			return false
		}

		time.Sleep(time.Millisecond)
	}

	return clipLength >= 0
}

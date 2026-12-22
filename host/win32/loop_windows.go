// SPDX-License-Identifier: GPL-3.0-or-later

package win32

import (
	"runtime"
	"sync/atomic"
	"time"

	"golang.org/x/sys/windows"
)

type message struct {
	hwnd    uintptr
	id      uint32
	wp, lp  uintptr
	stamp   uint32
	x, y    int32
	private uint32
}

type timer struct {
	due     time.Time
	fn      func()
	stopped atomic.Bool
}

func (t *timer) Stop() {
	t.stopped.Store(true)
}

func windowProc(hwnd, id, wp, lp, _ uintptr, w *Window) uintptr {
	if id == 0x82 { // WM_NCDESTROY
		_, _, _ = w.class.removeSubclass.Call(hwnd, windows.NewCallback(windowProc), 1)
		defer close(w.detached)
	} else if w.IsOpen() {
		if result, handled := w.message(id, wp, lp); handled {
			return result
		}
	}

	result, _, _ := w.class.defaultSubclass.Call(hwnd, id, wp, lp)
	runtime.KeepAlive(w)

	return result
}

// SPDX-License-Identifier: GPL-3.0-or-later

package win32

import (
	"strings"
	"unsafe"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/host/hostutil"
	"golang.org/x/sys/windows"
)

const unicodeText = 13

// shared: the Windows clipboard transfers ownership of movable global memory.
var (
	kernel         = windows.NewLazySystemDLL("kernel32.dll")
	copyMemory     = kernel.NewProc("RtlMoveMemory")
	globalLock     = kernel.NewProc("GlobalLock")
	globalUnlock   = kernel.NewProc("GlobalUnlock")
	openClipboard  = user.NewProc("OpenClipboard")
	closeClipboard = user.NewProc("CloseClipboard")
)

// ClipGet reads Unicode text and normalizes Windows line endings.
func (w *Window) ClipGet() (string, bool) {
	if !w.active() {
		return "", false
	}

	ok, _, _ := openClipboard.Call(w.hwnd)
	if ok == 0 {
		return "", false
	}

	defer func() { _, _, _ = closeClipboard.Call() }()

	h, _, _ := user.NewProc("GetClipboardData").Call(unicodeText)
	size, _, _ := kernel.NewProc("GlobalSize").Call(h)

	if size < 2 || size > 64<<20 {
		return "", false
	}

	ptr, _, _ := globalLock.Call(h)
	if ptr == 0 {
		return "", false
	}

	defer func() { _, _, _ = globalUnlock.Call(h) }()

	buf := make([]uint16, size/2)

	_, _, _ = copyMemory.Call(uintptr(unsafe.Pointer(&buf[0])), ptr, size&^1)

	return strings.ReplaceAll(windows.UTF16ToString(buf), "\r\n", "\n"), true
}

// ClipImage reads the registered PNG clipboard format, excluding bitmap-only offers.
func (w *Window) ClipImage() (rasm.ClipboardImage, bool) {
	if !w.active() {
		return rasm.ClipboardImage{}, false
	}

	name, _ := windows.UTF16PtrFromString("PNG")
	format, _, _ := user.NewProc("RegisterClipboardFormatW").Call(uintptr(unsafe.Pointer(name)))

	if format == 0 {
		return rasm.ClipboardImage{}, false
	}

	ok, _, _ := openClipboard.Call(w.hwnd)
	if ok == 0 {
		return rasm.ClipboardImage{}, false
	}

	defer func() { _, _, _ = closeClipboard.Call() }()

	h, _, _ := user.NewProc("GetClipboardData").Call(format)
	size, _, _ := kernel.NewProc("GlobalSize").Call(h)

	if size == 0 || size > uintptr(hostutil.ClipboardBudget()) {
		return rasm.ClipboardImage{}, false
	}

	ptr, _, _ := globalLock.Call(h)
	if ptr == 0 {
		return rasm.ClipboardImage{}, false
	}

	defer func() { _, _, _ = globalUnlock.Call(h) }()

	data := make([]byte, size)

	_, _, _ = copyMemory.Call(uintptr(unsafe.Pointer(&data[0])), ptr, size)

	return rasm.ClipboardImage{MIME: "image/png", Data: data}, true
}

// ClipSet publishes a NUL-terminated Unicode string to the system clipboard.
func (w *Window) ClipSet(s string) {
	if !w.active() {
		return
	}

	s = strings.ReplaceAll(s, "\r\n", "\n")

	buf, err := windows.UTF16FromString(strings.ReplaceAll(s, "\n", "\r\n"))
	if err != nil {
		return
	}

	ok, _, _ := openClipboard.Call(w.hwnd)
	if ok == 0 {
		return
	}

	defer func() { _, _, _ = closeClipboard.Call() }()

	size := uintptr(len(buf)) * 2
	h, _, _ := kernel.NewProc("GlobalAlloc").Call(2, size)

	if h == 0 {
		return
	}

	ptr, _, _ := globalLock.Call(h)
	if ptr != 0 {
		_, _, _ = copyMemory.Call(ptr, uintptr(unsafe.Pointer(&buf[0])), size)
		_, _, _ = globalUnlock.Call(h)

		if emptied, _, _ := user.NewProc("EmptyClipboard").Call(); emptied != 0 {
			if result, _, _ := user.NewProc("SetClipboardData").Call(unicodeText, h); result != 0 {
				return
			}
		}
	}

	_, _, _ = kernel.NewProc("GlobalFree").Call(h)
}

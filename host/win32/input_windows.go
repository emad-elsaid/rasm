// SPDX-License-Identifier: GPL-3.0-or-later

package win32

import (
	"math"
	"strconv"
	"strings"
	"unicode/utf16"
	"unsafe"

	"github.com/emad-elsaid/rasm"
	"golang.org/x/sys/windows"
)

type point struct{ x, y int32 }

type mouseTrack struct {
	size, flags uint32
	hwnd        uintptr
	hover       uint32
}

// shared: Win32 input procedures are independent of the window receiving the event.
var (
	getKeyState    = user.NewProc("GetKeyState")
	setCapture     = user.NewProc("SetCapture")
	releaseCapture = user.NewProc("ReleaseCapture")
	trackMouse     = user.NewProc("TrackMouseEvent")
	loadCursor     = user.NewProc("LoadCursorW")
	setCursor      = user.NewProc("SetCursor")
	screenToClient = user.NewProc("ScreenToClient")
	shell          = windows.NewLazySystemDLL("shell32.dll")
)

// SetCursor selects the system cursor for this client area.
func (w *Window) SetCursor(cursor int) {
	if !w.active() {
		return
	}

	id := uintptr(32512)

	switch cursor {
	case rasm.CursorText:
		id = 32513
	case rasm.CursorCrosshair:
		id = 32515
	case rasm.CursorEW:
		id = 32644
	case rasm.CursorNS:
		id = 32645
	case rasm.CursorMove:
		id = 32646
	case rasm.CursorNotAllowed:
		id = 32648
	case rasm.CursorHand:
		id = 32649
	}

	w.cursor, _, _ = loadCursor.Call(0, id)
	w.applyCursor()
}

// Warp moves the pointer to client pixel coordinates.
func (w *Window) Warp(x, y int) {
	if !w.active() {
		return
	}

	if x < math.MinInt32 || x > math.MaxInt32 || y < math.MinInt32 || y > math.MaxInt32 {
		return
	}

	p := point{int32(x), int32(y)}
	ok, _, _ := user.NewProc("ClientToScreen").Call(w.hwnd, uintptr(unsafe.Pointer(&p)))

	if ok != 0 {
		_, _, _ = user.NewProc("SetCursorPos").Call(intArg(p.x), intArg(p.y))
	}
}

func (w *Window) applyCursor() {
	if w.cursor == 0 {
		w.cursor, _, _ = loadCursor.Call(0, 32512)
	}

	_, _, _ = setCursor.Call(w.cursor)
}

func (w *Window) input(id, wp, lp uintptr) bool {
	switch id {
	case 0x233: // WM_DROPFILES
		w.dropFiles(wp)
	case 0x100, 0x101, 0x104, 0x105:
		return w.key(id, wp, lp)
	case 0x102:
		w.character(rune(wp&0xffff), lp)
	case 0x200, 0x201, 0x202, 0x204, 0x205, 0x207, 0x208, 0x20a, 0x20e:
		w.mouse(id, wp, lp)

	case 0x2a3: // WM_MOUSELEAVE
		w.tracking = false
		if !w.captured {
			w.ctx.Motion(-100000, -100000, modifiers())
		}

	case 0x215: // WM_CAPTURECHANGED
		if w.captured {
			w.captured = false
			w.ctx.Cancel(modifiers())
		}
	default:
		return false
	}

	return true
}

func (w *Window) dropFiles(handle uintptr) {
	defer func() { _, _, _ = shell.NewProc("DragFinish").Call(handle) }()

	var p point

	inside, _, _ := shell.NewProc("DragQueryPoint").Call(handle, uintptr(unsafe.Pointer(&p)))

	if inside == 0 {
		return
	}

	query := shell.NewProc("DragQueryFileW")
	count, _, _ := query.Call(handle, 0xffffffff, 0, 0)

	var paths []string

	for i := range count {
		n, _, _ := query.Call(handle, i, 0, 0)
		if n == 0 || n > 32767 {
			continue
		}

		buf := make([]uint16, n+1)
		read, _, _ := query.Call(handle, i, uintptr(unsafe.Pointer(&buf[0])), n+1)

		if read == n {
			paths = append(paths, windows.UTF16ToString(buf))
		}
	}

	w.ctx.DropFiles(int(p.x), int(p.y), paths)
}

func signedWord(v uintptr) int32 {
	return int32(v&0x7fff) - int32(v&0x8000)
}

func (w *Window) mouse(id, wp, lp uintptr) {
	p := point{signedWord(lp), signedWord(lp >> 16)}
	mods := modifiers()

	if id == 0x20a || id == 0x20e {
		_, _, _ = screenToClient.Call(w.hwnd, uintptr(unsafe.Pointer(&p)))

		delta := float32(signedWord(wp>>16)) / 120
		dx, dy := float32(0), delta

		if id == 0x20e {
			dx, dy = delta, 0
		}

		w.ctx.Scroll(int(p.x), int(p.y), dx, dy, mods)

		return
	}

	x, y := int(p.x), int(p.y)
	if id == 0x200 {
		w.motion(x, y, wp, mods)

		return
	}

	if id == 0x201 || id == 0x204 || id == 0x207 {
		_, _, _ = setCapture.Call(w.hwnd)
		w.captured = true
	} else if wp&0x13 == 0 && w.captured {
		w.captured = false
		_, _, _ = releaseCapture.Call()
	}

	switch id {
	case 0x201:
		w.ctx.Press(x, y, mods|rasm.Button1)
	case 0x202:
		w.ctx.Release(x, y, mods)
	case 0x204:
		w.ctx.ContextMenu(x, y, mods)
	case 0x205:
		w.ctx.Button(x, y, 3, true, mods)
	case 0x207, 0x208:
		w.ctx.Button(x, y, 2, id == 0x208, mods)
	}
}

func (w *Window) motion(x, y int, flags uintptr, mods int) {
	if !w.tracking {
		t := mouseTrack{flags: 2, hwnd: w.hwnd}

		t.size = uint32(unsafe.Sizeof(t))

		ok, _, _ := trackMouse.Call(uintptr(unsafe.Pointer(&t)))

		w.tracking = ok != 0
	}

	if flags&1 != 0 {
		mods |= rasm.Button1
	}

	if flags&2 != 0 {
		mods |= rasm.Button3
	}

	if flags&16 != 0 {
		mods |= rasm.Button2
	}

	w.ctx.Motion(x, y, mods)
}

func (w *Window) key(id, vk, lp uintptr) bool {
	mods := modifiers()
	name := keyName(vk, lp)

	if id == 0x101 || id == 0x105 {
		scan := lp >> 16 & 0x1ff
		if typed, ok := w.keys[scan]; ok {
			name = typed

			delete(w.keys, scan)
		}

		w.ctx.KeyRelease(name, mods)

		return id == 0x101
	}

	if id == 0x104 && vk == 0x73 {
		return false
	}

	alphanumeric := vk >= '0' && vk <= '9' || vk >= 'A' && vk <= 'Z'
	keypad := vk >= 0x60 && vk <= 0x6f
	punctuation := vk >= 0xba && vk <= 0xe2

	if vk == 0x20 || alphanumeric || keypad || punctuation {
		if mods&(rasm.Ctrl|rasm.Alt) == 0 || pressed(0xa5) {
			return true
		}
	}

	if name != "" {
		delete(w.keys, lp>>16&0x1ff)

		return w.ctx.Key("", name, mods) != 0
	}

	return false
}

func (w *Window) character(ch rune, lp uintptr) {
	if ch >= 0xd800 && ch <= 0xdbff {
		w.surrogate = ch

		return
	}

	if w.surrogate != 0 && utf16.IsSurrogate(ch) {
		ch = utf16.DecodeRune(w.surrogate, ch)
	}

	w.surrogate = 0

	mods := modifiers()

	if pressed(0xa5) {
		mods &^= rasm.Ctrl | rasm.Alt
	}

	if ch < 32 || ch == 127 || mods&rasm.Ctrl != 0 {
		return
	}

	name := strings.ToLower(string(ch))
	if ch == ' ' {
		name = "space"
	}

	w.keys[lp>>16&0x1ff] = name
	w.ctx.Key(string(ch), name, mods)
}

func pressed(vk uintptr) bool {
	state, _, _ := getKeyState.Call(vk)

	return state&0x8000 != 0
}

func modifiers() int {
	var mods int

	if pressed(0x10) {
		mods |= rasm.Shift
	}

	if pressed(0x11) {
		mods |= rasm.Ctrl
	}

	if pressed(0x12) {
		mods |= rasm.Alt
	}

	return mods
}

func keyName(vk, lp uintptr) string {
	if vk == 13 && lp&(1<<24) != 0 {
		return "KP_Enter"
	}

	if vk >= 0x70 && vk <= 0x87 {
		return "F" + strconv.Itoa(int(vk)-0x6f)
	}

	if vk >= '0' && vk <= '9' || vk >= 'A' && vk <= 'Z' {
		return strings.ToLower(string(rune(vk)))
	}

	names := [...]string{
		8: "BackSpace", 9: "Tab", 13: "Return", 16: "Shift_L", 17: "Control_L", 18: "Alt_L", 27: "Escape",
		32: "space", 33: "Prior", 34: "Next", 35: "End", 36: "Home", 37: "Left", 38: "Up", 39: "Right", 40: "Down",
		45: "Insert", 46: "Delete", 0xba: ";", 0xbb: "=", 0xbc: ",", 0xbd: "-", 0xbe: ".", 0xbf: "/", 0xc0: "`",
		0xdb: "[", 0xdc: "\\", 0xdd: "]", 0xde: "'",
	}
	if vk < uintptr(len(names)) {
		return names[vk]
	}

	return ""
}

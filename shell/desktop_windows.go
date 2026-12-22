// SPDX-License-Identifier: GPL-3.0-or-later

package shell

import (
	"errors"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"unsafe"

	"github.com/emad-elsaid/rasm"
	"golang.org/x/sys/windows"
)

const (
	trayEvent    = 0x8001
	trayRestore  = 0x8002
	trayStop     = 0x8003
	trayCallback = 0x8004
	nimAdd       = 0
	nimModify    = 1
	nimDelete    = 2
	nifMessage   = 1
	nifIcon      = 2
	nifTip       = 4
	nifInfo      = 16
)

type notifyIconData struct {
	size                uint32
	hwnd                uintptr
	id, flags, callback uint32
	icon                uintptr
	tip                 [128]uint16
	state, mask         uint32
	info                [256]uint16
	timeout             uint32
	title               [64]uint16
	infoFlags           uint32
	guid                windows.GUID
	balloonIcon         uintptr
}

type windowsTray struct {
	user32, shell32        *windows.LazyDLL
	postMessage, shellIcon *windows.LazyProc
	tray                   *Tray
	hwnd                   uintptr
	done                   chan struct{}
}

func desktopFeatures() int {
	return ShellFeatureTray | ShellFeatureNotify | ShellFeatureProgress | ShellFeatureRecent
}

func addRecentFile(_, path string) bool {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return false
	}

	name, err := windows.UTF16PtrFromString(absolute)
	if err != nil {
		return false
	}

	lib, err := windows.LoadLibraryEx("shell32.dll", 0, windows.LOAD_LIBRARY_SEARCH_SYSTEM32)
	if err != nil {
		return false
	}

	defer func() { _ = windows.FreeLibrary(lib) }()

	add, err := windows.GetProcAddress(lib, "SHAddToRecentDocs")
	if err != nil {
		return false
	}

	_, _, _ = syscall.SyscallN(add, 3, uintptr(unsafe.Pointer(name)))

	return true
}

func notifyDesktop(_, title, body, icon string) int {
	if body == "" {
		body, title = title, ""
	}

	data := &notifyIconData{flags: nifInfo, infoFlags: 1}
	if !copyWide(data.title[:], title) || !copyWide(data.info[:], body) {
		return 0
	}

	if _, err := startTray(nil, icon, data); err != nil {
		return 0
	}

	return 1
}

func openTray(t *Tray) (trayDriver, error) {
	data := &notifyIconData{flags: nifTip}
	if !copyWide(data.tip[:], t.tooltip) {
		return nil, errors.New("shell: invalid tooltip")
	}

	d, err := startTray(t, t.icon, data)
	if err != nil {
		return nil, err
	}

	return d, nil
}

func copyWide(dst []uint16, text string) bool {
	words, err := windows.UTF16FromString(text)
	if err != nil {
		return false
	}

	n := copy(dst[:len(dst)-1], words)
	if n > 0 && words[n-1] >= 0xd800 && words[n-1] <= 0xdbff {
		n--
	}

	dst[n] = 0

	return true
}

func (d *windowsTray) send(data *notifyIconData, op uintptr) bool {
	data.size = uint32(unsafe.Sizeof(*data))

	ok, _, _ := d.shellIcon.Call(op, uintptr(unsafe.Pointer(data)))

	return ok != 0
}

func (d *windowsTray) sendIcon(data *notifyIconData, op uintptr, icon string) bool {
	if icon != "" {
		path, err := windows.UTF16PtrFromString(icon)
		if err != nil {
			return false
		}

		data.icon, _, _ = d.user32.NewProc("LoadImageW").Call(0, uintptr(unsafe.Pointer(path)), 1, 0, 0, 0x50)
	}

	switch {
	case data.icon != 0:
		defer func() { _, _, _ = d.user32.NewProc("DestroyIcon").Call(data.icon) }()

		if data.flags&nifInfo != 0 {
			data.infoFlags, data.balloonIcon = 4, data.icon
		}
	case icon != "" && op == nimModify:
		return false
	default:
		data.icon, _, _ = d.user32.NewProc("LoadIconW").Call(0, 32512)
	}

	data.flags |= nifIcon

	return data.icon != 0 && d.send(data, op)
}

func (d *windowsTray) updateIcon(icon string) bool {
	data := notifyIconData{hwnd: d.hwnd}

	return d.sendIcon(&data, nimModify, icon)
}

func (d *windowsTray) updateTooltip(tooltip string) bool {
	data := notifyIconData{hwnd: d.hwnd, flags: nifTip}

	return copyWide(data.tip[:], tooltip) && d.send(&data, nimModify)
}

func (d *windowsTray) updateMenu([]rasm.MenuItem) bool {
	return true // The popup is built from the latest snapshot on right-click.
}

func (d *windowsTray) close() {
	defer d.release()

	select {
	case <-d.done:
		return
	default:
	}

	if ok, _, _ := d.postMessage.Call(d.hwnd, trayStop, 0, 0); ok == 0 {
		_, _, _ = d.user32.NewProc("SendMessageW").Call(d.hwnd, trayStop, 0, 0)
	}

	<-d.done
}

func (d *windowsTray) release() {
	_ = windows.FreeLibrary(windows.Handle(d.shell32.Handle()))
	_ = windows.FreeLibrary(windows.Handle(d.user32.Handle()))
}

type classDescriptor struct {
	style                              uint32
	proc                               uintptr
	classExtra, windowExtra            int32
	instance, icon, cursor, background uintptr
	menu, name                         *uint16
}

func (d *windowsTray) registerClass() (*classDescriptor, error) {
	var instance windows.Handle

	if err := windows.GetModuleHandleEx(2, nil, &instance); err != nil {
		return nil, err
	}

	id := strconv.FormatUint(uint64(windows.GetCurrentThreadId()), 10)
	name, _ := windows.UTF16PtrFromString("Rasm.shell." + id)
	class := classDescriptor{instance: uintptr(instance), name: name, proc: windows.NewCallback(trayProc)}

	if atom, _, err := d.user32.NewProc("RegisterClassW").Call(uintptr(unsafe.Pointer(&class))); atom == 0 {
		return nil, err
	}

	return &class, nil
}

// A static callback reuses one Go callback slot across tray lifetimes.
func trayProc(hwnd, msg, wp, lp uintptr) uintptr {
	name, _ := windows.UTF16PtrFromString("user32.dll")
	user := windows.DLL{Name: "user32.dll"}

	if windows.GetModuleHandleEx(windows.GET_MODULE_HANDLE_EX_FLAG_UNCHANGED_REFCOUNT, name, &user.Handle) != nil {
		return 0
	}

	switch msg {
	case trayCallback:
		_, _, _ = user.MustFindProc("PostMessageW").Call(hwnd, trayEvent, wp, lp)
	case trayStop:
		_, _, _ = user.MustFindProc("EndMenu").Call()
		_, _, _ = user.MustFindProc("PostQuitMessage").Call(0)
	case 0x10:
		return 0
	default:
		if msg >= 0xc000 {
			taskbar, _ := windows.UTF16PtrFromString("TaskbarCreated")
			restart, _, _ := user.MustFindProc("RegisterWindowMessageW").Call(uintptr(unsafe.Pointer(taskbar)))

			if msg == restart {
				_, _, _ = user.MustFindProc("PostMessageW").Call(hwnd, trayRestore, 0, 0)

				return 0
			}
		}

		result, _, _ := user.MustFindProc("DefWindowProcW").Call(hwnd, msg, wp, lp)

		return result
	}

	return 0
}

func startTray(t *Tray, icon string, data *notifyIconData) (*windowsTray, error) {
	d := &windowsTray{
		tray: t, done: make(chan struct{}),
		user32:  windows.NewLazySystemDLL("user32.dll"),
		shell32: windows.NewLazySystemDLL("shell32.dll"),
	}
	if err := d.user32.Load(); err != nil {
		return nil, err
	}

	if err := d.shell32.Load(); err != nil {
		_ = windows.FreeLibrary(windows.Handle(d.user32.Handle()))

		return nil, err
	}

	d.shellIcon = d.shell32.NewProc("Shell_NotifyIconW")
	d.postMessage = d.user32.NewProc("PostMessageW")

	ready := make(chan error)

	go d.run(icon, data, ready)

	if err := <-ready; err != nil {
		<-d.done

		if t != nil {
			d.release()
		}

		return nil, err
	}

	return d, nil
}

func (d *windowsTray) run(icon string, data *notifyIconData, ready chan<- error) {
	defer close(d.done)

	runtime.LockOSThread()

	defer runtime.UnlockOSThread()

	if d.tray == nil {
		defer d.release()
	}

	class, err := d.registerClass()
	if err != nil {
		ready <- err

		return
	}

	defer func() {
		_, _, _ = d.user32.NewProc("UnregisterClassW").Call(uintptr(unsafe.Pointer(class.name)), class.instance)
	}()

	d.create(class, icon, data, ready)
}

func (d *windowsTray) create(class *classDescriptor, icon string, data *notifyIconData, ready chan<- error) {
	hwnd, _, err := d.user32.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(class.name)), 0,
		0x80000000, 0, 0, 0, 0, 0, 0, class.instance, 0)
	if hwnd == 0 {
		ready <- err

		return
	}

	defer func() { _, _, _ = d.user32.NewProc("DestroyWindow").Call(hwnd) }()

	d.hwnd, data.hwnd = hwnd, hwnd

	data.flags |= nifMessage

	data.callback = trayCallback

	if !d.sendIcon(data, nimAdd, icon) {
		ready <- errors.New("shell: could not add notification icon")

		return
	}

	defer d.send(&notifyIconData{hwnd: hwnd}, nimDelete)

	if d.tray == nil {
		if timer, _, err := d.user32.NewProc("SetTimer").Call(hwnd, 1, 30000, 0); timer == 0 {
			ready <- err

			return
		}
	}

	ready <- nil

	d.pump()
}

func (d *windowsTray) pump() {
	var msg struct {
		hwnd                uintptr
		message             uint32
		wp, lp              uintptr
		time, x, y, private uint32
	}

	get := d.user32.NewProc("GetMessageW")
	dispatch := d.user32.NewProc("DispatchMessageW")

	for {
		status, _, _ := get.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if status == 0 || status&0x80000000 != 0 {
			return
		}

		switch {
		case d.tray == nil && msg.message == 0x113:
			return
		case msg.message == trayEvent:
			if d.tray != nil {
				d.activate(msg.lp)
			} else if msg.lp >= 0x403 && msg.lp <= 0x405 {
				return
			}
		case msg.message == trayRestore && d.tray != nil:
			d.restore()
		default:
			_, _, _ = dispatch.Call(uintptr(unsafe.Pointer(&msg)))
		}
	}
}

func (d *windowsTray) restore() {
	t := d.tray
	t.mu.Lock()
	defer t.mu.Unlock()

	data := notifyIconData{hwnd: d.hwnd, flags: nifMessage | nifTip, callback: trayCallback}
	copyWide(data.tip[:], t.tooltip)
	d.sendIcon(&data, nimAdd, t.icon)
}

func (d *windowsTray) activate(event uintptr) {
	t := d.tray

	var point struct{ x, y int32 }

	_, _, _ = d.user32.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&point)))

	x, y := point.x, point.y

	switch event {
	case 0x202, 0x401:
		t.enqueue(func() { t.emit(rasm.EvActivate, nil, float64(x), float64(y)) })
	case 0x205, 0x7b:
		t.mu.Lock()

		items := rasm.MenuSpecCopy(t.menu)
		t.mu.Unlock()

		if len(items) != 0 {
			d.popup(items, x, y)
		}
	}
}

func (d *windowsTray) popup(items []rasm.MenuItem, x, y int32) {
	var commands []rasm.MenuItem

	menu := d.popupMenu(items, &commands)

	if menu == 0 {
		return
	}

	defer func() { _, _, _ = d.user32.NewProc("DestroyMenu").Call(menu) }()

	_, _, _ = d.user32.NewProc("SetForegroundWindow").Call(d.hwnd)

	// Win32 reads signed 32-bit screen coordinates from the low word of each argument.
	coord := func(v int32) uintptr { return uintptr(int64(v) & 0xffffffff) }
	id, _, _ := d.user32.NewProc("TrackPopupMenu").Call(menu, 0x182, coord(x), coord(y), 0, d.hwnd, 0)

	_, _, _ = d.postMessage.Call(d.hwnd, 0, 0, 0)

	if id > 0 && id <= uintptr(len(commands)) {
		d.tray.selectItem(commands[id-1])
	}
}

func (d *windowsTray) popupMenu(items []rasm.MenuItem, commands *[]rasm.MenuItem) uintptr {
	menu, _, _ := d.user32.NewProc("CreatePopupMenu").Call()
	if menu == 0 {
		return 0
	}

	for _, item := range items {
		if !d.appendCommand(menu, item, commands) {
			_, _, _ = d.user32.NewProc("DestroyMenu").Call(menu)

			return 0
		}
	}

	return menu
}

func (d *windowsTray) appendCommand(menu uintptr, item rasm.MenuItem, commands *[]rasm.MenuItem) bool {
	appendMenu := d.user32.NewProc("AppendMenuW")
	if item.Text == "-" {
		ok, _, _ := appendMenu.Call(menu, 0x800, 0, 0)

		return ok != 0
	}

	label := item.Text
	if item.Shortcut != "" {
		label += "\t" + item.Shortcut
	}

	text, err := windows.UTF16PtrFromString(strings.ReplaceAll(label, "&", "&&"))
	if err != nil {
		return false
	}

	var flags, id uintptr

	if item.Enabled == 0 {
		flags |= 1
	}

	if item.Checked > 0 {
		flags |= 8
	}

	if len(item.Sub) != 0 {
		flags |= 16

		id = d.popupMenu(item.Sub, commands)

		if id == 0 {
			return false
		}
	} else {
		*commands = append(*commands, item)
		id = uintptr(len(*commands))
	}

	ok, _, _ := appendMenu.Call(menu, flags, id, uintptr(unsafe.Pointer(text)))
	if ok == 0 && len(item.Sub) != 0 {
		_, _, _ = d.user32.NewProc("DestroyMenu").Call(id)
	}

	return ok != 0
}

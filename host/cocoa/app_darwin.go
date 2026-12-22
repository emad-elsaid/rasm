//go:build !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package cocoa

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

type (
	point struct{ X, Y float64 }
	rect  struct{ X, Y, W, H float64 }
)

func viewClass() string {
	return fmt.Sprintf("RasmContentView_%p", methods)
}

// Application owns related windows and their main-thread event loop.
type Application struct {
	mu         sync.Mutex
	failLoop   func(error)
	badgeOwner *Window
	id, mode   objc.ID
	wakeEvent  objc.ID
	waiting    atomic.Bool
	windows    map[objc.ID]*Window
	cg         graphics
}

func init() {
	runtime.LockOSThread()
}

func class(name string) objc.ID {
	return objc.ID(objc.GetClass(name))
}

func send(id objc.ID, name string, args ...any) objc.ID {
	return id.Send(objc.RegisterName(name), args...)
}

func get[T any](id objc.ID, name string, args ...any) T {
	return objc.Send[T](id, objc.RegisterName(name), args...)
}

func str(s string) objc.ID {
	return send(class("NSString"), "stringWithUTF8String:", s)
}

func text(id objc.ID) string {
	if id == 0 {
		return ""
	}

	return get[string](id, "UTF8String")
}

func pool() func() {
	p := send(class("NSAutoreleasePool"), "new")

	return func() {
		send(p, "drain")
	}
}

// NewApplication creates a loop owner; the first window initializes AppKit.
func NewApplication() *Application {
	return new(Application)
}

// Close releases idle application resources after the last window and loop exit.
func (app *Application) Close() {
	if app.id == 0 || len(app.windows) != 0 || app.failLoop != nil {
		return
	}

	app.mu.Lock()
	defer app.mu.Unlock()

	send(app.wakeEvent, "release")
	send(app.mode, "release")

	app.id, app.mode, app.wakeEvent = 0, 0, 0
	_ = purego.Dlclose(app.cg.lib)
	app.cg = graphics{}
}

func (app *Application) start() error {
	if class("NSApplication") == 0 {
		if _, err := purego.Dlopen(
			"/System/Library/Frameworks/AppKit.framework/AppKit",
			purego.RTLD_LAZY|purego.RTLD_GLOBAL,
		); err != nil {
			return fmt.Errorf("cocoa: load AppKit: %w", err)
		}
	}

	if !get[bool](class("NSThread"), "isMainThread") {
		return errors.New("cocoa: open windows from main on the initial OS thread")
	}

	if app.id != 0 {
		return nil
	}

	defer pool()()

	first := class(viewClass()) == 0
	if first {
		protocols := []*objc.Protocol{objc.GetProtocol("NSTextInputClient")}

		if _, err := objc.RegisterClass(viewClass(), objc.GetClass("NSView"), protocols, nil, methods()); err != nil {
			return fmt.Errorf("cocoa: register view: %w", err)
		}
	}

	if err := app.cg.load(); err != nil {
		return err
	}

	app.windows = make(map[objc.ID]*Window)
	app.launch(first)

	return nil
}

func (app *Application) launch(first bool) {
	app.mode = send(str("kCFRunLoopDefaultMode"), "retain")
	app.id = send(class("NSApplication"), "sharedApplication")

	event := send(class("NSEvent"),
		"otherEventWithType:location:modifierFlags:timestamp:windowNumber:context:subtype:data1:data2:",
		15, point{}, 0, 0.0, 0, 0, int16(0), 0, 0)

	app.wakeEvent = send(event, "retain")
	if first {
		send(app.id, "setActivationPolicy:", 0)
		send(app.id, "finishLaunching")
	}
}

func (app *Application) wake() {
	if app == nil || !app.waiting.Swap(false) {
		return
	}

	runtime.LockOSThread()

	defer runtime.UnlockOSThread()
	defer pool()()

	app.mu.Lock()
	defer app.mu.Unlock()

	if app.wakeEvent != 0 {
		send(app.id, "postEvent:atStart:", app.wakeEvent, true)
	}
}

func windowFor(view objc.ID) *Window {
	block := objc.Block(send(view, "rasmOwner"))
	if block == 0 {
		return nil
	}

	w, _ := objc.InvokeBlock[*Window](block)

	return w
}

func methods() []objc.MethodDef {
	var (
		owner     func(objc.ID, objc.SEL) objc.ID
		associate func(objc.ID, objc.SEL, objc.ID, uintptr)
	)

	purego.RegisterLibFunc(&owner, purego.RTLD_DEFAULT, "objc_getAssociatedObject")
	purego.RegisterLibFunc(&associate, purego.RTLD_DEFAULT, "objc_setAssociatedObject")

	ownerKey := objc.RegisterName("rasmOwner")
	defs := []objc.MethodDef{
		{Cmd: ownerKey, Fn: owner},
		{Cmd: objc.RegisterName("setRasmOwner:"), Fn: func(view objc.ID, _ objc.SEL, block objc.ID) {
			associate(view, ownerKey, block, 1) // OBJC_ASSOCIATION_RETAIN_NONATOMIC
		}},
		{Cmd: objc.RegisterName("acceptsFirstResponder"), Fn: func(objc.ID, objc.SEL) bool { return true }},
		{Cmd: objc.RegisterName("windowShouldClose:"), Fn: shouldClose},
		{Cmd: objc.RegisterName("windowWillClose:"), Fn: willClose},
		{Cmd: objc.RegisterName("windowDidBecomeKey:"), Fn: focus},
		{Cmd: objc.RegisterName("windowDidResignKey:"), Fn: focus},
		{Cmd: objc.RegisterName("windowDidResize:"), Fn: resize},
		{Cmd: objc.RegisterName("windowDidChangeBackingProperties:"), Fn: resize},
		{Cmd: objc.RegisterName("windowDidChangeScreen:"), Fn: resize},
		{Cmd: objc.RegisterName("keyDown:"), Fn: key},
		{Cmd: objc.RegisterName("keyUp:"), Fn: key},
	}

	for _, name := range []string{
		"mouseDown:", "mouseUp:", "mouseMoved:", "mouseDragged:", "rightMouseDown:",
		"rightMouseUp:", "otherMouseDown:", "otherMouseUp:", "scrollWheel:", "mouseExited:",
		"rightMouseDragged:", "otherMouseDragged:",
	} {
		defs = append(defs, objc.MethodDef{Cmd: objc.RegisterName(name), Fn: mouse})
	}

	return append(defs, textMethods()...)
}

func shouldClose(view objc.ID, _ objc.SEL, _ objc.ID) bool {
	w := windowFor(view)
	if w == nil || w.cb.OnClose == nil {
		return true
	}

	return w.cb.OnClose(w.cb.Data, w) && w.IsOpen()
}

func willClose(view objc.ID, _ objc.SEL, _ objc.ID) {
	if w := windowFor(view); w != nil {
		w.closed()
	}
}

func focus(view objc.ID, sel objc.SEL, _ objc.ID) {
	w := windowFor(view)
	if w == nil {
		return
	}

	active := sel == objc.RegisterName("windowDidBecomeKey:")
	if !active {
		w.ctx.KeyHeld = ""
		w.controlClick = false
		w.ctx.Cancel(0)
	}

	if w.cb.OnFocus != nil {
		w.cb.OnFocus(w.cb.Data, w, active)
	}
}

func resize(view objc.ID, sel objc.SEL, _ objc.ID) {
	if w := windowFor(view); w != nil {
		if sel == objc.RegisterName("windowDidChangeScreen:") {
			w.stopDisplayLink()
		}

		w.syncSize()

		if get[bool](view, "inLiveResize") && !w.drawing {
			w.tick(time.Now())
		}
	}
}

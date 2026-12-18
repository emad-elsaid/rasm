//go:build !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package cocoa

import (
	"errors"
	"fmt"
	"runtime"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

type (
	point struct{ X, Y float64 }
	rect  struct{ X, Y, W, H float64 }
)

// shared: AppKit has one application and event queue per process.
var app struct {
	id, viewClass, mode objc.ID
	windows             map[objc.ID]*Window
	cg                  graphics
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

func start() error {
	if _, err := purego.Dlopen(
		"/System/Library/Frameworks/AppKit.framework/AppKit",
		purego.RTLD_LAZY|purego.RTLD_GLOBAL,
	); err != nil {
		return fmt.Errorf("cocoa: load AppKit: %w", err)
	}
	if !get[bool](class("NSThread"), "isMainThread") {
		return errors.New("cocoa: open windows from main on the initial OS thread")
	}
	if app.id != 0 {
		return nil
	}
	defer pool()()
	if err := app.cg.load(); err != nil {
		return err
	}
	protocols := []*objc.Protocol{objc.GetProtocol("NSTextInputClient")}
	view, err := objc.RegisterClass("BUIContentView", objc.GetClass("NSView"), protocols, nil, methods())
	if err != nil {
		return fmt.Errorf("cocoa: register view: %w", err)
	}
	app.viewClass = objc.ID(view)
	app.windows = make(map[objc.ID]*Window)
	app.mode = send(str("kCFRunLoopDefaultMode"), "retain")
	app.id = send(class("NSApplication"), "sharedApplication")
	send(app.id, "setActivationPolicy:", 0)
	send(app.id, "finishLaunching")

	return nil
}

func methods() []objc.MethodDef {
	defs := []objc.MethodDef{
		{Cmd: objc.RegisterName("acceptsFirstResponder"), Fn: func(objc.ID, objc.SEL) bool { return true }},
		{Cmd: objc.RegisterName("windowShouldClose:"), Fn: shouldClose},
		{Cmd: objc.RegisterName("windowWillClose:"), Fn: willClose},
		{Cmd: objc.RegisterName("windowDidBecomeKey:"), Fn: focus},
		{Cmd: objc.RegisterName("windowDidResignKey:"), Fn: focus},
		{Cmd: objc.RegisterName("windowDidResize:"), Fn: resize},
		{Cmd: objc.RegisterName("windowDidChangeBackingProperties:"), Fn: resize},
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
	w := app.windows[view]
	if w == nil || w.cb.OnClose == nil {
		return true
	}

	return w.cb.OnClose(w.cb.Data, w) && w.IsOpen()
}

func willClose(view objc.ID, _ objc.SEL, _ objc.ID) {
	if w := app.windows[view]; w != nil {
		w.open.Store(false)
		delete(app.windows, view)
	}
}

func focus(view objc.ID, sel objc.SEL, _ objc.ID) {
	w := app.windows[view]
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

func resize(view objc.ID, _ objc.SEL, _ objc.ID) {
	if w := app.windows[view]; w != nil {
		w.syncSize()
		if get[bool](view, "inLiveResize") && !w.drawing {
			w.tick(time.Now())
		}
	}
}

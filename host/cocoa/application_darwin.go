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
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/host/selection"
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

func goString(id objc.ID) string {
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

// NewWindow opens a window on this application's loop.
func (app *Application) NewWindow(title string, ctx *rasm.Context, width, height int) (*Window, error) {
	return app.NewWindowWithRenderer(title, ctx, width, height, "")
}

// NewWindowWithRenderer selects a renderer for this window instead of the environment default.
func (app *Application) NewWindowWithRenderer(
	title string,
	ctx *rasm.Context,
	width, height int,
	name string,
) (*Window, error) {
	if ctx == nil {
		return nil, errors.New("cocoa: missing context")
	}

	if err := app.start(); err != nil {
		return nil, err
	}

	defer app.Close()

	if len(app.windows) == 0 {
		app = app.activeLoop()
	}

	mode, err := selection.RendererRequest(name)
	if err != nil {
		return nil, err
	}

	plan, _, err := selection.PlanRenderers(mode, selection.Cocoa, RendererCandidates())
	if err != nil {
		return nil, err
	}

	w, err := app.openWindow(title, ctx, width, height)
	if err != nil {
		return nil, err
	}

	recovered, err := selection.Attach(plan, w.attachGPU)
	if err != nil {
		w.Free()

		return nil, err
	}

	ctx.ReportRenderError(recovered)

	return w, nil
}

func (app *Application) start() error {
	if class("NSApplication") == 0 {
		_, err := purego.Dlopen(
			"/System/Library/Frameworks/AppKit.framework/AppKit",
			purego.RTLD_LAZY|purego.RTLD_GLOBAL,
		)
		if err != nil {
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

func (app *Application) activeLoop() *Application {
	defer pool()()

	windows := send(app.id, "windows")
	viewType := class(viewClass())

	for i := range get[int](windows, "count") {
		view := send(send(windows, "objectAtIndex:", i), "contentView")
		if get[bool](view, "isKindOfClass:", viewType) {
			if w := windowFor(view); w != nil {
				return w.app
			}
		}
	}

	return app
}

func (app *Application) openWindow(title string, ctx *rasm.Context, width, height int) (*Window, error) {
	defer pool()()

	frame := rect{W: float64(max(1, width)), H: float64(max(1, height))}
	id := send(send(class("NSWindow"), "alloc"), "initWithContentRect:styleMask:backing:defer:", frame, 15, 2, false)

	if id == 0 {
		return nil, errors.New("cocoa: cannot allocate window")
	}

	send(id, "setReleasedWhenClosed:", false)

	w := &Window{app: app, id: id, ctx: ctx, prev: ctx.Host}
	if err := w.video.load(); err != nil {
		send(id, "release")

		return nil, err
	}

	send(id, "setAcceptsMouseMovedEvents:", true)
	send(id, "center")

	view := send(send(class(viewClass()), "alloc"), "initWithFrame:", frame)
	layer := send(class("CALayer"), "layer")
	send(view, "setLayer:", layer)
	send(view, "setWantsLayer:", true)
	send(id, "setContentView:", view)
	send(id, "setDelegate:", view)
	send(id, "makeFirstResponder:", view)
	track(view)
	send(view, "release")

	w.view, w.layer = view, layer

	block := objc.NewBlock(func(objc.Block) *Window { return w })
	send(view, "setRasmOwner:", objc.ID(block))
	block.Release()

	app.windows[view] = w
	w.open.Store(true)
	ctx.SetHost(w)
	w.SetTitle(title)
	w.syncSize()

	w.raster = gpu.NewRaster(w.width, w.height)

	return w, nil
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

// SPDX-License-Identifier: GPL-3.0-or-later

// Package app hosts a UI tree in a window or a headless context.
package app

import (
	"math"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/host"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/menu"
)

// Opts configures an app; nil pointers preserve the defaults.
type Opts struct {
	DisableVSync bool                                                           // request unpaced rendering for new windows where supported
	Images       *rasm.ImageCache                                               // caller-owned cache shared by this app's windows
	Theme        *rasm.Theme                                                    // nil uses the context default
	Padding      *int                                                           // root padding in px; nil uses 0.4 units
	Spacing      *int                                                           // root spacing in px; nil uses 0.3 units
	Header       rasm.Widget                                                    // a header column above the root
	A11y         rasm.A11yPublisher                                             // accessibility publisher; nil disables publishing
	A11yHooks    rasm.A11yHooks                                                 // a complete set replaces the standard hooks
	NewWindow    func(string, *rasm.Context, int, int) (rasm.HostWindow, error) // success requires a non-nil window
}

// App is a window hosting a component tree.
type App struct {
	Title  string
	Size   [2]int // logical pixels
	Opts   Opts
	Root   *column.Column
	Ctx    *rasm.Context
	Window rasm.HostWindow

	Raster        *gpu.Raster // RenderRaster's kept frame buffer
	defaultWindow func(string, *rasm.Context, int, int) (rasm.HostWindow, error)
	closed        bool
	pendingClose  bool
}

// NewApp builds an app with the default size and options.
func NewApp(title string, children ...rasm.Widget) *App {
	return NewAppWith(title, [2]int{420, 640}, Opts{}, children...)
}

// NewAppWith builds the root column and its bound context. An empty title stays
// empty; a zero or negative size side keeps the 420x640 default.
func NewAppWith(title string, size [2]int, o Opts, children ...rasm.Widget) *App {
	if size[0] <= 0 {
		size[0] = 420
	}

	if size[1] <= 0 {
		size[1] = 640
	}

	u := rasm.Unit()
	pad := int(math.RoundToEven(0.4 * float64(u)))
	gap := int(math.RoundToEven(0.3 * float64(u)))

	if o.Padding != nil {
		pad = *o.Padding
	}

	if o.Spacing != nil {
		gap = *o.Spacing
	}

	app := &App{Title: title, Size: size, Opts: o}

	app.Root = column.New(column.Opt{
		Padding: pad, Spacing: &gap,
	}, children...)
	app.Ctx = rasm.NewContext(app.Root)

	app.installA11y(app.Ctx)
	app.Ctx.SetImageCache(o.Images)

	if o.Theme != nil {
		t := *o.Theme

		app.Ctx.Theme = &t
	}

	app.Ctx.NewWindow = app.newWindow
	app.Ctx.A11y = o.A11y
	menu.Bind(app.Ctx)

	if o.Header != nil {
		app.Ctx.SetHeader(o.Header)
	}

	return app
}

// Add returns the single accepted child or the root if zero or multiple children were accepted.
func (a *App) Add(children ...rasm.Widget) rasm.Widget {
	if a == nil || a.Root == nil {
		return nil
	}

	var first rasm.Widget

	added := 0

	for _, c := range children {
		if !a.Root.Add(c) {
			continue
		}

		if first == nil {
			first = c
		}

		added++
	}

	if added == 0 {
		return a.Root // Add with no children returns the root
	}

	if added == 1 {
		return first
	}

	return a.Root
}

// Bind registers a window hotkey, for example Bind("ctrl+s", save).
func (a *App) Bind(combo string, fn func()) {
	if a == nil || a.Ctx == nil || fn == nil {
		return
	}

	a.Ctx.Bind(combo, fn)
}

// Cursor is the pointer shape the toolkit asks for (a rasm.Cursor* id).
func (a *App) Cursor() int {
	if a == nil || a.Ctx == nil {
		return rasm.CursorDefault
	}

	return a.Ctx.Cursor
}

// Render returns the redrawn region count and submission error; w and h only size headless frames.
func (a *App) Render(w, h int, full bool) (int, error) {
	if a == nil || a.Ctx == nil {
		return 0, nil
	}

	if a.Window != nil && a.Window.IsOpen() {
		r := a.Window.Raster()

		return a.Ctx.Render(r, r.Width(), r.Height(), full)
	}

	_, regions, err := a.renderFrame(w, h, full)

	return regions, err
}

// RenderRaster keeps a headless raster and redraws only changed regions on subsequent calls.
func (a *App) RenderRaster(w, h int, full bool) *gpu.Raster {
	if a == nil || a.Ctx == nil {
		return nil
	}

	r, _, _ := a.renderFrame(w, h, full)

	return r
}

// Press sends a pointer press at window coordinates (x, y).
func (a *App) Press(x, y, mods int) int {
	if a == nil || a.Ctx == nil {
		return 0
	}

	return a.Ctx.Press(x, y, mods)
}

// Release sends a pointer release at window coordinates (x, y).
func (a *App) Release(x, y, mods int) int {
	if a == nil || a.Ctx == nil {
		return 0
	}

	return a.Ctx.Release(x, y, mods)
}

// Motion sends a pointer move to window coordinates (x, y).
func (a *App) Motion(x, y, mods int) int {
	if a == nil || a.Ctx == nil {
		return 0
	}

	return a.Ctx.Motion(x, y, mods)
}

// ContextMenu requests a context menu at window coordinates (x, y).
func (a *App) ContextMenu(x, y, mods int) int {
	if a == nil || a.Ctx == nil {
		return 0
	}

	return a.Ctx.ContextMenu(x, y, mods)
}

// Key sends a key press using char, keysym and mods; keycode is ignored.
func (a *App) Key(char, keysym string, keycode, mods int) int {
	_ = keycode

	if a == nil || a.Ctx == nil {
		return 0
	}

	return a.Ctx.Key(char, keysym, mods)
}

// KeyRelease sends a key release with the supplied modifiers.
func (a *App) KeyRelease(keysym string, mods int) int {
	if a == nil || a.Ctx == nil {
		return 0
	}

	return a.Ctx.KeyRelease(keysym, mods)
}

// Wheel sends a scroll delta at window coordinates (x, y).
func (a *App) Wheel(x, y, delta, mods int) int {
	if a == nil || a.Ctx == nil {
		return 0
	}

	return a.Ctx.Wheel(x, y, delta, mods)
}

// Magnify sends a pinch gesture centered on (x, y).
func (a *App) Magnify(x, y int, delta float32, mods int) int {
	if a == nil || a.Ctx == nil {
		return 0
	}

	return a.Ctx.Magnify(x, y, delta, mods)
}

// Rotate sends a rotation in degrees around (x, y).
func (a *App) Rotate(x, y int, degrees float32, mods int) int {
	if a == nil || a.Ctx == nil {
		return 0
	}

	return a.Ctx.Rotate(x, y, degrees, mods)
}

type sentinel string

func (e sentinel) Error() string {
	return string(e)
}

// ErrAppClosed is returned by Open once the app is closed or has no context.
const ErrAppClosed sentinel = "app is closed"

// Open shows or reuses the app window without running its event loop.
func (a *App) Open() (rasm.HostWindow, error) {
	if a == nil || a.Ctx == nil || a.closed {
		return nil, ErrAppClosed
	}

	if a.Window != nil {
		if a.Window.IsOpen() {
			return a.Window, nil
		}

		a.Window.Free()

		a.Window = nil
	}

	w, err := a.newWindow(a.Title, a.Ctx, a.Size[0], a.Size[1])
	if err != nil {
		return nil, err
	}

	if a.closed {
		w.Free()

		return nil, ErrAppClosed
	}

	a.Window = w
	w.Show()

	if a.closed {
		return nil, ErrAppClosed
	}

	return w, nil
}

// Run opens the window and runs the event loop.
func (a *App) Run() error {
	w, err := a.Open()
	if err != nil {
		return err
	}

	err = w.Run()

	a.finalizeClose()

	return err
}

// RunFor opens the window and runs the loop for at most d; d <= 0 runs
// until the window closes. It is the headless/tool companion to Run.
func (a *App) RunFor(d time.Duration) error {
	w, err := a.Open()
	if err != nil {
		return err
	}

	err = w.RunFor(d)

	a.finalizeClose()

	return err
}

// Close requests shutdown during a loop; external loop drivers must call Close again after it returns.
func (a *App) Close() {
	if a == nil || (a.closed && !a.pendingClose) {
		return
	}

	a.closed = true
	if a.Window != nil && a.Window.Running() {
		if a.pendingClose {
			return
		}

		a.pendingClose = true // free after the loop unwinds
		a.Window.Quit()

		return
	}

	a.finalizeClose()
}

func (a *App) renderFrame(w, h int, full bool) (*gpu.Raster, int, error) {
	if w <= 0 {
		w = a.Size[0]
	}

	if h <= 0 {
		h = a.Size[1]
	}

	if a.Raster == nil || a.Raster.Width() != w || a.Raster.Height() != h {
		a.Raster = gpu.NewRaster(w, h)
		full = true
	}

	regions, err := a.Ctx.Render(a.Raster, w, h, full)

	return a.Raster, regions, err
}

func (a *App) installA11y(ctx *rasm.Context) {
	if !ctx.SetA11yHooks(a.Opts.A11yHooks) {
		a11y.Install(ctx)
	}
}

func (a *App) newWindow(title string, ctx *rasm.Context, w, h int) (rasm.HostWindow, error) {
	if ctx != nil && ctx != a.Ctx {
		ctx.InheritResources(a.Ctx)
		a.installA11y(ctx)
	}

	newWindow := a.Opts.NewWindow
	if newWindow == nil {
		if a.defaultWindow == nil {
			a.defaultWindow = host.Options{}.WindowFactory()
		}

		newWindow = a.defaultWindow
	}

	window, err := newWindow(title, ctx, w, h)
	if err == nil && window == nil {
		return nil, rasm.ErrNoHost
	}

	if err == nil && a.Opts.DisableVSync {
		if v, ok := window.(rasm.VSyncWindow); ok {
			v.SetVSync(false)
		}
	}

	return window, err
}

// finalizeClose frees the window and context once no loop is running.
func (a *App) finalizeClose() {
	if a == nil || !a.closed {
		return
	}

	a.pendingClose = false
	if a.Window != nil {
		a.Window.Free()

		a.Window = nil
	}

	if a.Ctx != nil {
		rasm.Unbind(a.Ctx)
		a.Ctx.Free()

		a.Ctx = nil
	}
}

// SPDX-License-Identifier: GPL-3.0-or-later

package app

import (
	"math"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/menu"
)

// Opts configures a window; nil pointers preserve the defaults.
type Opts struct {
	DisableVSync bool               // request unpaced rendering for new windows where supported
	Images       *rasm.ImageCache   // caller-owned cache shared with child windows
	Theme        *rasm.Theme        // nil uses the context default
	Padding      *int               // root padding in px; nil uses 0.4 units
	Spacing      *int               // root spacing in px; nil uses 0.3 units
	Header       rasm.Widget        // a header column above the root
	A11y         rasm.A11yPublisher // accessibility publisher; nil disables publishing
	A11yHooks    rasm.A11yHooks     // a complete set replaces the standard hooks
}

// Window owns a widget tree, its context and an optional native host.
type Window struct {
	owner *App
	Title string
	Size  [2]int // logical pixels
	Opts  Opts
	Root  *column.Column
	Ctx   *rasm.Context
	Host  rasm.HostWindow

	Raster *gpu.Raster // RenderRaster's kept frame buffer
	closed bool
}

// App returns the application that owns this window.
func (a *Window) App() *App {
	if a == nil {
		return nil
	}

	return a.owner
}

func buildWindow(owner *App, title string, size [2]int, o Opts, children ...rasm.Widget) *Window {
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

	win := &Window{owner: owner, Title: title, Size: size, Opts: o}

	win.Root = column.New(column.Opt{
		Padding: pad, Spacing: &gap,
	}, children...)
	win.Ctx = rasm.NewContextWithGPU(win.Root, &owner.gpu)
	win.installA11y(win.Ctx)
	win.Ctx.SetImageCache(o.Images)

	if o.Theme != nil {
		t := *o.Theme

		win.Ctx.Theme = &t
	}

	win.Ctx.NewWindow = win.openHost
	win.Ctx.A11y = o.A11y
	menu.Bind(win.Ctx)

	if o.Header != nil {
		win.Ctx.SetHeader(o.Header)
	}

	return win
}

// Add returns the single accepted child or the root if zero or multiple children were accepted.
func (a *Window) Add(children ...rasm.Widget) rasm.Widget {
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
func (a *Window) Bind(combo string, fn func()) {
	if a == nil || a.Ctx == nil || fn == nil {
		return
	}

	a.Ctx.Bind(combo, fn)
}

// Cursor is the pointer shape the toolkit asks for (a rasm.Cursor* id).
func (a *Window) Cursor() int {
	if a == nil || a.Ctx == nil {
		return rasm.CursorDefault
	}

	return a.Ctx.Cursor
}

// Render returns the redrawn region count and submission error; w and h only size headless frames.
func (a *Window) Render(w, h int, full bool) (int, error) {
	if a == nil || a.Ctx == nil {
		return 0, nil
	}

	if a.Host != nil && a.Host.IsOpen() {
		r := a.Host.Raster()

		return a.Ctx.Render(r, r.Width(), r.Height(), full)
	}

	_, regions, err := a.renderFrame(w, h, full)

	return regions, err
}

// RenderRaster keeps a headless raster and redraws only changed regions on subsequent calls.
func (a *Window) RenderRaster(w, h int, full bool) *gpu.Raster {
	if a == nil || a.Ctx == nil {
		return nil
	}

	r, _, _ := a.renderFrame(w, h, full)

	return r
}

// Press sends a pointer press at window coordinates (x, y).
func (a *Window) Press(x, y, mods int) int {
	if a == nil || a.Ctx == nil {
		return 0
	}

	return a.Ctx.Press(x, y, mods)
}

// Release sends a pointer release at window coordinates (x, y).
func (a *Window) Release(x, y, mods int) int {
	if a == nil || a.Ctx == nil {
		return 0
	}

	return a.Ctx.Release(x, y, mods)
}

// Motion sends a pointer move to window coordinates (x, y).
func (a *Window) Motion(x, y, mods int) int {
	if a == nil || a.Ctx == nil {
		return 0
	}

	return a.Ctx.Motion(x, y, mods)
}

// ContextMenu requests a context menu at window coordinates (x, y).
func (a *Window) ContextMenu(x, y, mods int) int {
	if a == nil || a.Ctx == nil {
		return 0
	}

	return a.Ctx.ContextMenu(x, y, mods)
}

// Key sends a key press using char, keysym and mods; keycode is ignored.
func (a *Window) Key(char, keysym string, keycode, mods int) int {
	_ = keycode

	if a == nil || a.Ctx == nil {
		return 0
	}

	return a.Ctx.Key(char, keysym, mods)
}

// KeyRelease sends a key release with the supplied modifiers.
func (a *Window) KeyRelease(keysym string, mods int) int {
	if a == nil || a.Ctx == nil {
		return 0
	}

	return a.Ctx.KeyRelease(keysym, mods)
}

// Wheel sends a scroll delta at window coordinates (x, y).
func (a *Window) Wheel(x, y, delta, mods int) int {
	if a == nil || a.Ctx == nil {
		return 0
	}

	return a.Ctx.Wheel(x, y, delta, mods)
}

// Magnify sends a pinch gesture centered on (x, y).
func (a *Window) Magnify(x, y int, delta float32, mods int) int {
	if a == nil || a.Ctx == nil {
		return 0
	}

	return a.Ctx.Magnify(x, y, delta, mods)
}

// Rotate sends a rotation in degrees around (x, y).
func (a *Window) Rotate(x, y int, degrees float32, mods int) int {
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

// Open shows or reuses the native window without running its event loop.
func (a *Window) Open() (rasm.HostWindow, error) {
	if a == nil || a.Ctx == nil || a.closed {
		return nil, ErrAppClosed
	}

	if a.Host != nil {
		if a.Host.IsOpen() {
			return a.Host, nil
		}

		a.Host.Free()

		a.Host = nil
	}

	native, err := a.openHost(a.Title, a.Ctx, a.Size[0], a.Size[1])
	if err != nil {
		return nil, err
	}

	if a.closed {
		native.Free()

		return nil, ErrAppClosed
	}

	a.Host = native
	a.Ctx.OnHostClosed = a.owner.refresh

	native.Show()

	if a.closed {
		return nil, ErrAppClosed
	}

	return native, nil
}

// Close requests shutdown during a loop; external loop drivers must call Close again after it returns.
func (a *Window) Close() {
	if a == nil || a.Ctx == nil {
		return
	}

	if a.owner != nil && a.owner.active != nil {
		a.closed = true
		a.owner.refresh()

		return
	}

	if a.Host != nil && a.Host.Running() {
		if !a.closed {
			a.closed = true
			a.Host.Quit()
		}

		return
	}

	a.finalizeClose()
}

func (a *Window) renderFrame(w, h int, full bool) (*gpu.Raster, int, error) {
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

func (a *Window) installA11y(ctx *rasm.Context) {
	if !ctx.SetA11yHooks(a.Opts.A11yHooks) {
		a11y.Install(ctx)
	}
}

func (a *Window) openHost(title string, ctx *rasm.Context, width, h int) (rasm.HostWindow, error) {
	if ctx != nil && ctx != a.Ctx {
		ctx.InheritResources(a.Ctx)
		a.installA11y(ctx)
	}

	window, err := a.owner.windowFactory()(title, ctx, width, h)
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
func (a *Window) finalizeClose() {
	a.closed = true
	if a.owner != nil {
		a.owner.remove(a)
	}

	ctx := a.Ctx

	a.Ctx = nil
	ctx.OnHostClosed = nil

	if a.Host != nil {
		a.Host.Free()

		a.Host = nil
	}

	rasm.Unbind(ctx)
	ctx.Free()
}

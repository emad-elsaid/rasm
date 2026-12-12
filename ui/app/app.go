// App: the Python binding's App, a window hosting a component tree.
//
// Like bui.components.app.App it owns a column root in a kit context and
// opens it in a native window for Run. The input methods drive the same
// context headlessly (tests, tools), as the Python methods do.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package app

import (
	"errors"
	"math"
	"time"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/a11y"
	"github.com/emad-elsaid/bui-go/kit/host"
	"github.com/emad-elsaid/bui-go/kit/widgets/filebrowser"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"
	"github.com/emad-elsaid/bui-go/ui/core"
)

// AppOpts is App's optional arguments; nil pointers keep the Python
// defaults.
type AppOpts struct {
	Padding   *int                                                         // root padding in px; nil uses 0.4 units
	Spacing   *int                                                         // root spacing in px; nil uses 0.3 units
	Header    *kit.Node                                                    // a header column above the root (ctx.set_header)
	Picker    kit.FilePicker                                               // file dialog; nil uses the built-in file browser
	A11y      kit.A11yBridge                                               // accessibility publisher; nil disables publishing
	NewWindow func(string, *kit.Context, int, int) (kit.HostWindow, error) // success requires a non-nil window
}

// App is a window hosting a component tree.
type App struct {
	Title  string
	Size   [2]int // logical pixels, as the Python size tuple
	Opts   AppOpts
	Root   *kit.Node
	Ctx    *kit.Context
	Window kit.HostWindow
	Picker kit.FilePicker
	A11y   kit.A11yBridge

	Raster       *gpu.Raster // RenderRaster's kept frame buffer
	closed       bool
	pendingClose bool
}

// New builds an app with the default size and options.
func New(title string, children ...*kit.Node) *App {
	return NewWith(title, [2]int{420, 640}, AppOpts{}, children...)
}

// NewWith builds the root column and its bound context. A zero or
// negative size side keeps the 420x640 default.
func NewWith(title string, size [2]int, o AppOpts, children ...*kit.Node) *App {
	if title == "" {
		title = "BUI"
	}
	if size[0] <= 0 {
		size[0] = 420
	}
	if size[1] <= 0 {
		size[1] = 640
	}
	u := kit.Unit()
	pad := int(math.RoundToEven(0.4 * float64(u)))
	gap := int(math.RoundToEven(0.3 * float64(u)))
	if o.Padding != nil {
		pad = *o.Padding
	}
	if o.Spacing != nil {
		gap = *o.Spacing
	}
	app := &App{Title: title, Size: size, Opts: o}
	a11y.Install()
	app.Root = core.ColumnWith(core.StackOpts{
		Padding: pad, Spacing: &gap,
	}, children...)
	app.Ctx = kit.NewContext(app.Root)
	app.Ctx.ContextMenuOpener = menus.OpenMenu
	app.Ctx.Picker = o.Picker
	if app.Ctx.Picker == nil {
		app.Ctx.Picker = kit.FilePickerFunc(func(title string, mode kit.FBMode, dir, file string, filters []string, multiple bool) ([]string, int, error) {
			return filebrowser.FileDialog(app.newWindow, title, mode, dir, file, filters, multiple)
		})
	}
	app.Ctx.A11y = o.A11y
	core.Bind(app.Ctx)
	if o.Header != nil {
		app.Ctx.SetHeader(o.Header)
	}
	return app
}

// Add appends children; a single child is returned, otherwise the root.
func (a *App) Add(children ...*kit.Node) *kit.Node {
	if a == nil || a.Root == nil {
		return nil
	}
	var first *kit.Node
	added := 0
	for _, c := range children {
		if c == nil {
			continue
		}
		if first == nil {
			first = c
		}
		added++
		a.Root.Add(c)
	}
	if added == 0 {
		return a.Root // Python's add() with no children returns self
	}
	if added == 1 {
		return first
	}
	return a.Root
}

// Bind adds a window hotkey: Bind("ctrl+s", save), Python's app.bind.
func (a *App) Bind(combo string, fn func()) {
	if a == nil || a.Ctx == nil || fn == nil {
		return
	}
	a.Ctx.Bind(combo, fn)
}

// Cursor is the pointer shape the kit asks for (a kit.Cursor* id).
func (a *App) Cursor() int {
	if a == nil || a.Ctx == nil {
		return kit.CursorDefault
	}
	return a.Ctx.Cursor
}

// Render draws into the window's raster, or into the kept headless
// raster when no window is open. It returns the regions redrawn (0:
// nothing changed, nothing to present). With a window the raster's own
// size wins; w and h only default the headless frame.
func (a *App) Render(w, h int, full bool) int {
	if a == nil || a.Ctx == nil {
		return 0
	}
	if a.Window != nil && a.Window.IsOpen() {
		r := a.Window.Raster()
		return a.Ctx.Render(r, r.Width(), r.Height(), full)
	}
	_, regions := a.renderRaster(w, h, full)
	return regions
}

// RenderRaster renders one frame headlessly and keeps the raster, so
// later calls redraw only what changed: Python's render_raster.
func (a *App) RenderRaster(w, h int, full bool) *gpu.Raster {
	if a == nil || a.Ctx == nil {
		return nil
	}
	r, _ := a.renderRaster(w, h, full)
	return r
}

func (a *App) renderRaster(w, h int, full bool) (*gpu.Raster, int) {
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
	return a.Raster, a.Ctx.Render(a.Raster, w, h, full)
}

// Press is the context's BK_press.
func (a *App) Press(x, y, mods int) int {
	if a == nil || a.Ctx == nil {
		return 0
	}
	return a.Ctx.Press(x, y, mods)
}

// Release is the context's BK_release.
func (a *App) Release(x, y, mods int) int {
	if a == nil || a.Ctx == nil {
		return 0
	}
	return a.Ctx.Release(x, y, mods)
}

// Motion is the context's BK_motion.
func (a *App) Motion(x, y, mods int) int {
	if a == nil || a.Ctx == nil {
		return 0
	}
	return a.Ctx.Motion(x, y, mods)
}

// ContextMenu is the context's BK_context_menu.
func (a *App) ContextMenu(x, y, mods int) int {
	if a == nil || a.Ctx == nil {
		return 0
	}
	return a.Ctx.ContextMenu(x, y, mods)
}

// Key is the context's BK_key. keycode is accepted for the Python
// signature; the kit derives the keysym itself, as the binding does.
func (a *App) Key(char, keysym string, keycode, mods int) int {
	_ = keycode
	if a == nil || a.Ctx == nil {
		return 0
	}
	return a.Ctx.Key(char, keysym, mods)
}

// KeyRelease is the context's BK_key_up.
func (a *App) KeyRelease(keysym string, mods int) int {
	if a == nil || a.Ctx == nil {
		return 0
	}
	return a.Ctx.KeyRelease(keysym, mods)
}

// Wheel is the context's BK_wheel.
func (a *App) Wheel(x, y, delta, mods int) int {
	if a == nil || a.Ctx == nil {
		return 0
	}
	return a.Ctx.Wheel(x, y, delta, mods)
}

// Magnify is the context's BK_magnify.
func (a *App) Magnify(x, y int, delta float32, mods int) int {
	if a == nil || a.Ctx == nil {
		return 0
	}
	return a.Ctx.Magnify(x, y, delta, mods)
}

// Rotate is the context's BK_rotate.
func (a *App) Rotate(x, y int, degrees float32, mods int) int {
	if a == nil || a.Ctx == nil {
		return 0
	}
	return a.Ctx.Rotate(x, y, degrees, mods)
}

// Open creates and shows the window without running the loop: Python's
// App.open. It returns the window, or nil when no display is available.
// ErrAppClosed is returned by Open once the app is closed or has no context.
var ErrAppClosed = errors.New("app is closed")

func (a *App) newWindow(title string, ctx *kit.Context, w, h int) (kit.HostWindow, error) {
	newWindow := a.Opts.NewWindow
	if newWindow == nil {
		newWindow = host.NewWindow
	}
	window, err := newWindow(title, ctx, w, h)
	if err == nil && window == nil {
		return nil, kit.ErrNoHost
	}
	return window, err
}

func (a *App) Open() (kit.HostWindow, error) {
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
	w.Show()
	a.Window = w
	return w, nil
}

// Run opens the window and runs the event loop.
func (a *App) Run() error {
	w, err := a.Open()
	if err != nil {
		return err
	}
	w.Run()
	a.finalizeClose()
	return nil
}

// RunFor opens the window and runs the loop for at most d; d <= 0 runs
// until the window closes. It is the headless/tool companion to Run.
func (a *App) RunFor(d time.Duration) error {
	w, err := a.Open()
	if err != nil {
		return err
	}
	w.RunFor(d)
	a.finalizeClose()
	return nil
}

// Close closes the window, stops event delivery and frees the context.
// It is idempotent.
func (a *App) Close() {
	if a == nil || a.closed {
		return
	}
	a.closed = true
	if a.Window != nil && a.Window.Running() {
		a.pendingClose = true // free after the loop unwinds
		a.Window.Quit()
		return
	}
	a.finalizeClose()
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
		core.Unbind(a.Ctx)
		a.Ctx.Free()
		a.Ctx = nil
	}
}

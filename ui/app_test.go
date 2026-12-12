// Tests for App: its headless lifecycle, input, hotkeys, header and
// rendering. A live X11 test runs only when a display is available.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package ui

import (
	"errors"
	"math"
	"testing"
	"time"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host"
	"github.com/stretchr/testify/require"
)

func TestAppWindowFactoriesAreIndependent(t *testing.T) {
	errFirst := errors.New("first host")
	errSecond := errors.New("second host")
	first := NewWith("first", [2]int{100, 200}, AppOpts{
		NewWindow: func(title string, ctx *kit.Context, w, h int) (kit.HostWindow, error) {
			require.Equal(t, "first", title)
			require.NotNil(t, ctx)
			require.Equal(t, [2]int{100, 200}, [2]int{w, h})
			return nil, errFirst
		},
	})
	defer first.Close()
	second := NewWith("second", [2]int{300, 400}, AppOpts{
		NewWindow: func(title string, ctx *kit.Context, w, h int) (kit.HostWindow, error) {
			require.Equal(t, "second", title)
			require.NotNil(t, ctx)
			require.Equal(t, [2]int{300, 400}, [2]int{w, h})
			return nil, errSecond
		},
	})
	defer second.Close()
	_, err := first.Open()
	require.ErrorIs(t, err, errFirst)
	_, err = second.Open()
	require.ErrorIs(t, err, errSecond)
}

func TestDefaultPickerUsesAppWindowFactory(t *testing.T) {
	errHost := errors.New("picker host")
	calls := 0
	app := NewWith("test", [2]int{100, 100}, AppOpts{
		NewWindow: func(string, *kit.Context, int, int) (kit.HostWindow, error) {
			calls++
			return nil, errHost
		},
	})
	defer app.Close()
	_, count, err := app.Ctx.Picker.Pick("open", kit.FBModeOpen, "", "", nil, false)
	require.ErrorIs(t, err, errHost)
	require.Equal(t, -1, count)
	require.Equal(t, 1, calls)
	app.Opts.NewWindow = func(string, *kit.Context, int, int) (kit.HostWindow, error) {
		return nil, nil
	}
	_, err = app.Open()
	require.ErrorIs(t, err, kit.ErrNoHost)
	_, count, err = app.Ctx.Picker.Pick("open", kit.FBModeOpen, "", "", nil, false)
	require.ErrorIs(t, err, kit.ErrNoHost)
	require.Equal(t, -1, count)
}

type testHostWindow struct {
	kit.HostWindow
	open  bool
	shows int
	frees int
}

func (w *testHostWindow) Show()         { w.open = true; w.shows++ }
func (w *testHostWindow) IsOpen() bool  { return w.open }
func (w *testHostWindow) Running() bool { return false }
func (w *testHostWindow) Free()         { w.open = false; w.frees++ }

func TestAppCustomWindowLifecycle(t *testing.T) {
	window := &testHostWindow{}
	calls := 0
	app := NewWith("test", [2]int{100, 100}, AppOpts{
		NewWindow: func(string, *kit.Context, int, int) (kit.HostWindow, error) {
			calls++
			return window, nil
		},
	})
	opened, err := app.Open()
	require.NoError(t, err)
	require.Same(t, window, opened)
	require.Equal(t, 1, window.shows)
	opened, err = app.Open()
	require.NoError(t, err)
	require.Same(t, window, opened)
	require.Equal(t, 1, calls)
	app.Close()
	require.Equal(t, 1, window.frees)
	require.Nil(t, app.Window)
}

func TestNewUsesDefaults(t *testing.T) {
	app := New("Defaults", Label("hello"))
	defer app.Close()
	require.Equal(t, "Defaults", app.Title)
	require.Equal(t, [2]int{420, 640}, app.Size)
	require.Len(t, app.Root.Kids, 1)
	require.NotNil(t, app.Ctx.Picker)
	require.NotNil(t, app.Ctx.ContextMenuOpener)
}

func TestAppLifecycleHeadless(t *testing.T) {
	app := NewWith("Test", [2]int{320, 240}, AppOpts{})
	require.NotNil(t, app)
	require.NotNil(t, app.Ctx)
	require.NotNil(t, app.Root)
	require.Equal(t, "column", app.Root.Type())
	require.Equal(t, int(math.RoundToEven(0.4*float64(kit.Unit()))), app.Root.Padding)
	require.Equal(t, int(math.RoundToEven(0.3*float64(kit.Unit()))), app.Root.Spacing)
	require.Equal(t, [2]int{320, 240}, app.Size)
	require.Equal(t, "Test", app.Title)

	clicks := 0
	btn := Button("Go", ButtonOpts{OnClick: func() { clicks++ }})
	require.Same(t, btn, app.Add(btn))
	require.Same(t, btn, app.Root.Kids[0])
	require.Same(t, app.Root, app.Add(nil), "add() with no children returns self")
	require.Same(t, app.Root, app.Add(Label("a", LabelOpts{}), Label("b", LabelOpts{})))

	require.NotZero(t, app.Render(320, 240, true))
	require.NotNil(t, app.Raster)
	require.Equal(t, 320, app.Raster.Width())
	require.Equal(t, 240, app.Raster.Height())
	x, y := btn.X+btn.W/2, btn.Y+btn.H/2
	app.Press(x, y, 0)
	app.Release(x, y, 0)
	require.Equal(t, 1, clicks)

	hot := 0
	app.Bind("ctrl+s", func() { hot++ })
	require.Equal(t, 1, app.Key("", "s", 0, kit.Ctrl))
	require.Equal(t, 1, hot)
	require.Zero(t, app.Key("", "s", 0, 0)) // no binding: the key goes nowhere
	require.Equal(t, 1, hot)
	app.KeyRelease("s", kit.Ctrl)
	app.Magnify(x, y, 1.1, 0)
	app.Rotate(x, y, 10, 0)

	// the kept raster is reused frame to frame
	r := app.RenderRaster(320, 240, false)
	require.Same(t, app.Raster, r)
	small := app.RenderRaster(100, 80, false)
	require.NotSame(t, r, small)
	require.Equal(t, 100, small.Width())

	require.Equal(t, kit.CursorDefault, app.Cursor())
	app.Close()
	require.Nil(t, app.Ctx)
	require.Nil(t, app.Window)
	app.Close() // idempotent
	require.Zero(t, app.Press(1, 1, 0))
	require.Zero(t, app.Release(1, 1, 0))
	require.Zero(t, app.Motion(1, 1, 0))
	require.Zero(t, app.Wheel(1, 1, 1, 0))
	require.Zero(t, app.ContextMenu(1, 1, 0))
	_, err := app.Open()
	require.ErrorIs(t, err, ErrAppClosed)
}

func TestNilAppSafe(t *testing.T) {
	var app *App
	require.Zero(t, app.Press(1, 1, 0))
	require.Zero(t, app.Release(1, 1, 0))
	require.Zero(t, app.Motion(1, 1, 0))
	require.Zero(t, app.ContextMenu(1, 1, 0))
	require.Zero(t, app.Key("", "a", 0, 0))
	require.Zero(t, app.KeyRelease("a", 0))
	require.Zero(t, app.Wheel(1, 1, 1, 0))
	require.Zero(t, app.Magnify(1, 1, 1, 0))
	require.Zero(t, app.Rotate(1, 1, 1, 0))
	require.Zero(t, app.Render(10, 10, true))
	require.Nil(t, app.RenderRaster(10, 10, true))
	require.Equal(t, kit.CursorDefault, app.Cursor())
	require.Nil(t, app.Add(Label("x", LabelOpts{})))
	_, err := app.Open()
	require.ErrorIs(t, err, ErrAppClosed)
	app.Bind("ctrl+s", func() {})
	require.ErrorIs(t, app.RunFor(0), ErrAppClosed)
	require.ErrorIs(t, app.Run(), ErrAppClosed)
	app.Close()
}

func TestAppOptionsAndHeader(t *testing.T) {
	pad, gap := 7, 3
	header := Row(Label("header", LabelOpts{}))
	app := NewWith("", [2]int{0, 0}, AppOpts{Padding: &pad, Spacing: &gap, Header: header})
	require.Equal(t, "BUI", app.Title)
	require.Equal(t, [2]int{420, 640}, app.Size)
	require.Equal(t, 7, app.Root.Padding)
	require.Equal(t, 3, app.Root.Spacing)
	require.Same(t, header, app.Ctx.Header)

	app.Render(320, 240, true)
	require.NotZero(t, app.Ctx.HeaderH)
	require.Equal(t, 0, header.Y)
	require.GreaterOrEqual(t, app.Root.Y, app.Ctx.HeaderH)
	app.Close()
}

func TestLiveApp(t *testing.T) {
	if !host.Supported() {
		t.Skip("no X11 display")
	}
	app := NewWith("BUI Go ui full test", [2]int{240, 160}, AppOpts{})
	defer app.Close()
	clicks := 0
	btn := Button("Go", ButtonOpts{OnClick: func() { clicks++ }})
	app.Add(btn)
	win, err := app.Open()
	require.NoError(t, err)
	require.NotNil(t, win)
	require.True(t, win.IsOpen())
	win.RenderNow()
	require.NotZero(t, win.Raster().Width())
	require.NotZero(t, win.Raster().Height())

	app.Press(btn.X+btn.W/2, btn.Y+btn.H/2, 0)
	app.Release(btn.X+btn.W/2, btn.Y+btn.H/2, 0)
	require.Equal(t, 1, clicks)
	require.NotZero(t, app.Render(0, 0, false))

	app.RunFor(40 * time.Millisecond)
	require.NotZero(t, win.Frames())
}

func TestAppWindowThroughHostWindow(t *testing.T) {
	app := NewWith("Host window", [2]int{160, 120}, AppOpts{})
	defer app.Close()
	require.Nil(t, app.Window, "no window until Open")
	require.NotZero(t, app.Render(160, 120, true), "headless render needs no window")

	if !host.Supported() {
		t.Skip("no X11 display")
	}
	win, err := app.Open()
	require.NoError(t, err)
	var host kit.HostWindow = win
	require.True(t, host.IsOpen())
	host.RenderNow()
	require.NotZero(t, host.Frames())
	require.True(t, host == app.Window, "App.Window is the open window")
}

func TestAppPickerAndA11y(t *testing.T) {
	picked := ""
	picker := kit.FilePickerFunc(func(title string, mode kit.FBMode, dir, file string, filters []string, multiple bool) ([]string, int, error) {
		picked = "picked"
		return nil, 0, nil
	})
	app := NewWith("Host", [2]int{320, 240}, AppOpts{Picker: picker, A11y: kit.A11yBridgeFunc(func([]kit.A11yNode, uint64) {})})
	defer app.Close()
	require.NotNil(t, app.Ctx.Picker)
	require.NotNil(t, app.Ctx.A11y)
	_ = picked
}

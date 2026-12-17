// SPDX-License-Identifier: GPL-3.0-or-later

// Facade-level tests for App through the public ui API.
package ui

import (
	"math"
	"testing"
	"time"

	"github.com/emad-elsaid/bui-go/ui/widgets"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host"
	"github.com/stretchr/testify/require"
)

func TestNewAppUsesDefaults(t *testing.T) {
	app := NewApp("Defaults", widgets.Label("hello"))
	defer app.Close()
	require.Equal(t, "Defaults", app.Title)
	require.Equal(t, [2]int{420, 640}, app.Size)
	require.Len(t, app.Root.Kids, 1)
	require.NotNil(t, app.Ctx.Picker)
	require.NotNil(t, app.Ctx.ContextMenuOpener)
}

func TestAppConstructors(t *testing.T) {
	app := NewApp("Default", widgets.Label("hello"))
	require.Equal(t, [2]int{420, 640}, app.Size)
	app.Close()

	appWith := NewAppWith("Custom", [2]int{320, 240}, AppOpts{})
	require.Equal(t, [2]int{320, 240}, appWith.Size)
	appWith.Close()
}

func TestAppLifecycleHeadless(t *testing.T) {
	app := NewAppWith("Test", [2]int{320, 240}, AppOpts{})
	require.NotNil(t, app)
	require.NotNil(t, app.Ctx)
	require.NotNil(t, app.Root)
	require.Equal(t, "column", app.Root.Type())
	require.Equal(t, int(math.RoundToEven(0.4*float64(kit.Unit()))), app.Root.Padding)
	require.Equal(t, int(math.RoundToEven(0.3*float64(kit.Unit()))), app.Root.Spacing)
	require.Equal(t, [2]int{320, 240}, app.Size)
	require.Equal(t, "Test", app.Title)

	clicks := 0
	btn := widgets.Button("Go", widgets.ButtonOpts{OnClick: func() { clicks++ }})
	require.Same(t, btn, app.Add(btn))
	require.Same(t, btn, app.Root.Kids[0])
	require.Same(t, app.Root, app.Add(nil), "Add with no children returns the root")
	require.Same(t, app.Root, app.Add(widgets.Label("a", widgets.LabelOpts{}), widgets.Label("b", widgets.LabelOpts{})))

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

	checkRasterAndClose(t, app)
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
	require.Nil(t, app.Add(widgets.Label("x", widgets.LabelOpts{})))
	_, err := app.Open()
	require.ErrorIs(t, err, ErrAppClosed)
	app.Bind("ctrl+s", func() {})
	require.ErrorIs(t, app.RunFor(0), ErrAppClosed)
	require.ErrorIs(t, app.Run(), ErrAppClosed)
	app.Close()
}

func TestAppOptionsAndHeader(t *testing.T) {
	pad, gap := 7, 3
	header := Row(widgets.Label("header", widgets.LabelOpts{}))
	app := NewAppWith("", [2]int{0, 0}, AppOpts{Padding: &pad, Spacing: &gap, Header: header})
	require.Empty(t, app.Title)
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
	app := NewAppWith("BUI Go ui full test", [2]int{240, 160}, AppOpts{})
	defer app.Close()
	clicks := 0
	btn := widgets.Button("Go", widgets.ButtonOpts{OnClick: func() { clicks++ }})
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

	require.NoError(t, app.RunFor(40*time.Millisecond))
	require.NotZero(t, win.Frames())
}

func checkRasterAndClose(t *testing.T, app *App) {
	t.Helper()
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

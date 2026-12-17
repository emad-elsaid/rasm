// SPDX-License-Identifier: GPL-3.0-or-later

// Application integration tests.
package app_test

import (
	"math"
	"testing"
	"time"

	"github.com/emad-elsaid/bui-go/kit"
	application "github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/host"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
	"github.com/stretchr/testify/require"
)

func TestNewAppUsesDefaults(t *testing.T) {
	app := application.NewApp("Defaults", label.New("hello", label.Opt{}))
	defer app.Close()
	require.Equal(t, "Defaults", app.Title)
	require.Equal(t, [2]int{420, 640}, app.Size)
	require.Len(t, app.Root.Kids, 1)
	require.NotNil(t, app.Ctx.Picker)
	require.NotNil(t, app.Ctx.ContextMenuOpener)
}

func TestAppConstructors(t *testing.T) {
	app := application.NewApp("Default", label.New("hello", label.Opt{}))
	require.Equal(t, [2]int{420, 640}, app.Size)
	app.Close()

	appWith := application.NewAppWith("Custom", [2]int{320, 240}, application.AppOpts{})
	require.Equal(t, [2]int{320, 240}, appWith.Size)
	appWith.Close()
}

func TestAppLifecycleHeadless(t *testing.T) {
	app := application.NewAppWith("Test", [2]int{320, 240}, application.AppOpts{})
	require.NotNil(t, app)
	require.NotNil(t, app.Ctx)
	require.NotNil(t, app.Root)
	require.Equal(t, "column", app.Root.Type())
	require.Equal(t, int(math.RoundToEven(0.4*float64(kit.Unit()))), app.Root.Padding)
	require.Equal(t, int(math.RoundToEven(0.3*float64(kit.Unit()))), app.Root.Spacing)
	require.Equal(t, [2]int{320, 240}, app.Size)
	require.Equal(t, "Test", app.Title)

	clicks := 0
	btn := button.New("Go", button.Opt{OnClick: func() { clicks++ }})
	require.Same(t, btn, app.Add(btn))
	require.Same(t, btn, app.Root.Child(0))
	require.Same(t, app.Root, app.Add(nil), "Add with no children returns the root")
	require.Same(t, app.Root, app.Add(label.New("a", label.Opt{}), label.New("b", label.Opt{})))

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
	var app *application.App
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
	require.Nil(t, app.Add(label.New("x", label.Opt{})))
	_, err := app.Open()
	require.ErrorIs(t, err, application.ErrAppClosed)
	app.Bind("ctrl+s", func() {})
	require.ErrorIs(t, app.RunFor(0), application.ErrAppClosed)
	require.ErrorIs(t, app.Run(), application.ErrAppClosed)
	app.Close()
}

func TestAppOptionsAndHeader(t *testing.T) {
	pad, gap := 7, 3
	header := row.New(row.Opt{}, label.New("header", label.Opt{}))
	app := application.NewAppWith("", [2]int{0, 0}, application.AppOpts{Padding: &pad, Spacing: &gap, Header: header})
	require.Empty(t, app.Title)
	require.Equal(t, [2]int{420, 640}, app.Size)
	require.Equal(t, 7, app.Root.Padding)
	require.Equal(t, 3, app.Root.Spacing)
	require.Same(t, header, app.Ctx.Header.Widget)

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
	app := application.NewAppWith("BUI Go ui full test", [2]int{240, 160}, application.AppOpts{})
	defer app.Close()
	clicks := 0
	btn := button.New("Go", button.Opt{OnClick: func() { clicks++ }})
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

func checkRasterAndClose(t *testing.T, app *application.App) {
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
	require.ErrorIs(t, err, application.ErrAppClosed)
}

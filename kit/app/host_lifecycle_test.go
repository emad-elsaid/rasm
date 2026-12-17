// SPDX-License-Identifier: GPL-3.0-or-later

package app_test

import (
	"errors"
	"testing"
	"time"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/stretchr/testify/require"
)

type loopWindow struct {
	kit.HostWindow
	open, running bool
	frees, quits  int
	onRun         func()
}

func (w *loopWindow) Show() {
	w.open = true
}

func (w *loopWindow) IsOpen() bool {
	return w.open
}

func (w *loopWindow) Running() bool {
	return w.running
}

func (w *loopWindow) Free() {
	w.open = false
	w.frees++
}

func (w *loopWindow) Quit() {
	w.quits++
}

func (w *loopWindow) Run() {
	w.running = true
	defer func() { w.running = false }()
	if w.onRun != nil {
		w.onRun()
	}
}

func (w *loopWindow) RunFor(time.Duration) {
	w.Run()
}

func newFakeApp(w *loopWindow) *app.App {
	return app.NewAppWith("fake", [2]int{100, 100}, app.AppOpts{
		NewWindow: func(string, *kit.Context, int, int) (kit.HostWindow, error) { return w, nil },
	})
}

func TestRunAndRunForSurfaceWindowErrors(t *testing.T) {
	for _, errHost := range []error{kit.ErrNoHost, errors.New("renderer selection failed")} {
		a := app.NewAppWith("x", [2]int{100, 100}, app.AppOpts{
			NewWindow: func(string, *kit.Context, int, int) (kit.HostWindow, error) { return nil, errHost },
		})
		require.ErrorIs(t, a.Run(), errHost)
		require.ErrorIs(t, a.RunFor(time.Millisecond), errHost)
		_, err := a.Open()
		require.ErrorIs(t, err, errHost)
		require.Nil(t, a.Window)
		require.NotNil(t, a.Ctx, "a failed start leaves the app usable")
		a.Close()
		a.Close()
	}
}

func TestCloseIsIdempotent(t *testing.T) {
	w := &loopWindow{}
	a := newFakeApp(w)
	_, err := a.Open()
	require.NoError(t, err)
	a.Close()
	a.Close()
	require.Equal(t, 1, w.frees)
	require.Zero(t, w.quits)
	require.Nil(t, a.Ctx)
	_, err = a.Open()
	require.ErrorIs(t, err, app.ErrAppClosed)
	require.Zero(t, a.Render(10, 10, true))
	require.Nil(t, a.RenderRaster(10, 10, true))
	require.ErrorIs(t, a.Run(), app.ErrAppClosed)
}

func TestCloseDuringRunDefersCleanup(t *testing.T) {
	w := &loopWindow{}
	a := newFakeApp(w)
	ctx := a.Ctx
	w.onRun = func() {
		a.Close()
		a.Close()
		require.Equal(t, 1, w.quits, "repeat Close asks the loop to quit once")
		require.Zero(t, w.frees, "nothing is freed while the loop runs")
		require.Same(t, ctx, a.Ctx, "the context stays usable until unwind")
		require.Same(t, w, a.Window)
	}
	require.NoError(t, a.Run())
	require.Equal(t, 1, w.frees)
	require.Nil(t, a.Ctx)
	require.Nil(t, a.Window)
	a.Close()
	require.Equal(t, 1, w.frees)
}

func TestRunForWithoutCloseKeepsWindow(t *testing.T) {
	w := &loopWindow{}
	a := newFakeApp(w)
	require.NoError(t, a.RunFor(time.Millisecond))
	require.Zero(t, w.frees)
	require.NotNil(t, a.Ctx)
	again, err := a.Open()
	require.NoError(t, err)
	require.Same(t, w, again)
	a.Close()
	require.Equal(t, 1, w.frees)
}

func TestOpenReplacesDeadWindow(t *testing.T) {
	first, second := &loopWindow{}, &loopWindow{}
	windows := []*loopWindow{first, second}
	a := app.NewAppWith("x", [2]int{100, 100}, app.AppOpts{
		NewWindow: func(string, *kit.Context, int, int) (kit.HostWindow, error) {
			w := windows[0]
			windows = windows[1:]

			return w, nil
		},
	})
	defer a.Close()
	_, err := a.Open()
	require.NoError(t, err)
	first.open = false // the user closed it
	got, err := a.Open()
	require.NoError(t, err)
	require.Same(t, second, got)
	require.Equal(t, 1, first.frees)
}

func TestHeadlessRenderAndInput(t *testing.T) {
	btn := column.New(column.Opt{}).BaseWidget()
	a := app.NewApp("headless", btn)
	defer a.Close()
	require.Same(t, btn, a.Add(btn, nil)) // already a child: still returned
	require.Same(t, a.Root, a.Add())
	require.Same(t, a.Root, a.Add(column.New(column.Opt{}).BaseWidget(), column.New(column.Opt{}).BaseWidget()))
	pressed := 0
	a.Bind("ctrl+s", func() { pressed++ })
	a.Bind("ctrl+s", nil)
	require.Equal(t, kit.CursorDefault, a.Cursor())

	require.NotZero(t, a.Render(0, 0, true), "zero size takes the app size")
	r := a.RenderRaster(0, 0, false)
	require.Equal(t, 420, r.Width())
	require.Same(t, r, a.RenderRaster(0, 0, false), "same size keeps the raster")
	require.NotSame(t, r, a.RenderRaster(50, 60, false))

	a.Motion(5, 5, 0)
	a.Press(5, 5, 0)
	a.Release(5, 5, 0)
	a.ContextMenu(5, 5, 0)
	a.Key("a", "a", 0, 0)
	a.KeyRelease("a", 0)
	a.Wheel(5, 5, 1, 0)
	a.Magnify(5, 5, 1, 0)
	a.Rotate(5, 5, 1, 0)
}

func TestNilAppIsInert(t *testing.T) {
	var a *app.App
	require.Nil(t, a.Add(column.New(column.Opt{}).BaseWidget()))
	require.Equal(t, kit.CursorDefault, a.Cursor())
	require.Zero(t, a.Render(1, 1, true))
	require.Nil(t, a.RenderRaster(1, 1, true))
	require.Zero(t, a.Press(0, 0, 0)+a.Release(0, 0, 0)+a.Motion(0, 0, 0)+a.ContextMenu(0, 0, 0))
	require.Zero(
		t,
		a.Key("a", "a", 0, 0)+a.KeyRelease("a", 0)+a.Wheel(0, 0, 1, 0)+a.Magnify(0, 0, 1, 0)+a.Rotate(0, 0, 1, 0),
	)
	a.Bind("x", func() {})
	a.Close()
	_, err := a.Open()
	require.ErrorIs(t, err, app.ErrAppClosed)
}

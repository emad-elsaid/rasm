// SPDX-License-Identifier: GPL-3.0-or-later

// App lifecycle, window factory and picker behavior.
package app_test

import (
	"errors"
	"testing"

	"github.com/emad-elsaid/bui-go/kit/app"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host"

	"github.com/stretchr/testify/require"
)

func TestAppWindowFactoriesAreIndependent(t *testing.T) {
	errFirst := errors.New("first host")
	errSecond := errors.New("second host")
	first := app.NewAppWith("first", [2]int{100, 200}, app.AppOpts{
		NewWindow: func(title string, ctx *kit.Context, w, h int) (kit.HostWindow, error) {
			require.Equal(t, "first", title)
			require.NotNil(t, ctx)
			require.Equal(t, [2]int{100, 200}, [2]int{w, h})

			return nil, errFirst
		},
	})
	defer first.Close()
	second := app.NewAppWith("second", [2]int{300, 400}, app.AppOpts{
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

func TestEmptyTitleReachesWindowFactory(t *testing.T) {
	got := "sentinel"
	a := app.NewAppWith("", [2]int{100, 100}, app.AppOpts{
		NewWindow: func(title string, _ *kit.Context, _, _ int) (kit.HostWindow, error) {
			got = title

			return nil, errors.New("stop")
		},
	})
	defer a.Close()
	_, _ = a.Open()
	require.Empty(t, got)
}

func TestDefaultPickerUsesAppWindowFactory(t *testing.T) {
	errHost := errors.New("picker host")
	calls := 0
	a := app.NewAppWith("test", [2]int{100, 100}, app.AppOpts{
		NewWindow: func(string, *kit.Context, int, int) (kit.HostWindow, error) {
			calls++

			return nil, errHost
		},
	})
	defer a.Close()
	_, count, err := a.Ctx.Picker.Pick("open", kit.FBModeOpen, "", "", nil, false)
	require.ErrorIs(t, err, errHost)
	require.Equal(t, -1, count)
	require.Equal(t, 1, calls)
	a.Opts.NewWindow = func(string, *kit.Context, int, int) (kit.HostWindow, error) {
		return nil, nil
	}
	_, err = a.Open()
	require.ErrorIs(t, err, kit.ErrNoHost)
	_, count, err = a.Ctx.Picker.Pick("open", kit.FBModeOpen, "", "", nil, false)
	require.ErrorIs(t, err, kit.ErrNoHost)
	require.Equal(t, -1, count)
}

type testHostWindow struct {
	kit.HostWindow
	open  bool
	shows int
	frees int
}

func (w *testHostWindow) Show() {
	w.open = true
	w.shows++
}

func (w *testHostWindow) IsOpen() bool {
	return w.open
}

func (w *testHostWindow) Running() bool {
	return false
}

func (w *testHostWindow) Free() {
	w.open = false
	w.frees++
}

func TestAppCustomWindowLifecycle(t *testing.T) {
	window := &testHostWindow{}
	calls := 0
	a := app.NewAppWith("test", [2]int{100, 100}, app.AppOpts{
		NewWindow: func(string, *kit.Context, int, int) (kit.HostWindow, error) {
			calls++

			return window, nil
		},
	})
	opened, err := a.Open()
	require.NoError(t, err)
	require.Same(t, window, opened)
	require.Equal(t, 1, window.shows)
	opened, err = a.Open()
	require.NoError(t, err)
	require.Same(t, window, opened)
	require.Equal(t, 1, calls)
	a.Close()
	require.Equal(t, 1, window.frees)
	require.Nil(t, a.Window)
}

func TestAppWindowThroughHostWindow(t *testing.T) {
	a := app.NewAppWith("Host window", [2]int{160, 120}, app.AppOpts{})
	defer a.Close()
	require.Nil(t, a.Window, "no window until Open")
	require.NotZero(t, a.Render(160, 120, true), "headless render needs no window")

	if !host.Supported() {
		t.Skip("no X11 display")
	}
	win, err := a.Open()
	require.NoError(t, err)
	host := win
	require.True(t, host.IsOpen())
	host.RenderNow()
	require.NotZero(t, host.Frames())
	require.True(t, host == a.Window, "App.Window is the open window")
}

func TestAppPickerAndA11y(t *testing.T) {
	picked := ""
	picker := kit.FilePickerFunc(
		func(title string, mode kit.FBMode, dir, file string, filters []string, multiple bool) ([]string, int, error) {
			picked = "picked"

			return nil, 0, nil
		},
	)
	a := app.NewAppWith(
		"Host",
		[2]int{320, 240},
		app.AppOpts{Picker: picker, A11y: kit.A11yBridgeFunc(func([]kit.A11yNode, uint64) {})},
	)
	defer a.Close()
	require.NotNil(t, a.Ctx.Picker)
	require.NotNil(t, a.Ctx.A11y)
	_ = picked
}

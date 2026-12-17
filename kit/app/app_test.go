// SPDX-License-Identifier: GPL-3.0-or-later

package app_test

import (
	"errors"
	"math"
	"os"
	"os/exec"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/anim"
	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/emad-elsaid/bui-go/kit/host"
	"github.com/emad-elsaid/bui-go/kit/widgets/area"
	boxw "github.com/emad-elsaid/bui-go/kit/widgets/box"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/canvas"
	"github.com/emad-elsaid/bui-go/kit/widgets/checkbox"
	"github.com/emad-elsaid/bui-go/kit/widgets/colorpicker"
	"github.com/emad-elsaid/bui-go/kit/widgets/colorramp"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/decorator"
	"github.com/emad-elsaid/bui-go/kit/widgets/dropdown"
	"github.com/emad-elsaid/bui-go/kit/widgets/enum"
	"github.com/emad-elsaid/bui-go/kit/widgets/filebrowser"
	"github.com/emad-elsaid/bui-go/kit/widgets/frame"
	gridw "github.com/emad-elsaid/bui-go/kit/widgets/grid"
	"github.com/emad-elsaid/bui-go/kit/widgets/histogram"
	"github.com/emad-elsaid/bui-go/kit/widgets/hotkey"
	"github.com/emad-elsaid/bui-go/kit/widgets/image"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/list"
	"github.com/emad-elsaid/bui-go/kit/widgets/menu"
	"github.com/emad-elsaid/bui-go/kit/widgets/menubar"
	"github.com/emad-elsaid/bui-go/kit/widgets/menubutton"
	"github.com/emad-elsaid/bui-go/kit/widgets/meter"
	"github.com/emad-elsaid/bui-go/kit/widgets/nodeeditor"
	"github.com/emad-elsaid/bui-go/kit/widgets/normal"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"
	"github.com/emad-elsaid/bui-go/kit/widgets/popover"
	"github.com/emad-elsaid/bui-go/kit/widgets/progress"
	roww "github.com/emad-elsaid/bui-go/kit/widgets/row"
	"github.com/emad-elsaid/bui-go/kit/widgets/screen"
	"github.com/emad-elsaid/bui-go/kit/widgets/scroll"
	"github.com/emad-elsaid/bui-go/kit/widgets/scrollbar"
	"github.com/emad-elsaid/bui-go/kit/widgets/search"
	"github.com/emad-elsaid/bui-go/kit/widgets/separator"
	"github.com/emad-elsaid/bui-go/kit/widgets/sidebar"
	"github.com/emad-elsaid/bui-go/kit/widgets/sidetabs"
	"github.com/emad-elsaid/bui-go/kit/widgets/slider"
	"github.com/emad-elsaid/bui-go/kit/widgets/split"
	"github.com/emad-elsaid/bui-go/kit/widgets/swatch"
	tabsw "github.com/emad-elsaid/bui-go/kit/widgets/tabs"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
	"github.com/emad-elsaid/bui-go/kit/widgets/textarea"
	"github.com/emad-elsaid/bui-go/kit/widgets/toggle"
	"github.com/emad-elsaid/bui-go/kit/widgets/tree"
	"github.com/emad-elsaid/bui-go/kit/widgets/vectorfield"
	"github.com/emad-elsaid/bui-go/kit/widgets/video"
	"github.com/stretchr/testify/require"
)

func TestNewPreservesAccessibilityHooks(t *testing.T) {
	if os.Getenv("BUI_TEST_CUSTOM_A11Y") == "" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestNewPreservesAccessibilityHooks$", "-test.count=1")
		cmd.Env = append(os.Environ(), "BUI_TEST_CUSTOM_A11Y=1")
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, "%s", out)

		return
	}
	calls := 0
	published := 0
	require.True(t, kit.SetA11yHooks(kit.A11yHooks{
		NodeFree: func(*kit.Base) {},
		CtxFree:  func(*kit.Context) { calls++ },
		Forget:   func(*kit.Context, *kit.Base) {},
		Publish:  func(*kit.Context, string) { published++ },
	}))
	a := app.NewApp("test")
	a.Ctx.A11y = kit.A11yBridgeFunc(func([]kit.A11yNode, uint64) {})
	a.Ctx.Render(gpu.NewRaster(20, 20), 20, 20, true)
	a.Close()
	require.Equal(t, 1, calls)
	require.Equal(t, 1, published)
}

func TestNewInstallsAccessibilityHooks(t *testing.T) {
	if os.Getenv("BUI_TEST_DEFAULT_A11Y") == "" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestNewInstallsAccessibilityHooks$", "-test.count=1")
		cmd.Env = append(os.Environ(), "BUI_TEST_DEFAULT_A11Y=1")
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, "%s", out)

		return
	}
	a := app.NewApp("test")
	ctx := a.Ctx
	calls := 0
	ctx.A11y = kit.A11yBridgeFunc(func([]kit.A11yNode, uint64) { calls++ })
	ctx.Render(gpu.NewRaster(20, 20), 20, 20, true)
	require.Equal(t, 1, calls)
	require.NotNil(t, ctx.A11yState)
	a.Close()
	require.Nil(t, ctx.A11yState)
}

func TestNewAppUsesDefaults(t *testing.T) {
	a := app.NewApp("Defaults", label.New("hello", label.Opt{}))
	defer a.Close()
	require.Equal(t, "Defaults", a.Title)
	require.Equal(t, [2]int{420, 640}, a.Size)
	require.Len(t, a.Root.Kids, 1)
	require.NotNil(t, a.Ctx.Picker)
	require.NotNil(t, a.Ctx.ContextMenuOpener)
}

func TestAppConstructors(t *testing.T) {
	a := app.NewApp("Default", label.New("hello", label.Opt{}))
	require.Equal(t, [2]int{420, 640}, a.Size)
	a.Close()

	appWith := app.NewAppWith("Custom", [2]int{320, 240}, app.AppOpts{})
	require.Equal(t, [2]int{320, 240}, appWith.Size)
	appWith.Close()
}

func TestAppLifecycleHeadless(t *testing.T) {
	a := app.NewAppWith("Test", [2]int{320, 240}, app.AppOpts{})
	require.NotNil(t, a)
	require.NotNil(t, a.Ctx)
	require.NotNil(t, a.Root)
	require.Equal(t, "column", a.Root.Type())
	require.Equal(t, int(math.RoundToEven(0.4*float64(kit.Unit()))), a.Root.Padding)
	require.Equal(t, int(math.RoundToEven(0.3*float64(kit.Unit()))), a.Root.Spacing)
	require.Equal(t, [2]int{320, 240}, a.Size)
	require.Equal(t, "Test", a.Title)

	clicks := 0
	btn := button.New("Go", button.Opt{OnClick: func() { clicks++ }})
	require.Same(t, btn, a.Add(btn))
	require.Same(t, btn, a.Root.Child(0))
	require.Same(t, a.Root, a.Add(nil), "Add with no children returns the root")
	require.Same(t, a.Root, a.Add(label.New("a", label.Opt{}), label.New("b", label.Opt{})))

	require.NotZero(t, a.Render(320, 240, true))
	require.NotNil(t, a.Raster)
	require.Equal(t, 320, a.Raster.Width())
	require.Equal(t, 240, a.Raster.Height())
	x, y := btn.X+btn.W/2, btn.Y+btn.H/2
	a.Press(x, y, 0)
	a.Release(x, y, 0)
	require.Equal(t, 1, clicks)

	hot := 0
	a.Bind("ctrl+s", func() { hot++ })
	require.Equal(t, 1, a.Key("", "s", 0, kit.Ctrl))
	require.Equal(t, 1, hot)
	require.Zero(t, a.Key("", "s", 0, 0)) // no binding: the key goes nowhere
	require.Equal(t, 1, hot)
	a.KeyRelease("s", kit.Ctrl)
	a.Magnify(x, y, 1.1, 0)
	a.Rotate(x, y, 10, 0)

	checkRasterAndClose(t, a)
}

func TestNilAppSafe(t *testing.T) {
	var a *app.App
	require.Zero(t, a.Press(1, 1, 0))
	require.Zero(t, a.Release(1, 1, 0))
	require.Zero(t, a.Motion(1, 1, 0))
	require.Zero(t, a.ContextMenu(1, 1, 0))
	require.Zero(t, a.Key("", "a", 0, 0))
	require.Zero(t, a.KeyRelease("a", 0))
	require.Zero(t, a.Wheel(1, 1, 1, 0))
	require.Zero(t, a.Magnify(1, 1, 1, 0))
	require.Zero(t, a.Rotate(1, 1, 1, 0))
	require.Zero(t, a.Render(10, 10, true))
	require.Nil(t, a.RenderRaster(10, 10, true))
	require.Equal(t, kit.CursorDefault, a.Cursor())
	require.Nil(t, a.Add(label.New("x", label.Opt{})))
	_, err := a.Open()
	require.ErrorIs(t, err, app.ErrAppClosed)
	a.Bind("ctrl+s", func() {})
	require.ErrorIs(t, a.RunFor(0), app.ErrAppClosed)
	require.ErrorIs(t, a.Run(), app.ErrAppClosed)
	a.Close()
}

func TestAppOptionsAndHeader(t *testing.T) {
	pad, gap := 7, 3
	header := roww.New(roww.Opt{}, label.New("header", label.Opt{}))
	a := app.NewAppWith("", [2]int{0, 0}, app.AppOpts{Padding: &pad, Spacing: &gap, Header: header})
	require.Empty(t, a.Title)
	require.Equal(t, [2]int{420, 640}, a.Size)
	require.Equal(t, 7, a.Root.Padding)
	require.Equal(t, 3, a.Root.Spacing)
	require.Same(t, header, a.Ctx.Header.Widget)

	a.Render(320, 240, true)
	require.NotZero(t, a.Ctx.HeaderH)
	require.Equal(t, 0, header.Y)
	require.GreaterOrEqual(t, a.Root.Y, a.Ctx.HeaderH)
	a.Close()
}

func TestLiveApp(t *testing.T) {
	if !host.Supported() {
		t.Skip("no X11 display")
	}
	a := app.NewAppWith("BUI Go ui full test", [2]int{240, 160}, app.AppOpts{})
	defer a.Close()
	clicks := 0
	btn := button.New("Go", button.Opt{OnClick: func() { clicks++ }})
	a.Add(btn)
	win, err := a.Open()
	require.NoError(t, err)
	require.NotNil(t, win)
	require.True(t, win.IsOpen())
	win.RenderNow()
	require.NotZero(t, win.Raster().Width())
	require.NotZero(t, win.Raster().Height())

	a.Press(btn.X+btn.W/2, btn.Y+btn.H/2, 0)
	a.Release(btn.X+btn.W/2, btn.Y+btn.H/2, 0)
	require.Equal(t, 1, clicks)
	require.NotZero(t, a.Render(0, 0, false))

	require.NoError(t, a.RunFor(40*time.Millisecond))
	require.NotZero(t, win.Frames())
}

func checkRasterAndClose(t *testing.T, a *app.App) {
	t.Helper()
	// the kept raster is reused frame to frame
	r := a.RenderRaster(320, 240, false)
	require.Same(t, a.Raster, r)
	small := a.RenderRaster(100, 80, false)
	require.NotSame(t, r, small)
	require.Equal(t, 100, small.Width())

	require.Equal(t, kit.CursorDefault, a.Cursor())
	a.Close()
	require.Nil(t, a.Ctx)
	require.Nil(t, a.Window)
	a.Close() // idempotent
	require.Zero(t, a.Press(1, 1, 0))
	require.Zero(t, a.Release(1, 1, 0))
	require.Zero(t, a.Motion(1, 1, 0))
	require.Zero(t, a.Wheel(1, 1, 1, 0))
	require.Zero(t, a.ContextMenu(1, 1, 0))
	_, err := a.Open()
	require.ErrorIs(t, err, app.ErrAppClosed)
}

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

func TestBindConfiguresContextMenu(t *testing.T) {
	ctx := kit.NewContext(column.New(column.Opt{}))
	defer ctx.Free()
	menu.Bind(ctx)
	require.NotNil(t, ctx.ContextMenuOpener)
	called := false
	ctx.ContextMenuOpener = func(*kit.Context, *kit.Base, []kit.MenuItem, string, string, int, int) *kit.Base {
		called = true

		return nil
	}
	menu.Bind(ctx)
	ctx.ContextMenuOpener(ctx, nil, nil, "", "", 0, 0)
	require.True(t, called)
}

func TestEventsEnableRawDelivery(t *testing.T) {
	root := column.New(column.Opt{})
	ctx := coretest.Bind(root)
	n := label.New("raw", label.Opt{Events: true, ViewEvents: true})
	plain := label.New("plain", label.Opt{})
	root.Add(n)
	root.Add(plain)
	require.NotZero(t, n.EventsEnabled())
	require.NotZero(t, n.ViewEventsEnabled())
	require.Zero(t, plain.EventsEnabled())

	keys, wheels, releases, presses, released := 0, 0, 0, 0, 0
	enters, leaves := 0, 0
	kit.On(n, kit.Handlers{
		Key:        func(_ kit.Widget, text, keysym string, mods int) { keys++ },
		Wheel:      func(_ kit.Widget, delta float64, mods int) { wheels++ },
		KeyRelease: func(_ kit.Widget, keysym string, mods int) { releases++ },
		Press:      func(_ kit.Widget, mods, button, x, y int) { presses++ },
		Release:    func(_ kit.Widget, mods, button, x, y int) { released++ },
		Enter:      func(_ kit.Widget, mods int) { enters++ },
		Leave:      func(_ kit.Widget, mods int) { leaves++ },
	})
	ctx.Configure(240, 160)
	x, y := n.X+n.W/2, n.Y+n.H/2
	ctx.Motion(x, y, 0)
	ctx.Key("a", "a", 0)
	ctx.Wheel(x, y, 1, 0)
	ctx.KeyRelease("a", 0)
	ctx.Press(x, y, 0)
	ctx.Release(x, y, 0)
	require.Equal(t, 1, keys)
	require.Equal(t, 1, wheels)
	require.Equal(t, 1, releases)
	require.Equal(t, 1, presses)
	require.Equal(t, 1, released)
	require.Equal(t, 1, enters)

	ctx.Motion(plain.X+plain.W/2, plain.Y+plain.H/2, 0)
	require.Equal(t, 1, leaves)
	ctx.Key("b", "b", 0)
	require.Equal(t, 1, keys, "a node without Events gets no raw key")
}

func TestBindOnUnbind(t *testing.T) {
	root := column.New(column.Opt{})
	ctx := kit.NewContext(root)
	defer ctx.Free()
	calls := 0
	kit.On(root, kit.Handlers{Click: func() { calls++ }})
	menu.Bind(ctx)
	ctx.Deliver(root, kit.ClickEvent{N: root.BaseWidget()})
	require.Equal(t, 1, calls)
	kit.Unbind(ctx)
	ctx.Deliver(root, kit.ClickEvent{N: root.BaseWidget()})
	require.Equal(t, 1, calls)
	menu.Bind(ctx)
	ctx.Deliver(root, kit.ClickEvent{N: root.BaseWidget()})
	require.Equal(t, 2, calls)
}

func TestListViewFacadeDispatch(t *testing.T) {
	root := column.New(column.Opt{})
	ctx := coretest.Bind(root)
	defer ctx.Free()
	n := list.New([]string{"one", "two"}, 0, list.Opt{})
	root.Add(n)
	renamed, activated := "", -1
	kit.On(n, kit.Handlers{
		Rename: func(_ kit.Widget, index int, text string) {
			renamed = text
			require.Equal(t, 1, index)
		},
		Activate: func(_ kit.Widget, index int) { activated = index },
	})
	ctx.Deliver(n, kit.RenameEvent{N: n.BaseWidget(), Row: 1, Text: "two"})
	ctx.Deliver(n, kit.ActivateEvent{N: n.BaseWidget(), Index: 1})
	require.Equal(t, "two", renamed)
	require.Equal(t, 1, activated)
}

func TestMotionPropsMount(t *testing.T) {
	if !anim.Available() {
		t.Skip("the noanim build has no engine")
	}
	n := slider.New("V", 0.8, slider.Opt{
		Initial:    map[int]any{anim.PropValue: 0.0},
		Animate:    map[int]any{anim.PropValue: 1.0},
		Transition: map[string]any{"duration": 1.0},
	})
	require.NotNil(t, kit.MotionOf(n), "the metadata is kept")
	anim.Tick(0)
	anim.Tick(0.25)
	mid := n.Value
	require.Greater(t, mid, 0.1)
	require.Less(t, mid, 0.9)

	for tick := 0.3; tick <= 3.0; tick += 0.1 { // lag smoothing clamps a big jump
		anim.Tick(tick)
	}
	require.InDelta(t, 1.0, n.Value, 1e-3)
}

func TestMotionHeldInitial(t *testing.T) {
	if !anim.Available() {
		t.Skip("the noanim build has no engine")
	}
	n := slider.New("V", 0.8, slider.Opt{
		Initial: map[int]any{anim.PropValue: 0.0},
		Animate: map[int]any{kit.PropWeight: 0.0},
	})
	require.InDelta(t, 0.8, n.Value, 1e-6, "the constructor wins until the first tick")
	anim.Tick(0)
	anim.Tick(0.01)
	require.InDelta(t, 0.0, n.Value, 1e-6, "an initial-only value holds from the first tick")
}

func TestPanelAccessors(t *testing.T) {
	p := panel.New("Title", panel.Opt{Collapsed: true, Pinned: true},
		label.New("body", label.Opt{}))
	require.Equal(t, "Title", p.Text)
	require.True(t, p.Collapsed)
	require.True(t, p.Pinned)

	p.Toggle()
	require.False(t, p.Collapsed)
	p.SetCollapsed(true)
	require.True(t, p.Collapsed)
	p.SetPinned(false)
	require.False(t, p.Pinned)
}

func TestTabsAccessors(t *testing.T) {
	current := -1
	a, b := column.New(column.Opt{}), column.New(column.Opt{})
	tabs := tabsw.New([]tabsw.Tab{{Title: "One", Page: a}, {Title: "Two", Page: b}},
		tabsw.Opt{Current: 0, OnChange: func(i int) { current = i }})
	require.Equal(t, 0, tabs.Current)
	require.Equal(t, []string{"One", "Two"}, tabs.Titles())

	tabs.Select(1)
	require.Equal(t, 1, tabs.Current)
	require.Equal(t, 1, current)
	tabs.Select(1) // unchanged: no callback
	require.Equal(t, 1, current)
	tabs.Select(5) // out of range
	require.Equal(t, 1, tabs.Current)
	require.Equal(t, 1, current)
}

func TestTabPageIdentity(t *testing.T) {
	var missing *label.Label

	for _, side := range []bool{false, true} {
		page := label.New("second", label.Opt{})
		var tabs interface {
			kit.Widget
			Select(int)
			Page() kit.Widget
		}
		if side {
			tabs = sidetabs.New([]sidetabs.SideTab{{Page: missing}, {Page: page}}, sidetabs.Opt{})
		} else {
			tabs = tabsw.New([]tabsw.Tab{{Page: missing}, {Page: page}}, tabsw.Opt{})
		}
		var source kit.Widget
		kit.On(tabs, kit.Handlers{Change: func(w kit.Widget) { source = w }})
		tabs.Select(1)
		require.Same(t, tabs, source)
		require.Same(t, page, tabs.Page())
	}
}

func TestReplace(t *testing.T) {
	parent := column.New(column.Opt{})
	a, b, c := label.New(
		"a",
		label.Opt{},
	), label.New(
		"b",
		label.Opt{},
	), label.New(
		"c",
		label.Opt{},
	)
	d := label.New("d", label.Opt{})
	parent.Add(a)
	parent.Add(b)
	parent.Add(c)

	require.Nil(t, kit.Replace(parent, d, label.New("x", label.Opt{})), "old is not a child")
	require.Nil(t, kit.Replace(nil, a, d))

	require.Same(t, d, kit.Replace(parent, b, d))
	require.Equal(t, []kit.Widget{a, d, c}, slices.Collect(parent.Children()))

	// a node already in the tree moves here; the index is counted without it
	require.Same(t, c, kit.Replace(parent, a, c))
	require.Equal(t, []kit.Widget{c, d}, slices.Collect(parent.Children()))
	require.Same(t, parent, c.ParentWidget())
}

func TestMotionMetadata(t *testing.T) {
	initial := map[int]any{anim.PropValue: 0.0}
	animate := map[int]any{anim.PropValue: 0.8}
	transition := map[string]any{"duration": "0.3s"}
	n := slider.New("Volume", 0.4, slider.Opt{
		Initial: initial, Animate: animate, Transition: transition,
	})
	m := kit.MotionOf(n)
	require.NotNil(t, m)
	require.Equal(t, 0.0, m.Initial[anim.PropValue])
	require.Equal(t, 0.8, m.Animate[anim.PropValue])
	require.Equal(t, "0.3s", m.Transition["duration"])

	// a component with callbacks keeps its motion metadata
	clicks := 0
	btn := button.New("Go", button.Opt{
		Initial: map[int]any{kit.PropWeight: 0},
		OnClick: func() { clicks++ },
	})
	require.NotNil(t, kit.MotionOf(btn))
	kit.Click(btn)
	require.Equal(t, 1, clicks)
	require.NotNil(t, kit.MotionOf(btn))

	require.Nil(t, kit.MotionOf(label.New("plain", label.Opt{})))
}

func TestNumberModes(t *testing.T) {
	integer := number.New("Count", 4, number.Opt{Integer: true})
	require.True(t, integer.Integer)
	require.Equal(t, 4.0, integer.Value)
	require.Equal(t, 1.0, integer.Step)
	decimal := number.New("Amount", 0.4, number.Opt{})
	require.False(t, decimal.Integer)
	require.Equal(t, 0.4, decimal.Value)
	require.Equal(t, 0.1, decimal.Step)
}

func TestWidgetMethodBoundaries(t *testing.T) {
	for _, tc := range []struct {
		widget kit.Widget
		absent []string
	}{
		{(*label.Label)(nil), []string{"SetRows", "SetValue", "SetIconOn", "SetEmboss", "SetLive"}},
		{(*button.Button)(nil), []string{"SetRows", "SetTextValue", "SetIconOn", "SetBold", "SetValue"}},
		{(*checkbox.Checkbox)(nil), []string{"SetIcon", "SetMin", "SetText"}},
		{(*textarea.Textarea)(nil), []string{"SetMask", "SetPlaceholder", "SetLive", "SetIcon"}},
		{(*hotkey.Hotkey)(nil), []string{"SetMask", "SetPlaceholder", "SetLive"}},
		{(*list.List)(nil), []string{"SetPrecision", "SetStep", "SetMin", "SetScrollX"}},
		{(*dropdown.Dropdown)(nil), []string{"SetInteger", "SetSuffix", "SetMax"}},
		{(*panel.Panel)(nil), []string{"SetValue", "SetDefault", "SetRows"}},
		{(*meter.Meter)(nil), []string{"SetPrecision", "SetSuffix", "SetInteger"}},
		{(*frame.Frame)(nil), []string{"SetSpacing", "SetAlign", "SetIcon"}},
	} {
		typ := reflect.TypeOf(tc.widget)
		t.Run(typ.Elem().Name(), func(t *testing.T) {
			for _, name := range tc.absent {
				_, found := typ.MethodByName(name)
				require.False(t, found, "%v promotes %s", typ, name)
			}
		})
	}
}

func requireComponentOwners(t *testing.T, w kit.Widget, value reflect.Value) {
	t.Helper()

	for field := range value.Type().Fields() {
		if !field.Anonymous || field.Type.Kind() != reflect.Struct || field.Type == reflect.TypeFor[kit.Base]() {
			continue
		}
		part := value.FieldByIndex(field.Index)
		if field.Type.Name() == "component" && field.Type.PkgPath() == reflect.TypeFor[kit.Base]().PkgPath() {
			require.Equal(t, reflect.ValueOf(w.BaseWidget()).Pointer(), part.FieldByName("owner").Pointer(),
				"%T must initialize %s", w, value.Type())
			continue
		}
		requireComponentOwners(t, w, part)
	}
}

func TestFeatureImportsOpenColorPicker(t *testing.T) {
	root := column.New(column.Opt{})
	ctx := coretest.Bind(root)
	cp := swatch.New("c", kit.Color{0.2, 0.4, 0.6, 1}, swatch.Opt{})
	root.Add(cp)
	ctx.Configure(300, 200)
	ctx.Press(cp.X+cp.W/2, cp.Y+cp.H/2, 0)
	ctx.Release(cp.X+cp.W/2, cp.Y+cp.H/2, 0)
	require.Equal(t, 1, ctx.PopupCount())
	picker := kit.As[*colorpicker.ColorPicker](ctx.Popup(0))
	require.NotNil(t, picker)
	require.NotNil(t, picker.Hex)
}

func TestFeatureImportsBuildEveryFamily(t *testing.T) {
	body := func() kit.Widget { return label.New("body", label.Opt{}) }

	builders := map[string]func() kit.Widget{
		"button":   func() kit.Widget { return button.New("b", button.Opt{}) },
		"label":    body,
		"number":   func() kit.Widget { return number.New("n", 1, number.Opt{}) },
		"text":     func() kit.Widget { return text.New("t", "v", text.Opt{}) },
		"textarea": func() kit.Widget { return textarea.New("v", textarea.Opt{}) },
		"checkbox": func() kit.Widget { return checkbox.New("c", true, checkbox.Opt{}) },
		"dropdown": func() kit.Widget { return dropdown.New("d", []string{"a", "b"}, "a", dropdown.Opt{}) },
		"progress": func() kit.Widget { return progress.New(0.5, progress.Opt{}) },
		"toggle":   func() kit.Widget { return toggle.New("t", true, toggle.Opt{}) },
		"search":   func() kit.Widget { return search.New("", search.Opt{}) },
		"hotkey":   func() kit.Widget { return hotkey.New("h", "", hotkey.Opt{}) },
		"enum":     func() kit.Widget { return enum.New("e", []string{"a", "b"}, "a", enum.Opt{}) },
		"swatch":   func() kit.Widget { return swatch.New("c", kit.Color{}, swatch.Opt{}) },
		"meter":    func() kit.Widget { return meter.New(0.5, meter.Opt{}) },

		"menubutton": func() kit.Widget {
			return menubutton.New("m", []menu.MenuItem{{Text: "x"}}, menubutton.Opt{})
		},
		"menubar": func() kit.Widget { return menubar.New(menubar.Opt{}) },
		"list": func() kit.Widget {
			return list.New([]string{"a", "b"}, 0, list.Opt{Icons: []string{"FILE", "FILE"}})
		},
		"tree": func() kit.Widget {
			root := tree.Item(
				"r",
				tree.TreeItemOpts{Icon: "FILE"},
				tree.Item("c", tree.TreeItemOpts{Icon: "FILE"}),
			)

			return tree.New([]*tree.TreeItem{root}, tree.Opt{})
		},
		"menubar2": func() kit.Widget {
			return menubar.New(
				menubar.Opt{},
				menubutton.New("File", []menu.MenuItem{{Text: "x"}}, menubutton.Opt{}),
			)
		},
		"filebrowser": func() kit.Widget { return filebrowser.New("/tmp", filebrowser.Opt{}) },
		"colorpicker": func() kit.Widget { return swatch.New("c", kit.Color{}, swatch.Opt{}) },
		"popover":     func() kit.Widget { return popover.New("p", popover.Opt{}, body()) },
		"panel":       func() kit.Widget { return panel.New("p", panel.Opt{}, body()) },
		"tabs":        func() kit.Widget { return tabsw.New([]tabsw.Tab{{Title: "a", Page: body()}}, tabsw.Opt{}) },
		"sidetabs": func() kit.Widget {
			return sidetabs.New([]sidetabs.SideTab{{Icon: "FILE", Title: "a", Page: body()}}, sidetabs.Opt{})
		},

		"image":      func() kit.Widget { return image.New("", image.Opt{}) },
		"video":      func() kit.Widget { return video.New("", video.Opt{}) },
		"nodeeditor": func() kit.Widget { return nodeeditor.New(nodeeditor.Opt{}) },
		"colorramp":  func() kit.Widget { return colorramp.New(nil, colorramp.Opt{}) },
		"histogram":  func() kit.Widget { return histogram.New([]float64{1, 2}, histogram.Opt{}) },
		"normalball": func() kit.Widget {
			return normal.New("n", [3]float64{0, 0, 1}, normal.Opt{})
		},
		"screen": func() kit.Widget {
			return screen.New(screen.Opt{}, area.New("Viewport", body(), area.Opt{}))
		},
	}
	for name, build := range builders {
		t.Run(name, func(t *testing.T) {
			app := app.NewAppWith(name, [2]int{480, 320}, app.AppOpts{})
			defer app.Close()
			require.NotPanics(t, func() {
				w := build()
				requireComponentOwners(t, w, reflect.ValueOf(w).Elem())
				require.Same(t, w, app.Add(w))
				require.Same(t, w, app.Root.Child(0))
				require.Same(t, app.Root, w.BaseWidget().ParentWidget())
				require.NotZero(t, app.Render(480, 320, true))
			})
		})
	}
}

func TestSwatchFacadeCallback(t *testing.T) {
	var got kit.Color
	sw := swatch.New(
		"kit.Color",
		kit.Color{},
		swatch.Opt{OnChange: func(c kit.Color) { got = c }},
	)
	ctx := coretest.Bind(column.New(column.Opt{}, sw))
	defer ctx.Free()
	sw.SetValueColor([4]float32{0.1, 0.2, 0.3, 1})
	require.InDelta(t, 0.1, got[0], 1e-6)
	require.InDelta(t, 0.2, got[1], 1e-6)
	require.InDelta(t, 0.3, got[2], 1e-6)
	require.InDelta(t, 1, got[3], 1e-6)
}

func TestStackMapping(t *testing.T) {
	a, b := label.New("a", label.Opt{}), label.New("b", label.Opt{})
	col := column.New(column.Opt{
		Desc: "tip", Weight: 2, Fill: true, Disabled: true, Hidden: true,
		Align:   true,
		Spacing: new(6),
		Padding: 4,
	}, a, b)
	require.Equal(t, "column", col.Type())
	require.Len(t, col.Kids, 2)
	require.Same(t, a, col.Child(0))
	require.Same(t, b, col.Child(1))
	require.Equal(t, "tip", col.Desc)
	require.InDelta(t, 2, col.Weight, 1e-6)
	require.Equal(t, 1, col.Fill)
	require.True(t, col.Align)
	require.Zero(t, col.Enabled())
	require.Zero(t, col.Visible())
	require.Equal(t, 6, col.Spacing)
	require.Equal(t, 4, col.Padding)

	def := column.New(column.Opt{})
	require.InDelta(t, 1, def.Weight, 1e-6)
	require.Equal(t, -1, def.Spacing)
	require.Equal(t, 0, def.Padding)
	require.False(t, def.Align)

	row := roww.New(roww.Opt{}, a)
	require.Equal(t, "row", row.Type())
	box := boxw.New(boxw.Opt{})
	require.Equal(t, "box", box.Type())
	grid := gridw.New(gridw.Opt{Columns: new(3)})
	require.Equal(t, "grid", grid.Type())
	require.Equal(t, 3, grid.Columns)
	require.Equal(t, 2, gridw.New(gridw.Opt{}).Columns)
}

func TestRowWeightsAlignAndPadding(t *testing.T) {
	a := label.New("fixed", label.Opt{Fixed: true})
	b := label.New("wide", label.Opt{Weight: 2})
	c := label.New("narrow", label.Opt{Weight: 1})
	row := roww.New(roww.Opt{Spacing: new(5), Padding: 2}, a, b, c)
	require.Zero(t, a.Weight)
	require.InDelta(t, 2, b.Weight, 1e-6)
	require.InDelta(t, 1, c.Weight, 1e-6)

	ctx := kit.NewContext(row)
	ctx.Configure(400, 120)
	require.Equal(t, 2, a.X)
	require.Equal(t, a.X+a.W+5, b.X)
	require.Equal(t, b.X+b.W+5, c.X)
	require.LessOrEqual(t, kit.AbsInt(b.W-2*c.W), 1)
	require.InDelta(t, 400-2*2-a.W-2*5, b.W+c.W, 1)

	left, right := label.New("l", label.Opt{}), label.New("r", label.Opt{})
	sp := split.New(left, right, split.Opt{Factor: new(0.3)})
	require.Equal(t, "split", sp.Type())
	require.InDelta(t, 0.3, sp.Split, 1e-6)
	require.InDelta(t, 0.3, left.Weight, 1e-6)
	require.InDelta(t, 0.7, right.Weight, 1e-6)
	sp.SetSplit(0.8)
	require.InDelta(t, 0.8, left.Weight, 1e-6)
	require.InDelta(t, 0.2, right.Weight, 1e-6)
	left2, right2 := label.New("l", label.Opt{}), label.New("r", label.Opt{})
	split.New(left2, right2, split.Opt{})
	require.InDelta(t, 0.4, left2.Weight, 1e-6)
}

func TestZeroValueConfigs(t *testing.T) {
	require.Equal(t, 0, column.New(column.Opt{Spacing: new(0)}).Spacing)
	require.Equal(t, 0, gridw.New(gridw.Opt{Columns: new(0)}).Columns)

	left, right := label.New("l", label.Opt{}), label.New("r", label.Opt{})
	split.New(left, right, split.Opt{Factor: new(0.0)})
	require.Zero(t, left.Weight)
	require.InDelta(t, 1, right.Weight, 1e-6)

	sep := separator.New(separator.Opt{Factor: new(0.0)})
	require.Zero(t, sep.Factor)
	require.InDelta(t, 0.5, separator.New(separator.Opt{}).Factor, 1e-9)

	sc := scroll.New(nil, scroll.Opt{Rows: new(0.0)})
	require.Equal(t, 0, sc.Rows)
	require.Equal(t, 8, scroll.New(nil, scroll.Opt{}).Rows)
}

func TestColor3(t *testing.T) {
	require.Equal(t, kit.Color{0.1, 0.2, 0.3, 1}, kit.Color3(0.1, 0.2, 0.3))
}

func TestTextCallbacksThroughBind(t *testing.T) {
	root := column.New(column.Opt{})
	ctx := coretest.Bind(root)

	var gotText string
	tf := text.New("", "", text.Opt{OnChange: func(s string) { gotText = s }})
	root.Add(tf)
	tf.SetValueString("abc")
	require.Equal(t, "abc", gotText)

	var gotArea string
	ta := textarea.New("", textarea.Opt{OnChange: func(s string) { gotArea = s }})
	root.Add(ta)
	ctx.Configure(300, 240)
	ctx.FocusNode(ta)
	ctx.Key("x", "x", 0)
	require.Equal(t, "x", gotArea)
}

func TestNumberAndBooleanCallbacks(t *testing.T) {
	root := column.New(column.Opt{})
	ctx := coretest.Bind(root)

	numberEvents, lastNumber := 0, -1.0
	num := number.New("Count", 5, number.Opt{
		Min: new(0.0), Max: new(100.0), Integer: true,
		OnChange: func(v float64) {
			numberEvents++
			lastNumber = v
		},
	})
	root.Add(num)
	require.Equal(t, "number", num.Type())
	require.Equal(t, "Count", num.Label)
	require.InDelta(t, 5, num.Value, 1e-9)
	require.InDelta(t, 0, num.Vmin, 1e-9)
	require.InDelta(t, 100, num.Vmax, 1e-9)
	require.True(t, num.HasMin)
	require.True(t, num.HasMax)
	require.True(t, num.Integer)
	require.InDelta(t, 1, num.Step, 1e-9)
	require.Equal(t, 0, num.Precision)
	require.InDelta(t, 5, num.Defval, 1e-9)

	num.SetValue(7)
	require.Equal(t, 1, numberEvents)
	require.InDelta(t, 7, lastNumber, 1e-9)
	num.SetValue(7) // unchanged: no event
	require.Equal(t, 1, numberEvents)
	menu.Bind(ctx) // idempotent: no second dispatcher
	num.SetValue(8)
	require.Equal(t, 2, numberEvents)
	kit.Unbind(ctx)
	num.SetValue(9)
	require.Equal(t, 2, numberEvents)
	menu.Bind(ctx)
	num.SetValue(10)
	require.Equal(t, 3, numberEvents)
	require.InDelta(t, 10, lastNumber, 1e-9)

	checkSliderAndBooleans(t, root)

	_ = ctx
}

func TestButtonClick(t *testing.T) {
	root := column.New(column.Opt{})
	ctx := coretest.Bind(root)
	clicks := 0
	btn := button.New("Run", button.Opt{Icon: "PLAY", OnClick: func() { clicks++ }})
	root.Add(btn)
	require.Equal(t, "button", btn.Type())
	require.Equal(t, "Run", btn.Text)
	require.Equal(t, kit.IconsLookup("PLAY"), btn.Icon)

	kit.Click(btn)
	require.Equal(t, 1, clicks)

	kit.NodeKey(btn, &kit.InputEvent{Keysym: "Return"})
	require.Equal(t, 2, clicks)

	off := button.New("Off", button.Opt{Disabled: true, OnClick: func() { clicks++ }})
	root.Add(off)
	kit.Click(off)
	kit.NodeKey(off, &kit.InputEvent{Keysym: "Return"})
	require.Equal(t, 2, clicks)

	ib := button.New("", button.Opt{Icon: "ADD", Flat: true, OnClick: func() { clicks++ }})
	require.False(t, ib.Emboss)
	kit.Click(ib)
	require.Equal(t, 3, clicks)

	_ = ctx
}

func TestTabsPanelAndSidebar(t *testing.T) {
	kit.SetAnimations(false)
	t.Cleanup(func() { kit.SetAnimations(true) })

	pageA, pageB := column.New(column.Opt{}), column.New(column.Opt{})
	pageA.Add(label.New("A", label.Opt{}))
	pageB.Add(label.New("B", label.Opt{}))
	changed := -1
	tabs := tabsw.New([]tabsw.Tab{{Title: "One", Page: pageA}, {Title: "Two", Page: pageB}},
		tabsw.Opt{Current: 0, OnChange: func(i int) { changed = i }})
	require.Equal(t, "tabs", tabs.Type())
	require.Equal(t, []string{"One", "Two"}, tabs.Items)
	require.Len(t, tabs.Kids, 2)
	require.Equal(t, 0, tabs.Current)
	require.Equal(t, 0, tabs.Current)

	root := column.New(column.Opt{}, tabs)
	ctx := coretest.Bind(root)
	ctx.Configure(400, 300)
	x := tabs.X + int(kit.NewRenderer().TextWidth("One", false)) + 2*kit.Unit() + 2 + 3
	ctx.Press(x, tabs.Y+3, 0)
	ctx.Release(x, tabs.Y+3, 0)
	require.Equal(t, 1, changed)
	require.Equal(t, 1, tabs.Current)
	require.Equal(t, 1, tabs.Current)
	tabs.SetCurrent(0)
	require.Equal(t, 0, tabs.Current)

	checkPanelToggle(t)

	checkPanelReorder(t)

	checkPanelPin(t)

	checkSidebarTabs(t)
}

func TestProgressSeparatorAndScroll(t *testing.T) {
	pr := progress.New(0.6, progress.Opt{Text: "60%"})
	require.Equal(t, "progress", pr.Type())
	require.InDelta(t, 0.6, pr.Factor, 1e-9)
	require.Equal(t, "60%", pr.Text)

	sep := separator.New(separator.Opt{Factor: new(2.0), Line: true})
	require.Equal(t, "separator", sep.Type())
	require.InDelta(t, 2, sep.Factor, 1e-9)
	require.True(t, sep.Line)
	sp := separator.New(separator.Opt{Factor: new(1.0), Opt: kit.Opt{}})
	require.InDelta(t, 1, sp.Factor, 1e-9)
	require.InDelta(t, 1, sp.Weight, 1e-6)

	tall := column.New(column.Opt{}, label.New("row", label.Opt{}))
	sc := scroll.New(tall, scroll.Opt{Rows: new(4.0)})
	require.Equal(t, "scroll", sc.Type())
	require.Equal(t, 4, sc.Rows)
	require.Same(t, tall, sc.Child(0))
	sc2 := scroll.New(nil, scroll.Opt{Height: 90})
	require.InDelta(t, 90.0/float64(kit.Unit()), sc2.HeightUnits, 1e-6)

	sbar := scrollbar.New(scrollbar.Opt{Fixed: true, First: 0.25, Last: 0.5})
	require.Equal(t, "scrollbar", sbar.Type())
	require.InDelta(t, 0.25, sbar.Value, 1e-9)
	require.InDelta(t, 0.5, sbar.Factor, 1e-9)
	require.Zero(t, sbar.Weight)
	hbar := scrollbar.New(scrollbar.Opt{Horizontal: true})
	require.False(t, hbar.Vertical)

	cv := canvas.New(canvas.Opt{})
	require.Equal(t, "canvas", cv.Type())
}

func checkSliderAndBooleans(t *testing.T, root *column.Column) {
	t.Helper()
	var sliderValue float64
	sl := slider.New("Amount", 2, slider.Opt{
		Min: new(-5.0), Max: new(5.0),
		OnChange: func(v float64) { sliderValue = v },
	})
	root.Add(sl)
	require.Equal(t, "slider", sl.Type())
	require.InDelta(t, -5, sl.Vmin, 1e-9)
	require.InDelta(t, 5, sl.Vmax, 1e-9)
	sl.SetValue(3)
	require.InDelta(t, 3, sliderValue, 1e-9)

	var checked bool
	cb := checkbox.New("Check", true, checkbox.Opt{
		Default:  new(false),
		OnChange: func(v bool) { checked = v },
	})
	root.Add(cb)
	require.Equal(t, "checkbox", cb.Type())
	require.InDelta(t, 1, cb.Value, 1e-9)
	require.InDelta(t, 0, cb.Defval, 1e-9)
	cb.SetValue(0)
	require.False(t, checked)

	var toggled bool
	tg := toggle.New(
		"Toggle",
		false,
		toggle.Opt{Icon: "CHECKMARK", OnChange: func(v bool) { toggled = v }},
	)
	root.Add(tg)
	tg.SetValue(1)
	require.True(t, toggled)
	require.Equal(t, kit.IconsLookup("CHECKMARK"), tg.Icon)

	dec := decorator.New(true, decorator.Opt{})
	root.Add(dec)
	require.Equal(t, "decorator", dec.Type())
	require.InDelta(t, 1, dec.Value, 1e-9)
}

func checkPanelToggle(t *testing.T) {
	t.Helper()
	opened := true
	hdr := button.New("H", button.Opt{})
	p := panel.New(
		"First",
		panel.Opt{Header: []kit.Widget{hdr}, OnToggle: func(open bool) { opened = open }},
		label.New("inside", label.Opt{}),
	)
	require.Equal(t, "panel", p.Type())
	require.Equal(t, "First", p.Text)
	body := p.Body
	require.NotNil(t, body)
	require.Len(t, body.Kids, 1)
	require.Equal(t, "inside", kit.As[*label.Label](body.Child(0)).Text)
	require.Same(t, body, p.Child(0))
	require.Same(t, hdr, p.Child(1))

	root2 := column.New(column.Opt{}, p)
	ctx2 := coretest.Bind(root2)
	ctx2.Configure(400, 300)
	ctx2.Press(p.X+5, p.Y+5, 0)
	ctx2.Release(p.X+5, p.Y+5, 0)
	require.False(t, opened)
	require.True(t, p.Collapsed)
}

func checkPanelReorder(t *testing.T) {
	t.Helper()
	movedFrom, movedTo := -1, -1
	p1 := panel.New("One", panel.Opt{OnMove: func(f, to int) { movedFrom, movedTo = f, to }},
		label.New("a", label.Opt{}))
	p2 := panel.New("Two", panel.Opt{}, label.New("b", label.Opt{}))
	orderRoot := column.New(column.Opt{}, p1, p2)
	ctxOrder := coretest.Bind(orderRoot)
	ctxOrder.Configure(300, 300)
	gx := p1.X + p1.W - 3
	gy := p1.Y + 5
	ctxOrder.Press(gx, gy, 0)
	ctxOrder.Motion(gx, p2.Y+p2.H/2+2, 0)
	ctxOrder.Release(gx, p2.Y+p2.H/2+2, 0)
	require.Equal(t, 0, movedFrom)
	require.Equal(t, 1, movedTo)
	require.Same(t, p2, orderRoot.Child(0))
	require.Same(t, p1, orderRoot.Child(1))

	cp := panel.New("Closed", panel.Opt{Collapsed: true, Pinned: true, Category: "Cat"})
	require.True(t, cp.Collapsed)
	require.True(t, cp.Pinned)
	require.Equal(t, "Cat", cp.Category)
	require.Empty(t, cp.Body.Kids)
}

func checkPanelPin(t *testing.T) {
	t.Helper()
	pinned := false
	pinPanel := panel.New("Pin", panel.Opt{Category: "One", OnPin: func(v bool) { pinned = v }},
		label.New("pin", label.Opt{}))
	other := panel.New("Other", panel.Opt{Category: "Two"}, label.New("other", label.Opt{}))
	pinSide := sidebar.New(sidebar.Opt{}, pinPanel, other)
	ctxPin := coretest.Bind(pinSide)
	ctxPin.Configure(240, 300)
	ctxPin.Press(pinPanel.X+5, pinPanel.Y+5, kit.Shift)
	ctxPin.Release(pinPanel.X+5, pinPanel.Y+5, kit.Shift)
	require.True(t, pinned)
	require.True(t, pinPanel.Pinned)
}

func checkSidebarTabs(t *testing.T) {
	t.Helper()
	sideChanged := -1
	sb := sidebar.New(sidebar.Opt{Current: 1, OnChange: func(i int) { sideChanged = i }}, []kit.Widget{
		panel.New("A", panel.Opt{Category: "One"}, label.New("a", label.Opt{})),
		panel.New("B", panel.Opt{Category: "Two"}, label.New("b", label.Opt{})),
		panel.New("C", panel.Opt{Category: "Two", Pinned: true}),
	}...)
	require.Equal(t, "sidebar", sb.Type())
	require.Len(t, sb.Kids, 3)
	require.Equal(t, 1, sb.Current)
	require.Equal(t, "One", kit.As[*panel.Panel](sb.Child(0)).Category)
	require.Equal(t, "Two", kit.As[*panel.Panel](sb.Child(1)).Category)
	require.True(t, kit.As[*panel.Panel](sb.Child(2)).Pinned)
	require.Equal(t, 1, sb.Current)
	sb.SetCurrent(0)
	require.Equal(t, 0, sb.Current)
	sb.SetCurrent(1) // restore for the tab click below

	ctxSide := coretest.Bind(sb)
	ctxSide.Configure(240, 300)
	ctxSide.Press(sb.X+sb.W-10, sb.Y+10, 0)
	ctxSide.Release(sb.X+sb.W-10, sb.Y+10, 0)
	require.Equal(t, 0, sideChanged)
	require.Equal(t, 0, sb.Current)

	st := sidetabs.New([]sidetabs.SideTab{
		{Icon: "OBJECT_DATA", Title: "Object", Page: column.New(column.Opt{})},
		{Icon: "MODIFIER", Title: "Modifiers", Page: column.New(column.Opt{}), Group: true},
	}, sidetabs.Opt{})
	require.Equal(t, []string{"OBJECT_DATA", "MODIFIER"}, st.ItemIconsS)
	require.Equal(t, []string{"Object", "Modifiers"}, st.Items)
	require.Equal(t, []string{"0", "1"}, st.Groups)
	require.Equal(t, 0, st.Current)
	st.SetCurrent(1)
	require.Equal(t, 1, st.Current)
}

func TestVectorFieldOptions(t *testing.T) {
	vec := []float64{1, 2, 3}
	var gotVec []float64
	vf := vectorfield.New("Location", vec, vectorfield.Opt{
		Desc: "axis", Weight: 2, Fill: true, Disabled: true, Hidden: true,
		Axes:     "XY",
		Default:  new(9.0),
		OnChange: func(v []float64) { gotVec = v },
	})
	require.Equal(t, "column", vf.Type())
	require.Len(t, vf.Kids, 2)
	require.Equal(t, "Location", kit.As[*label.Label](vf.Child(0)).Text)
	block := kit.As[*column.Column](vf.Child(1))
	require.True(t, block.Align)
	require.Len(t, block.Kids, 3)
	x := kit.As[*number.Number](block.Child(0))
	z := kit.As[*number.Number](block.Child(2))
	require.Equal(t, "X", x.Label)
	require.Equal(t, "Y", kit.As[*number.Number](block.Child(1)).Label)
	require.Equal(t, "2", z.Label)
	require.InDelta(t, 2, x.Weight, 1e-6)
	require.Equal(t, 1, x.Fill)
	require.Equal(t, "axis", x.Desc)
	require.Zero(t, x.Enabled())
	require.Zero(t, x.Visible())
	require.InDelta(t, 9, x.Defval, 1e-9)
	require.InDelta(t, 9, z.Defval, 1e-9)
	require.True(t, block.Vector)
	require.Len(t, vf.Values(), 3)
	require.InDelta(t, 1, vf.Weight, 1e-6)
	require.Empty(t, vf.Desc)

	root := column.New(column.Opt{}, vf)
	ctx := coretest.Bind(root)
	_ = ctx
	x.SetValue(4)
	require.Equal(t, []float64{4, 2, 3}, gotVec)

	def := vectorfield.New("", []float64{0, 0, 0, 0, 0}, vectorfield.Opt{Axes: ""})
	require.Equal(t, "X", kit.As[*number.Number](def.Kids[0].Kids[0]).Label)
	require.Equal(t, "W", kit.As[*number.Number](def.Kids[0].Kids[3]).Label)
	require.Equal(t, "4", kit.As[*number.Number](def.Kids[0].Kids[4]).Label)
}

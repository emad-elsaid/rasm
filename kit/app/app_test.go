// SPDX-License-Identifier: GPL-3.0-or-later

package app_test

import (
	"errors"
	"math"
	"os"
	"os/exec"
	"reflect"
	"testing"
	"time"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/emad-elsaid/bui-go/kit/host"
	"github.com/emad-elsaid/bui-go/kit/widgets/area"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/checkbox"
	"github.com/emad-elsaid/bui-go/kit/widgets/colorramp"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/dropdown"
	"github.com/emad-elsaid/bui-go/kit/widgets/enum"
	"github.com/emad-elsaid/bui-go/kit/widgets/filebrowser"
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
	"github.com/emad-elsaid/bui-go/kit/widgets/search"
	"github.com/emad-elsaid/bui-go/kit/widgets/sidetabs"
	"github.com/emad-elsaid/bui-go/kit/widgets/swatch"
	tabsw "github.com/emad-elsaid/bui-go/kit/widgets/tabs"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
	"github.com/emad-elsaid/bui-go/kit/widgets/textarea"
	"github.com/emad-elsaid/bui-go/kit/widgets/toggle"
	"github.com/emad-elsaid/bui-go/kit/widgets/tree"
	"github.com/emad-elsaid/bui-go/kit/widgets/video"
	"github.com/stretchr/testify/require"
)

func TestNewApp(t *testing.T) {
	t.Run("ContextClickWithEventObserver", func(t *testing.T) {
		value := number.New("Size", 1, number.Opt{})
		a := app.NewApp("test", value)
		defer a.Close()
		a.Render(320, 240, true)
		var observed kit.Event
		a.Ctx.On = func(e kit.Event) { observed = e }
		a.ContextMenu(value.X+5, value.Y+5, 0)
		require.Equal(t, 1, a.Ctx.PopupCount())
		require.Same(t, value.BaseWidget(), a.Ctx.Popup(0).Parent)
		require.Equal(t, kit.EventKind(kit.EvContextClick), observed.EventKind())
	})

	t.Run("NewPreservesAccessibilityHooks", func(t *testing.T) {
		if os.Getenv("BUI_TEST_CUSTOM_A11Y") == "" {
			cmd := exec.Command(os.Args[0], "-test.run=^TestNewApp$/^NewPreservesAccessibilityHooks$", "-test.count=1")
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
		a.Ctx.A11y = func([]kit.A11yNode, uint64) {}
		a.Ctx.Render(gpu.NewRaster(20, 20), 20, 20, true)
		a.Close()
		require.Equal(t, 1, calls)
		require.Equal(t, 1, published)
	})

	t.Run("NewInstallsAccessibilityHooks", func(t *testing.T) {
		if os.Getenv("BUI_TEST_DEFAULT_A11Y") == "" {
			cmd := exec.Command(os.Args[0], "-test.run=^TestNewApp$/^NewInstallsAccessibilityHooks$", "-test.count=1")
			cmd.Env = append(os.Environ(), "BUI_TEST_DEFAULT_A11Y=1")
			out, err := cmd.CombinedOutput()
			require.NoError(t, err, "%s", out)

			return
		}
		a := app.NewApp("test")
		ctx := a.Ctx
		calls := 0
		ctx.A11y = func([]kit.A11yNode, uint64) { calls++ }
		ctx.Render(gpu.NewRaster(20, 20), 20, 20, true)
		require.Equal(t, 1, calls)
		a.Close()
	})

	t.Run("NewAppUsesDefaults", func(t *testing.T) {
		a := app.NewApp("Defaults", label.New("hello", label.Opt{}))
		defer a.Close()
		require.Equal(t, "Defaults", a.Title)
		require.Equal(t, [2]int{420, 640}, a.Size)
		require.Len(t, a.Root.Kids, 1)
		require.NotNil(t, a.Ctx.NewWindow)
	})

	t.Run("AppConstructors", func(t *testing.T) {
		a := app.NewApp("Default", label.New("hello", label.Opt{}))
		require.Equal(t, [2]int{420, 640}, a.Size)
		a.Close()

		appWith := app.NewAppWith("Custom", [2]int{320, 240}, app.AppOpts{})
		require.Equal(t, [2]int{320, 240}, appWith.Size)
		appWith.Close()
	})
}

func TestNewAppWith(t *testing.T) {
	t.Run("OwnedResources", func(t *testing.T) {
		cache := kit.NewImageCache()
		defer cache.Exit()
		theme := *kit.ActiveTheme()
		a := app.NewAppWith("Isolated", [2]int{160, 80}, app.AppOpts{
			Images: cache, Theme: &theme,
			NewWindow: func(_ string, c *kit.Context, _, _ int) (kit.HostWindow, error) {
				require.Same(t, cache, c.ImageCache())
				require.Equal(t, &theme, c.ThemeSnapshot())
				require.NotSame(t, &theme, c.ThemeSnapshot())

				return &testHostWindow{}, nil
			},
		})
		defer a.Close()
		require.Positive(t, a.Render(160, 80, true))
		require.Same(t, cache, a.Ctx.ImageCache())
		require.Same(t, &theme, a.Ctx.ThemeSnapshot())
		child := kit.NewContext(nil)
		defer child.Free()
		window, err := a.Ctx.NewWindow("Child", child, 80, 40)
		require.NoError(t, err)
		window.Free()
	})
	t.Run("AppLifecycleHeadless", func(t *testing.T) {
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

		require.Nil(t, a.Window, "no window until Open")
		require.NotZero(t, a.Render(320, 240, true))
		require.Nil(t, a.Window, "headless rendering must not open a window")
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
	})

	t.Run("AppOptionsAndHeader", func(t *testing.T) {
		pad, gap := 7, 3
		header := roww.New(roww.Opt{}, label.New("header", label.Opt{}))
		a := app.NewAppWith("", [2]int{0, 0}, app.AppOpts{Padding: &pad, Spacing: &gap, Header: header})
		require.Empty(t, a.Title)
		require.Equal(t, [2]int{420, 640}, a.Size)
		require.Equal(t, 7, a.Root.Padding)
		require.Equal(t, 3, a.Root.Spacing)
		require.Same(t, header, a.Ctx.Header().Widget)

		a.Render(320, 240, true)
		require.NotZero(t, a.Ctx.HeaderHeight())
		require.Equal(t, 0, header.Y)
		require.GreaterOrEqual(t, a.Root.Y, a.Ctx.HeaderHeight())
		a.Close()
	})

	if coretest.Live {
		t.Run("LiveApp", func(t *testing.T) {
			if !host.Supported() {
				t.Fatal("no desktop display")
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
		})
	}

	t.Run("AppWindowFactoriesAreIndependent", func(t *testing.T) {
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
	})

	t.Run("EmptyTitleReachesWindowFactory", func(t *testing.T) {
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
	})

	t.Run("FileDialogUsesAppWindowFactory", func(t *testing.T) {
		errHost := errors.New("dialog host")
		calls := 0
		a := app.NewAppWith("test", [2]int{100, 100}, app.AppOpts{
			NewWindow: func(string, *kit.Context, int, int) (kit.HostWindow, error) {
				calls++

				return nil, errHost
			},
		})
		defer a.Close()
		_, count, err := filebrowser.FileDialog(a.Ctx.NewWindow, "open", filebrowser.FBModeOpen, "", "", nil, false)
		require.ErrorIs(t, err, errHost)
		require.Equal(t, -1, count)
		require.Equal(t, 1, calls)
		a.Opts.NewWindow = func(string, *kit.Context, int, int) (kit.HostWindow, error) {
			return nil, nil
		}
		_, err = a.Open()
		require.ErrorIs(t, err, kit.ErrNoHost)
		_, count, err = filebrowser.FileDialog(a.Ctx.NewWindow, "open", filebrowser.FBModeOpen, "", "", nil, false)
		require.ErrorIs(t, err, kit.ErrNoHost)
		require.Equal(t, -1, count)
	})

	t.Run("AppCustomWindowLifecycle", func(t *testing.T) {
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
	})

	if coretest.Live {
		t.Run("AppWindowThroughHostWindow", func(t *testing.T) {
			a := app.NewAppWith("Host window", [2]int{160, 120}, app.AppOpts{})
			defer a.Close()
			require.Nil(t, a.Window, "no window until Open")
			require.NotZero(t, a.Render(160, 120, true), "headless render needs no window")

			if !host.Supported() {
				t.Fatal("no desktop display")
			}
			win, err := a.Open()
			require.NoError(t, err)
			host := win
			require.True(t, host.IsOpen())
			host.RenderNow()
			require.NotZero(t, host.Frames())
			require.True(t, host == a.Window, "App.Window is the open window")
		})
	}

	t.Run("AppA11y", func(t *testing.T) {
		a := app.NewAppWith(
			"Host",
			[2]int{320, 240},
			app.AppOpts{A11y: func([]kit.A11yNode, uint64) {}},
		)
		defer a.Close()
		require.NotNil(t, a.Ctx.A11y)
	})

	t.Run("FeatureImportsBuildEveryFamily", func(t *testing.T) {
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
			"video":      func() kit.Widget { return video.New(nil, video.Opt{}) },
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
	})
}

func TestApp_Press(t *testing.T) {
	t.Run("NilAppSafe", func(t *testing.T) {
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
	})

	t.Run("NilAppIsInert", func(t *testing.T) {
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
	})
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

type testHostWindow struct {
	kit.HostWindow
	unpaced bool
	open    bool
	shows   int
	frees   int
}

func (w *testHostWindow) SetVSync(on bool) bool {
	w.unpaced = !on

	return true
}

func (w *testHostWindow) VSync() bool {
	return !w.unpaced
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

func TestApp_RunFor(t *testing.T) {
	t.Run("RunAndRunForSurfaceWindowErrors", func(t *testing.T) {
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
	})

	t.Run("RunForWithoutCloseKeepsWindow", func(t *testing.T) {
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
	})
}

func TestApp_Close(t *testing.T) {
	t.Run("ExternalLoop", func(t *testing.T) {
		w := &loopWindow{}
		a := newFakeApp(w)
		a.Render(100, 100, true)
		released := 0
		a.Ctx.OnFree(func() { released++ })
		win, err := a.Open()
		require.NoError(t, err)
		w.onRun = a.Close
		win.Run()
		a.Close()
		a.Close()
		require.Equal(t, 1, w.quits)
		require.Equal(t, 1, w.frees)
		require.Equal(t, 1, released)
	})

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

func TestApp_Run(t *testing.T) {
	t.Run("CloseDuringRunDefersCleanup", func(t *testing.T) {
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
	})
}

func TestApp_Open(t *testing.T) {
	t.Run("DisableVSync", func(t *testing.T) {
		window := &testHostWindow{}
		a := app.NewAppWith("unpaced", [2]int{100, 100}, app.AppOpts{
			DisableVSync: true,
			NewWindow: func(string, *kit.Context, int, int) (kit.HostWindow, error) {
				return window, nil
			},
		})
		defer a.Close()
		_, err := a.Open()
		require.NoError(t, err)
		require.False(t, window.VSync())
		require.True(t, window.SetVSync(true))
		_, err = a.Open()
		require.NoError(t, err)
		require.True(t, window.VSync())
	})

	t.Run("OpenReplacesDeadWindow", func(t *testing.T) {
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
	})
}

func TestApp_Render(t *testing.T) {
	btn := column.New(column.Opt{}).BaseWidget()
	a := app.NewApp("headless", btn)
	defer a.Close()
	require.Same(t, btn, a.Add(btn, nil)) // already a child: still returned
	other := app.NewApp("other")
	defer other.Close()
	require.Same(t, btn, a.Add(other.Root, btn))
	require.Nil(t, other.Root.Parent)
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

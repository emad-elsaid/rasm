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

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/host"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/area"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/colorramp"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/enum"
	"github.com/emad-elsaid/rasm/widgets/filebrowser"
	"github.com/emad-elsaid/rasm/widgets/histogram"
	"github.com/emad-elsaid/rasm/widgets/hotkey"
	"github.com/emad-elsaid/rasm/widgets/image"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/list"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/menubar"
	"github.com/emad-elsaid/rasm/widgets/menubutton"
	"github.com/emad-elsaid/rasm/widgets/meter"
	"github.com/emad-elsaid/rasm/widgets/nodeeditor"
	"github.com/emad-elsaid/rasm/widgets/normal"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/popover"
	"github.com/emad-elsaid/rasm/widgets/progress"
	roww "github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/screen"
	"github.com/emad-elsaid/rasm/widgets/search"
	"github.com/emad-elsaid/rasm/widgets/sidetabs"
	"github.com/emad-elsaid/rasm/widgets/swatch"
	tabsw "github.com/emad-elsaid/rasm/widgets/tabs"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textarea"
	"github.com/emad-elsaid/rasm/widgets/toggle"
	"github.com/emad-elsaid/rasm/widgets/tree"
	"github.com/emad-elsaid/rasm/widgets/video"
	"github.com/stretchr/testify/require"
)

func TestNewApp(t *testing.T) {
	t.Run("ContextClickWithEventObserver", func(t *testing.T) {
		value := number.New("Size", 1, number.Opt{})
		a := app.NewApp("test", value)
		defer a.Close()
		_, drawErr := a.Render(320, 240, true)
		require.NoError(t, drawErr)
		var observed rasm.Event
		a.Ctx.On = func(e rasm.Event) { observed = e }
		a.ContextMenu(value.X+5, value.Y+5, 0)
		require.Equal(t, 1, a.Ctx.PopupCount())
		require.Same(t, value.BaseWidget(), a.Ctx.Popup(0).Parent)
		require.Equal(t, rasm.EventKind(rasm.EvContextClick), observed.EventKind())
	})

	t.Run("NewPreservesAccessibilityHooks", func(t *testing.T) {
		if os.Getenv("RASM_TEST_CUSTOM_A11Y") == "" {
			cmd := exec.Command(os.Args[0], "-test.run=^TestNewApp$/^NewPreservesAccessibilityHooks$", "-test.count=1")
			cmd.Env = append(os.Environ(), "RASM_TEST_CUSTOM_A11Y=1")
			out, err := cmd.CombinedOutput()
			require.NoError(t, err, "%s", out)

			return
		}
		calls := 0
		published := 0
		require.True(t, rasm.SetA11yHooks(rasm.A11yHooks{
			NodeFree: func(*rasm.Base) {},
			CtxFree:  func(*rasm.Context) { calls++ },
			Forget:   func(*rasm.Context, *rasm.Base) {},
			Publish:  func(*rasm.Context, string) { published++ },
		}))
		a := app.NewApp("test")
		a.Ctx.A11y = func([]rasm.A11yNode, uint64) {}
		_, drawErr := a.Ctx.Render(gpu.NewRaster(20, 20), 20, 20, true)
		require.NoError(t, drawErr)
		a.Close()
		require.Equal(t, 1, calls)
		require.Equal(t, 1, published)
	})

	t.Run("NewInstallsAccessibilityHooks", func(t *testing.T) {
		if os.Getenv("RASM_TEST_DEFAULT_A11Y") == "" {
			cmd := exec.Command(os.Args[0], "-test.run=^TestNewApp$/^NewInstallsAccessibilityHooks$", "-test.count=1")
			cmd.Env = append(os.Environ(), "RASM_TEST_DEFAULT_A11Y=1")
			out, err := cmd.CombinedOutput()
			require.NoError(t, err, "%s", out)

			return
		}
		a := app.NewApp("test")
		ctx := a.Ctx
		calls := 0
		ctx.A11y = func([]rasm.A11yNode, uint64) { calls++ }
		_, drawErr := ctx.Render(gpu.NewRaster(20, 20), 20, 20, true)
		require.NoError(t, drawErr)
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
		cache := rasm.NewImageCache()
		defer cache.Exit()
		theme := *rasm.ActiveTheme()
		a := app.NewAppWith("Isolated", [2]int{160, 80}, app.AppOpts{
			Images: cache, Theme: &theme,
			NewWindow: func(_ string, c *rasm.Context, _, _ int) (rasm.HostWindow, error) {
				require.Same(t, cache, c.ImageCache())
				require.Equal(t, &theme, c.ThemeSnapshot())
				require.NotSame(t, &theme, c.ThemeSnapshot())

				return &testHostWindow{}, nil
			},
		})
		defer a.Close()
		regions, renderErr := a.Render(160, 80, true)
		require.NoError(t, renderErr)
		require.Positive(t, regions)
		require.Same(t, cache, a.Ctx.ImageCache())
		require.Same(t, &theme, a.Ctx.ThemeSnapshot())
		child := rasm.NewContext(nil)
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
		require.Equal(t, int(math.RoundToEven(0.4*float64(rasm.Unit()))), a.Root.Padding)
		require.Equal(t, int(math.RoundToEven(0.3*float64(rasm.Unit()))), a.Root.Spacing)
		require.Equal(t, [2]int{320, 240}, a.Size)
		require.Equal(t, "Test", a.Title)

		clicks := 0
		btn := button.New("Go", button.Opt{OnClick: func() { clicks++ }})
		require.Same(t, btn, a.Add(btn))
		require.Same(t, btn, a.Root.Child(0))
		require.Same(t, a.Root, a.Add(nil), "Add with no children returns the root")
		require.Same(t, a.Root, a.Add(label.New("a", label.Opt{}), label.New("b", label.Opt{})))

		require.Nil(t, a.Window, "no window until Open")
		regions, renderErr := a.Render(320, 240, true)
		require.NoError(t, renderErr)
		require.NotZero(t, regions)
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
		require.Equal(t, 1, a.Key("", "s", 0, rasm.Ctrl))
		require.Equal(t, 1, hot)
		require.Zero(t, a.Key("", "s", 0, 0)) // no binding: the key goes nowhere
		require.Equal(t, 1, hot)
		a.KeyRelease("s", rasm.Ctrl)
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

		_, drawErr := a.Render(320, 240, true)
		require.NoError(t, drawErr)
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
			a := app.NewAppWith("Rasm ui full test", [2]int{240, 160}, app.AppOpts{})
			defer a.Close()
			clicks := 0
			btn := button.New("Go", button.Opt{OnClick: func() { clicks++ }})
			a.Add(btn)
			win, err := a.Open()
			require.NoError(t, err)
			require.NotNil(t, win)
			require.True(t, win.IsOpen())
			require.NoError(t, win.RenderNow())
			require.NotZero(t, win.Raster().Width())
			require.NotZero(t, win.Raster().Height())

			a.Press(btn.X+btn.W/2, btn.Y+btn.H/2, 0)
			a.Release(btn.X+btn.W/2, btn.Y+btn.H/2, 0)
			require.Equal(t, 1, clicks)
			regions, renderErr := a.Render(0, 0, false)
			require.NoError(t, renderErr)
			require.NotZero(t, regions)

			require.NoError(t, a.RunFor(40*time.Millisecond))
			require.NotZero(t, win.Frames())
		})
	}

	t.Run("AppWindowFactoriesAreIndependent", func(t *testing.T) {
		errFirst := errors.New("first host")
		errSecond := errors.New("second host")
		first := app.NewAppWith("first", [2]int{100, 200}, app.AppOpts{
			NewWindow: func(title string, ctx *rasm.Context, w, h int) (rasm.HostWindow, error) {
				require.Equal(t, "first", title)
				require.NotNil(t, ctx)
				require.Equal(t, [2]int{100, 200}, [2]int{w, h})

				return nil, errFirst
			},
		})
		defer first.Close()
		second := app.NewAppWith("second", [2]int{300, 400}, app.AppOpts{
			NewWindow: func(title string, ctx *rasm.Context, w, h int) (rasm.HostWindow, error) {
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
			NewWindow: func(title string, _ *rasm.Context, _, _ int) (rasm.HostWindow, error) {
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
			NewWindow: func(string, *rasm.Context, int, int) (rasm.HostWindow, error) {
				calls++

				return nil, errHost
			},
		})
		defer a.Close()
		_, count, err := filebrowser.FileDialog(a.Ctx.NewWindow, "open", filebrowser.FBModeOpen, "", "", nil, false)
		require.ErrorIs(t, err, errHost)
		require.Equal(t, -1, count)
		require.Equal(t, 1, calls)
		a.Opts.NewWindow = func(string, *rasm.Context, int, int) (rasm.HostWindow, error) {
			return nil, nil
		}
		_, err = a.Open()
		require.ErrorIs(t, err, rasm.ErrNoHost)
		_, count, err = filebrowser.FileDialog(a.Ctx.NewWindow, "open", filebrowser.FBModeOpen, "", "", nil, false)
		require.ErrorIs(t, err, rasm.ErrNoHost)
		require.Equal(t, -1, count)
	})

	t.Run("AppCustomWindowLifecycle", func(t *testing.T) {
		window := &testHostWindow{}
		calls := 0
		a := app.NewAppWith("test", [2]int{100, 100}, app.AppOpts{
			NewWindow: func(string, *rasm.Context, int, int) (rasm.HostWindow, error) {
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
			regions, renderErr := a.Render(160, 120, true)
			require.NoError(t, renderErr)
			require.NotZero(t, regions, "headless render needs no window")

			if !host.Supported() {
				t.Fatal("no desktop display")
			}
			win, err := a.Open()
			require.NoError(t, err)
			host := win
			require.True(t, host.IsOpen())
			require.NoError(t, host.RenderNow())
			require.NotZero(t, host.Frames())
			require.True(t, host == a.Window, "App.Window is the open window")
		})
	}

	t.Run("AppA11y", func(t *testing.T) {
		a := app.NewAppWith(
			"Host",
			[2]int{320, 240},
			app.AppOpts{A11y: func([]rasm.A11yNode, uint64) {}},
		)
		defer a.Close()
		require.NotNil(t, a.Ctx.A11y)
	})

	t.Run("FeatureImportsBuildEveryFamily", func(t *testing.T) {
		body := func() rasm.Widget { return label.New("body", label.Opt{}) }

		builders := map[string]func() rasm.Widget{
			"button":   func() rasm.Widget { return button.New("b", button.Opt{}) },
			"label":    body,
			"number":   func() rasm.Widget { return number.New("n", 1, number.Opt{}) },
			"text":     func() rasm.Widget { return text.New("t", "v", text.Opt{}) },
			"textarea": func() rasm.Widget { return textarea.New("v", textarea.Opt{}) },
			"checkbox": func() rasm.Widget { return checkbox.New("c", true, checkbox.Opt{}) },
			"dropdown": func() rasm.Widget { return dropdown.New("d", []string{"a", "b"}, "a", dropdown.Opt{}) },
			"progress": func() rasm.Widget { return progress.New(0.5, progress.Opt{}) },
			"toggle":   func() rasm.Widget { return toggle.New("t", true, toggle.Opt{}) },
			"search":   func() rasm.Widget { return search.New("", search.Opt{}) },
			"hotkey":   func() rasm.Widget { return hotkey.New("h", "", hotkey.Opt{}) },
			"enum":     func() rasm.Widget { return enum.New("e", []string{"a", "b"}, "a", enum.Opt{}) },
			"swatch":   func() rasm.Widget { return swatch.New("c", rasm.Color{}, swatch.Opt{}) },
			"meter":    func() rasm.Widget { return meter.New(0.5, meter.Opt{}) },

			"menubutton": func() rasm.Widget {
				return menubutton.New("m", []menu.MenuItem{{Text: "x"}}, menubutton.Opt{})
			},
			"menubar": func() rasm.Widget { return menubar.New(menubar.Opt{}) },
			"list": func() rasm.Widget {
				return list.New([]string{"a", "b"}, 0, list.Opt{Icons: []*icons.Icon{icons.File, icons.File}})
			},
			"tree": func() rasm.Widget {
				root := tree.Item(
					"r",
					tree.TreeItemOpts{Icon: icons.File},
					tree.Item("c", tree.TreeItemOpts{Icon: icons.File}),
				)

				return tree.New([]*tree.TreeItem{root}, tree.Opt{})
			},
			"menubar2": func() rasm.Widget {
				return menubar.New(
					menubar.Opt{},
					menubutton.New("File", []menu.MenuItem{{Text: "x"}}, menubutton.Opt{}),
				)
			},
			"filebrowser": func() rasm.Widget { return filebrowser.New("/tmp", filebrowser.Opt{}) },
			"colorpicker": func() rasm.Widget { return swatch.New("c", rasm.Color{}, swatch.Opt{}) },
			"popover":     func() rasm.Widget { return popover.New("p", popover.Opt{}, body()) },
			"panel":       func() rasm.Widget { return panel.New("p", panel.Opt{}, body()) },
			"tabs":        func() rasm.Widget { return tabsw.New([]tabsw.Tab{{Title: "a", Page: body()}}, tabsw.Opt{}) },
			"sidetabs": func() rasm.Widget {
				return sidetabs.New([]sidetabs.SideTab{{Icon: icons.File, Title: "a", Page: body()}}, sidetabs.Opt{})
			},

			"image":      func() rasm.Widget { return image.New("", image.Opt{}) },
			"video":      func() rasm.Widget { return video.New(nil, video.Opt{}) },
			"nodeeditor": func() rasm.Widget { return nodeeditor.New(nodeeditor.Opt{}) },
			"colorramp":  func() rasm.Widget { return colorramp.New(nil, colorramp.Opt{}) },
			"histogram":  func() rasm.Widget { return histogram.New([]float64{1, 2}, histogram.Opt{}) },
			"normalball": func() rasm.Widget {
				return normal.New("n", [3]float64{0, 0, 1}, normal.Opt{})
			},
			"screen": func() rasm.Widget {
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
					regions, renderErr := app.Render(480, 320, true)
					require.NoError(t, renderErr)
					require.NotZero(t, regions)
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
		regions, renderErr := a.Render(10, 10, true)
		require.NoError(t, renderErr)
		require.Zero(t, regions)
		require.Nil(t, a.RenderRaster(10, 10, true))
		require.Equal(t, rasm.CursorDefault, a.Cursor())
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
		require.Equal(t, rasm.CursorDefault, a.Cursor())
		regions, renderErr := a.Render(1, 1, true)
		require.NoError(t, renderErr)
		require.Zero(t, regions)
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

	require.Equal(t, rasm.CursorDefault, a.Cursor())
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
	rasm.HostWindow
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
	rasm.HostWindow
	runErr        error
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

func (w *loopWindow) Run() error {
	w.running = true
	defer func() { w.running = false }()
	if w.onRun != nil {
		w.onRun()
	}

	return w.runErr
}

func (w *loopWindow) RunFor(time.Duration) error {
	return w.Run()
}

func newFakeApp(w *loopWindow) *app.App {
	return app.NewAppWith("fake", [2]int{100, 100}, app.AppOpts{
		NewWindow: func(string, *rasm.Context, int, int) (rasm.HostWindow, error) { return w, nil },
	})
}

func TestApp_RunFor(t *testing.T) {
	t.Run("RunAndRunForSurfaceWindowErrors", func(t *testing.T) {
		for _, errHost := range []error{rasm.ErrNoHost, errors.New("renderer selection failed")} {
			a := app.NewAppWith("x", [2]int{100, 100}, app.AppOpts{
				NewWindow: func(string, *rasm.Context, int, int) (rasm.HostWindow, error) { return nil, errHost },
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
		_, drawErr := a.Render(100, 100, true)
		require.NoError(t, drawErr)
		released := 0
		a.Ctx.OnFree(func() { released++ })
		win, err := a.Open()
		require.NoError(t, err)
		w.onRun = a.Close
		require.NoError(t, win.Run())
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
	regions, renderErr := a.Render(10, 10, true)
	require.NoError(t, renderErr)
	require.Zero(t, regions)
	require.Nil(t, a.RenderRaster(10, 10, true))
	require.ErrorIs(t, a.Run(), app.ErrAppClosed)
}

func TestApp_Run(t *testing.T) {
	t.Run("LoopFailure", func(t *testing.T) {
		failure := errors.New("present failed")
		w := &loopWindow{runErr: failure}
		a := newFakeApp(w)
		require.ErrorIs(t, a.RunFor(time.Millisecond), failure)
		w.onRun = a.Close
		require.ErrorIs(t, a.Run(), failure)
		require.Equal(t, 1, w.frees)
	})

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
	t.Run("CloseDuringFallback", func(t *testing.T) {
		w := &loopWindow{}
		a := newFakeApp(w)
		a.Ctx.OnRenderError = func(error) { a.Close() }
		a.Opts.NewWindow = func(_ string, ctx *rasm.Context, _, _ int) (rasm.HostWindow, error) {
			ctx.ReportRenderError(errors.New("GPU unavailable"))

			return w, nil
		}
		win, err := a.Open()
		require.ErrorIs(t, err, app.ErrAppClosed)
		require.Nil(t, win)
		require.Nil(t, a.Window)
		require.Equal(t, 1, w.frees)
	})

	t.Run("DisableVSync", func(t *testing.T) {
		window := &testHostWindow{}
		a := app.NewAppWith("unpaced", [2]int{100, 100}, app.AppOpts{
			DisableVSync: true,
			NewWindow: func(string, *rasm.Context, int, int) (rasm.HostWindow, error) {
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
			NewWindow: func(string, *rasm.Context, int, int) (rasm.HostWindow, error) {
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
	require.Equal(t, rasm.CursorDefault, a.Cursor())

	regions, renderErr := a.Render(0, 0, true)
	require.NoError(t, renderErr)
	require.NotZero(t, regions, "zero size takes the app size")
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

func requireComponentOwners(t *testing.T, w rasm.Widget, value reflect.Value) {
	t.Helper()

	for field := range value.Type().Fields() {
		if !field.Anonymous || field.Type.Kind() != reflect.Struct || field.Type == reflect.TypeFor[rasm.Base]() {
			continue
		}
		part := value.FieldByIndex(field.Index)
		if field.Type.Name() == "component" && field.Type.PkgPath() == reflect.TypeFor[rasm.Base]().PkgPath() {
			require.Equal(t, reflect.ValueOf(w.BaseWidget()).Pointer(), part.FieldByName("owner").Pointer(),
				"%T must initialize %s", w, value.Type())
			continue
		}
		requireComponentOwners(t, w, part)
	}
}

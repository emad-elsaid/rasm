// SPDX-License-Identifier: GPL-3.0-or-later

package app_test

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/app/filedialog"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/host"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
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
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/screen"
	"github.com/emad-elsaid/rasm/widgets/search"
	"github.com/emad-elsaid/rasm/widgets/sidetabs"
	"github.com/emad-elsaid/rasm/widgets/swatch"
	"github.com/emad-elsaid/rasm/widgets/tabs"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textarea"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/emad-elsaid/rasm/widgets/toggle"
	"github.com/emad-elsaid/rasm/widgets/tree"
	"github.com/emad-elsaid/rasm/widgets/video"
	"github.com/stretchr/testify/require"
)

type testHostWindow struct {
	rasm.HostWindow

	unpaced bool
	open    bool
	shows   int
	frees   int
}

type loopWindow struct {
	rasm.NoHost
	*rasm.HeadlessSurface

	ctx           *rasm.Context
	duration      time.Duration
	runErr        error
	open, running bool
	frees, quits  int
	pumps         int
	onRun         func()
}

func TestApp_NewWindow(t *testing.T) {
	t.Run("RejectUnavailableRoot", func(t *testing.T) {
		owner := app.New()
		defer owner.Close()

		child := rasm.Init(&text.Text{String: "child"})
		root := rasm.Init(&column.Column{Content: []rasm.Widget{child}})
		w := owner.NewWindow("first", root)

		for name, unavailable := range map[string]rasm.Widget{
			"missing": nil, "typed nil": (*text.Text)(nil), "uninitialized": &rasm.Base{},
			"child": child, "duplicate": root,
		} {
			t.Run(name, func(t *testing.T) {
				require.Nil(t, owner.NewWindow(name, unavailable))
			})
		}

		require.Same(t, root.BaseWidget(), w.Ctx.Root())
	})
	t.Run("ContextClickWithEventObserver", func(t *testing.T) {
		value := rasm.Init(&number.Number{Label: text.Text{String: "Size"}, Value: 1})
		a := app.New().NewWindow("test", value)

		defer a.Close()

		_, drawErr := a.Render(320, 240, true)
		require.NoError(t, drawErr)

		var observed rasm.Event

		a.Ctx.On = func(e rasm.Event) { observed = e }
		a.Ctx.ContextMenu(value.X+5, value.Y+5, 0)
		require.Equal(t, 1, a.Ctx.Popups.Len())
		require.Same(t, value.BaseWidget(), a.Ctx.Popups.At(0).Parent())

		contextClick := observed.EventKind() == rasm.BuiltinKind(rasm.EvContextClick)
		require.True(t, contextClick)
	})

	t.Run("NewPreservesAccessibilityHooks", func(t *testing.T) {
		calls := 0
		published := 0

		hooks := a11y.Hooks{
			NodeFree: func(a11y.Source) {},
			CtxFree:  func(a11y.Context) { calls++ },
			Forget:   func(a11y.Context, a11y.Source) {},
			Publish:  func(ctx a11y.Context, _ string) { ctx.A11yState().Publisher(nil, a11y.ID{}) },
		}
		a := app.New().NewWindowWith("test", [2]int{}, app.Opts{A11yHooks: hooks}, rasm.Init(&column.Column{}))

		a.Ctx.A11y.Publisher = func([]a11y.Node, a11y.ID) { published++ }

		_, drawErr := a.Ctx.Render(gpu.NewRaster(20, 20), 20, 20, true)
		require.NoError(t, drawErr)
		a.Close()

		require.Equal(t, 1, calls)
		require.Equal(t, 1, published)
	})

	t.Run("NewInstallsAccessibilityHooks", func(t *testing.T) {
		a := app.New().NewWindow("test", rasm.Init(&column.Column{}))
		ctx := a.Ctx
		calls := 0

		ctx.A11y.Publisher = func([]a11y.Node, a11y.ID) { calls++ }

		_, drawErr := ctx.Render(gpu.NewRaster(20, 20), 20, 20, true)
		require.NoError(t, drawErr)
		require.Equal(t, 1, calls)
		a.Close()
	})

	t.Run("NewAppUsesDefaults", func(t *testing.T) {
		a := app.New().NewWindow("Defaults", rasm.Init(&text.Text{String: "hello"}))
		defer a.Close()

		require.Equal(t, "Defaults", a.Title)
		require.Equal(t, [2]int{420, 640}, a.Size)
		require.Equal(t, "text", a.Ctx.Root().Type())
		require.NotNil(t, a.Ctx.NewWindow)
	})

	t.Run("AppConstructors", func(t *testing.T) {
		a := app.New().NewWindow("Default", rasm.Init(&text.Text{String: "hello"}))
		require.Equal(t, [2]int{420, 640}, a.Size)
		a.Close()

		appWith := app.New().NewWindowWith("Custom", [2]int{320, 240}, app.Opts{}, rasm.Init(&column.Column{}))
		require.Equal(t, [2]int{320, 240}, appWith.Size)
		appWith.Close()
	})
}

func TestApp_NewWindowWith(t *testing.T) {
	t.Run("ChildPublishesBeforeWindowFactoryReturns", func(t *testing.T) {
		calls := 0

		child := rasm.NewContext(rasm.Init(&text.Text{String: "Child"}))
		defer child.Free()

		child.A11y.Publisher = func([]a11y.Node, a11y.ID) { calls++ }

		owner := app.New()

		owner.WindowFactory = func(_ string, ctx *rasm.Context, _, _ int) (rasm.HostWindow, error) {
			_, err := ctx.Render(gpu.NewRaster(80, 40), 80, 40, true)
			require.NoError(t, err)
			require.Equal(t, 1, calls)

			return &testHostWindow{}, nil
		}

		a := owner.NewWindowWith("Parent", [2]int{}, app.Opts{}, rasm.Init(&column.Column{}))

		defer a.App().Close()

		window, err := a.Ctx.NewWindow("Child", child, 80, 40)
		require.NoError(t, err)
		window.Free()
	})

	t.Run("OwnedResources", func(t *testing.T) {
		cache := rasm.NewImageCache()
		defer cache.Exit()

		theme := *rasm.DefaultTheme()
		owner := app.New()

		owner.WindowFactory = func(_ string, c *rasm.Context, _, _ int) (rasm.HostWindow, error) {
			require.Same(t, cache, c.ImageCache())
			require.Equal(t, &theme, c.ThemeSnapshot())
			require.NotSame(t, &theme, c.ThemeSnapshot())

			return &testHostWindow{}, nil
		}

		a := owner.NewWindowWith("Isolated", [2]int{160, 80}, app.Opts{
			Images: cache, Theme: &theme,
		}, rasm.Init(&column.Column{}))

		defer a.App().Close()

		regions, renderErr := a.Render(160, 80, true)
		require.NoError(t, renderErr)
		require.Positive(t, regions)
		require.Same(t, cache, a.Ctx.ImageCache())
		require.Equal(t, &theme, a.Ctx.ThemeSnapshot())
		require.NotSame(t, &theme, a.Ctx.ThemeSnapshot())

		child := rasm.NewContext(nil)

		defer child.Free()

		window, err := a.Ctx.NewWindow("Child", child, 80, 40)
		require.NoError(t, err)
		window.Free()
	})
	t.Run("AppLifecycleHeadless", func(t *testing.T) {
		clicks := 0
		btn := rasm.Init(&button.Button{String: "Go", OnClick: func() { clicks++ }})
		a := app.New().NewWindowWith("Test", [2]int{320, 240}, app.Opts{}, btn)

		defer a.App().Close()

		require.Same(t, btn.BaseWidget(), a.Ctx.Root())
		require.Nil(t, btn.Parent())
		require.Equal(t, [2]int{320, 240}, a.Size)
		require.Equal(t, "Test", a.Title)
		require.Nil(t, a.Host, "no window until Open")

		regions, renderErr := a.Render(320, 240, true)
		require.NoError(t, renderErr)
		require.NotZero(t, regions)
		require.Nil(t, a.Host, "headless rendering must not open a window")
		require.NotNil(t, a.Raster)
		require.Equal(t, 320, a.Raster.Width())
		require.Equal(t, 240, a.Raster.Height())
		require.Equal(t, [2]int{320, 240}, [2]int{btn.W, btn.H})

		x, y := btn.X+btn.W/2, btn.Y+btn.H/2
		a.Ctx.Press(x, y, 0)
		a.Ctx.Release(x, y, 0)
		require.Equal(t, 1, clicks)

		hot := 0

		a.Bind("ctrl+s", func() { hot++ })
		require.Equal(t, 1, a.Ctx.Key("", "s", input.Ctrl))
		require.Equal(t, 1, hot)
		require.Zero(t, a.Ctx.Key("", "s", 0)) // no binding: the key goes nowhere
		require.Equal(t, 1, hot)
		a.Ctx.KeyRelease("s", input.Ctrl)

		checkRasterAndClose(t, a)
	})

	t.Run("AppOptionsAndHeader", func(t *testing.T) {
		header := rasm.Init(&row.Row{Content: []rasm.Widget{rasm.Init(&text.Text{String: "header"})}})
		a := app.New().NewWindowWith("", [2]int{0, 0}, app.Opts{Header: header}, rasm.Init(&column.Column{}))

		defer a.App().Close()

		require.Empty(t, a.Title)
		require.Equal(t, [2]int{420, 640}, a.Size)

		require.Same(t, header, a.Ctx.Header().Widget())

		_, drawErr := a.Render(320, 240, true)
		require.NoError(t, drawErr)
		require.NotZero(t, a.Ctx.HeaderHeight())
		require.Equal(t, 0, header.Y)
		require.GreaterOrEqual(t, a.Ctx.Root().Y, a.Ctx.HeaderHeight())
	})

	if coretest.Live {
		t.Run("LiveApp", func(t *testing.T) {
			if !host.Supported() {
				t.Fatal("no desktop display")
			}

			clicks := 0
			btn := rasm.Init(&button.Button{String: "Go", OnClick: func() { clicks++ }})
			a := app.New().NewWindowWith("Rasm ui full test", [2]int{240, 160}, app.Opts{}, btn)

			defer a.App().Close()

			win, err := a.Open()

			require.NoError(t, err)
			require.NotNil(t, win)
			require.True(t, win.IsOpen())
			require.NoError(t, win.RenderNow())
			require.NotZero(t, win.Raster().Width())
			require.NotZero(t, win.Raster().Height())

			a.Ctx.Press(btn.X+btn.W/2, btn.Y+btn.H/2, 0)
			a.Ctx.Release(btn.X+btn.W/2, btn.Y+btn.H/2, 0)
			require.Equal(t, 1, clicks)

			regions, renderErr := a.Render(0, 0, false)
			require.NoError(t, renderErr)
			require.NotZero(t, regions)

			require.NoError(t, a.App().RunFor(40*time.Millisecond))
			require.NotZero(t, win.Frames())
		})
	}

	t.Run("AppA11y", func(t *testing.T) {
		a := app.New().NewWindowWith(
			"Host",
			[2]int{320, 240},
			app.Opts{A11y: func([]a11y.Node, a11y.ID) {}},
			rasm.Init(&column.Column{}),
		)
		defer a.App().Close()

		require.NotNil(t, a.Ctx.A11y.Publisher)
	})

	t.Run("FeatureImportsBuildEveryFamily", func(t *testing.T) {
		body := func() rasm.Widget { return rasm.Init(&text.Text{String: "body"}) }

		builders := map[string]func() rasm.Widget{
			"button":    func() rasm.Widget { return rasm.Init(&button.Button{String: "b"}) },
			"text":      body,
			"number":    func() rasm.Widget { return rasm.Init(&number.Number{Label: text.Text{String: "n"}, Value: 1}) },
			"textfield": func() rasm.Widget { return rasm.Init(&textfield.TextField{Label: "t", Text: "v"}) },
			"textarea":  func() rasm.Widget { return rasm.Init(&textarea.Textarea{Text: "v"}) },
			"checkbox":  func() rasm.Widget { return rasm.Init(&checkbox.Checkbox{Label: text.Text{String: "c"}, Value: 1}) },
			"dropdown": func() rasm.Widget {
				return rasm.Init(&dropdown.Dropdown{Label: "d", Items: []string{"a", "b"}, Initial: "a"})
			},
			"progress": func() rasm.Widget { return rasm.Init(&progress.Progress{Factor: 0.5}) },
			"toggle":   func() rasm.Widget { return rasm.Init(&toggle.Toggle{Label: text.Text{String: "t"}, Value: 1}) },
			"search":   func() rasm.Widget { return rasm.Init(&search.Search{}) },
			"hotkey":   func() rasm.Widget { return rasm.Init(&hotkey.Hotkey{Label: "h"}) },
			"enum":     func() rasm.Widget { return rasm.Init(&enum.Enum{Label: "e", Items: []string{"a", "b"}, Initial: "a"}) },
			"swatch": func() rasm.Widget {
				return rasm.Init(&swatch.Swatch{Label: text.Text{String: "c"}, Color: colors.Color{}})
			},
			"meter": func() rasm.Widget { return rasm.Init(&meter.Meter{Value: 0.5}) },

			"menubutton": func() rasm.Widget {
				return rasm.Init(&menubutton.Menubutton{String: "m", Items: []menu.Item{{Text: "x"}}})
			},
			"menubar": func() rasm.Widget { return rasm.Init(&menubar.Menubar{}) },
			"list": func() rasm.Widget {
				return rasm.Init(
					&list.List{Items: []string{"a", "b"}, ItemIcons: []icons.Icon{icons.File(), icons.File()}},
				)
			},
			"tree": func() rasm.Widget {
				root := &tree.Node{
					Label: "r", Icon: icons.File(),
					Children: []*tree.Node{
						{Label: "c", Icon: icons.File()},
					},
				}

				return rasm.Init(&tree.Tree{Roots: []*tree.Node{root}})
			},
			"menubar2": func() rasm.Widget {
				return rasm.Init(&menubar.Menubar{
					Content: []rasm.Widget{
						rasm.Init(
							&menubutton.Menubutton{String: "File", Items: []menu.Item{{Text: "x"}}},
						),
					},
				})
			},
			"filebrowser": func() rasm.Widget { return rasm.Init(&filebrowser.Filebrowser{Directory: "/tmp"}) },
			"colorpicker": func() rasm.Widget {
				return rasm.Init(&swatch.Swatch{Label: text.Text{String: "c"}, Color: colors.Color{}})
			},
			"popover": func() rasm.Widget {
				return rasm.Init(&popover.Popover{String: "p", Content: []rasm.Widget{body()}})
			},
			"panel": func() rasm.Widget {
				return rasm.Init(&panel.Panel{Title: text.Text{String: "p"}, Content: []rasm.Widget{body()}})
			},
			"tabs": func() rasm.Widget { return rasm.Init(&tabs.Tabs{Tabs: []tabs.Tab{{Title: "a", Page: body()}}}) },
			"sidetabs": func() rasm.Widget {
				return rasm.Init(
					&sidetabs.Sidetabs{Tabs: []sidetabs.SideTab{{Icon: icons.File(), Title: "a", Page: body()}}},
				)
			},

			"image":      func() rasm.Widget { return rasm.Init(&image.Image{}) },
			"video":      func() rasm.Widget { return rasm.Init(&video.Video{}) },
			"nodeeditor": func() rasm.Widget { return rasm.Init(&nodeeditor.NodeEditor{}) },
			"colorramp":  func() rasm.Widget { return rasm.Init(&colorramp.ColorRamp{}) },
			"histogram":  func() rasm.Widget { return rasm.Init(&histogram.Histogram{Bins: []float64{1, 2}}) },
			"normalball": func() rasm.Widget {
				return rasm.Init(&normal.Normal{Label: "n", Direction: [3]float64{0, 0, 1}})
			},
			"screen": func() rasm.Widget {
				return rasm.Init(
					&screen.Screen{Areas: []*area.Area{rasm.Init(&area.Area{EditorName: "Viewport", Body: body()})}},
				)
			},
		}
		for name, build := range builders {
			t.Run(name, func(t *testing.T) {
				w := build()
				win := app.New().NewWindowWith(name, [2]int{480, 320}, app.Opts{}, w)

				defer win.App().Close()

				require.NotPanics(t, func() {
					require.Same(t, w.BaseWidget(), win.Ctx.Root())
					require.Nil(t, w.BaseWidget().Parent())

					regions, renderErr := win.Render(480, 320, true)
					require.NoError(t, renderErr)
					require.NotZero(t, regions)
				})
			})
		}
	})
}

func TestApp_RunFor(t *testing.T) {
	t.Run("NilReceiver", func(t *testing.T) {
		var a *app.App

		require.ErrorIs(t, a.RunFor(0), app.ErrAppClosed)
	})

	if coretest.Live {
		t.Run("secondary native close releases context before main loop exits", func(t *testing.T) {
			a := app.New()
			defer a.Close()

			main := a.NewWindow("Editor", rasm.Init(&column.Column{}))
			tools := a.NewWindow("Tools", rasm.Init(&column.Column{}))
			tools.Ctx.OnFree(func() {
				if main.Host != nil && main.Host.IsOpen() {
					main.Host.After(0, main.Close)
				}
			})

			h, err := tools.Open()
			require.NoError(t, err)
			h.After(0, h.Close)
			require.NoError(t, a.RunFor(2*time.Second))
			require.Nil(t, tools.Ctx)
			require.Nil(t, main.Ctx)
		})
	}

	t.Run("RunAndRunForSurfaceWindowErrors", func(t *testing.T) {
		for _, errHost := range []error{rasm.ErrNoHost, errors.New("renderer selection failed")} {
			owner := app.New()

			owner.WindowFactory = func(string, *rasm.Context, int, int) (rasm.HostWindow, error) { return nil, errHost }

			a := owner.NewWindowWith("x", [2]int{100, 100}, app.Opts{}, rasm.Init(&column.Column{}))
			require.ErrorIs(t, a.App().Run(), errHost)
			require.ErrorIs(t, a.App().RunFor(time.Millisecond), errHost)

			_, err := a.Open()
			require.ErrorIs(t, err, errHost)
			require.Nil(t, a.Host)
			require.NotNil(t, a.Ctx, "a failed start leaves the app usable")
			a.Close()
			a.Close()
		}
	})

	t.Run("RunForWithoutCloseKeepsWindow", func(t *testing.T) {
		w := &loopWindow{}
		a := newFakeWindow(w)
		require.NoError(t, a.App().RunFor(time.Second))
		require.Positive(t, w.duration)
		require.LessOrEqual(t, w.duration, time.Second)

		_, controls := a.Host.(rasm.WindowControls)
		require.False(t, controls)
		require.NoError(t, a.Host.RenderNow())
		require.Equal(t, 1, a.Host.Frames())
		require.Equal(t, 100, a.Host.Raster().Width())
		require.Zero(t, w.frees)
		require.NotNil(t, a.Ctx)

		again, err := a.Open()
		require.NoError(t, err)
		require.Same(t, w, again)
		a.Close()

		require.Equal(t, 1, w.frees)
	})
}

func TestWindow_Close(t *testing.T) {
	t.Run("NilReceiver", func(t *testing.T) {
		var w *app.Window

		w.Close()
	})

	t.Run("AppCloseDuringCleanup", func(t *testing.T) {
		owner := app.New()
		sibling := owner.NewWindow("sibling", rasm.Init(&column.Column{}))
		w := owner.NewWindow("closing", rasm.Init(&column.Column{}))
		ctx := w.Ctx
		cache := rasm.Cache[int](ctx)

		ctx.OnFree(owner.Close)
		ctx.OnFree(func() { require.Same(t, cache, rasm.Cache[int](ctx)) })
		w.Close()
		require.Nil(t, sibling.Ctx)
		require.Nil(t, owner.NewWindow("late", rasm.Init(&column.Column{})))
	})

	t.Run("ExternalLoop", func(t *testing.T) {
		w := &loopWindow{}
		a := newFakeWindow(w)
		_, drawErr := a.Render(100, 100, true)
		require.NoError(t, drawErr)

		released := 0

		a.Ctx.OnFree(func() { released++ })

		win, err := a.Open()
		require.NoError(t, err)

		frame := a.Raster

		frame.Pixels()[0] = 0xff123456
		w.onRun = a.Close

		require.NoError(t, win.Run())
		require.Same(t, frame, a.Raster)

		a.Close()
		a.Close()
		require.Nil(t, a.Raster)
		require.Len(t, frame.Pixels(), 100*100)
		require.Equal(t, uint32(0xff123456), frame.Pixels()[0])
		require.Equal(t, 1, w.quits)
		require.Equal(t, 1, w.frees)
		require.Equal(t, 1, released)
	})

	w := &loopWindow{}
	a := newFakeWindow(w)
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
	require.ErrorIs(t, a.App().Run(), app.ErrAppClosed)
}

func TestApp_Run(t *testing.T) {
	for _, action := range []string{"submit", "cancel", "native close", "parent close"} {
		t.Run("file dialog/"+action, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("RASM_BOOKMARKS", filepath.Join(dir, "bookmarks"))

			main, child := &loopWindow{}, &loopWindow{}
			owner := app.New()

			defer owner.Close()

			owner.WindowFactory = fakeWindowFactory(main, child)

			parent := owner.NewWindow("main", &column.Column{})
			picker := filedialog.New(parent)

			var (
				dialog  *app.Window
				results [][]string
			)

			browser := &filebrowser.Filebrowser{
				Directory: dir, InitialMode: filebrowser.FBModeDirectory,
				OnSubmit: func(paths []string) { results = append(results, paths) },
			}
			turn := 0

			main.onRun = func() {
				turn++
				switch turn {
				case 1:
					dialog = picker.Open("", browser)
					require.NotNil(t, dialog)
					require.Nil(t, dialog.Host)
				case 2:
					require.Same(t, child, dialog.Host)
					require.NoError(t, child.RenderNow())

					finishFileDialog(action, browser, parent, child)

					require.Zero(t, child.frees)
					require.Empty(t, results)
				case 3:
					require.Nil(t, dialog.Ctx)
					require.True(t, main.open)
					parent.Close()
				default:
					t.Fatal("unexpected dispatch")
				}
			}

			require.NoError(t, owner.Run())
			require.Equal(t, 1, child.frees)
			require.Zero(t, child.pumps)
			require.Len(t, results, 1)

			if action == "submit" {
				require.Equal(t, []string{dir}, results[0])
			} else {
				require.Empty(t, results[0])
			}
		})
	}

	t.Run("NilReceiver", func(t *testing.T) {
		var a *app.App

		require.ErrorIs(t, a.Run(), app.ErrAppClosed)
	})

	t.Run("factory closes earlier native host", func(t *testing.T) {
		a := app.New()
		defer a.Close()

		a.NewWindow("main", rasm.Init(&column.Column{}))

		tools := a.NewWindow("tools", rasm.Init(&column.Column{}))
		a.NewWindow("last", rasm.Init(&column.Column{}))

		native := &loopWindow{}

		a.WindowFactory = func(title string, _ *rasm.Context, _, _ int) (rasm.HostWindow, error) {
			switch title {
			case "tools":
				return native, nil
			case "last":
				native.open = false

				tools.Ctx.OnHostClosed()
			}

			return &loopWindow{onRun: func() {
				require.Nil(t, tools.Ctx)
				a.Close()
			}}, nil
		}

		require.NoError(t, a.Run())
		require.Equal(t, 1, native.frees)
	})

	t.Run("factory closes earlier windows", func(t *testing.T) {
		a := app.New()
		defer a.Close()

		first := a.NewWindow("first", rasm.Init(&column.Column{}))
		second := a.NewWindow("second", rasm.Init(&column.Column{}))
		a.NewWindow("third", rasm.Init(&column.Column{}))

		last := a.NewWindow("last", rasm.Init(&column.Column{}))

		a.WindowFactory = func(title string, _ *rasm.Context, _, _ int) (rasm.HostWindow, error) {
			if title == "third" {
				first.Close()
				second.Close()
			}

			return &loopWindow{onRun: func() {
				require.NotNil(t, last.Host)
				require.True(t, last.Host.IsOpen())
				a.Close()
			}}, nil
		}

		require.NoError(t, a.Run())
		require.Nil(t, last.Ctx)
	})

	t.Run("cleanup closes a previously visited native window", func(t *testing.T) {
		a := app.New()
		defer a.Close()

		main := a.NewWindow("main", rasm.Init(&column.Column{}))
		tools := a.NewWindow("tools", rasm.Init(&column.Column{}))
		host := &loopWindow{onRun: tools.Close}
		tools.Ctx.OnFree(func() {
			host.open = false

			main.Ctx.OnHostClosed()
		})

		a.WindowFactory = func(title string, _ *rasm.Context, _, _ int) (rasm.HostWindow, error) {
			if title == "main" {
				require.Nil(t, main.Host)
				require.NotNil(t, tools.Ctx, "main must not reopen after tools closes")

				return host, nil
			}

			return &loopWindow{}, nil
		}

		require.NoError(t, a.Run())
		require.Nil(t, main.Ctx)
		require.Equal(t, 1, host.frees)
	})

	t.Run("create and close a secondary window during dispatch", func(t *testing.T) {
		a := app.New()
		defer a.Close()

		main, child := &loopWindow{}, &loopWindow{}

		a.WindowFactory = fakeWindowFactory(main, child)
		a.NewWindow("main", rasm.Init(&column.Column{}))

		var secondary *app.Window

		turns := 0

		main.onRun = func() {
			turns++
			switch turns {
			case 1:
				secondary = a.NewWindow("child", rasm.Init(&column.Column{}))
			case 2:
				require.True(t, child.open)

				child.open = false

				secondary.Ctx.OnHostClosed()
				require.Zero(t, child.frees)
			case 3:
				require.Nil(t, secondary.Ctx)
				require.Equal(t, 1, child.frees)

				main.open = false
			}
		}

		require.NoError(t, a.Run())
		require.Equal(t, 3, turns)
		require.Equal(t, 2, main.quits)
		require.Equal(t, 1, main.frees)
	})

	t.Run("continue after closing the first window", func(t *testing.T) {
		a := app.New()
		defer a.Close()

		first, second := &loopWindow{}, &loopWindow{}

		a.WindowFactory = func(title string, _ *rasm.Context, _, _ int) (rasm.HostWindow, error) {
			if title == "first" {
				return first, nil
			}

			return second, nil
		}

		editor := a.NewWindow("first", rasm.Init(&column.Column{}))
		tools := a.NewWindow("second", rasm.Init(&column.Column{}))

		first.onRun = func() {
			require.True(t, second.open)
			editor.Close()
			require.Zero(t, first.frees)
		}
		second.onRun = func() {
			require.Nil(t, editor.Ctx)
			require.NotNil(t, tools.Ctx)
			a.Close()
			a.Close()
			require.Zero(t, second.frees)
		}

		require.NoError(t, a.Run())
		require.Equal(t, 1, first.frees)
		require.Equal(t, 1, second.quits)
		require.Equal(t, 1, second.frees)
		require.Nil(t, tools.Ctx)
	})

	t.Run("LoopFailure", func(t *testing.T) {
		failure := errors.New("present failed")
		w := &loopWindow{runErr: failure}
		a := newFakeWindow(w)
		require.ErrorIs(t, a.App().RunFor(time.Millisecond), failure)

		w.onRun = a.Close
		require.ErrorIs(t, a.App().Run(), failure)
		require.Equal(t, 1, w.frees)
	})

	t.Run("CloseDuringRunDefersCleanup", func(t *testing.T) {
		w := &loopWindow{}
		a := newFakeWindow(w)
		ctx := a.Ctx

		w.onRun = func() {
			a.Close()
			a.Close()
			require.Equal(t, 1, w.quits, "repeat Close asks the loop to quit once")
			require.Zero(t, w.frees, "nothing is freed while the loop runs")
			require.Same(t, ctx, a.Ctx, "the context stays usable until unwind")
			require.Same(t, w, a.Host)
		}

		require.NoError(t, a.App().Run())
		require.Equal(t, 1, w.frees)
		require.Nil(t, a.Ctx)
		require.Nil(t, a.Host)
		a.Close()

		require.Equal(t, 1, w.frees)
	})
}

func TestWindow_Open(t *testing.T) {
	t.Run("NilReceiver", func(t *testing.T) {
		var w *app.Window

		_, err := w.Open()
		require.ErrorIs(t, err, app.ErrAppClosed)
	})

	t.Run("CloseDuringFallback", func(t *testing.T) {
		w := &loopWindow{}
		a := newFakeWindow(w)

		a.Ctx.OnRenderError = func(error) { a.Close() }
		a.App().WindowFactory = func(_ string, ctx *rasm.Context, _, _ int) (rasm.HostWindow, error) {
			ctx.ReportRenderError(errors.New("GPU unavailable"))

			return w, nil
		}

		win, err := a.Open()
		require.ErrorIs(t, err, app.ErrAppClosed)
		require.Nil(t, win)
		require.Nil(t, a.Host)
		require.Equal(t, 1, w.frees)
	})

	t.Run("AppWindowFactoriesAreIndependent", func(t *testing.T) {
		errFirst := errors.New("first host")
		errSecond := errors.New("second host")
		firstOwner := app.New()

		firstOwner.WindowFactory = func(title string, ctx *rasm.Context, w, h int) (rasm.HostWindow, error) {
			require.Equal(t, "first", title)
			require.NotNil(t, ctx)
			require.Equal(t, [2]int{100, 200}, [2]int{w, h})

			return nil, errFirst
		}

		first := firstOwner.NewWindowWith("first", [2]int{100, 200}, app.Opts{}, rasm.Init(&column.Column{}))

		defer firstOwner.Close()

		secondOwner := app.New()

		secondOwner.WindowFactory = func(title string, ctx *rasm.Context, w, h int) (rasm.HostWindow, error) {
			require.Equal(t, "second", title)
			require.NotNil(t, ctx)
			require.Equal(t, [2]int{300, 400}, [2]int{w, h})

			return nil, errSecond
		}

		second := secondOwner.NewWindowWith("second", [2]int{300, 400}, app.Opts{}, rasm.Init(&column.Column{}))

		defer secondOwner.Close()

		_, err := first.Open()
		require.ErrorIs(t, err, errFirst)

		_, err = second.Open()
		require.ErrorIs(t, err, errSecond)
	})

	t.Run("EmptyTitleReachesWindowFactory", func(t *testing.T) {
		got := "sentinel"
		owner := app.New()

		owner.WindowFactory = func(title string, _ *rasm.Context, _, _ int) (rasm.HostWindow, error) {
			got = title

			return nil, errors.New("stop")
		}

		a := owner.NewWindowWith("", [2]int{100, 100}, app.Opts{}, rasm.Init(&column.Column{}))

		defer a.App().Close()

		_, _ = a.Open()

		require.Empty(t, got)
	})

	errDialog := errors.New("dialog host")
	for _, tc := range []struct {
		name             string
		factoryErr, want error
	}{
		{"factory error", errDialog, errDialog},
		{"missing host", nil, rasm.ErrNoHost},
	} {
		t.Run("FileDialogUsesAppWindowFactory/"+tc.name, func(t *testing.T) {
			calls := 0
			owner := app.New()

			defer owner.Close()

			owner.WindowFactory = func(title string, _ *rasm.Context, _, _ int) (rasm.HostWindow, error) {
				if title == "main" {
					return &loopWindow{}, nil
				}

				calls++

				return nil, tc.factoryErr
			}

			parent := owner.NewWindow("main", &column.Column{})
			dialog := filedialog.New(parent).Open("open", &filebrowser.Filebrowser{Directory: t.TempDir()})
			require.NotNil(t, dialog)
			require.ErrorIs(t, owner.Run(), tc.want)
			require.Equal(t, 1, calls)

			_, err := dialog.Open()
			require.ErrorIs(t, err, tc.want)
		})
	}

	t.Run("AppCustomWindowLifecycle", func(t *testing.T) {
		window := &testHostWindow{}
		calls := 0
		owner := app.New()

		owner.WindowFactory = func(string, *rasm.Context, int, int) (rasm.HostWindow, error) {
			calls++

			return window, nil
		}

		a := owner.NewWindowWith("test", [2]int{100, 100}, app.Opts{}, rasm.Init(&column.Column{}))
		defer owner.Close()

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
		require.Nil(t, a.Host)
	})

	if coretest.Live {
		t.Run("AppWindowThroughHostWindow", func(t *testing.T) {
			a := app.New().NewWindowWith("Host window", [2]int{160, 120}, app.Opts{}, rasm.Init(&column.Column{}))
			defer a.App().Close()

			require.Nil(t, a.Host, "no window until Open")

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
			require.Same(t, host, a.Host, "Window.Host is the open window")
		})
	}

	t.Run("DisableVSync", func(t *testing.T) {
		window := &testHostWindow{}
		owner := app.New()

		owner.WindowFactory = func(string, *rasm.Context, int, int) (rasm.HostWindow, error) {
			return window, nil
		}

		a := owner.NewWindowWith("unpaced", [2]int{100, 100}, app.Opts{
			DisableVSync: true,
		}, rasm.Init(&column.Column{}))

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
		owner := app.New()

		owner.WindowFactory = func(string, *rasm.Context, int, int) (rasm.HostWindow, error) {
			w := windows[0]

			windows = windows[1:]

			return w, nil
		}

		a := owner.NewWindowWith("x", [2]int{100, 100}, app.Opts{}, rasm.Init(&column.Column{}))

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

func TestWindow_Render(t *testing.T) {
	t.Run("NilReceiver", func(t *testing.T) {
		var w *app.Window

		regions, err := w.Render(10, 10, true)
		require.NoError(t, err)
		require.Zero(t, regions)
		require.Nil(t, w.RenderRaster(10, 10, true))
	})

	root := rasm.Init(&column.Column{}).BaseWidget()
	a := app.New().NewWindow("headless", root)

	defer a.Close()

	require.Equal(t, input.CursorDefault, a.Ctx.Cursor)

	regions, renderErr := a.Render(0, 0, true)
	require.NoError(t, renderErr)
	require.NotZero(t, regions, "zero size takes the app size")

	r := a.RenderRaster(0, 0, false)
	require.Equal(t, 420, r.Width())
	require.Same(t, r, a.RenderRaster(0, 0, false), "same size keeps the raster")
	require.NotSame(t, r, a.RenderRaster(50, 60, false))

	root.SetEvents(true)

	var observed rasm.Event

	root.On = func(e rasm.Event) { observed = e }

	a.Ctx.Motion(5, 5, 0)
	require.Same(t, root, a.Ctx.Hover)
	a.Ctx.Wheel(5, 5, 1, 0)

	wheel, ok := observed.(rasm.WheelEvent)
	require.True(t, ok)
	require.InDelta(t, 1, wheel.Delta, 0)

	a.Ctx.Magnify(5, 5, 0.5, 0)
	require.Equal(t, rasm.GestureEvent{N: root, Kind: input.GestureMagnify, Amount: 0.5, X: 5, Y: 5}, observed)
	a.Ctx.Rotate(5, 5, 15, 0)
	require.Equal(t, rasm.GestureEvent{N: root, Kind: input.GestureRotate, Amount: 15, X: 5, Y: 5}, observed)
}

func checkRasterAndClose(t *testing.T, a *app.Window) {
	t.Helper()

	// the kept raster is reused frame to frame
	r := a.RenderRaster(320, 240, false)
	require.Same(t, a.Raster, r)

	small := a.RenderRaster(100, 80, false)
	require.NotSame(t, r, small)
	require.Equal(t, 100, small.Width())

	require.Equal(t, input.CursorDefault, a.Ctx.Cursor)
	a.Close()
	require.Nil(t, a.Ctx)
	require.Nil(t, a.Host)
	a.Close() // idempotent

	_, err := a.Open()
	require.ErrorIs(t, err, app.ErrAppClosed)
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

func (w *loopWindow) Renderer() *rasm.Renderer {
	return w.ctx.RD
}

func (*loopWindow) RendererName() string {
	return "software"
}

func (w *loopWindow) RenderNow() error {
	width, height := w.Size()
	r := gpu.NewRaster(width, height)

	if _, err := w.ctx.Render(r, width, height, true); err != nil {
		return err
	}

	return w.Present(nil, r)
}

func (*loopWindow) RequestFrame(bool) {}

func (*loopWindow) SetCallbacks(rasm.WindowCallbacks) {}

func (w *loopWindow) Pump() int {
	w.pumps++
	if w.open {
		return 1
	}

	return 0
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

func (w *loopWindow) RunFor(d time.Duration) error {
	w.duration = d

	return w.Run()
}

func (w *loopWindow) openWindow(_ string, ctx *rasm.Context, width, height int) (rasm.HostWindow, error) {
	w.ctx = ctx
	w.HeadlessSurface = rasm.NewHeadlessSurface(width, height)
	ctx.SetHost(w)

	return w, nil
}

func newFakeWindow(w *loopWindow) *app.Window {
	owner := app.New()

	owner.WindowFactory = w.openWindow

	return owner.NewWindowWith("fake", [2]int{100, 100}, app.Opts{}, rasm.Init(&column.Column{}))
}

func fakeWindowFactory(main, child *loopWindow) func(string, *rasm.Context, int, int) (rasm.HostWindow, error) {
	return func(title string, ctx *rasm.Context, width, height int) (rasm.HostWindow, error) {
		if title == "main" {
			return main.openWindow(title, ctx, width, height)
		}

		return child.openWindow(title, ctx, width, height)
	}
}

func finishFileDialog(action string, browser *filebrowser.Filebrowser, parent *app.Window, child *loopWindow) {
	switch action {
	case "submit":
		browser.Execute()
		browser.CancelDialog()
	case "cancel":
		browser.CancelDialog()
	case "native close":
		child.open = false

		child.ctx.OnHostClosed()
	case "parent close":
		parent.Close()
	}
}

// SPDX-License-Identifier: GPL-3.0-or-later

package rasm_test

import (
	"errors"
	"image/color"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"golang.org/x/image/font/gofont/gomono"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/frame"
	"github.com/emad-elsaid/rasm/widgets/logview"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/selectionhandles"
	"github.com/emad-elsaid/rasm/widgets/sidetabs"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textarea"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/stretchr/testify/require"
)

type popupProbe struct {
	rasm.Base

	arrange, draw func()
	placement     func() *rasm.PopupPlacement
	keys          int
}

func TestContext_Scale(t *testing.T) {
	a := rasm.NewContext(rasm.Init(&column.Column{}))
	b := rasm.NewContext(rasm.Init(&column.Column{}))

	t.Cleanup(a.Free)
	t.Cleanup(b.Free)

	a.SetScale(2)

	require.InDelta(t, float32(2), a.Scale(), 0)
	require.InDelta(t, float32(1), b.Scale(), 0)

	b.SetScale(0.1)
	require.InDelta(t, float32(0.5), b.Scale(), 0)
	require.InDelta(t, float32(2), a.Scale(), 0)
}

func TestContext_IconSize(t *testing.T) {
	ctx := rasm.NewContext(nil)
	defer ctx.Free()

	for _, points := range []float32{11, 16, 24} {
		ctx.SetFontSize(points)
		require.Equal(t, 16, ctx.IconSize())
		require.Equal(t, 16, ctx.RD.IconSize())
	}

	ctx.SetFontSize(6)
	require.Equal(t, 16, ctx.IconSize())
	require.Equal(t, 16, ctx.RD.IconSize())

	ctx.RD.TextScale = 0.25
	require.Equal(t, 16, ctx.RD.IconSize())

	ctx.RD.ViewScale = 1.5
	require.Equal(t, 24, ctx.RD.IconSize())
}

func TestContext_SetFontSize(t *testing.T) {
	control := &number.Number{}
	root := rasm.Init(&column.Column{Content: []rasm.Widget{control}})
	s := coretest.New(root, 300, 200)

	defer s.Close()

	_, height := rasm.Natural(control, s.Ctx.RD)
	require.InDelta(t, 28, height, 0)
	s.Ctx.SetFontSize(11)

	_, small := rasm.Natural(control, s.Ctx.RD)
	require.InDelta(t, 28, small, 0)
	require.Greater(t, small, s.Ctx.RD.LineHeight())
	s.Ctx.SetFontSize(20)

	_, large := rasm.Natural(control, s.Ctx.RD)
	require.InDelta(t, s.Ctx.RD.RowHeight(), large, 0)
	require.GreaterOrEqual(t, large, s.Ctx.RD.LineHeight())
	control.SetGeometry(rasm.Geom{Reqh: 50})
	s.Ctx.SetFontSize(11)

	_, fixed := rasm.Natural(control, s.Ctx.RD)
	require.InDelta(t, 50, fixed, 0)
}

func TestContext_ThemeSnapshot(t *testing.T) {
	a := rasm.NewContext(rasm.Init(&column.Column{}))
	b := rasm.NewContext(rasm.Init(&column.Column{}))

	t.Cleanup(a.Free)
	t.Cleanup(b.Free)

	require.True(t, a.SetTheme("light"))
	require.NotSame(t, a.ThemeSnapshot(), b.ThemeSnapshot())
	require.Same(t, a.Theme, a.ThemeSnapshot())
	require.Equal(t, rasm.DefaultTheme(), b.ThemeSnapshot())
}

func TestContext_InheritResources(t *testing.T) {
	t.Setenv("RASM_THEME", "light")

	parent, child := rasm.NewContext(nil), rasm.NewContext(nil)
	t.Cleanup(parent.Free)
	t.Cleanup(child.Free)
	require.True(t, child.ThemeIsLight())
	require.True(t, parent.SetTheme("dark"))
	child.InheritResources(parent)
	require.False(t, child.ThemeIsLight())

	require.True(t, child.SetTheme("light"))
	child.InheritResources(parent)
	require.True(t, child.ThemeIsLight())

	child.SetTheme("dark")

	child.Theme = nil
	require.Equal(t, "light", child.ThemeMode())
	require.False(t, child.TextShadow())
}

func (*popupProbe) FullWindow() {}

func (p *popupProbe) Key(*input.Event) int {
	p.keys++

	return 0
}

func (p *popupProbe) Placement() *rasm.PopupPlacement {
	if p.placement == nil {
		return nil
	}

	return p.placement()
}

func (p *popupProbe) Layout(rd *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	return 4 * rd.LayoutUnit(), rd.LayoutUnit()
}

func (p *popupProbe) Placed(rd *rasm.Renderer) {
	if p.arrange != nil {
		p.arrange()
	}
}

func (p *popupProbe) Draw(*rasm.Renderer) {
	if p.draw != nil {
		p.draw()
	}
}

func TestPopupStack_CloseAfter(t *testing.T) {
	for _, phase := range []string{"partial repaint", "diagnostic redraw"} {
		t.Run(phase+" keeps damage from child dismissal", func(t *testing.T) {
			t.Setenv("RASM_CHECK_DAMAGE", "1")

			ctx := rasm.NewContext(newDot())
			t.Cleanup(ctx.Free)

			r := gpu.NewRaster(64, 48)
			outer, inner := &popupProbe{}, &popupProbe{}
			rasm.InitBase(outer)
			rasm.InitBase(inner)
			ctx.Popups.Open(outer, ctx.Root(), nil)
			ctx.Popups.Open(inner, outer, outer)

			corner := color.NRGBA{0, 255, 0, 255}

			inner.draw = func() {
				rasm.RendererOf(inner).Fill(0, 0, 64, 48, color.NRGBA{0, 255, 0, 255})
				rasm.RendererOf(inner).Fill(0, 0, 1, 1, corner)
			}

			_, err := ctx.Render(r, 64, 48, true)
			require.NoError(t, err)

			const outside = 40*64 + 50

			before := slices.Clone(r.Pixels())
			childPixel := before[outside]

			corner = color.NRGBA{0, 0, 255, 255}

			outer.draw = func() {
				if phase == "diagnostic redraw" && rasm.RendererOf(outer).Clip.Dx() != 64 {
					return
				}

				outer.draw = nil

				ctx.Popups.CloseAfter(outer)
			}

			ctx.DirtyRect(rasm.Pixels(0, 0, 8, 8))

			_, err = ctx.Render(r, 64, 48, false)
			require.NoError(t, err)
			require.Equal(t, 1, ctx.Popups.Len())
			require.True(t, ctx.NeedsRender())
			require.Equal(t, childPixel, r.Pixels()[outside])
			require.NotEmpty(t, r.Damage())

			if phase == "diagnostic redraw" {
				before[0] = 0x0000ff
				require.Equal(t, before, r.Pixels())
			} else {
				require.NotEqual(t, childPixel, r.Pixels()[0])
			}

			regions, err := ctx.Render(r, 64, 48, false)
			require.NoError(t, err)
			require.Positive(t, regions)
			require.NotEqual(t, childPixel, r.Pixels()[outside])
			require.Equal(t, r.Pixels()[0], r.Pixels()[outside])
			require.NotEmpty(t, r.Damage())
			require.False(t, ctx.NeedsRender())

			draws := 0

			outer.draw = func() { draws++ }

			ctx.DirtyRect(rasm.Pixels(0, 0, 8, 8))

			_, err = ctx.Render(r, 64, 48, false)
			require.NoError(t, err)
			require.Equal(t, 2, draws, "stable partial frames still get a diagnostic redraw")
		})
	}

	t.Run("close nested popup during damage request", func(t *testing.T) {
		ctx := rasm.NewContext(rasm.Init(&column.Column{}))
		t.Cleanup(ctx.Free)
		ctx.Configure(32, 24)

		outer, inner := &popupProbe{}, &popupProbe{}
		rasm.InitBase(outer)
		rasm.InitBase(inner)
		ctx.Popups.Open(outer, ctx.Root(), nil)
		ctx.Popups.Open(inner, outer, outer)
		ctx.SetHost(rasm.HostFuncs{RequestFunc: func() {
			ctx.SetHost(nil)
			ctx.Popups.CloseAfter(outer)
		}})

		ctx.LayoutDirty = true
		ctx.Layout()
		require.Equal(t, 1, ctx.Popups.Len())
	})

	for _, phase := range []string{"Arrange", "Draw"} {
		t.Run("close nested popup during "+phase, func(t *testing.T) {
			ctx := rasm.NewContext(rasm.Init(&column.Column{}))
			t.Cleanup(ctx.Free)

			outer, inner := &popupProbe{}, &popupProbe{}
			rasm.InitBase(outer)
			rasm.InitBase(inner)
			ctx.Popups.Open(outer, ctx.Root(), nil)
			ctx.Popups.Open(inner, outer, outer)
			require.Equal(t, 2, ctx.Popups.Len())

			closeInner := func() { ctx.Popups.CloseAfter(outer) }
			stale := func() { t.Fatal("visited closed popup") }

			if phase == "Arrange" {
				outer.arrange = closeInner
				inner.arrange = stale
			} else {
				outer.draw = closeInner
				inner.draw = stale
			}

			_, err := ctx.Render(gpu.NewRaster(32, 24), 32, 24, true)
			require.NoError(t, err)
			require.Equal(t, 1, ctx.Popups.Len())
			require.Same(t, &outer.Base, ctx.Popups.At(0))
		})
	}
}

func TestContext_CheckDamage(t *testing.T) {
	t.Setenv("RASM_CHECK_DAMAGE", "1")

	ctx := rasm.NewContext(newDot())
	t.Cleanup(ctx.Free)

	r := gpu.NewRaster(64, 48)
	popup := &popupProbe{}
	rasm.InitBase(popup)
	ctx.Popups.Open(popup, ctx.Root(), nil)

	_, err := ctx.Render(r, 64, 48, true)
	require.NoError(t, err)

	before := slices.Clone(r.Pixels())

	popup.draw = func() {
		rd := rasm.RendererOf(popup)
		if rd.Clip.Dx() == 64 {
			rd.Fill(0, 0, 64, 48, color.NRGBA{0, 255, 0, 255})
			ctx.Free()
		}
	}

	ctx.DirtyRect(rasm.Pixels(0, 0, 8, 8))

	regions, err := ctx.Render(r, 64, 48, false)
	require.NoError(t, err)
	require.Nil(t, ctx.Root())
	require.Zero(t, regions)
	require.Equal(t, before, r.Pixels())
}

func TestContext_PaintFrame(t *testing.T) {
	for _, mode := range []string{"skipped", "full", "partial", "cached"} {
		t.Run("input after "+mode+" paint", func(t *testing.T) {
			t.Setenv("RASM_CHECK_DAMAGE", "")

			log := &logview.LogView{Rows: 2}
			edit := &textarea.Textarea{Text: strings.Repeat("one two three\n", 20)}
			side := &sidetabs.Sidetabs{Tabs: make([]sidetabs.SideTab, 12)}
			field := &textfield.TextField{Text: "one two", Live: true}
			handles := &selectionhandles.SelectionHandles{Owner: field}
			inside, outside := newFrameProbe(), newFrameProbe()
			panel := rasm.Init(&frame.Frame{
				Content: []rasm.Widget{log, edit, side, field, inside, handles}, CachePaint: mode == "cached",
			})
			root := rasm.Init(&frame.Frame{Content: []rasm.Widget{panel, outside}})
			box := func(x, y, w, h float32) frame.Item {
				return frame.Item{
					Manager: frame.GeomPlace, X: x, Y: y, Width: w, Height: h, HasWidth: true, HasHeight: true,
				}
			}

			root.SetChildLayout(panel, box(0, 0, 440, 240))
			root.SetChildLayout(outside, box(500, 0, 10, 10))
			panel.SetChildLayout(inside, box(200, 190, 10, 10))
			panel.SetChildLayout(field, box(70, 70, 140, 20))
			panel.SetChildLayout(log, box(0, 150, 220, 40))
			panel.SetChildLayout(side, box(220, 0, 220, 140))
			panel.SetChildLayout(edit, box(220, 150, 220, 60))
			panel.SetChildLayout(handles, box(0, 0, 220, 100))

			s := coretest.New(root, 540, 240)
			defer s.Close()

			s.Ctx.SetAnimations(false)
			log.Append("one", "two", "three", "four", "five")
			s.Ctx.FocusNode(field)
			s.Key("", "Home", 0)

			r := s.Frame()

			regions, err := s.Ctx.Render(r, 540, 240, false)
			require.NoError(t, err)
			require.Zero(t, regions)

			s.Wheel(10, 160, 1, 0)
			panel.SetChildLayout(log, box(0, 150, 220, 60))
			s.Key("a", "a", input.Ctrl)
			s.Ctx.Layout()
			s.Wheel(228, 50, -1, 0)
			edit.SetView(0, 100)

			cut := rasm.BaseOf(handles.Child(0).Child(0))
			sideTarget := s.Ctx.HitAt(228, 50)
			editBounds := rasm.NodeRect(edit)
			toolbarBounds := rasm.NodeRect(handles.Child(0))
			cutBounds := rasm.NodeRect(cut)

			require.Same(t, cut, s.Ctx.HitAt(20, 40))

			switch mode {
			case "partial":
				regions, err = s.Ctx.Render(r, 540, 240, false)
				require.NoError(t, err)
				require.Positive(t, regions)
				require.Greater(t, inside.draws, 1)
				require.Equal(t, 1, outside.draws)
			case "full":
				s.Frame()
				require.Equal(t, 2, inside.draws)
				require.Equal(t, 2, outside.draws)
			case "cached":
				s.Frame()
				s.Frame()
				require.Equal(t, 2, inside.draws)
				require.Equal(t, 3, outside.draws)
			}

			require.Equal(t, editBounds, rasm.NodeRect(edit))
			require.Equal(t, toolbarBounds, rasm.NodeRect(handles.Child(0)))
			require.Equal(t, cutBounds, rasm.NodeRect(cut))
			require.Same(t, cut, s.Ctx.HitAt(20, 40))
			require.Same(t, sideTarget, s.Ctx.HitAt(228, 50))
			require.Equal(t, 1, rasm.As[*button.Button](cut).Key(&input.Event{Keysym: "Return"}))
			require.Equal(t, "one two", s.Clipboard())
			require.Empty(t, field.Text)

			log.Append("six")
			require.Zero(t, s.Wheel(10, 160, -1, 0))
			s.Click(228, 50, 0)
			require.Equal(t, 2, side.Current)

			first, visible, total := edit.View(0)
			require.Equal(t, total-visible, first)
			s.Click(230, 160, 0)
			s.Key("X", "", 0)
			require.Equal(t, first*len("one two three\n"), strings.Index(edit.TextValue(), "X"))
		})
	}
}

func TestContext_Render(t *testing.T) {
	t.Run("LateFontRepaintsWrappedTextarea", func(t *testing.T) {
		edit := rasm.Init(&textarea.Textarea{Text: strings.Repeat("i", 120), HTML: true})
		edit.SetGrow(true)

		probe := newFrameProbe()
		root := &column.Column{Content: []rasm.Widget{edit, probe}}
		s := coretest.New(rasm.Init(root), 120, 400)

		defer s.Close()

		ctx := s.Ctx
		ctx.SetFont("test-late-font")

		r := s.Frame()
		oldY := probe.Y

		require.NoError(t, ctx.RD.TextResources().AddFont("test-late-font", 0, gomono.TTF))

		var frameY int

		probe.onFrame = func() { frameY = probe.Y }
		probe.RequestFrame(0)

		regions, err := ctx.Render(r, 120, 400, false)
		require.NoError(t, err)
		require.Positive(t, regions)
		require.NotEqual(t, oldY, probe.Y)
		require.Equal(t, probe.Y, frameY)

		regions, err = ctx.Render(r, 120, 400, false)
		require.NoError(t, err)
		require.Zero(t, regions)

		ctx.Redraw()
		require.True(t, slices.Equal(r.Pixels(), s.Frame().Pixels()), "incremental pixels should match a redraw")
	})

	t.Run("theme selected during a frame wakes the next frame", func(t *testing.T) {
		ctx, n, r := frameRig(t)
		ctx.SetTheme("dark")

		n.onFrame = func() { ctx.SetTheme("light") }

		_, err := ctx.Render(r, 300, 200, true)
		require.NoError(t, err)

		before := r.Pixels()[0]

		require.True(t, ctx.NeedsRender())

		_, err = ctx.Render(r, 300, 200, false)
		require.NoError(t, err)
		require.NotEqual(t, before, r.Pixels()[0])
	})

	t.Run("RetryAfterSubmissionFailure", func(t *testing.T) {
		ctx := rasm.NewContext(nil)
		defer ctx.Free()

		r := gpu.NewRaster(32, 24)
		failure := errors.New("submission failed")

		r.AttachSink(&gpu.FuncSink{EndFrameFunc: func() error { return failure }})

		n, err := ctx.Render(r, 32, 24, true)
		require.ErrorIs(t, err, failure)
		require.Zero(t, n)
		require.True(t, ctx.NeedsRender())

		r.DetachSink()

		n, err = ctx.Render(r, 32, 24, false)
		require.NoError(t, err)
		require.Equal(t, 1, n)
		require.False(t, ctx.NeedsRender())
	})

	t.Run("ExternalPluginWidget", func(t *testing.T) {
		n := newDot()
		require.NotNil(t, n)
		require.Equal(t, "plugin-dot", n.Type())
		require.Same(t, n, n.Widget())
		require.Nil(t, n.Parent())

		root := rasm.Init(&column.Column{})
		require.True(t, root.Add(n))

		ctx := rasm.NewContext(root)

		defer ctx.Free()

		r := gpu.NewRaster(120, 80)
		_, drawErr := ctx.Render(r, 120, 80, true)
		require.NoError(t, drawErr)

		require.Positive(t, n.W)
		require.Positive(t, n.H)

		x, y := n.X+n.W/2, n.Y+n.H/2
		require.Less(t, y*r.Width()+x, len(r.Pixels()))

		pix := r.Pixels()[y*r.Width()+x]
		require.Equal(t, uint32(0x00FF0000), pix, "the plugin's Draw reached the raster")
	})

	t.Run("ContextsRenderWithIndependentStyles", func(t *testing.T) {
		aLabel, bLabel := rasm.Init(&text.Text{String: "Context style"}), rasm.Init(&text.Text{String: "Context style"})
		a, b := rasm.NewContext(aLabel), rasm.NewContext(bLabel)
		t.Cleanup(a.Free)
		t.Cleanup(b.Free)

		require.True(t, a.SetTheme("light"))
		a.SetScale(2)
		require.True(t, b.SetTheme("dark"))
		b.SetScale(1)

		aRaster, bRaster := gpu.NewRaster(180, 50), gpu.NewRaster(180, 50)
		_, drawErr := a.Render(aRaster, 180, 50, true)
		require.NoError(t, drawErr)

		_, drawErr = b.Render(bRaster, 180, 50, true)
		require.NoError(t, drawErr)

		aWidth, aHeight := rasm.Natural(a.Root(), a.RD)
		bWidth, bHeight := rasm.Natural(b.Root(), b.RD)
		require.NotEqual(t, [2]float32{aWidth, aHeight}, [2]float32{bWidth, bHeight})
		require.NotEqual(t, aRaster.Pixels(), bRaster.Pixels())

		b.SetScale(2)

		bRaster = gpu.NewRaster(180, 50)
		_, drawErr = b.Render(bRaster, 180, 50, true)
		require.NoError(t, drawErr)
		require.InDelta(t, a.Scale(), b.Scale(), 0)
		require.NotEqual(
			t,
			aRaster.Pixels(),
			bRaster.Pixels(),
			"context themes still render independently at equal scale",
		)
	})

	t.Run("ConcurrentContexts", func(t *testing.T) {
		const workers = 4

		var wg sync.WaitGroup

		for i := range workers {
			wg.Add(1)

			go func(i int) {
				defer wg.Done()

				root := concurrentTree("context " + "ABCD"[i:i+1])
				ctx := rasm.NewContext(root)

				r := gpu.NewRaster(320, 200)
				for frame := range 8 {
					_, drawErr := ctx.Render(r, 320, 200, frame == 0)
					if !assert.NoError(t, drawErr) {
						return
					}

					assert.Len(t, r.Pixels(), 320*200)
				}
			}(i)
		}

		wg.Wait()
	})

	t.Run("ConcurrentSettingsChanges", func(t *testing.T) {
		var wg sync.WaitGroup

		for i := range 4 {
			wg.Go(func() {
				ctx := rasm.NewContext(concurrentTree("Label text"))
				defer ctx.Free()

				r := gpu.NewRaster(400, 300)

				for j := range 10 {
					name := []string{"light", "dark"}[(i+j)%2]
					ctx.SetTheme(name)
					ctx.SetScale(float32(i + 1))
					ctx.SetFontSize(float32(9 + j))
					ctx.SetTextShadow(j%3 != 0)
					ctx.SetTextShadowStyle(i % 3)

					_, err := ctx.Render(r, 400, 300, false)
					if err != nil {
						t.Errorf("render settings change %d: %v", j, err)

						return
					}

					assert.Equal(t, name, ctx.ThemeName())
					assert.InDelta(t, float32(i+1), ctx.Scale(), 0)
					assert.InDelta(t, float32(9+j), ctx.FontSizePoints(), 0)
				}
			})
		}

		wg.Wait()
	})

	t.Run("RenderFullAndClean", func(t *testing.T) {
		ctx, r, _ := renderRig(t)
		require.True(t, ctx.NeedsRender() || ctx.LayoutDirty)

		regions, renderErr := ctx.Render(r, 200, 100, true)
		require.NoError(t, renderErr)
		require.Equal(t, 1, regions)
		require.True(t, slices.ContainsFunc(r.Pixels(), func(p uint32) bool { return p != 0 }))
		require.False(t, ctx.NeedsRender())

		regions, renderErr = ctx.Render(r, 200, 100, false)

		require.NoError(t, renderErr)
		require.Equal(t, 0, regions)
	})

	t.Run("RenderCommandsReplayMatchesCPU", func(t *testing.T) {
		const (
			width, height = 160, 200
			mixed         = "Before \u202eone two three four five six seven eight nine ten\u202c after"
		)

		directRaster := gpu.NewRaster(width, height)
		recordingRaster := gpu.NewRaster(width, height)
		replayRaster := gpu.NewRaster(width, height)

		directRoot := rasm.Init(&column.Column{})
		directRoot.Add(rasm.Init(&text.Text{String: "Command replay"}))
		directRoot.Add(rasm.Init(&text.Text{String: mixed, Wrap: true}))

		directContext := rasm.NewContext(directRoot)
		_, drawErr := directContext.Render(directRaster, width, height, true)
		require.NoError(t, drawErr)

		wrapped := directRoot.Child(1).BaseWidget()
		require.Greater(t, float32(wrapped.H), directContext.RD.LayoutUnit())
		require.Less(t, wrapped.Y+wrapped.H, height)

		recordingRoot := rasm.Init(&column.Column{})
		recordingRoot.Add(rasm.Init(&text.Text{String: "Command replay"}))
		recordingRoot.Add(rasm.Init(&text.Text{String: mixed, Wrap: true}))

		recordingContext := rasm.NewContext(recordingRoot)
		commands := gpu.NewCommandBuffer()
		recordingRaster.AttachSink(commands)

		_, drawErr = recordingContext.Render(recordingRaster, width, height, true)
		require.NoError(t, drawErr)
		recordingRaster.DetachSink()

		backend := gpu.NewSoftwareBackend(replayRaster)
		require.NoError(t, commands.Replay(backend))
		require.Equal(t, directRaster.Pixels(), replayRaster.Pixels())
	})

	t.Run("RenderDamageRegions", func(t *testing.T) {
		ctx, r, root := renderRig(t)
		_, drawErr := ctx.Render(r, 200, 100, true)
		require.NoError(t, drawErr)

		before := append([]uint32(nil), r.Pixels()...)

		rasm.As[*text.Text](root.Child(0)).SetText("changed") // the label property change damages it

		regions, renderErr := ctx.Render(r, 200, 100, false)

		require.NoError(t, renderErr)
		require.Equal(t, 1, regions)
		require.False(t, ctx.NeedsRender())
		require.NotEqual(t, before, r.Pixels(), "the label’s pixels were repainted")
	})
}

func concurrentTree(s string) *rasm.Base {
	root := rasm.Init(&column.Column{})
	for range 4 {
		root.Add(rasm.Init(&text.Text{String: s}))
	}

	return &root.Base
}

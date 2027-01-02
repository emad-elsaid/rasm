// SPDX-License-Identifier: GPL-3.0-or-later

package colorpicker_test

import (
	"image"
	"image/color"
	"runtime"
	"testing"
	"time"
	"weak"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/colorpicker"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/enum"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/hsvcontrol"
	"github.com/emad-elsaid/rasm/widgets/popoverpanel"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/swatch"
	"github.com/stretchr/testify/require"
)

func TestColorPicker_Init(t *testing.T) {
	t.Run("Only the picker can change its controls", func(t *testing.T) {
		sw := rasm.Init(&swatch.Swatch{Color: colors.Color{1, 0, 0, 1}})
		root := rasm.Init(&column.Column{Content: []rasm.Widget{sw}})
		s := coretest.New(root, 400, 460)

		defer s.Close()

		p := &colorpicker.ColorPicker{Swatch: sw}
		s.Ctx.Popups.Open(p, sw, nil)
		require.Same(t, &p.Base, s.Ctx.Popups.At(0))
		require.Equal(t, 9, p.Base.ChildCount())

		for i, child := range p.ChildBases() {
			require.False(t, root.Add(child))
			require.Nil(t, rasm.Replace(p, child, &column.Column{}))
			require.Same(t, p, child.ParentWidget())
			require.Same(t, child.Widget(), p.Child(i))
		}

		alpha := p.AlphaSlider

		sw.SetAlpha(false)
		p.Relayout()
		s.Frame()
		require.True(t, root.Add(alpha))
		require.Same(t, &p.Hex, p.Base.Child(6))
		require.Same(t, &p.Dropper.Base, p.ChildBase(7))
		require.Nil(t, p.Base.Child(8))
	})

	t.Run("literal", func(t *testing.T) {
		sw := rasm.Init(&swatch.Swatch{Color: colors.Color{1, 0, 0, 0.4}})
		p := colorpicker.ColorPicker{Swatch: sw}
		p.Init()

		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{sw}}), 400, 460)
		defer s.Close()

		s.Ctx.Popups.Open(&p, sw, nil)

		area, strip, alpha := &p.Area, &p.Strip, p.AlphaSlider
		require.Same(t, &p, area.Picker)
		require.Same(t, &p, strip.Picker)
		require.Zero(t, area.ChildCount())
		require.Zero(t, strip.ChildCount())

		s.Press(alpha.X+5, alpha.Y+5, 0)
		require.Same(t, &alpha.Base, s.Ctx.Grab)
		sw.SetSquare(true)
		sw.SetAlpha(false)
		require.Same(t, alpha, p.Child(6))
		require.Equal(t, 9, p.ChildCount())
		p.Relayout()
		s.Frame()

		require.Nil(t, alpha.Parent())
		require.Nil(t, s.Ctx.Grab)
		require.Equal(t, 8, p.ChildCount())
		require.Same(t, &p.Hex, p.Child(6))
		require.Same(t, &p.Dropper, p.Child(7))

		require.Same(t, area, p.Child(0))
		require.Same(t, strip, p.Child(1))
		require.Equal(t, hsvcontrol.Square, area.Mode)
		require.Equal(t, hsvcontrol.HueStrip, strip.Mode)
		require.GreaterOrEqual(t, strip.Y, area.Y+area.H)

		alpha.SetValue(0.8)
		require.InDelta(t, 0.4, sw.Color[3], 1e-6)

		p.SetHSV(0.7, 0, 1)
		p.Init()
		require.InDelta(t, 0.7, p.HSV()[0], 1e-6)

		sw.SetAlpha(true)
		p.Relayout()
		s.Frame()
		require.Same(t, p.AlphaSlider, p.Child(6))
		require.InDelta(t, 0.4, p.AlphaSlider.Value, 1e-6)
	})

	t.Run("PickerConstructionAndParts", func(t *testing.T) {
		sw := rasm.Init(&swatch.Swatch{Color: colors.Color{1, 1, 1, 1}})

		sw.Color = [4]float32{0.2, 0.4, 0.8, 0.5}

		p := rasm.Init(&colorpicker.ColorPicker{Swatch: sw})
		require.Equal(t, "colorpicker", p.Type())
		require.Equal(t, 9, p.ChildCount())

		require.Equal(t, "#3366CC", p.Hex.Text)
		require.Equal(t, hsvcontrol.Circle, p.Area.Mode)
		require.Equal(t, hsvcontrol.ValueStrip, p.Strip.Mode)
		require.Equal(t, []string{"RGB", "HSV", "HSL"}, p.Tabs.Items)

		require.InDelta(t, 1, p.Tabs.Value, 0) // HSV
		require.Equal(t, "Hex", p.Hex.Label)
		require.NotZero(t, p.Dropper.Icon)
		require.Equal(t, "Sample a color from the window", p.Dropper.TooltipText())

		for i := range 3 {
			require.InDelta(t, 0.01, p.Sliders[i].Step, 0)
		}

		require.Equal(t, "A", p.AlphaSlider.Label.String)

		parts := []rasm.Widget{
			&p.Area, &p.Strip, &p.Tabs, &p.Sliders[0], &p.Sliders[1], &p.Sliders[2], p.AlphaSlider, &p.Hex, &p.Dropper,
		}
		for i, part := range parts {
			require.Same(t, part, p.Child(i))
			require.Same(t, p, part.BaseWidget().ParentWidget())
			require.Same(t, part.BaseWidget(), p.ChildBase(i))
		}

		require.Nil(t, p.Child(-1))
		require.Nil(t, p.Child(len(parts)))
	})

	t.Run("PickerPopupOpenClose", func(t *testing.T) {
		ctx, sw := colorRig(t)
		picker := openPicker(t, ctx, sw)
		require.Equal(t, "colorpicker", picker.Type())
		require.Equal(t, hsvcontrol.Circle, picker.Area.Mode)
		require.NotNil(t, picker.AlphaSlider)

		// an outside click closes it
		ctx.Press(2, 2, 0)
		ctx.Release(2, 2, 0)
		require.Zero(t, ctx.Popups.Len())

		// Escape closes it too
		picker = openPicker(t, ctx, sw)
		ctx.Key("", "Escape", 0)
		require.Zero(t, ctx.Popups.Len())

		_ = picker

		// the swatch's own press toggles (the owns-popup branch)
		picker = openPicker(t, ctx, sw)
		require.Equal(t, 1, ctx.Popups.Len())
		sw.Press(&input.Event{})
		require.Zero(t, ctx.Popups.Len())

		_ = picker
	})
}

func TestColorPicker_Destroy(t *testing.T) {
	t.Run("Host dismisses the picker during Hex press invalidation", func(t *testing.T) {
		sw := &swatch.Swatch{Color: colors.Color{1, 0, 0, 1}}
		s := coretest.New(&column.Column{Content: []rasm.Widget{sw}}, 400, 460)

		defer s.Close()

		ref := func() weak.Pointer[colorpicker.ColorPicker] {
			p := openPicker(t, s.Ctx, sw)
			s.Ctx.SetHost(rasm.HostFuncs{RequestFunc: func() {
				if s.Ctx.Grab != nil && s.Ctx.Popups.Len() != 0 {
					s.Ctx.Popups.CloseAll()
				}
			}})
			s.Click(p.Hex.X+5, p.Hex.Y+5, 0)
			require.Zero(t, s.Ctx.Popups.Len())
			require.Nil(t, s.Ctx.Grab)

			return weak.Make(p)
		}()

		require.Eventually(t, func() bool {
			runtime.GC()

			return ref.Value() == nil
		}, time.Second, 10*time.Millisecond)
	})

	t.Run("Dismissed controls cannot edit the swatch", func(t *testing.T) {
		ctx, sw := colorRig(t)
		defer ctx.Free()

		p := openPicker(t, ctx, sw)
		before := sw.Color

		ctx.Popups.CloseAll()
		require.NotPanics(t, func() {
			p.Hex.SetValueString("#00ff00")
			p.Sliders[0].SetValue(0.4)
			p.AlphaSlider.SetValue(0.5)
			p.Tabs.Reset()
			rasm.Click(&p.Dropper)
		})
		require.Equal(t, before, sw.Color)
		require.Nil(t, ctx.Modal)
	})

	t.Run("Dismiss while dragging then reopen from the current color", func(t *testing.T) {
		sw := rasm.Init(&swatch.Swatch{Color: colors.Color{1, 0, 0, 1}})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{sw}}), 400, 460)

		defer s.Close()

		var calls []string

		sw.BeforeChange = func() { calls = append(calls, "change") }
		s.Ctx.Tap = func(e rasm.Event) {
			if _, ok := e.(rasm.ChangeEvent); ok {
				calls = append(calls, "event")
			}
		}
		require.Zero(t, s.Ctx.Popups.Len())
		s.Click(10, 10, 0)

		p := rasm.As[*colorpicker.ColorPicker](s.Ctx.Popups.At(0))
		require.NotNil(t, p)

		x, y := p.Strip.X+2, p.Strip.Y+p.Strip.H/2
		s.Press(x, y, 0)
		require.Same(t, &p.Strip.Base, s.Ctx.Grab)
		require.Equal(t, []string{"change", "event"}, calls)
		s.Ctx.Popups.CloseAll()
		require.Nil(t, s.Ctx.Grab)
		require.Nil(t, p.Swatch)
		s.Release(x, y, 0)

		sw.SetSquare(true)
		s.Click(10, 10, 0)

		next := rasm.As[*colorpicker.ColorPicker](s.Ctx.Popups.At(0))
		require.NotNil(t, next)
		require.NotSame(t, p, next)
		require.Equal(t, hsvcontrol.Square, next.Area.Mode)
		require.InDelta(t, 0.5, next.HSV()[2], 1e-6)
		require.Equal(t, []string{"change", "event"}, calls)
	})

	sw := rasm.Init(&swatch.Swatch{Color: colors.Color{1, 0, 0, 1}})
	s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{sw}}), 400, 460)

	defer s.Close()

	ref := func() weak.Pointer[colorpicker.ColorPicker] {
		s.Click(10, 10, 0)

		p := rasm.As[*colorpicker.ColorPicker](s.Ctx.Popups.At(0))
		require.NotNil(t, p)
		s.Click(p.Hex.X+5, p.Hex.Y+5, 0)
		require.Same(t, &p.Hex.Base, s.Focus())

		state, changed := s.Ctx.IME.State()
		require.True(t, changed)
		require.Equal(t, 1, state.Enabled)
		s.Ctx.Popups.CloseAll()
		require.Nil(t, s.Focus())
		require.Nil(t, p.Ctx())

		return weak.Make(p)
	}()

	require.Eventually(t, func() bool {
		runtime.GC()

		return ref.Value() == nil
	}, time.Second, 10*time.Millisecond)

	state, changed := s.Ctx.IME.State()
	require.True(t, changed)
	require.Zero(t, state.Enabled)
}

func TestColorPicker_SetRGB(t *testing.T) {
	sw := rasm.Init(&swatch.Swatch{Color: colors.Color{1, 0, 0, 1}})
	p := rasm.Init(&colorpicker.ColorPicker{Swatch: sw})
	p.Tabs.Reset()
	require.Equal(t, "R", p.Sliders[0].Label.String)
	require.InDelta(t, float64(1), p.Sliders[0].Value, 0)
}

func TestColorPicker_Layout(t *testing.T) {
	t.Run("large font expands only text rows", func(t *testing.T) {
		for _, square := range []bool{false, true} {
			sw := rasm.Init(&swatch.Swatch{Color: colors.Color{1, 0, 0, 1}})
			sw.SetSquare(square)

			s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{sw}}), 600, 800)

			defer s.Close()

			p := openPicker(t, s.Ctx, sw)
			s.Frame()

			area, strip, width := p.Area.LayoutRect, p.Strip.LayoutRect, p.W

			s.Ctx.SetFontSize(32)
			s.Frame()

			rd := s.Ctx.RD

			require.Equal(t, width, p.W)
			require.InDelta(t, area.W(), p.Area.LayoutRect.W(), 0.01)
			require.InDelta(t, area.H(), p.Area.LayoutRect.H(), 0.01)
			require.InDelta(t, strip.W(), p.Strip.LayoutRect.W(), 0.01)
			require.InDelta(t, strip.H(), p.Strip.LayoutRect.H(), 0.01)
			require.InDelta(t, rd.RowHeight(), p.Tabs.LayoutRect.H(), 0.01)
			require.InDelta(t, rd.RowHeight(), p.Sliders[0].LayoutRect.H(), 0.01)
			require.InDelta(t, rd.RowHeight(), p.Hex.LayoutRect.H(), 0.01)

			require.InDelta(t, rd.LayoutUnit(), p.Dropper.LayoutRect.W(), 0.01)
			require.InDelta(t, rd.LayoutUnit(), p.Dropper.LayoutRect.H(), 0.01)

			require.LessOrEqual(t, p.Hex.Y+p.Hex.H, s.Ctx.WinH)
		}
	})

	t.Run("narrow embedded picker scrolls only when necessary", func(t *testing.T) {
		sw := rasm.Init(&swatch.Swatch{Color: colors.Color{1, 0, 0, 1}})
		p := rasm.Init(&colorpicker.ColorPicker{Swatch: sw})
		s := coretest.New(p, 180, 360)

		defer s.Close()

		s.Wheel(1, 1, -1, 0)
		s.Frame()
		require.Zero(t, p.Y)

		s.Resize(180, 200)
		s.Frame()
		s.Wheel(1, 1, -1, 0)
		s.Frame()
		require.Negative(t, p.Y)
	})

	for _, tc := range []struct {
		name          string
		width, height int
		square, alpha bool
		footer        bool
	}{
		{"wheel alpha", 440, 440, false, true, true},
		{"square", 440, 440, true, false, true},
		{"square alpha", 440, 400, true, true, true},
		{"narrow tall wheel", 180, 480, false, true, true},
		{"small wheel", 160, 200, false, true, false},
		{"small square", 160, 200, true, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sw := rasm.Init(&swatch.Swatch{Color: colors.Color{1, 0, 0, 1}})
			sw.SetSquare(tc.square)
			sw.SetAlpha(tc.alpha)

			s := coretest.New(rasm.Init(&column.Column{Padding: 16, Content: []rasm.Widget{sw}}), tc.width, tc.height)

			defer s.Close()

			p := openPicker(t, s.Ctx, sw)
			s.Frame()
			require.Greater(t, p.Area.LayoutRect.H(), float32(0))
			require.Greater(t, p.Area.LayoutRect.W(), float32(0))
			require.GreaterOrEqual(t, p.Area.LayoutRect.Xmin, p.LayoutRect.Xmin)
			require.LessOrEqual(t, p.Area.LayoutRect.Xmax, p.LayoutRect.Xmax)
			require.LessOrEqual(t, p.Area.LayoutRect.Ymax, p.Tabs.LayoutRect.Ymin)
			s.Click(p.Area.X+p.Area.W/2, p.Area.Y+p.Area.H/2, 0)
			require.NotEqual(t, colors.Color{1, 0, 0, 1}, sw.Color)

			if tc.footer {
				require.GreaterOrEqual(t, p.X, 0)
				require.GreaterOrEqual(t, p.Y, 0)
				require.LessOrEqual(t, p.X+p.W, tc.width)
				require.LessOrEqual(t, p.Y+p.H, tc.height)
				require.LessOrEqual(t, p.Hex.Y+p.Hex.H, tc.height)
				s.Click(p.Hex.X+5, p.Hex.Y+5, 0)
				require.Same(t, &p.Hex.Base, s.Focus())
			}
		})
	}

	for i, name := range []string{"area", "strip", "tabs", "hue", "saturation", "value", "alpha", "hex", "dropper"} {
		t.Run(name+" keeps its bounds after a popup request", func(t *testing.T) {
			sw := &swatch.Swatch{Color: colors.Color{1, 0, 0, 1}}
			s := coretest.New(&column.Column{Content: []rasm.Widget{sw}}, 400, 460)

			defer s.Close()

			p := openPicker(t, s.Ctx, sw)
			child := p.ChildBase(i)
			want := child.LayoutRect
			panel := &popoverpanel.PopoverPanel{Owner: &p.Base, Body: child}
			s.Ctx.Popups.Open(panel, p, nil)

			if child == &p.AlphaSlider.Base {
				require.Same(t, panel, child.ParentWidget())

				want = child.LayoutRect
			} else {
				require.Same(t, p, child.ParentWidget())
				require.Equal(t, 1, s.Ctx.Popups.Len())
			}

			p.Relayout()
			s.Frame()
			require.Equal(t, want, child.LayoutRect)
		})
	}

	t.Run("Removing the alpha slider closes its nested popup", func(t *testing.T) {
		sw := rasm.Init(&swatch.Swatch{Color: colors.Color{1, 0, 0, 1}})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{sw}}), 400, 460)

		defer s.Close()

		p := openPicker(t, s.Ctx, sw)
		nested := rasm.Init(&colorpicker.ColorPicker{Swatch: sw})
		s.Ctx.Popups.Open(nested, p.AlphaSlider, nil)
		require.Equal(t, 2, s.Ctx.Popups.Len())

		sw.SetAlpha(false)
		p.Relayout()
		require.NotPanics(t, func() { s.Frame() })
		require.Nil(t, p.AlphaSlider)
		require.Nil(t, nested.Ctx())
		require.Equal(t, 1, s.Ctx.Popups.Len())
		require.Same(t, &p.Base, s.Ctx.Popups.At(0))
	})

	t.Run("Removing a dragged alpha slider restores the cursor", func(t *testing.T) {
		sw := rasm.Init(&swatch.Swatch{Color: colors.Color{1, 0, 0, 1}})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{sw}}), 400, 460)

		defer s.Close()

		p := openPicker(t, s.Ctx, sw)
		a := p.AlphaSlider
		s.Press(a.X+20, a.Y+5, 0)
		s.Motion(a.X+5, a.Y+5, 0)
		require.Same(t, &a.Base, s.Ctx.Grab)
		require.Equal(t, input.CursorNone, s.Ctx.Cursor)

		sw.SetAlpha(false)
		p.Relayout()
		s.Frame()
		require.Nil(t, s.Ctx.Grab)
		require.Equal(t, input.CursorDefault, s.Ctx.Cursor)
	})

	rd := rasm.NewRenderer()

	rd.ViewScale = 1.25

	sw := rasm.Init(&swatch.Swatch{Color: colors.Color{1, 1, 1, 1}})
	p := rasm.Init(&colorpicker.ColorPicker{Swatch: sw})
	require.True(t, sw.AlphaEnabled())

	w, h := rasm.Natural(p, rd)
	rasm.Arrange(p, 0.25, 0.75, w, h, rd)
	require.True(t, p.AlphaSlider.Visible())
	require.Positive(t, p.AlphaSlider.W)
	require.InDelta(t, p.Sliders[2].LayoutRect.Ymax, p.AlphaSlider.LayoutRect.Ymin, 0.0001)
	require.InDelta(t, 0.25+rd.LayoutPad(), p.AlphaSlider.LayoutRect.Xmin, 0.0001)
	require.InDelta(t, rd.LayoutUnit(), p.AlphaSlider.LayoutRect.H(), 0.0001)

	alphaH := h

	noAlpha := rasm.Init(&swatch.Swatch{Color: colors.Color{1, 1, 1, 1}})
	noAlpha.SetAlpha(false)

	plain := rasm.Init(&colorpicker.ColorPicker{Swatch: noAlpha})
	w2, h2 := rasm.Natural(plain, rd)
	rasm.Arrange(plain, 0, 0, w2, h2, rd)
	require.Nil(t, plain.AlphaSlider)
	require.Equal(t, 8, plain.ChildCount())
	require.Same(t, &plain.Hex, plain.Child(6))
	require.InDelta(t, rd.LayoutUnit(), alphaH-h2, 0.0001)

	// Square mode replaces the wheel and value strip.
	square := rasm.Init(&swatch.Swatch{Color: colors.Color{1, 1, 1, 1}})
	square.SetSquare(true)

	sp := rasm.Init(&colorpicker.ColorPicker{Swatch: square})
	require.Equal(t, hsvcontrol.Square, sp.Area.Mode)
	require.Equal(t, hsvcontrol.HueStrip, sp.Strip.Mode)
}

func TestColorPicker_SetHSV(t *testing.T) {
	t.Run("PickerSetColorMapping", func(t *testing.T) {
		sw := rasm.Init(&swatch.Swatch{Color: colors.Color{1, 1, 1, 1}})

		sw.Color = [4]float32{1, 0, 0, 1}

		p := rasm.Init(&colorpicker.ColorPicker{Swatch: sw})

		p.SetHSV(1.0/3, 1, 1)
		require.InDelta(t, 1.0/3, p.HSV()[0], 1e-6)
		require.InDelta(t, 0, sw.Color[0], 1e-5)
		require.InDelta(t, 1, sw.Color[1], 1e-5)
		require.InDelta(t, 0, sw.Color[2], 1e-5)
		require.InDelta(t, 1, sw.Color[3], 1e-5)

		// s and v clamp, the hue wraps only when drawing
		p.SetHSV(0.25, 5, -2)
		require.InDelta(t, 0.25, p.HSV()[0], 1e-6)
		require.InDelta(t, 1, p.HSV()[1], 1e-6)
		require.InDelta(t, 0, p.HSV()[2], 1e-6)

		// a gray keeps the hue
		p.SetHSV(0.42, 0.8, 1)

		p.Hex.Text = "#808080"
		p.Hex.BeforeChange()
		require.InDelta(t, 0.42, p.HSV()[0], 1e-5)
		require.InDelta(t, 0, p.HSV()[1], 1e-5)

		// black keeps the saturation
		p.SetHSV(0.42, 0.7, 1)

		p.Hex.Text = "#000000"
		p.Hex.BeforeChange()
		require.InDelta(t, 0.42, p.HSV()[0], 1e-5)
		require.InDelta(t, 0.7, p.HSV()[1], 1e-5)
		require.InDelta(t, 0, p.HSV()[2], 1e-5)

		// alpha follows the alpha slider
		p.Hex.Text = "#3366CC"
		p.Hex.BeforeChange()

		rgb := swatchRGB(sw)

		p.AlphaSlider.SetValue(0.25)
		require.InDelta(t, 0.25, p.AlphaSlider.Value, 1e-6)
		require.InDelta(t, 0.25, sw.Color[3], 1e-6)
		require.Equal(t, rgb, swatchRGB(sw))
	})

	t.Run("PickerSquareAndHueStripPixels", func(t *testing.T) {
		ctx, sw := colorRig(t)
		sw.SetSquare(true)

		p := openPicker(t, ctx, sw)
		require.Equal(t, hsvcontrol.Square, p.Area.Mode)
		p.SetHSV(1.0/3, 0.5, 0.5)

		r := gpu.NewRaster(ctx.WinW, ctx.WinH)
		_, drawErr := ctx.Render(r, ctx.WinW, ctx.WinH, true)
		require.NoError(t, drawErr)

		a := &p.Area
		tl := pixel(r, a.X+2, a.Y+2)
		require.True(t, pixNear(tl, color.NRGBA{255, 255, 255, 255}, 12), "SV top-left white, got %08x", tl)

		tr := pixel(r, a.X+a.W-4, a.Y+3)
		require.True(t, pixNear(tr, color.NRGBA{0, 255, 0, 255}, 10), "SV top-right hue, got %08x", tr)

		br := pixel(r, a.X+a.W-4, a.Y+a.H-4)
		require.True(t, pixNear(br, color.NRGBA{0, 0, 0, 255}, 8), "SV bottom-right black, got %08x", br)

		bl := pixel(r, a.X+3, a.Y+a.H-4)
		require.True(t, pixNear(bl, color.NRGBA{0, 0, 0, 255}, 8), "SV bottom-left black, got %08x", bl)

		// hue strip at 5/6 is magenta; the cursor sits at 1/3 (green)
		hs := &p.Strip
		magenta := pixel(r, hs.X+hs.W*5/6, hs.Y+hs.H/2)
		require.True(t, pixNear(magenta, color.NRGBA{255, 0, 255, 255}, 12), "hue 5/6 magenta, got %08x", magenta)
	})
}

func TestColorPicker_HexChanged(t *testing.T) {
	t.Run("PickerHexField", func(t *testing.T) {
		sw := rasm.Init(&swatch.Swatch{Color: colors.Color{1, 1, 1, 1}})

		sw.Color = [4]float32{0.1, 0.2, 0.3, 0.6}

		p := rasm.Init(&colorpicker.ColorPicker{Swatch: sw})

		require.Equal(t, "#1A334D", p.Hex.Text) // Round the scaled value to the nearest byte.

		// a valid hex sets the color; the alpha stays the picker's
		p.Hex.Text = "#00ff00"
		p.Hex.BeforeChange()
		require.Equal(t, [3]float32{0, 1, 0}, swatchRGB(sw))
		require.InDelta(t, 0.6, sw.Color[3], 1e-6)
		require.InDelta(t, 1.0/3, p.HSV()[0], 1e-5)

		// an invalid one snaps the text back to the current color
		p.Hex.Text = "#nope"
		p.Hex.BeforeChange()
		require.Equal(t, "#00FF00", p.Hex.Text)
		require.Equal(t, [3]float32{0, 1, 0}, swatchRGB(sw))

		// ParseHex takes "#rrggbbaa" over its alpha argument
		c, ok := colors.ParseHex("#11223344", 0.5)
		require.True(t, ok)
		require.InDelta(t, 0x11/255.0, c[0], 1e-6)
		require.InDelta(t, 0x22/255.0, c[1], 1e-6)
		require.InDelta(t, 0x33/255.0, c[2], 1e-6)
		require.InDelta(t, 0x44/255.0, c[3], 1e-6)

		_, ok = colors.ParseHex("#12345", 0)
		require.False(t, ok)
	})

	t.Run("PickerHexEditByKeys", func(t *testing.T) {
		ctx, sw := colorRig(t)
		p := openPicker(t, ctx, sw)

		p.Hex.Activate() // select all, as a click would afterwards
		require.Same(t, &p.Hex.Base, ctx.Focus)

		for _, ch := range "#0000ff" {
			ctx.Key(string(ch), string(ch), 0)
		}

		ctx.Key("", "Return", 0)
		require.Nil(t, ctx.Focus)
		require.InDelta(t, 0, sw.Color[0], 1e-6)
		require.InDelta(t, 0, sw.Color[1], 1e-6)
		require.InDelta(t, 1, sw.Color[2], 1e-6)
		require.Equal(t, "#0000FF", p.Hex.Text)

		undo, _ := ctx.History.Depth()
		require.Equal(t, 1, undo)
	})
}

func TestColorPicker_HSV(t *testing.T) {
	t.Run("PickerTabsAndSliderDrag", func(t *testing.T) {
		ctx, sw := colorRig(t)
		p := openPicker(t, ctx, sw)

		// default HSV tabs read H/S/V
		require.Equal(t, []string{"H", "S", "V"},
			[]string{p.Sliders[0].Label.String, p.Sliders[1].Label.String, p.Sliders[2].Label.String})

		// click the RGB tab (the first segment)
		rgbSeg := enumSegmentOf(t, &p.Tabs, 0)
		ctx.Press(rgbSeg.Min.X+2, rgbSeg.Min.Y+2, 0)
		ctx.Release(rgbSeg.Min.X+2, rgbSeg.Min.Y+2, 0)
		require.InDelta(t, 0, p.Tabs.Value, 0)
		require.Equal(t, []string{"R", "G", "B"},
			[]string{p.Sliders[0].Label.String, p.Sliders[1].Label.String, p.Sliders[2].Label.String})
		require.InDelta(t, 1, p.Sliders[0].Value, 1e-6) // red
		require.InDelta(t, 0, p.Sliders[1].Value, 1e-6)

		// drag G past the right edge: clamped to 1, the swatch turns yellow
		g := &p.Sliders[1]
		y := g.Y + g.H/2
		ctx.Press(g.X+5, y, 0)
		ctx.Motion(g.X+g.W+30, y, 0)
		ctx.Release(g.X+g.W+30, y, 0)
		require.InDelta(t, 1, g.Value, 1e-6)
		require.InDelta(t, 1, sw.Color[0], 1e-5)
		require.InDelta(t, 1, sw.Color[1], 1e-5)
		require.InDelta(t, 0, sw.Color[2], 1e-5)

		// the HSV tab brings back the HSV labels and values
		hsvSeg := enumSegmentOf(t, &p.Tabs, 1)
		ctx.Press(hsvSeg.Min.X+2, hsvSeg.Min.Y+2, 0)
		ctx.Release(hsvSeg.Min.X+2, hsvSeg.Min.Y+2, 0)
		require.InDelta(t, 1, p.Tabs.Value, 0)
		require.Equal(t, []string{"H", "S", "V"},
			[]string{p.Sliders[0].Label.String, p.Sliders[1].Label.String, p.Sliders[2].Label.String})
		require.InDelta(t, 1.0/6, p.Sliders[0].Value, 1e-6) // yellow hue 1/6
		require.InDelta(t, 1, p.Sliders[1].Value, 1e-6)

		// HSL tab: the labels switch too, and the values round trip
		hslSeg := enumSegmentOf(t, &p.Tabs, 2)
		ctx.Press(hslSeg.Min.X+2, hslSeg.Min.Y+2, 0)
		ctx.Release(hslSeg.Min.X+2, hslSeg.Min.Y+2, 0)
		require.InDelta(t, 2, p.Tabs.Value, 0)
		require.Equal(t, []string{"H", "S", "L"},
			[]string{p.Sliders[0].Label.String, p.Sliders[1].Label.String, p.Sliders[2].Label.String})
		require.InDelta(t, 1.0/6, p.Sliders[0].Value, 1e-5) // yellow hue 1/6 in HSL
		require.InDelta(t, 1, p.Sliders[1].Value, 1e-6)
		require.InDelta(t, 0.5, p.Sliders[2].Value, 1e-6)
	})

	t.Run("PickerCircleStripAndSliderPixels", func(t *testing.T) {
		ctx, sw := colorRig(t)
		p := openPicker(t, ctx, sw)
		// red at value 1/2, saturation 1: the wheel's center must stay white
		p.SetHSV(0, 1, 0.5)

		r := gpu.NewRaster(ctx.WinW, ctx.WinH)
		_, drawErr := ctx.Render(r, ctx.WinW, ctx.WinH, true)
		require.NoError(t, drawErr)

		area := &p.Area
		cx, cy, rad := float32(area.X+area.W/2), float32(area.Y+area.H/2), float32(area.W/2-1)
		center := pixel(r, int(cx), int(cy))
		require.True(t, pixNear(center, color.NRGBA{128, 128, 128, 255}, 5),
			"wheel center is unsaturated at value 1/2, got %08x", center)

		// right of the wheel: hue 3/4 (blue-violet)
		right := pixel(r, int(cx+rad-8), int(cy))
		require.Less(t, right>>16&0xff, right&0xff, "right side is blue, got %08x", right)
		require.Less(t, right>>8&0xff, uint32(80), "right side has little green, got %08x", right)

		// value strip: top at full value, bottom black
		strip := &p.Strip
		top := pixel(r, strip.X+3, strip.Y+3)
		require.True(t, pixNear(top, color.NRGBA{255, 0, 0, 255}, 8), "strip top is red, got %08x", top)

		bot := pixel(r, strip.X+3, strip.Y+strip.H-4)
		require.True(t, pixNear(bot, color.NRGBA{0, 0, 0, 255}, 8), "strip bottom is black, got %08x", bot)

		// HSV sliders: H=0, S=1, V=1/2, so S's track fills and H's does not
		hpx := pixel(r, p.Sliders[0].X+p.Sliders[0].W-4, p.Sliders[0].Y+p.Sliders[0].H/2)
		spx := pixel(r, p.Sliders[1].X+p.Sliders[1].W-4, p.Sliders[1].Y+p.Sliders[1].H/2)
		require.NotEqual(t, hpx, spx, "S at 1 fills the slider, H at 0 does not")
		require.NotZero(t, hpx)
		require.NotZero(t, spx)

		// the alpha slider is visible and draws a track
		require.True(t, p.AlphaSlider.Visible())

		apx := pixel(r, p.AlphaSlider.X+4, p.AlphaSlider.Y+p.AlphaSlider.H/2)
		require.NotZero(t, apx)
	})
}

func TestColorPicker_Sample(t *testing.T) {
	t.Run("Host dismisses the picker when sampling ends", func(t *testing.T) {
		sw := rasm.Init(&swatch.Swatch{Color: colors.Color{1, 0, 0, 1}})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{sw}}), 400, 460)

		defer s.Close()

		p := openPicker(t, s.Ctx, sw)
		s.Frame()
		s.Click(p.Dropper.X+5, p.Dropper.Y+5, 0)
		require.NotNil(t, s.Ctx.Modal)
		s.Ctx.SetHost(rasm.HostFuncs{CursorFunc: func(int) { s.Ctx.Popups.CloseAll() }})

		before := sw.Color

		require.NotPanics(t, func() { s.Press(10, 400, 0) })
		require.Nil(t, s.Ctx.Modal)
		require.Zero(t, s.Ctx.Popups.Len())
		require.Equal(t, before, sw.Color)
	})

	t.Run("Dismissing the picker cancels its eyedropper", func(t *testing.T) {
		sw := rasm.Init(&swatch.Swatch{Color: colors.Color{1, 0, 0, 1}})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{sw}}), 400, 460)

		defer s.Close()

		s.Click(10, 10, 0)

		p := rasm.As[*colorpicker.ColorPicker](s.Ctx.Popups.At(0))
		require.NotNil(t, p)
		s.Click(p.Dropper.X+5, p.Dropper.Y+5, 0)
		require.NotNil(t, s.Ctx.Modal)
		s.Ctx.Popups.CloseAll()
		require.Nil(t, s.Ctx.Modal)
	})

	t.Run("Last sink frame", func(t *testing.T) {
		ctx, sw := colorRig(t)
		defer ctx.Free()

		p := openPicker(t, ctx, sw)
		r := gpu.NewRaster(ctx.WinW, ctx.WinH)
		target := gpu.NewRaster(ctx.WinW, ctx.WinH)
		r.AttachSink(gpu.NewSoftwareBackend(target).Sink())

		_, drawErr := ctx.Render(r, ctx.WinW, ctx.WinH, true)
		require.NoError(t, drawErr)

		d := &p.Dropper
		x, y := d.X+d.W/2, d.Y+d.H/2
		ctx.Press(x, y, 0)
		ctx.Release(x, y, 0)
		require.NotNil(t, ctx.Modal)

		p.SetHSV(1.0/3, 1, 1)

		strip := &p.Strip
		ctx.Press(strip.X+3, strip.Y+strip.H/2, 0)
		require.Nil(t, ctx.Modal)
		require.InDelta(t, 0.5, sw.Color[0], 0.03)
		require.Zero(t, sw.Color[1])
		require.Zero(t, sw.Color[2])
	})

	ctx, sw := colorRig(t)

	sw.Color = [4]float32{1, 0, 0, 1}

	p := openPicker(t, ctx, sw)

	r := gpu.NewRaster(120, 80)
	_, drawErr := ctx.Render(r, 120, 80, true)
	require.NoError(t, drawErr)
	r.FillRect(10, 10, 1, 1, [4]float32{0.2, 0.4, 0.8, 1})

	p.Dropper.OnClick()
	require.NotNil(t, ctx.Modal)
	require.Equal(t, "eyedropper", ctx.Modal.Type())

	ctx.Press(10, 10, 0)
	require.Nil(t, ctx.Modal)
	require.InDelta(t, 0.2, sw.Color[0], 1e-5)
	require.InDelta(t, 0.4, sw.Color[1], 1e-5)
	require.InDelta(t, 0.8, sw.Color[2], 1e-5)
	require.InDelta(t, 1, p.AlphaSlider.Value, 1e-6)

	// a point outside the raster ends the modal without changing the color
	p.Dropper.OnClick()
	require.NotNil(t, ctx.Modal)

	before := sw.Color

	ctx.Press(200, 200, 0)
	require.Nil(t, ctx.Modal)
	require.Equal(t, before, sw.Color)
}

func colorRig(t *testing.T) (*rasm.Context, *swatch.Swatch) {
	t.Helper()

	root := rasm.Init(&column.Column{})
	ctx := rasm.NewContext(root)

	ctx.WinW, ctx.WinH = 400, 460
	ctx.Host = rasm.HostFuncs{RequestFunc: func() {}}

	controls := rasm.Init(&row.Row{})

	sw := rasm.Init(&swatch.Swatch{Color: colors.Color{1, 1, 1, 1}})

	sw.Color = [4]float32{1, 0, 0, 1}
	controls.Add(sw)
	controls.SetItem(sw, flex.Item{})
	root.Add(controls)
	ctx.Layout()

	return ctx, sw
}

func openPicker(t *testing.T, ctx *rasm.Context, sw *swatch.Swatch) *colorpicker.ColorPicker {
	t.Helper()
	sw.Press(&input.Event{})
	require.Equal(t, 1, ctx.Popups.Len())

	picker := rasm.As[*colorpicker.ColorPicker](ctx.Popups.At(0))
	require.NotNil(t, picker)
	require.Equal(t, sw.BaseWidget(), ctx.Popups.Owner(0))

	return picker
}

func swatchRGB(n *swatch.Swatch) [3]float32 {
	return [3]float32{n.Color[0], n.Color[1], n.Color[2]}
}

// enumSegmentOf reads a segment rect through the class's a11y item hook.
func enumSegmentOf(t *testing.T, n *enum.Enum, i int) image.Rectangle {
	t.Helper()

	var a a11y.Node

	require.True(t, n.A11yItem(i, &a))

	return rasm.Pixels(int(a.X), int(a.Y), int(a.W), int(a.H))
}

func pixNear(p uint32, c color.NRGBA, d int) bool {
	r := int(p >> 16 & 0xff)
	g := int(p >> 8 & 0xff)
	b := int(p & 0xff)

	return scalar.AbsInt(r-int(c.R)) <= d && scalar.AbsInt(g-int(c.G)) <= d && scalar.AbsInt(b-int(c.B)) <= d
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

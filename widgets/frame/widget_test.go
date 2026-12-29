// SPDX-License-Identifier: GPL-3.0-or-later

package frame

import (
	"image"
	"image/color"
	"math"
	"slices"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestFrame_DrawTree(t *testing.T) {
	build := func(cached bool) (*Frame, *text.Text) {
		child := &text.Text{String: "before"}
		panel := rasm.Init(&Frame{Content: []rasm.Widget{child}, CachePaint: cached})
		panel.SetChildLayout(child, Item{Manager: GeomPlace, Relwidth: 1, Relheight: 1})

		root := rasm.Init(&Frame{Content: []rasm.Widget{panel}})
		root.SetChildLayout(panel, Item{Manager: GeomPlace, Relwidth: 1, Relheight: 1})

		return root, child
	}

	t.Run("inherited colors invalidate cached children", func(t *testing.T) {
		root, child := build(true)

		child.ParagraphStyle = func(rd *rasm.Renderer, _ int) (color.NRGBA, float32) {
			return color.NRGBA{rd.Foreground.R, rd.Background.G, rd.Foreground.B, 255}, 0
		}

		ctx := rasm.NewContext(root)

		defer ctx.Free()

		ctx.Configure(180, 40)

		rd := ctx.RD
		r := gpu.NewRaster(180, 40)
		rd.BeginFrame(r, 180, 40)

		defer rd.EndFrame()

		paint := func(fg, bg color.NRGBA) []uint32 {
			rd.Foreground, rd.Background = fg, bg

			clear(r.Pixels())
			rasm.DrawTree(root, rd)

			return slices.Clone(r.Pixels())
		}

		red := color.NRGBA{R: 255, A: 255}
		green := color.NRGBA{G: 255, A: 255}
		blue := color.NRGBA{B: 255, A: 255}
		require.NotEqual(t, paint(red, red), paint(blue, red))
		require.NotEqual(t, paint(blue, red), paint(blue, green))
	})

	var want [][]uint32

	for _, cached := range []bool{false, true} {
		root, child := build(cached)
		ctx := rasm.NewContext(root)
		r := gpu.NewRaster(180, 40)
		width := 180

		steps := []string{
			"initial", "repaint", "disable", "enable", "shadow", "edit",
			"redraw", "damage", "repaint", "resize", "theme",
		}
		for i, step := range steps {
			switch step {
			case "disable", "enable":
				root.SetEnabled(step == "enable")
			case "repaint":
				root.Invalidate()
			case "shadow":
				ctx.SetTextShadow(!ctx.TextShadow())
			case "edit":
				child.SetText("changed")
			case "redraw":
				child.String = "redrawn"

				root.Redraw()
			case "damage":
				child.String = "external"

				ctx.DirtyRect(image.Rect(0, 0, width, 40))
			case "resize":
				width = 140
			case "theme":
				ctx.SetTheme("light")
			}

			_, err := ctx.Render(r, width, 40, false)
			require.NoError(t, err)

			if cached {
				require.Equal(t, want[i], r.Pixels(), step)
			} else {
				want = append(want, slices.Clone(r.Pixels()))
			}
		}

		ctx.Free()
	}
}

func TestFrame_Layout(t *testing.T) {
	t.Run("hiding the heading repaints the frame", func(t *testing.T) {
		f := rasm.Init(&Frame{String: "Title"})
		ctx := rasm.NewContext(f)

		defer ctx.Free()

		frame := gpu.NewRaster(160, 80)
		_, err := ctx.Render(frame, 160, 80, true)
		require.NoError(t, err)

		f.Text.SetLayoutVisible(false)
		f.Relayout()

		_, err = ctx.Render(frame, 160, 80, false)
		require.NoError(t, err)

		full := gpu.NewRaster(160, 80)

		_, err = ctx.Render(full, 160, 80, true)
		require.NoError(t, err)
		require.Equal(t, full.Pixels(), frame.Pixels())
	})

	t.Run("loose grid uses its chosen width for wrapping", func(t *testing.T) {
		rd := rasm.NewRenderer()
		label := &text.Text{String: "one two three four five six", Wrap: true}
		f := rasm.Init(&Frame{Content: []rasm.Widget{label}})
		label.SetGeometry(rasm.Geom{Reqw: 40})
		f.SetChildLayout(label, Item{Manager: GeomGrid, Sticky: rasm.AnchorW | rasm.AnchorE})
		f.SetGridWeight(1, 0, 1, 0)

		width, height := rasm.Layout(f, rd, rasm.Constraints{MaxWidth: 480, MaxHeight: rasm.Unbounded}).Size()
		_, want := rasm.Layout(label, rd, rasm.Loose(40)).Preferred()

		require.InDelta(t, 40, width, 0.001)
		require.InDelta(t, want, height, 0.001)
	})

	for name, item := range map[string]Item{
		"pack": {Manager: GeomPack, Fill: 1},
		"grid": {Manager: GeomGrid, Sticky: rasm.AnchorW | rasm.AnchorE},
	} {
		t.Run("wrap at allocated width "+name, func(t *testing.T) {
			rd := rasm.NewRenderer()
			label := &text.Text{String: "one two three four five six seven eight", Wrap: true}
			f := rasm.Init(&Frame{Content: []rasm.Widget{label}})

			item.Padx = [2]int{3, 5}
			f.SetChildLayout(label, item)

			if item.Manager == GeomGrid {
				label.SetGeometry(rasm.Geom{Reqw: 40})
				f.SetGridWeight(1, 0, 1, 0)
			}

			rasm.Layout(f, rd, rasm.Tight(480, 200)).At(rd, 0, 0)

			_, height := rasm.Layout(f, rd, rasm.Loose(68)).Preferred()
			_, want := rasm.Layout(label, rd, rasm.Loose(60)).Preferred()
			rasm.Layout(f, rd, rasm.Tight(68, 200)).At(rd, 0, 0)
			require.Equal(t, rasm.R(3, 0, 60, want), label.Box().LayoutRect)
			require.InDelta(t, want, height, 0.001)
		})
	}

	t.Run("an unmanaged child loses its former parent's offset", func(t *testing.T) {
		rd := rasm.NewRenderer()
		child := geomNode(t, 12, 14)
		list := rasm.Init(&column.Column{Padding: 4, Content: []rasm.Widget{child}})
		rasm.Layout(list, rd, rasm.Tight(50, 50)).At(rd, 0, 0)
		require.Equal(t, 4, child.Box().X)

		f := rasm.Init(&Frame{Content: []rasm.Widget{child}})
		rasm.Layout(f, rd, rasm.Tight(50, 50)).At(rd, 10, 10)
		require.Same(t, f, child.ParentWidget())
		require.Empty(t, child.Box().LayoutRect)
	})

	t.Run("switch geometry managers", func(t *testing.T) {
		rd := rasm.NewRenderer()
		c := geomNode(t, 12, 14)
		f := rasm.Init(&Frame{Content: []rasm.Widget{c}})

		for _, manager := range []int{GeomPlace, GeomGrid, GeomNone, GeomPack, GeomPlace} {
			require.True(t, f.SetChildLayout(c, Item{Manager: manager, Width: 32, Height: 20}))

			width, _ := rasm.Layout(f, rd, rasm.Loose(0)).Preferred()
			rasm.Layout(f, rd, rasm.Tight(90, 50)).At(rd, 0, 0)

			switch manager {
			case GeomPlace:
				require.Zero(t, width)
				require.Equal(t, 32, c.Box().W)
			case GeomNone:
				require.Zero(t, width)
				require.Zero(t, c.Box().W)
			default:
				require.InDelta(t, 12, width, 0)
				require.Equal(t, 12, c.Box().W)
			}
		}
	})

	t.Run("SparseGrid", func(t *testing.T) {
		rd := rasm.NewRenderer()
		a := geomNode(t, 10, 10)
		b := geomNode(t, 10, 10)

		f := rasm.Init(&Frame{Content: []rasm.Widget{a, b}})
		f.SetChildLayout(a, Item{Manager: GeomGrid, Column: 63, Row: 63})
		f.SetChildLayout(
			b,
			Item{
				Manager: GeomGrid,
				Column:  math.MaxInt,
				Row:     64,
				Sticky:  rasm.AnchorW | rasm.AnchorE | rasm.AnchorN | rasm.AnchorS,
			},
		)
		f.SetGridWeight(1, 64, 0, 5)
		f.SetGridWeight(1, math.MaxInt, 1, 20)
		f.SetGridWeight(0, 64, 1, 15)

		w, h := f.Layout(rd, rasm.Constraints{MaxHeight: rasm.Unbounded})
		require.InDelta(t, 35, w, 0)
		require.InDelta(t, 25, h, 0)

		rasm.Layout(f, rd, rasm.Tight(100, 60)).At(rd, 0, 0)

		require.Equal(t, rasm.R(15, 10, 85, 50), b.Box().LayoutRect)

		item := f.ChildLayout(a)

		item.Columnspan = math.MaxInt
		item.Sticky = rasm.AnchorW | rasm.AnchorE
		f.SetChildLayout(a, item)

		rasm.Layout(f, rd, rasm.Tight(100, 60)).At(rd, 0, 0)
		require.Equal(t, 100, a.Box().W)
	})

	t.Run("FramePackMeasureAndArrange", func(t *testing.T) {
		rd := rasm.NewRenderer()

		a := geomNode(t, 40.5, 10.25)
		b := geomNode(t, 100, 30)

		f := rasm.Init(&Frame{Content: []rasm.Widget{a, b}})
		for _, child := range f.ChildBases() {
			f.SetChildLayout(child, Item{Manager: GeomPack, Anchor: rasm.AnchorW})
		}

		w, h := rasm.Layout(f, rd, rasm.Loose(0)).Preferred()
		require.InDelta(t, 100, w, 0)
		require.InDelta(t, 40.25, h, 0)

		rasm.Layout(f, rd, rasm.Tight(200, 100)).At(rd, 0, 0)
		require.Equal(t, rasm.R(0, 0, 40.5, 10.25), a.Box().LayoutRect)
		require.Equal(t, rasm.R(0, 10.25, 100, 30), b.Box().LayoutRect)
	})

	t.Run("FramePlace", func(t *testing.T) {
		rd := rasm.NewRenderer()

		f := rasm.Init(&Frame{})
		c := rasm.Init(&text.Text{})
		f.Add(c)
		f.SetChildLayout(c, Item{Manager: GeomPlace, Relx: 0.5, Rely: 0.5, Anchor: rasm.AnchorN | rasm.AnchorW})

		rasm.Layout(f, rd, rasm.Tight(201, 100.5)).At(rd, 0.25, 0.5)

		cw, ch := rasm.Layout(c, rd, rasm.Loose(0)).Preferred()
		require.Equal(t, rasm.R(100.75, 50.75, cw, ch), c.Box().LayoutRect)

		c.SetVisible(false)
		rasm.Layout(f, rd, rasm.Tight(201, 100.5)).At(rd, 0.25, 0.5)
		require.Zero(t, c.Box().LayoutRect)
		require.Zero(t, rasm.Pixels(c.Box().X, c.Box().Y, c.Box().W, c.Box().H))

		c.SetVisible(true)
		rasm.Layout(f, rd, rasm.Tight(201, 100.5)).At(rd, 0.25, 0.5)
		require.Equal(t, rasm.R(100.75, 50.75, cw, ch), c.Box().LayoutRect)

		f.SetChildLayout(c, Item{})
		rasm.Layout(f, rd, rasm.Tight(201, 100.5)).At(rd, 0.25, 0.5)
		require.Zero(t, c.Box().LayoutRect)
		require.Zero(t, rasm.Pixels(c.Box().X, c.Box().Y, c.Box().W, c.Box().H))
	})
}

func TestFrameHeaderH(t *testing.T) {
	rd := rasm.NewRenderer()

	f := rasm.Init(&Frame{})

	f.SetText("F")

	f.Padding = 5

	c := rasm.Init(&text.Text{})
	c.SetGeometry(rasm.Geom{Reqw: 20, Reqh: 10})
	f.Add(c)
	f.SetChildLayout(c, Item{Manager: GeomGrid})

	_, h := rasm.Layout(f, rd, rasm.Loose(0)).Preferred()
	l, top, r, b := frameInsets(rd, f)
	require.InDelta(t, 5, l, 0)
	require.InDelta(t, 5+frameHeaderH(rd, f), top, 0)
	require.InDelta(t, 5, r, 0)
	require.InDelta(t, 5, b, 0)
	require.InDelta(t, 10+top+b, h, 0)
	require.InDelta(t, 1.25*rd.LayoutUnit(), frameHeaderH(rd, f), 0)

	rasm.Layout(f, rd, rasm.Tight(120, h)).At(rd, 0, 0)
	require.Equal(t, rasm.R(l, top, 20, 10), c.Box().LayoutRect)

	f.SetText("")

	_, without := rasm.Layout(f, rd, rasm.Loose(0)).Preferred()
	require.InDelta(t, 20, without, 0)
	f.SetText("Scene")

	_, restored := rasm.Layout(f, rd, rasm.Loose(0)).Preferred()
	require.InDelta(t, h, restored, 0)
}

func TestFrame_SetGridWeight(t *testing.T) {
	rd := rasm.NewRenderer()

	f := rasm.Init(&Frame{})
	a := geomNode(t, 10, 10)

	b := geomNode(t, 10, 10)

	f.Add(a)
	f.Add(b)

	for i, c := range f.ChildBases() {
		f.SetChildLayout(c, Item{Manager: GeomGrid, Column: i, Sticky: rasm.AnchorW | rasm.AnchorE})
	}

	f.SetGridWeight(1, 0, 1, 0)
	f.SetGridWeight(1, 1, 1, 0)

	require.InDelta(t, 20, rasm.Layout(f, rd, rasm.Loose(0)).PreferredWidth, 0)

	rasm.Layout(f, rd, rasm.Tight(200, 20)).At(rd, 0, 0)
	require.Equal(t, rasm.R(0, 0, 100, 10), a.Box().LayoutRect)
	require.Equal(t, rasm.R(100, 0, 100, 10), b.Box().LayoutRect)
}

func TestFrame_Hit(t *testing.T) {
	f := rasm.Init(&Frame{})

	back := geomNode(t, 30, 30)

	front := geomNode(t, 30, 30)
	for _, child := range []*text.Text{back, front} {
		child.SetEvents(true)
		f.Add(child)
		f.SetChildLayout(child, Item{Manager: GeomPlace})
	}

	rd := rasm.NewRenderer()
	rasm.Layout(f, rd, rasm.Tight(100, 100)).At(rd, 0, 0)
	require.Same(t, front.BaseWidget(), f.Hit(5, 5))
	f.SetChildLayout(front, Item{})
	require.Same(t, back.BaseWidget(), f.Hit(5, 5))
	back.SetVisible(false)
	require.Nil(t, f.Hit(5, 5))
}

func TestLayout_Detached(t *testing.T) {
	child := geomNode(t, 20, 10)
	first := rasm.Init(&Frame{Content: []rasm.Widget{child}})
	first.SetChildLayout(child, Item{Manager: GeomGrid, Column: 4})

	second := rasm.Init(&Frame{Content: []rasm.Widget{child}})
	require.Equal(t, Item{}, first.ChildLayout(child))
	require.Equal(t, Item{}, second.ChildLayout(child))
	require.InDelta(t, 20, rasm.Layout(child, rasm.NewRenderer(), rasm.Loose(0)).PreferredWidth, 0)
}

func TestDistribute(t *testing.T) {
	var w [6]float32

	w[0], w[1], w[5] = 1, 1, 6 // column 5 doesn't exist

	sizes := []float32{0, 0}
	distribute(sizes, w[:], 10.5)
	require.Equal(t, []float32{5.25, 5.25}, sizes)
}

func geomNode(t *testing.T, reqw, reqh float32) *text.Text {
	t.Helper()

	n := rasm.Init(&text.Text{})
	n.SetGeometry(rasm.Geom{Reqw: reqw, Reqh: reqh})

	return n
}

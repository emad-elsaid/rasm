// SPDX-License-Identifier: GPL-3.0-or-later

package gridview

import (
	"image/color"
	"math"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/stretchr/testify/require"
)

func TestGridview_Layout(t *testing.T) {
	rd := rasm.NewRenderer()
	g := rasm.Init(&Gridview{})
	require.NotNil(t, g)
	require.InDelta(t, float32(4), g.Tile, 0)
	require.InDelta(t, float32(2), g.HeightUnits, 0)

	_, h := rasm.Natural(g, rd)
	require.InDelta(t, 2*(4*rd.LayoutUnit()+rd.LayoutPad())+rd.LayoutPad(), h, 0)

	g.SetTile(2)

	_, h = rasm.Natural(g, rd)
	require.InDelta(t, 2*(2*rd.LayoutUnit()+rd.LayoutPad())+rd.LayoutPad(), h, 0)

	ctx := rasm.NewContext(g)

	ctx.WinW, ctx.WinH = 200, 200
	ctx.Layout()
	require.Equal(t, 2, gridCols(g))

	r0, r1 := gridTile(g, 0), gridTile(g, 1)
	require.Equal(t, r0.Min.Y, r1.Min.Y)
	require.Greater(t, r1.Min.X, r0.Max.X-1)
	require.Equal(t, 2*rd.Unit(), r0.Dx())
	require.Equal(t, 2*rd.Unit(), r0.Dy())

	r2 := gridTile(g, 2)
	require.Equal(t, r0.Min.X, r2.Min.X)
	require.Equal(t, r0.Min.Y+2*rd.Unit()+rasm.Pad(), r2.Min.Y)
}

func TestGridview_Wheel(t *testing.T) {
	t.Run("shrink after scrolling", func(t *testing.T) {
		ctx, g := listRig(t, rasm.Init(&Gridview{}), []string{"a", "b", "c", "d", "e", "f"}, 260, 250)
		defer ctx.Free()

		ctx.Wheel(100, 100, -1, 0)
		require.Positive(t, g.Scroll)
		g.SetTiles([]GridItem{{Label: "last"}})
		ctx.Layout()
		require.Zero(t, g.Scroll)
	})

	t.Run("GridSelectionHitKeysWheel", func(t *testing.T) {
		ctx, g := listRig(t, rasm.Init(&Gridview{}), []string{"a", "b", "c", "d", "e", "f"}, 260, 250)
		require.Equal(t, 0, int(g.Value))

		var activates []float64

		ctx.Tap = func(e rasm.Event) {
			if a, ok := e.(rasm.ActivateEvent); ok {
				activates = append(activates, float64(a.Index))
			}
		}
		// clicking a tile selects it
		t2 := gridTile(g, 2)
		ctx.Motion(t2.Min.X+5, t2.Min.Y+5, 0)
		require.Equal(t, 2, g.Hot)
		ctx.Press(t2.Min.X+t2.Dx()/2, t2.Min.Y+t2.Dy()/2, 0)
		ctx.Release(t2.Min.X+t2.Dx()/2, t2.Min.Y+t2.Dy()/2, 0)
		require.InDelta(t, 2, g.Value, 0)

		// the keyboard walks the grid by columns
		require.Equal(t, 1, ctx.Key("", "Left", 0))
		require.InDelta(t, 1, g.Value, 0)
		require.Equal(t, 1, ctx.Key("", "Down", 0))
		require.InDelta(t, 1+gridCols(g), g.Value, 0)
		require.Equal(t, 1, ctx.Key("", "Up", 0))
		require.InDelta(t, 1, g.Value, 0)
		g.Dbl(&input.Event{X: t2.Min.X + 5, Y: t2.Min.Y + 5})
		require.InDelta(t, 2, g.Value, 0)
		require.Equal(t, []float64{2}, activates)

		// wheel scrolls rows (6 items, 2 columns, 3 rows), input.Ctrl+wheel steps
		require.Equal(t, 3, gridContentRows(g))
		require.Equal(t, 2, gridVisibleRows(g))
		require.Equal(t, 1, ctx.Wheel(100, 100, -1, 0))
		require.Equal(t, 1, g.Scroll)
		require.Equal(t, 1, ctx.Wheel(100, 100, 1, 0))
		require.Equal(t, 0, g.Scroll)
		ctx.ScrollPx(100, 100, -1, -5, 0)

		require.Equal(t, 1, g.Scroll)
		require.Equal(t, 1, ctx.Wheel(100, 100, 1, input.Ctrl))
		require.InDelta(t, 1, g.Value, 0)
	})

	t.Run("GridScrollWheelAndStep", func(t *testing.T) {
		items := make([]string, 40)
		for i := range items {
			items[i] = "tile"
		}

		ctx, g := listRig(t, rasm.Init(&Gridview{}), items, 260, 250)
		cols := gridCols(g)
		require.Equal(t, 2, cols)
		require.Equal(t, 20, gridContentRows(g))
		require.Equal(t, 2, gridVisibleRows(g))
		require.Equal(t, 1, ctx.Wheel(100, 100, -1, 0))
		require.Equal(t, 1, g.Scroll)
		require.Equal(t, 1, ctx.Wheel(100, 100, 1, 0))
		require.Equal(t, 0, g.Scroll)

		// the value step keeps the index inside the items
		g.SetValue(float64(len(items) - 1))
		g.StepBy(-1)
		require.InDelta(t, len(items)-1, g.Value, 0)
		g.StepBy(1)
		require.InDelta(t, len(items)-2, g.Value, 0)

		text, ok := g.ToText()
		require.True(t, ok)
		require.Equal(t, "tile", text)
	})
}

func TestGridview_DrawTree(t *testing.T) {
	rd := rasm.NewRenderer()
	r := coretest.Frame(rd, 220, 200)

	g := rasm.Init(&Gridview{})

	g.Items = []string{"one", "two", "three", "four"}

	ctx := rasm.NewContext(g)

	ctx.WinW, ctx.WinH = 220, 200
	ctx.Layout()
	rasm.DrawTree(g, rd)

	t0 := gridTile(g, 0)
	sel := pixel(r, t0.Min.X+t0.Dx()/2, t0.Min.Y+3)
	require.Equal(t, uint32(0x4772B3), sel, "the selected tile fills with inner_sel")

	t1 := gridTile(g, 1)
	plain := pixel(r, t1.Min.X+t1.Dx()/2, t1.Min.Y+3)
	require.NotEqual(t, sel, plain, "unselected tiles keep the preview tint")

	// a preview color replaces the icon rectangle
	g.SetColors([]color.NRGBA{{255, 0, 0, 255}})
	rasm.DrawTree(g, rd)

	preview := pixel(r, t0.Min.X+t0.Dx()/2, t0.Min.Y+30)
	require.Equal(t, uint32(0xFF0000), preview)

	t.Run("caption fills tile", func(t *testing.T) {
		grid := rasm.Init(&Gridview{Tiles: []GridItem{{Label: "Tile: 2"}}, Tile: 2})
		s := coretest.New(grid, 120, 80)

		defer s.Close()

		s.Ctx.SetFontSize(40)

		without := append([]uint32(nil), s.Frame().Pixels()...)

		grid.SetIcons([]icons.Icon{icons.NodeMaterial()})
		require.Equal(t, without, s.Frame().Pixels())

		s.Ctx.SetFontSize(12)

		with := append([]uint32(nil), s.Frame().Pixels()...)

		grid.SetIcons(nil)
		require.NotEqual(t, with, s.Frame().Pixels())
	})
}

func TestGridview_Colors(t *testing.T) {
	require.Nil(t, (*Gridview)(nil).Colors())

	grid := rasm.Init(&Gridview{Tiles: []GridItem{{Label: "Red"}}})

	red := color.NRGBA{255, 0, 0, 255}
	palette := []color.NRGBA{red}
	grid.SetColors(palette)

	palette[0] = color.NRGBA{}

	snapshot := grid.Colors()
	require.Equal(t, []color.NRGBA{red}, snapshot)

	snapshot[0] = color.NRGBA{}

	require.Equal(t, []color.NRGBA{red}, grid.Colors())
}

func TestGridview_SetTile(t *testing.T) {
	grid := rasm.Init(&Gridview{})
	require.InDelta(t, float32(4), grid.Tile, 0)
	grid.SetTile(2)
	require.InDelta(t, float32(2), grid.Tile, 0)
}

func TestGridview_Init(t *testing.T) {
	t.Run("GridKeepsValue", func(t *testing.T) {
		require.Equal(t, 0, int(rasm.Init(&Gridview{Tiles: []GridItem{{Label: "a"}}, Value: -1}).Value))
	})

	t.Run("GridViewMappingAndCallbacks", func(t *testing.T) {
		root := rasm.Init(&column.Column{})
		ctx := coretest.Bind(root)
		changed, activated := -1, -1
		gv := rasm.Init(&Gridview{
			Tiles: []GridItem{
				{Label: "mat", Icon: icons.NodeMaterial()},
				{Label: "red", Color: &color.NRGBA{255, 0, 0, 255}},
			},
			Value:       1,
			Tile:        3,
			HeightUnits: 4,
			OnChange:    func(i int) { changed = i },
			OnActivate:  func(i int) { activated = i },
		})
		root.Add(gv)
		require.Equal(t, "gridview", gv.Type())
		require.Equal(t, []string{"mat", "red"}, gv.Items)
		require.Equal(t, []icons.Icon{icons.NodeMaterial(), {}}, gv.ItemIcons)

		tile := gv.Tile

		require.InDelta(t, 3, tile, 1e-6)
		require.InDelta(t, 4, gv.HeightUnits, 1e-6)
		require.Equal(t, 1, int(gv.Value))
		require.Equal(t, 4, gv.RowCount())

		gv.SetValue(0)
		require.Equal(t, 0, changed)
		ctx.Deliver(gv, rasm.NewEvent(gv, rasm.EvActivate, nil, 1, 0))
		require.Equal(t, 1, activated)

		ctx.Configure(240, 200)

		r := gv.TileRect(0)
		require.Equal(t, int(math.RoundToEven(3*float64(rasm.Unit()))), r.Dx())
		require.Equal(t, r.Dx(), r.Dy())
	})
}

func TestGridview_TileRect(t *testing.T) {
	grid := rasm.Init(&Gridview{Tiles: []GridItem{{Label: "first"}, {Label: "second"}}, Tile: 2})
	ctx := rasm.NewContext(grid)
	t.Cleanup(ctx.Free)
	ctx.SetScale(2)
	ctx.Configure(300, 200)
	ctx.Layout()

	r := grid.TileRect(1)
	require.Equal(t, 2*ctx.RD.Unit(), r.Dx())
	grid.Press(&input.Event{X: r.Max.X - 1, Y: r.Max.Y - 1})
	require.Equal(t, 1, int(grid.Value))
}

func TestGridview_TileItems(t *testing.T) {
	root := rasm.Init(&column.Column{})
	ctx := coretest.Bind(root)

	grid := rasm.Init(&Gridview{Tiles: []GridItem{{Label: "x"}}})
	root.Add(grid)
	grid.SetTiles([]GridItem{
		{Label: "p", Icon: icons.NodeMaterial(), Color: &color.NRGBA{255, 0, 0, 0}},
		{Label: "q", Color: &color.NRGBA{0, 0, 0, 128}},
		{Label: "default"},
	})

	palette := grid.Colors()
	got := grid.TileItems()
	require.Len(t, got, 3)
	require.Equal(t, "p", got[0].Label)
	require.Equal(t, icons.NodeMaterial(), got[0].Icon)
	require.Equal(t, "q", got[1].Label)
	require.Equal(t, &color.NRGBA{0, 0, 0, 128}, got[1].Color)
	require.Nil(t, got[2].Color)

	got[0].Label = "renamed"
	grid.SetTiles(got)
	require.Equal(t, palette, grid.Colors())

	_ = ctx
}

func listRig(t *testing.T, n *Gridview, items []string, w, h int) (*rasm.Context, *Gridview) {
	t.Helper()
	require.NotNil(t, n)
	n.SetItems(items)

	ctx := rasm.NewContext(n)

	ctx.WinW, ctx.WinH = w, h
	ctx.Layout()

	return ctx, n
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

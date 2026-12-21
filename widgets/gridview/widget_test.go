// SPDX-License-Identifier: GPL-3.0-or-later

package gridview

import (
	"math"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/stretchr/testify/require"
)

func listRig(t *testing.T, n *Gridview, items []string, w, h int) (*rasm.Context, *Gridview) {
	t.Helper()
	require.NoError(t, rasm.SetTheme("dark"))
	rasm.SetScale(1)
	rasm.MeasureReset()
	require.NotNil(t, n)
	n.SetItems(items)

	ctx := rasm.NewContext(n)

	ctx.WinW, ctx.WinH = w, h
	ctx.Layout()

	return ctx, n
}

// shared: frame setup and drawing assertions use the same renderer in serial tests.
var testRD = rasm.NewRenderer()

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

func drawRig(w, h int) {
	r := gpu.NewRaster(w, h)
	testRD.BeginFrame(r, w, h)
	testRD.ClipReset(w, h)
}

func TestGridview_Measure(t *testing.T) {
	rasm.SetScale(1)
	rasm.MeasureReset()

	g := New(nil, 0, Opt{})
	require.NotNil(t, g)
	require.Equal(t, float32(4), g.Tile)
	require.Equal(t, float32(2), g.HeightUnits)

	_, h := rasm.Natural(g, testRD)
	require.Equal(t, 2*(tilePx(g)+rasm.Pad())+rasm.Pad(), h)

	g.SetTile(2)

	_, h = rasm.Natural(g, testRD)
	require.Equal(t, 2*(40+rasm.Pad())+rasm.Pad(), h)

	ctx := rasm.NewContext(g)

	ctx.WinW, ctx.WinH = 200, 200
	ctx.Layout()
	require.Equal(t, 4, gridCols(g)) // (200-8)/(40+8)

	r0, r1 := gridTile(g, 0), gridTile(g, 1)
	require.Equal(t, r0.Ymin, r1.Ymin)
	require.Greater(t, r1.Xmin, r0.Xmax-1)
	require.Equal(t, 40, r0.W())
	require.Equal(t, 40, r0.H())

	r4 := gridTile(g, 4)
	require.Equal(t, r0.Xmin, r4.Xmin)
	require.Equal(t, r0.Ymin+40+rasm.Pad(), r4.Ymin)
}

func TestGridview_Wheel(t *testing.T) {
	t.Run("GridSelectionHitKeysWheel", func(t *testing.T) {
		ctx, g := listRig(t, New(nil, 0, Opt{}), []string{"a", "b", "c", "d", "e", "f"}, 220, 200)
		require.Equal(t, 0, int(g.Value))

		var activates []float64

		ctx.Tap = func(e rasm.Event) {
			if a, ok := e.(rasm.ActivateEvent); ok {
				activates = append(activates, float64(a.Index))
			}
		}
		// clicking a tile selects it
		t2 := gridTile(g, 2)
		ctx.Motion(t2.Xmin+5, t2.Ymin+5, 0)
		require.Equal(t, 2, g.Hot)
		ctx.Press(t2.Xmin+t2.W()/2, t2.Ymin+t2.H()/2, 0)
		ctx.Release(t2.Xmin+t2.W()/2, t2.Ymin+t2.H()/2, 0)
		require.InDelta(t, 2, g.Value, 0)

		// the keyboard walks the grid by columns
		require.Equal(t, 1, ctx.Key("", "Left", 0))
		require.InDelta(t, 1, g.Value, 0)
		require.Equal(t, 1, ctx.Key("", "Down", 0))
		require.InDelta(t, 1+gridCols(g), g.Value, 0)
		require.Equal(t, 1, ctx.Key("", "Up", 0))
		require.InDelta(t, 1, g.Value, 0)
		g.Dbl(&rasm.InputEvent{X: t2.Xmin + 5, Y: t2.Ymin + 5})
		require.InDelta(t, 2, g.Value, 0)
		require.Equal(t, []float64{2}, activates)

		// wheel scrolls rows (6 items, 2 columns, 3 rows), rasm.Ctrl+wheel steps
		require.Equal(t, 3, gridContentRows(g))
		require.Equal(t, 2, gridVisibleRows(g))
		require.Equal(t, 1, ctx.Wheel(100, 100, -1, 0))
		require.Equal(t, 1, g.Scroll)
		require.Equal(t, 1, ctx.Wheel(100, 100, 1, 0))
		require.Equal(t, 0, g.Scroll)
		ctx.ScrollPx(100, 100, -1, -5, 0)

		require.Equal(t, 1, g.Scroll)
		require.Equal(t, 1, ctx.Wheel(100, 100, 1, rasm.Ctrl))
		require.InDelta(t, 1, g.Value, 0)
	})

	t.Run("GridScrollWheelAndStep", func(t *testing.T) {
		items := make([]string, 40)
		for i := range items {
			items[i] = "tile"
		}

		ctx, g := listRig(t, New(nil, 0, Opt{}), items, 220, 200)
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

func TestGridview_Draw(t *testing.T) {
	require.NoError(t, rasm.SetTheme("dark"))
	rasm.SetScale(1)
	rasm.MeasureReset()
	drawRig(220, 200)

	g := New(nil, 0, Opt{})

	g.Items = []string{"one", "two", "three", "four"}

	ctx := rasm.NewContext(g)

	ctx.WinW, ctx.WinH = 220, 200
	ctx.Layout()
	rasm.DrawTree(g, testRD)

	t0 := gridTile(g, 0)
	sel := pixel(testRD.R, t0.Xmin+t0.W()/2, t0.Ymin+3)
	require.Equal(t, uint32(0x4772B3), sel, "the selected tile fills with inner_sel")

	t1 := gridTile(g, 1)
	plain := pixel(testRD.R, t1.Xmin+t1.W()/2, t1.Ymin+3)
	require.NotEqual(t, sel, plain, "unselected tiles keep the preview tint")

	// a preview color replaces the icon rectangle
	SetColors(g, [][4]float32{{1, 0, 0, 1}})
	rasm.DrawTree(g, testRD)

	preview := pixel(testRD.R, t0.Xmin+t0.W()/2, t0.Ymin+30)
	require.Equal(t, uint32(0xFF0000), preview)
}

func TestGridview_SetTile(t *testing.T) {
	grid := New(nil, 0, Opt{})
	require.Equal(t, float32(4), grid.Tile)
	grid.SetTile(2)
	require.Equal(t, float32(2), grid.Tile)
}

func TestNew(t *testing.T) {
	t.Run("GridKeepsValue", func(t *testing.T) {
		require.Equal(t, 0, int(New([]GridItem{{Label: "a"}}, -1, Opt{}).Value))
	})

	t.Run("GridViewMappingAndCallbacks", func(t *testing.T) {
		root := column.New(column.Opt{})
		ctx := coretest.Bind(root)
		changed, activated := -1, -1
		gv := New([]GridItem{
			{Label: "mat", Icon: icons.NodeMaterial},
			{Label: "red", Color: &rasm.Color{1, 0, 0, 1}},
		}, 1, Opt{
			Tile: 3, Rows: 4,
			OnChange:   func(i int) { changed = i },
			OnActivate: func(i int) { activated = i },
		})
		root.Add(gv)
		require.Equal(t, "gridview", gv.Type())
		require.Equal(t, []string{"mat", "red"}, gv.Items)
		require.Equal(t, []*icons.Icon{icons.NodeMaterial, nil}, gv.ItemIcons)

		tile := gv.Tile

		require.InDelta(t, 3, tile, 1e-6)
		require.InDelta(t, 4, gv.HeightUnits, 1e-6)
		require.Equal(t, 1, int(gv.Value))
		require.Equal(t, 4, GridRowCount(gv))

		gv.SetValue(0)
		require.Equal(t, 0, changed)
		ctx.Deliver(gv, rasm.NewEvent(gv, rasm.EvActivate, nil, 1, 0))
		require.Equal(t, 1, activated)

		ctx.Configure(240, 200)

		r := GridTileRect(gv, 0)
		require.Equal(t, int(math.RoundToEven(3*float64(rasm.Unit()))), r.W())
		require.Equal(t, r.W(), r.H())
	})
}

func TestGridTileRect(t *testing.T) {
	grid := New([]GridItem{{Label: "first"}, {Label: "second"}}, 0, Opt{Tile: 2})
	ctx := rasm.NewContext(grid)
	t.Cleanup(ctx.Free)
	ctx.SetScale(2)
	ctx.Configure(300, 200)
	ctx.Layout()

	r := GridTileRect(grid, 1)
	require.Equal(t, 2*ctx.RD.Unit(), r.W())
	grid.Press(&rasm.InputEvent{X: r.Xmax - 1, Y: r.Ymax - 1})
	require.Equal(t, 1, int(grid.Value))
}

func TestItems(t *testing.T) {
	root := column.New(column.Opt{})
	ctx := coretest.Bind(root)

	grid := New([]GridItem{{Label: "x"}}, 0, Opt{})
	root.Add(grid)
	SetGridViewItems(grid, []GridItem{{Label: "p"}, {Label: "q"}})

	got := Items(grid)
	require.Len(t, got, 2)
	require.Equal(t, "p", got[0].Label)
	require.Equal(t, "q", got[1].Label)

	_ = ctx
}

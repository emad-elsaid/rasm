// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image/color"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/frame"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestCanvas_SetBackgroundColor(t *testing.T) {
	c := &Canvas{BackgroundColor: color.NRGBA{255, 0, 0, 255}}
	root := rasm.Init(&frame.Frame{BackgroundColor: color.NRGBA{0, 255, 0, 255}, Content: []rasm.Widget{c}})
	root.SetChildLayout(c, frame.Item{Manager: frame.GeomPlace, Relwidth: 1, Relheight: 1})

	s := coretest.New(root, 16, 16)
	defer s.Close()

	require.Equal(t, uint32(0xff0000), s.Frame().Pixels()[0])
	c.SetBackgroundColor(color.NRGBA{R: 255})
	require.Equal(t, uint32(0x00ff00), s.Frame().Pixels()[0])
	root.SetBackgroundColor(color.NRGBA{0, 0, 255, 255})
	require.Equal(t, uint32(0x0000ff), s.Frame().Pixels()[0])
}

func TestCanvas_SetScrollX(t *testing.T) {
	c := rasm.Init(&Canvas{})
	c.SetScroll(8)
	c.SetScrollX(12)
	require.Equal(t, 8, c.Scroll)
	require.Equal(t, 12, c.ScrollX)
}

func TestCanvas_SetChildLayout(t *testing.T) {
	c := rasm.Init(&Canvas{})
	child := rasm.Init(&text.Text{String: "Note"})
	c.Add(child)

	item := frame.Item{Manager: frame.GeomPlace, X: 5, Y: 7, Width: 60, Height: 20}
	require.True(t, c.SetChildLayout(child, item))
	require.False(t, c.SetChildLayout(child, frame.Item{Manager: frame.GeomGrid}))

	rd := rasm.NewRenderer()
	rasm.Layout(c, rd, rasm.Tight(100, 100)).At(rd, 0, 0)
	require.Equal(t, rasm.R(5, 7, 60, 20), child.Box().LayoutRect)

	c.Remove(child)
	require.Equal(t, frame.Item{}, c.ChildLayout(child))
}

func TestCitemBBoxEx(t *testing.T) {
	rd := rasm.NewRenderer()

	var ci cItem

	citemAssign(&ci, &Item{
		ID: 1, Type: ItemLine, Coords: []float32{10, 10, 50, 10},
		Width: 2, Fill: color.NRGBA{0, 0, 0, 255},
	})

	tight, ok := citemBBoxEx(rd, &ci, true)
	require.True(t, ok)

	loose, ok := citemBBoxEx(rd, &ci, false)
	require.True(t, ok)
	require.Equal(t, [4]float32{7, 7, 53, 13}, tight) // max(width/2, 3)
	require.Equal(t, [4]float32{5, 5, 55, 15}, loose) // width + 3 margin
}

func TestCItem_ImageBox(t *testing.T) {
	pm := &gpu.Pixmap{W: 20, H: 10, Format: gpu.PixmapARGB, PX: make([]uint32, 200)}

	var ci cItem

	citemAssign(&ci, &Item{ID: 2, Type: ItemImage, Coords: []float32{100, 100}, Pixmap: pm})

	b, ok := ci.imageBox()
	require.True(t, ok)
	require.Equal(t, [4]float32{90, 95, 20, 10}, b) // centered on the point

	ci.it.Anchor = rasm.AnchorN | rasm.AnchorW
	b, ok = ci.imageBox()

	require.True(t, ok)
	require.Equal(t, [4]float32{100, 100, 20, 10}, b)

	// four coords: fitted into the box
	ci.it.Coords = []float32{10, 20, 50, 40}
	b, ok = ci.imageBox()
	require.True(t, ok)
	require.Equal(t, [4]float32{10, 20, 40, 20}, b)

	ci.it.Coords = []float32{50, 40, 10, 20}
	b, ok = ci.imageBox()
	require.True(t, ok)
	require.Equal(t, [4]float32{10, 20, 40, 20}, b)
}

func TestCitemSame(t *testing.T) {
	pm := &gpu.Pixmap{W: 4, H: 4, Format: gpu.PixmapARGB, PX: make([]uint32, 16)}
	it := &Item{
		ID: 1, Type: ItemImage, Coords: []float32{0, 0, 8, 8},
		Pixmap: pm, Fit: 1, Frame: 2, Fade: 0.5,
	}

	var ci cItem

	require.False(t, citemSame(&ci, it)) // an empty slot is never the same
	citemAssign(&ci, it)
	require.True(t, citemSame(&ci, it))

	// fit/frame/fade are part of an image's identity
	for _, mut := range []func(*Item){
		func(v *Item) { v.Fit = 0 },
		func(v *Item) { v.Frame = 3 },
		func(v *Item) { v.Fade = 1 },
		func(v *Item) { v.Coords = []float32{0, 0, 9, 8} },
		func(v *Item) { v.Hidden = 1 },
		func(v *Item) { v.Pixmap = &gpu.Pixmap{W: 4, H: 4} },
	} {
		v := *it
		mut(&v)
		require.False(t, citemSame(&ci, &v))
	}

	// Copied RGBA buffers always redraw.
	rgba := &Item{
		ID: 1, Type: ItemImage, Coords: []float32{0, 0, 8, 8},
		RGBA: make([]byte, 4*4*4), IW: 4, IH: 4,
	}
	citemAssign(&ci, rgba)
	require.False(t, citemSame(&ci, rgba))
}

func TestCanvas_PutItem(t *testing.T) {
	c := rasm.Init(&Canvas{BackgroundColor: color.NRGBA{0, 0, 0, 255}})
	c.SetEvents(true)
	c.SetHitItems(true)

	ctx := rasm.NewContext(c)

	defer ctx.Free()

	r := gpu.NewRaster(100, 100)
	render := func() {
		_, err := ctx.Render(r, 100, 100, false)
		require.NoError(t, err)
	}

	it := &Item{
		Type: ItemImage, Coords: []float32{10, 10, 20, 20},
		ClipOn: 1, Clip: [4]float32{10, 10, 5, 10},
		Pixmap: &gpu.Pixmap{W: 1, H: 1, Format: gpu.PixmapARGB, PX: []uint32{0xffff0000}},
	}
	c.PutItem(0, it)
	render()
	require.Equal(t, uint32(0xff0000), r.Pixels()[12*100+12])
	require.Zero(t, r.Pixels()[12*100+15])
	require.Same(t, &c.Base, c.Hit(12, 12))
	require.Nil(t, c.Hit(15, 12))

	c.PutItem(0, it)
	require.False(t, ctx.NeedsRender())

	it.Pixmap.PX[0] = 0xff00ff00
	it.Frame++
	c.PutItem(0, it)
	require.True(t, ctx.NeedsRender())
	render()
	require.Equal(t, uint32(0x00ff00), r.Pixels()[12*100+12])

	it.Coords[0], it.Coords[2] = 40, 50
	it.ClipOn = 0
	it.Pixmap = nil
	it.RGBA, it.IW, it.IH = []byte{0, 0, 255, 128}, 1, 1
	c.PutItem(0, it)

	it.RGBA[2] = 0

	render()
	require.Zero(t, r.Pixels()[12*100+12])
	require.Equal(t, uint32(0x000080), r.Pixels()[12*100+42])
	c.PutItem(0, it)
	require.True(t, ctx.NeedsRender())
}

func TestCanvasFind(t *testing.T) {
	rd := rasm.NewRenderer()

	c := rasm.Init(&Canvas{})

	w, _ := rasm.Layout(c, rd, rasm.Loose(0)).Preferred()
	require.InDelta(t, 10*rd.LayoutUnit(), w, 0.0001)

	c.SetItem(&Item{ID: 1, Type: ItemRect, Coords: []float32{0, 0, 10, 10}})
	c.SetItem(&Item{ID: 2, Type: ItemOval, Coords: []float32{5, 5, 15, 15}})
	require.Equal(t, 2, c.Count())

	// replace by id, not a third item
	c.SetItem(&Item{ID: 1, Type: ItemRect, Coords: []float32{0, 0, 12, 12}})
	require.Equal(t, 2, c.Count())

	d := &c.data
	require.Equal(t, 0, canvasFind(d, 1))

	c.Raise(1, true)
	require.Equal(t, 1, canvasFind(d, 1))
	require.Equal(t, 0, canvasFind(d, 2))
	c.Raise(1, false)
	require.Equal(t, 0, canvasFind(d, 1))

	c.Delete(2)
	require.Equal(t, 1, c.Count())
	require.Equal(t, -1, canvasFind(d, 2))

	c.PutItem(1, &Item{ID: 3, Type: ItemRect, Coords: []float32{1, 1, 2, 2}})
	require.Equal(t, 2, c.Count())
	c.Truncate(1)
	require.Equal(t, 1, c.Count())
	c.Delete(-1)
	require.Zero(t, c.Count())
}

func TestCanvas_Hit(t *testing.T) {
	c := rasm.Init(&Canvas{})
	c.SetEvents(true)

	rd := rasm.RendererOf(c)
	rasm.Layout(c, rd, rasm.Tight(100, 100)).At(rd, 0, 0)
	c.SetHitItems(true)
	c.SetItem(&Item{
		ID: 1, Type: ItemRect, Coords: []float32{10, 10, 40, 40},
		Fill: color.NRGBA{255, 0, 0, 255},
	})
	require.Same(t, c.BaseWidget(), c.Hit(20, 20))
	require.Nil(t, c.Hit(60, 60))

	// Hidden items and items excluded from hit testing let the pointer through.
	c.SetItem(&Item{
		ID: 1, Type: ItemRect, Coords: []float32{10, 10, 40, 40},
		Fill: color.NRGBA{255, 0, 0, 255}, NoHit: 1,
	})
	require.Nil(t, c.Hit(20, 20))

	// without hititems the canvas takes the pointer everywhere
	c.SetHitItems(false)
	require.Same(t, c.BaseWidget(), c.Hit(60, 60))
}

func TestPixmapFromRGBA(t *testing.T) {
	// Rounding 128/255 gives 1; truncation would give 0.
	pm := pixmapFromRGBA([]byte{128, 0, 0, 1}, 1, 1)
	require.NotNil(t, pm)
	require.Equal(t, uint32(0x01010000), pm.PX[0])

	opaque := pixmapFromRGBA([]byte{10, 20, 30, 255}, 1, 1)
	require.Equal(t, uint32(0xFF0A141E), opaque.PX[0])
}

func TestCanvas_Delete(t *testing.T) {
	c := rasm.Init(&Canvas{})
	c.SetItem(&Item{ID: 1, Type: ItemRect, Coords: []float32{0, 0, 10, 10}})
	c.SetItem(&Item{ID: 2, Type: ItemRect, Coords: []float32{0, 0, 10, 10}})

	d := &c.data
	backing := d.items[:2:2]
	require.NotNil(t, backing[0].it.Coords)
	c.Delete(-1)

	require.Zero(t, c.Count())

	for _, it := range backing {
		require.Nil(t, it.it.Coords)
		require.Nil(t, it.img)
	}
}

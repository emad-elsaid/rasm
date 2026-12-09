// Tests for the frame geometry managers, radio and canvas item math.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/stretchr/testify/require"
)

func geomNode(t *testing.T, manager, side, reqw, reqh int) *Node {
	t.Helper()
	n := NewNode("label")
	SetGeomManager(n, manager)
	if side >= 0 {
		GeomSet(n, "side", float64(side))
	}
	if reqw > 0 {
		GeomSet(n, "reqwidth", float64(reqw))
	}
	if reqh > 0 {
		GeomSet(n, "reqheight", float64(reqh))
	}
	return n
}

func TestFramePackMeasureAndArrange(t *testing.T) {
	regionSetup(t)
	f := NewNode("frame")
	a := geomNode(t, GeomPack, 0, 40, 10)
	b := geomNode(t, GeomPack, 0, 100, 30)
	GeomSet(a, "anchor", float64(AnchorW))
	GeomSet(b, "anchor", float64(AnchorW))
	f.Add(a)
	f.Add(b)

	w, h := Natural(f, testRD)
	require.Equal(t, 100, w)
	require.Equal(t, 40, h)

	f.X, f.Y, f.W, f.H = 0, 0, 200, 100
	testRD.frameArrange(f)
	require.Equal(t, R(0, 0, 40, 10), R(a.X, a.Y, a.W, a.H))
	require.Equal(t, R(0, 10, 100, 30), R(b.X, b.Y, b.W, b.H))
}

func TestFrameHeaderInsetsAndGrid(t *testing.T) {
	regionSetup(t)
	f := NewNode("frame")
	f.Text = "F"
	f.Padding = 5
	c := NewNode("label")
	SetGeomManager(c, GeomGrid)
	GeomSet(c, "row", 0)
	GeomSet(c, "column", 0)
	GeomSet(c, "reqwidth", 20)
	GeomSet(c, "reqheight", 10)
	f.Add(c)

	_, h := Natural(f, testRD)
	l, top, r, b := frameInsets(f)
	require.Equal(t, 5, l)
	require.Equal(t, 5+frameHeaderH(f), top)
	require.Equal(t, 5, r)
	require.Equal(t, 5, b)
	require.Equal(t, 10+top+b, h)
	require.Equal(t, iround(1.25*float32(Unit())), frameHeaderH(f))

	f.X, f.Y, f.W, f.H = 0, 0, 120, h
	testRD.frameArrange(f)
	require.Equal(t, R(l, top, 20, 10), R(c.X, c.Y, c.W, c.H))
}

func TestFrameGridWeights(t *testing.T) {
	regionSetup(t)
	f := NewNode("frame")
	a := geomNode(t, GeomGrid, -1, 10, 10)
	b := geomNode(t, GeomGrid, -1, 10, 10)
	GeomSet(a, "column", 0)
	GeomSet(b, "column", 1)
	GeomSet(a, "sticky", float64(AnchorW|AnchorE))
	GeomSet(b, "sticky", float64(AnchorW|AnchorE))
	f.Add(a)
	f.Add(b)
	FrameGridWeight(f, 1, 0, 1, 0)
	FrameGridWeight(f, 1, 1, 1, 0)

	require.Equal(t, 20, func() int { w, _ := Natural(f, testRD); return w }())
	f.X, f.Y, f.W, f.H = 0, 0, 200, 20
	testRD.frameArrange(f)
	require.Equal(t, R(0, 0, 100, 10), R(a.X, a.Y, a.W, a.H))
	require.Equal(t, R(100, 0, 100, 10), R(b.X, b.Y, b.W, b.H))
}

func TestFramePlace(t *testing.T) {
	regionSetup(t)
	f := NewNode("frame")
	c := NewNode("label")
	SetGeomManager(c, GeomPlace)
	GeomSet(c, "relx", 0.5)
	GeomSet(c, "rely", 0.5)
	GeomSet(c, "anchor", float64(AnchorN|AnchorW)) // the point sits at the anchor
	f.Add(c)
	f.X, f.Y, f.W, f.H = 0, 0, 200, 100
	testRD.frameArrange(f)
	cw, ch := Natural(c, testRD)
	require.Equal(t, R(100, 50, cw, ch), R(c.X, c.Y, c.W, c.H))
}

func TestRadioSelection(t *testing.T) {
	regionSetup(t)
	r := NewNode("radio")
	r.Label = "Pick"
	w, h := Natural(r, testRD)
	require.Equal(t, Unit()+int(testRD.TextWidth(r.Label, false))+Pad(), w)
	require.Equal(t, Unit(), h)
	require.Zero(t, r.Value)

	require.Equal(t, 1, radioPress(r, &InputEvent{}))
	require.InDelta(t, 1.0, r.Value, 0)
	text, ok := radioToText(r)
	require.True(t, ok)
	require.Equal(t, "1", text)
	// a radio only ever turns itself on
	radioPress(r, &InputEvent{})
	require.InDelta(t, 1.0, r.Value, 0)
}

func TestCanvasItemLineBBox(t *testing.T) {
	var ci cItem
	citemAssign(&ci, &CanvasItem{ID: 1, Type: ItemLine, Coords: []float32{10, 10, 50, 10},
		Width: 2, Fill: [4]float32{0, 0, 0, 1}})
	var tight, loose [4]float32
	require.True(t, testRD.citemBBoxEx(&ci, &tight, true))
	require.True(t, testRD.citemBBoxEx(&ci, &loose, false))
	require.Equal(t, [4]float32{7, 7, 53, 13}, tight) // max(width/2, 3)
	require.Equal(t, [4]float32{5, 5, 55, 15}, loose) // width + 3 margin
}

func TestCanvasImageBoxAnchor(t *testing.T) {
	pm := &gpu.Pixmap{W: 20, H: 10, Format: gpu.PixmapARGB, PX: make([]uint32, 200)}
	var ci cItem
	citemAssign(&ci, &CanvasItem{ID: 2, Type: ItemImage, Coords: []float32{100, 100}, Pixmap: pm})
	var b [4]float32
	require.True(t, citemImageBox(&ci, &b))
	require.Equal(t, [4]float32{90, 95, 20, 10}, b) // centered on the point
	ci.it.Anchor = AnchorN | AnchorW
	require.True(t, citemImageBox(&ci, &b))
	require.Equal(t, [4]float32{100, 100, 20, 10}, b)

	// four coords: fitted into the box
	ci.it.Coords = []float32{10, 20, 50, 40}
	require.True(t, citemImageBox(&ci, &b))
	require.Equal(t, [4]float32{10, 20, 40, 20}, b)
	ci.it.Coords = []float32{50, 40, 10, 20}
	require.True(t, citemImageBox(&ci, &b))
	require.Equal(t, [4]float32{10, 20, 40, 20}, b)
}

func TestCanvasCItemSameImages(t *testing.T) {
	pm := &gpu.Pixmap{W: 4, H: 4, Format: gpu.PixmapARGB, PX: make([]uint32, 16)}
	it := &CanvasItem{ID: 1, Type: ItemImage, Coords: []float32{0, 0, 8, 8},
		Pixmap: pm, Fit: 1, Frame: 2, Fade: 0.5}
	var ci cItem
	require.False(t, citemSame(&ci, it)) // an empty slot is never the same
	citemAssign(&ci, it)
	require.True(t, citemSame(&ci, it))

	// fit/frame/fade are part of an image's identity
	for _, mut := range []func(*CanvasItem){
		func(v *CanvasItem) { v.Fit = 0 },
		func(v *CanvasItem) { v.Frame = 3 },
		func(v *CanvasItem) { v.Fade = 1 },
		func(v *CanvasItem) { v.Coords = []float32{0, 0, 9, 8} },
		func(v *CanvasItem) { v.Hidden = 1 },
		func(v *CanvasItem) { v.Pixmap = &gpu.Pixmap{W: 4, H: 4} },
	} {
		v := *it
		mut(&v)
		require.False(t, citemSame(&ci, &v))
	}

	// copied RGBA buffers always redraw, as the C's rgba buffers do
	rgba := &CanvasItem{ID: 1, Type: ItemImage, Coords: []float32{0, 0, 8, 8},
		RGBA: make([]byte, 4*4*4), IW: 4, IH: 4}
	citemAssign(&ci, rgba)
	require.False(t, citemSame(&ci, rgba))

	// effects and passes move every frame
	eff := &CanvasItem{ID: 1, Type: ItemEffect, Coords: []float32{0, 0, 8, 8}}
	citemAssign(&ci, eff)
	require.False(t, citemSame(&ci, eff))
}

func TestCanvasDisplayList(t *testing.T) {
	regionSetup(t)
	c := NewNode("canvas")
	require.Equal(t, 10*Unit(), func() int { w, _ := Natural(c, testRD); return w }())

	CanvasSetItem(c, &CanvasItem{ID: 1, Type: ItemRect, Coords: []float32{0, 0, 10, 10}})
	CanvasSetItem(c, &CanvasItem{ID: 2, Type: ItemOval, Coords: []float32{5, 5, 15, 15}})
	require.Equal(t, 2, CanvasCount(c))

	// replace by id, not a third item
	CanvasSetItem(c, &CanvasItem{ID: 1, Type: ItemRect, Coords: []float32{0, 0, 12, 12}})
	require.Equal(t, 2, CanvasCount(c))
	d := canvasOf(c)
	require.Equal(t, 0, canvasFind(d, 1))

	CanvasRaise(c, 1, true)
	require.Equal(t, 1, canvasFind(d, 1))
	require.Equal(t, 0, canvasFind(d, 2))
	CanvasRaise(c, 1, false)
	require.Equal(t, 0, canvasFind(d, 1))

	CanvasDelete(c, 2)
	require.Equal(t, 1, CanvasCount(c))
	require.Equal(t, -1, canvasFind(d, 2))

	CanvasPutItem(c, 1, &CanvasItem{ID: 3, Type: ItemRect, Coords: []float32{1, 1, 2, 2}})
	require.Equal(t, 2, CanvasCount(c))
	CanvasTruncate(c, 1)
	require.Equal(t, 1, CanvasCount(c))
	CanvasDelete(c, -1)
	require.Zero(t, CanvasCount(c))
}

func TestCanvasHitItems(t *testing.T) {
	regionSetup(t)
	c := NewNode("canvas")
	c.Flags |= NFEvents
	c.X, c.Y, c.W, c.H = 0, 0, 100, 100
	setPropNum(c, "hititems", 1)
	CanvasSetItem(c, &CanvasItem{ID: 1, Type: ItemRect, Coords: []float32{10, 10, 40, 40},
		Fill: [4]float32{1, 0, 0, 1}})
	require.Equal(t, c, canvasHit(c, 20, 20))
	require.Nil(t, canvasHit(c, 60, 60))

	// a hidden or no_hit item lets the pointer through
	CanvasSetItem(c, &CanvasItem{ID: 1, Type: ItemRect, Coords: []float32{10, 10, 40, 40},
		Fill: [4]float32{1, 0, 0, 1}, NoHit: 1})
	require.Nil(t, canvasHit(c, 20, 20))

	// without hititems the canvas takes the pointer everywhere
	setPropNum(c, "hititems", 0)
	require.Equal(t, c, canvasHit(c, 60, 60))
}

func TestCanvasImagePremultiplyRounds(t *testing.T) {
	// imb_premultiply_rgba: 128*1+128 = 256, +1 >> 8 = 1 (truncating would give 0)
	pm := pixmapFromRGBA([]byte{128, 0, 0, 1}, 1, 1)
	require.NotNil(t, pm)
	require.Equal(t, uint32(0x01010000), pm.PX[0])

	opaque := pixmapFromRGBA([]byte{10, 20, 30, 255}, 1, 1)
	require.Equal(t, uint32(0xFF0A141E), opaque.PX[0])
}

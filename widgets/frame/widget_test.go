// SPDX-License-Identifier: GPL-3.0-or-later

package frame

import (
	"math"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/stretchr/testify/require"
)

func geomNode(t *testing.T, manager, side, reqw, reqh int) *label.Label {
	t.Helper()

	n := label.New("", label.Opt{})
	n.SetGeometry(rasm.Geom{Manager: manager, Side: max(0, side), Reqw: reqw, Reqh: reqh})

	return n
}

func TestFrame_Arrange(t *testing.T) {
	t.Run("SparseGrid", func(t *testing.T) {
		rd := rasm.NewRenderer()
		a := geomNode(t, rasm.GeomGrid, 0, 10, 10)
		b := geomNode(t, rasm.GeomGrid, 0, 10, 10)

		a.Geom.Column, a.Geom.Row = 63, 63
		b.Geom.Column, b.Geom.Row = math.MaxInt, 64
		b.Geom.Sticky = rasm.AnchorW | rasm.AnchorE | rasm.AnchorN | rasm.AnchorS

		f := New(a, b)
		f.SetGridWeight(1, 64, 0, 5)
		f.SetGridWeight(1, math.MaxInt, 1, 20)
		f.SetGridWeight(0, 64, 1, 15)

		w, h := f.Measure(rd)
		require.Equal(t, 35, w)
		require.Equal(t, 25, h)

		f.W, f.H = 100, 60
		f.Arrange(rd)

		require.Equal(t, rasm.R(15, 10, 85, 50), rasm.R(b.X, b.Y, b.W, b.H))

		a.Geom.Columnspan = math.MaxInt
		a.Geom.Sticky = rasm.AnchorW | rasm.AnchorE

		f.Arrange(rd)
		require.Equal(t, 100, a.W)
	})

	t.Run("FramePackMeasureAndArrange", func(t *testing.T) {
		rd := rasm.NewRenderer()

		rasm.SetScale(1)
		rasm.MeasureReset()

		a := geomNode(t, rasm.GeomPack, 0, 40, 10)
		b := geomNode(t, rasm.GeomPack, 0, 100, 30)

		a.Geom.Anchor = rasm.AnchorW
		b.Geom.Anchor = rasm.AnchorW

		f := New(a, b)

		w, h := rasm.Natural(f, rd)
		require.Equal(t, 100, w)
		require.Equal(t, 40, h)

		f.X, f.Y, f.W, f.H = 0, 0, 200, 100
		f.Arrange(rd)
		require.Equal(t, rasm.R(0, 0, 40, 10), rasm.R(a.X, a.Y, a.W, a.H))
		require.Equal(t, rasm.R(0, 10, 100, 30), rasm.R(b.X, b.Y, b.W, b.H))
	})

	t.Run("FramePlace", func(t *testing.T) {
		rd := rasm.NewRenderer()

		rasm.SetScale(1)
		rasm.MeasureReset()

		f := New()
		c := label.New("", label.Opt{})
		c.SetGeometry(rasm.Geom{Manager: rasm.GeomPlace, Relx: 0.5, Rely: 0.5, Anchor: rasm.AnchorN | rasm.AnchorW})
		f.Add(c)

		f.X, f.Y, f.W, f.H = 0, 0, 200, 100
		f.Arrange(rd)

		cw, ch := rasm.Natural(c, rd)
		require.Equal(t, rasm.R(100, 50, cw, ch), rasm.R(c.X, c.Y, c.W, c.H))
	})
}

func TestFrameHeaderH(t *testing.T) {
	rd := rasm.NewRenderer()

	rasm.SetScale(1)
	rasm.MeasureReset()

	f := New()

	f.Text = "F"
	f.Padding = 5

	c := label.New("", label.Opt{})
	c.SetGeometry(rasm.Geom{Manager: rasm.GeomGrid, Reqw: 20, Reqh: 10})
	f.Add(c)

	_, h := rasm.Natural(f, rd)
	l, top, r, b := frameInsets(f)
	require.Equal(t, 5, l)
	require.Equal(t, 5+frameHeaderH(f), top)
	require.Equal(t, 5, r)
	require.Equal(t, 5, b)
	require.Equal(t, 10+top+b, h)
	require.Equal(t, rasm.IRound(1.25*float32(rasm.Unit())), frameHeaderH(f))

	f.X, f.Y, f.W, f.H = 0, 0, 120, h
	f.Arrange(rd)
	require.Equal(t, rasm.R(l, top, 20, 10), rasm.R(c.X, c.Y, c.W, c.H))
}

func TestFrame_SetGridWeight(t *testing.T) {
	rd := rasm.NewRenderer()

	rasm.SetScale(1)
	rasm.MeasureReset()

	f := New()
	a := geomNode(t, rasm.GeomGrid, -1, 10, 10)

	b := geomNode(t, rasm.GeomGrid, -1, 10, 10)

	a.Geom.Column = 0
	b.Geom.Column = 1
	a.Geom.Sticky = rasm.AnchorW | rasm.AnchorE
	b.Geom.Sticky = rasm.AnchorW | rasm.AnchorE

	f.Add(a)
	f.Add(b)
	f.SetGridWeight(1, 0, 1, 0)
	f.SetGridWeight(1, 1, 1, 0)

	require.Equal(t, 20, func() int {
		w, _ := rasm.Natural(f, rd)

		return w
	}())

	f.X, f.Y, f.W, f.H = 0, 0, 200, 20
	f.Arrange(rd)
	require.Equal(t, rasm.R(0, 0, 100, 10), rasm.R(a.X, a.Y, a.W, a.H))
	require.Equal(t, rasm.R(100, 0, 100, 10), rasm.R(b.X, b.Y, b.W, b.H))
}

func TestFrame_Hit(t *testing.T) {
	f := New()

	f.W, f.H = 100, 100

	back := geomNode(t, rasm.GeomPlace, 0, 30, 30)

	front := geomNode(t, rasm.GeomPlace, 0, 30, 30)
	for _, child := range []*label.Label{back, front} {
		child.SetEvents(true)
		f.Add(child)
	}

	f.Arrange(rasm.NewRenderer())
	require.Same(t, front.BaseWidget(), f.Hit(5, 5))
	front.SetGeometry(rasm.Geom{})
	require.Same(t, back.BaseWidget(), f.Hit(5, 5))
	back.SetVisible(false)
	require.Nil(t, f.Hit(5, 5))
}

func TestDistribute(t *testing.T) {
	var w [6]float32

	w[0], w[1], w[5] = 1, 1, 6 // column 5 doesn't exist

	sizes := []int{0, 0}
	distribute(sizes, w[:], 10)
	require.Equal(t, []int{5, 5}, sizes)
}

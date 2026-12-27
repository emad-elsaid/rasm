// SPDX-License-Identifier: GPL-3.0-or-later

package button

import (
	"image"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/theme"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/stretchr/testify/require"
)

func TestButton_Click(t *testing.T) {
	b := New("Run", Opt{})
	ctx := rasm.NewContext(b)

	defer ctx.Free()

	clicks := 0

	b.OnClick = func() { clicks++ }

	var events int

	ctx.Tap = func(e rasm.Event) {
		if e.EventKind() == rasm.BuiltinKind(rasm.EvClick) {
			events++
		}
	}

	require.Equal(t, 1, b.Press(&input.Event{}))
	// the release only clicks inside
	b.Release(&input.Event{Inside: false})
	require.Zero(t, clicks)
	b.Release(&input.Event{Inside: true})
	require.Equal(t, 1, clicks)
	require.Equal(t, 1, events)

	// Return clicks too
	b.Key(&input.Event{Keysym: "Return"})
	require.Equal(t, 2, clicks)
}

func TestButton_SetActiveDefault(t *testing.T) {
	rd := rasm.NewRenderer()
	b := New("Save", Opt{})
	require.Zero(t, rasm.StateOf(b)&(rasm.STNoEmboss|rasm.STActiveDefault))
	b.SetActiveDefault(true)
	require.NotZero(t, rasm.StateOf(&b.Base)&rasm.STActiveDefault)
	b.SetActiveDefault(false)
	require.Zero(t, rasm.StateOf(b)&rasm.STActiveDefault)

	icon := New("", Opt{Flat: true, Icon: icons.File()})
	require.NotZero(t, rasm.StateOf(icon)&rasm.STNoEmboss)
	require.NotZero(t, icon.Icon)

	w, h := rasm.Natural(icon, rd)
	require.InDelta(t, rd.Unit(), w, 0)
	require.InDelta(t, w, h, 0)
}

func TestButton_Measure(t *testing.T) {
	rd := rasm.NewRenderer()
	b := New("Hi", Opt{})
	w, h := rasm.Natural(b, rd)
	require.InDelta(t, rd.Unit(), h, 0)
	require.GreaterOrEqual(t, w, float32(3*rd.Unit()))

	empty := New("", Opt{})

	w, _ = rasm.Natural(empty, rd)
	require.InDelta(t, rd.Unit(), w, 0)
	empty.SetLabel("Accessible name")
	empty.SetText("Save changes")
	require.Greater(t, rasm.NaturalW(empty, rd), w)
	require.Equal(t, "Accessible name", empty.LabelValue())
	require.Equal(t, "Save changes", empty.DisplayText())
}

func TestButton_Draw(t *testing.T) {
	rd := rasm.NewRenderer()
	// a source that never decodes: the ref exists, the size does not
	paint := func(text string) []uint32 {
		n := New(text, Opt{})

		n.SetImageSourceFS(nil, "/nonexistent/button.png", rasm.FitContain)

		r := coretest.Frame(rd, 80, 24)

		rasm.Arrange(n, 0, 0, 80, 24, rd)
		rasm.DrawTree(n, rd)
		require.Equal(t, text, n.DisplayText())

		return append([]uint32(nil), r.Pixels()...)
	}
	require.Equal(t, paint(""), paint("Label"), "upstream draws no label when an image ref is set")
}

func TestDrawBackground(t *testing.T) {
	r := gpu.NewRaster(60, 40)
	w := theme.WCol{Inner: [4]uint8{10, 20, 30, 255}, Outline: [4]uint8{50, 60, 70, 255}}
	rd := rasm.NewRenderer()
	rd.BeginFrame(r, r.Width(), r.Height())
	DrawBackground(rd, &w, image.Rect(10, 10, 50, 30), 0, rasm.CnrAll)
	// the inner shape fills the middle
	require.Equal(t, uint32(0x000A141E), coretest.Pixel(r, 30, 20))
	// and nothing paints outside the rect
	require.Zero(t, coretest.Pixel(r, 5, 5))
}

func TestNew(t *testing.T) {
	t.Run("ButtonClick", func(t *testing.T) {
		root := rasm.Init(&column.Column{})
		ctx := coretest.Bind(root)

		defer ctx.Free()

		clicks := 0
		btn := New("Run", Opt{Icon: icons.Play(), OnClick: func() { clicks++ }})
		root.Add(btn)
		require.Equal(t, "button", btn.Type())
		require.Equal(t, "Run", btn.DisplayText())
		require.Equal(t, icons.Play(), btn.Icon)

		rasm.Click(btn)
		require.Equal(t, 1, clicks)

		rasm.NodeKey(btn, &input.Event{Keysym: "Return"})
		require.Equal(t, 2, clicks)

		off := New("Off", Opt{Disabled: true, OnClick: func() { clicks++ }})
		root.Add(off)
		rasm.Click(off)
		rasm.NodeKey(off, &input.Event{Keysym: "Return"})
		require.Equal(t, 2, clicks)

		ib := New("", Opt{Icon: icons.Add(), Flat: true, OnClick: func() { clicks++ }})
		require.False(t, ib.Emboss)
		rasm.Click(ib)
		require.Equal(t, 3, clicks)
	})
}

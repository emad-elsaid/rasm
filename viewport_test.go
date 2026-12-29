// SPDX-License-Identifier: GPL-3.0-or-later

package rasm_test

import (
	"image"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/badge"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/frame"
	"github.com/emad-elsaid/rasm/widgets/progress"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/zoomview"
	"github.com/stretchr/testify/require"
)

type viewportRow struct {
	rasm.Base
	rasm.Container

	measures, arranges int
	absolute, reflow   bool
}

type viewportLeaf struct {
	rasm.Base

	height   float32
	measures int
	reset    *viewportLeaf
}

func (w *viewportLeaf) Layout(_ *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	w.measures++

	return 100, w.height
}

func (w *viewportLeaf) Placed(*rasm.Renderer) {
	if w.reset != nil {
		w.reset.height = 85
		w.reset.ResetMeasurement()

		w.reset = nil
	}
}

func TestContext_ScrollViewport(t *testing.T) {
	t.Run("a discarded width probe preserves scroll translation", func(t *testing.T) {
		root, rows := newViewportTable(8)
		s := coretest.New(root, 320, 180)

		defer s.Close()

		s.Frame()

		before := rows[0].arranges
		rasm.Layout(rows[0], s.Ctx.RD, rasm.Loose(120))
		require.Equal(t, 1, s.ScrollPx(10, 70, 0, -10, 0))
		s.Frame()
		require.Equal(t, -10, rows[0].Box().Y)
		require.Equal(t, before, rows[0].arranges)
	})

	t.Run("coalesced pixel and wheel input match a full layout", func(t *testing.T) {
		root, rows := newViewportTable(24)
		header := rasm.Init(&text.Text{String: "Fixed"})
		header.SetGeometry(rasm.Geom{Reqh: 25})
		header.SetEvents(true)

		s := coretest.New(root, 320, 180)
		t.Cleanup(s.Close)
		s.Ctx.SetHeader(header)

		r := s.Frame()
		require.True(t, s.Ctx.TakeFocus(rows[1]))

		var configured []int

		s.Ctx.Tap = func(event rasm.Event) {
			if e, ok := event.(rasm.ConfigureEvent); ok {
				configured = append(configured, e.N.Box().Y)
			}
		}

		for _, wheel := range []bool{false, true} {
			configured = nil

			before := rows[0].arranges
			start := root.Box().Y

			if wheel {
				require.Equal(t, 1, s.Wheel(10, 70, -1, 0))
			} else {
				require.Equal(t, 1, s.ScrollPx(10, 70, 0, -17, 0))
				require.Equal(t, 1, s.ScrollPx(10, 70, 0, -28, 0))
			}

			require.Equal(t, start, root.Box().Y)
			require.Empty(t, configured)

			n, err := s.Ctx.Render(r, 320, 180, false)
			require.NoError(t, err)
			require.Positive(t, n)
			require.Less(t, root.Box().Y, start)
			require.Equal(t, before, rows[0].arranges)

			require.Same(t, &rows[1].Base, s.Focus())
			require.Same(t, &header.Base, s.Ctx.HitAt(10, 24))
			require.Same(t, &rows[(25-root.Box().Y)/44].Base, s.Ctx.HitAt(10, 25))
			require.Len(t, configured, len(rows))

			for i, row := range rows {
				require.Equal(t, root.Box().Y+44*i, configured[i])
				require.Equal(t, configured[i], row.Box().Y)
			}

			placed := viewportBounds(&root.Base)

			s.Ctx.MeasureReset()

			full := s.Frame()

			require.Equal(t, placed, viewportBounds(&root.Base))
			require.Equal(t, full.Pixels(), r.Pixels())
		}
	})

	t.Run("absolute placement runs on every move", func(t *testing.T) {
		root, rows := newViewportTable(8)

		rows[0].absolute = true

		s := coretest.New(root, 320, 180)
		t.Cleanup(s.Close)
		s.Frame()
		require.Equal(t, 1, s.ScrollPx(10, 70, 0, -10, 0))
		s.Frame()
		require.Equal(t, -10, rows[0].Box().Y)
		require.Zero(t, rows[0].ChildBase(0).Box().Y)
	})

	t.Run("placement cannot consume a pending measurement reset", func(t *testing.T) {
		row := &viewportLeaf{height: 40}
		last := &viewportLeaf{height: 150}
		trigger := &viewportLeaf{reset: row}
		rasm.InitBase(row)
		rasm.InitBase(last)
		rasm.InitBase(trigger)

		panel := rasm.Init(&frame.Frame{Content: []rasm.Widget{trigger}})
		panel.SetGeometry(rasm.Geom{Reqh: 100})
		panel.SetChildLayout(trigger, frame.Item{Manager: frame.GeomPlace, Relwidth: 1, Relheight: 1})

		root := &flex.Flex{Direction: flex.Column, Spacing: flex.NoGap, Content: []rasm.Widget{panel, row, last}}
		s := coretest.New(root, 320, 180)
		t.Cleanup(s.Close)
		s.Frame()
		require.Equal(t, 1, row.measures)
		require.Equal(t, 40, row.Box().H)

		rasm.Layout(row, s.Ctx.RD, rasm.Loose(140))
		require.Equal(t, 1, s.ScrollPx(10, 70, 0, -10, 0))
		s.Ctx.Layout()
		require.Equal(t, 3, row.measures)
		require.Equal(t, 85, row.Box().H)
		require.Equal(t, 175, last.Box().Y)
	})

	t.Run("resolver reads the new origin", func(t *testing.T) {
		table, _ := newViewportTable(8)
		root := &flex.Flex{
			Direction: flex.Column,
			Content:   []rasm.Widget{table},
			Resolve: func(_ *rasm.Renderer, _, child, _ *rasm.Base, item flex.Item) flex.Item {
				item.Margin.Top = float32(-child.Parent().Box().Y)

				return item
			},
		}
		s := coretest.New(root, 320, 180)
		t.Cleanup(s.Close)
		s.Frame()
		require.Equal(t, 1, s.ScrollPx(10, 70, 0, -10, 0))
		s.Frame()
		require.Equal(t, -10, root.Box().Y)
		require.Zero(t, table.Box().Y)
	})

	t.Run("configure callback changes the next row", func(t *testing.T) {
		root, rows := newViewportTable(8)
		s := coretest.New(root, 320, 180)
		t.Cleanup(s.Close)
		s.Frame()

		rows[0].On = func(event rasm.Event) {
			if _, ok := event.(rasm.ConfigureEvent); ok {
				rows[1].SetGeometry(rasm.Geom{Reqh: 50})
			}
		}

		require.Equal(t, 1, s.ScrollPx(10, 70, 0, -10, 0))
		s.Frame()
		require.Equal(t, 84, rows[2].Box().Y)
		require.False(t, s.Ctx.LayoutDirty)
	})

	for _, change := range []string{"relayout", "reflow", "reset", "resize", "scale", "clip", "zoom", "header"} {
		t.Run(change, func(t *testing.T) {
			root, rows := newViewportTable(8)
			row := rows[1]

			switch change {
			case "clip":
				row.SetGeometry(rasm.Geom{HasClip: true, Clip: image.Rect(0, 60, 200, 80)})
			case "zoom":
				root.Add(&zoomview.ZoomView{Content: &text.Text{String: "Scaled"}, Scale: 1.5})
			}

			s := coretest.New(root, 320, 180)
			t.Cleanup(s.Close)

			if change == "header" {
				s.Ctx.SetHeader(&text.Text{String: "Fixed"})
			}

			s.Frame()

			before := row.arranges

			require.Equal(t, 1, s.ScrollPx(10, 70, 0, -10, 0))

			switch change {
			case "relayout":
				row.SetGeometry(rasm.Geom{Reqh: 65})
			case "reflow":
				row.reflow = true
				row.Reflow()
			case "reset":
				row.ResetMeasurement()
			case "resize":
				s.Resize(320, 200)
			case "scale":
				s.Ctx.SetScale(1.25)
			case "header":
				s.Ctx.SetHeader(nil)
			}

			r := s.Frame()

			require.Greater(t, row.arranges, before)
			require.False(t, s.Ctx.LayoutDirty)

			placed := viewportBounds(&root.Base)

			s.Ctx.MeasureReset()
			require.Equal(t, r.Pixels(), s.Frame().Pixels())
			require.Equal(t, placed, viewportBounds(&root.Base))
		})
	}
}

func newViewportTable(count int) (*flex.Flex, []*viewportRow) {
	root := rasm.Init(&flex.Flex{Direction: flex.Column, Spacing: flex.NoGap})
	rows := make([]*viewportRow, count)

	for i := range rows {
		line := &flex.Flex{AlignItems: flex.Center, Spacing: flex.NoGap, Content: []rasm.Widget{
			&text.Text{String: "Order"}, &badge.Badge{String: "Paid"},
			&progress.Progress{Factor: float64(i%10) / 10},
		}}
		panel := rasm.Init(&frame.Frame{Content: []rasm.Widget{line}})
		panel.SetChildLayout(line, frame.Item{Manager: frame.GeomPlace, Relwidth: 1, Relheight: 1})

		row := &viewportRow{}
		rasm.InitBase(row, row.Component())
		row.Add(panel)
		row.SetEvents(true)
		root.Add(row)

		rows[i] = row
	}

	return root, rows
}

func (r *viewportRow) Layout(rd *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	r.measures++

	return 300, 44
}

func (r *viewportRow) Placed(rd *rasm.Renderer) {
	r.arrange(rd)
}

func viewportBounds(n *rasm.Base) []rasm.Rect {
	out := make([]rasm.Rect, 1, n.ChildCount()+1)

	out[0] = n.Box().LayoutRect

	for _, child := range n.ChildBases() {
		out = append(out, viewportBounds(child)...)
	}

	return out
}

func (r *viewportRow) arrange(rd *rasm.Renderer) {
	r.arranges++

	y := r.Box().Y

	if r.absolute {
		y = max(0, y)
	} else {
		rasm.AllowScrollTranslation(r)
	}

	rasm.Layout(r.ChildBase(0), rd, rasm.Tight(float32(r.Box().W), 44)).At(rd, 0, float32(y))

	if r.reflow {
		r.reflow = false
		r.Reflow()
	}
}

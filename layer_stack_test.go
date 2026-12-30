// SPDX-License-Identifier: GPL-3.0-or-later

package rasm_test

import (
	"slices"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/stretchr/testify/require"
)

type layerProbe struct {
	rasm.Base

	destroy  func()
	place    func()
	wheel    int
	keys     int
	ups      int
	releases int
}

func (p *layerProbe) Destroy() {
	if p.destroy != nil {
		p.destroy()
	}
}

func (p *layerProbe) Key(*input.Event) int {
	p.keys++

	return 1
}

func (p *layerProbe) KeyUp(*input.Event) int {
	p.ups++

	return 1
}

func (p *layerProbe) Release(*input.Event) int {
	p.releases++

	return 1
}

func (p *layerProbe) Placed(*rasm.Renderer) {
	if p.place != nil {
		p.place()
	}
}

func (p *layerProbe) Wheel(*input.Event) int {
	p.wheel++

	return 1
}

func TestLayerStack_Add(t *testing.T) {
	t.Run("a popup cannot dismiss its own anchor during registration", func(t *testing.T) {
		root, hover, popup := newFrameProbe(), newFrameProbe(), newFrameProbe()

		ctx := rasm.NewContext(root)
		defer ctx.Free()

		require.True(t, ctx.Layers.AddPassiveAt(hover, rasm.LayerHover, root))
		require.False(t, ctx.Layers.AddAt(popup, rasm.LayerPopup, hover))
		require.Zero(t, popup.frees)
		require.Same(t, &hover.Base, ctx.HoverLayer())

		ctx.Popups.Open(popup, hover, nil)
		require.Zero(t, ctx.Popups.Len())
		require.Zero(t, popup.frees)
		require.True(t, ctx.Layers.AddAt(popup, rasm.LayerPopup, root))
		require.Nil(t, ctx.HoverLayer())
	})

	t.Run("anchored app layers detach for reuse when the anchor leaves", func(t *testing.T) {
		root := newFrameProbe()

		ctx := rasm.NewContext(root)
		defer ctx.Free()

		panel, notice := newFrameProbe(), newFrameProbe()
		require.True(t, ctx.Layers.AddAt(panel, rasm.AfterRoot, root))
		require.True(t, ctx.Layers.AddPassiveAt(notice, rasm.AfterHover, panel))
		require.Same(t, &panel.Base, notice.Parent())
		require.False(t, ctx.Layers.SetPosition(panel, rasm.AfterHover))

		require.True(t, ctx.Layers.Remove(root))
		require.Nil(t, panel.Parent())
		require.Nil(t, notice.Parent())
		require.Zero(t, ctx.Layers.Len(rasm.AfterHover))
		require.True(t, ctx.Layers.Add(notice))
	})

	t.Run("popup peers use shared ordering without crossing their anchor", func(t *testing.T) {
		root := newFrameProbe()

		ctx := rasm.NewContext(root)
		defer ctx.Free()

		a, b, child := newFrameProbe(), newFrameProbe(), newFrameProbe()
		require.True(t, ctx.Layers.AddAt(a, rasm.LayerPopup, root))
		require.True(t, ctx.Layers.AddAt(b, rasm.LayerPopup, root))

		var seen []*rasm.Base

		for node, pos := range ctx.Layers.All {
			if pos == rasm.LayerPopup {
				seen = append(seen, node)
				if node == &a.Base {
					require.True(t, ctx.Layers.Raise(a))
				}
			}
		}

		require.Len(t, seen, 2)
		require.Same(t, &b.Base, seen[1])
		require.Same(t, &a.Base, ctx.Popups.At(1))
		require.True(t, ctx.Layers.Lower(a))
		require.Same(t, &a.Base, ctx.Popups.At(0))

		require.True(t, ctx.Layers.AddAt(child, rasm.LayerPopup, b))
		require.False(t, ctx.Layers.Raise(b))
		require.False(t, ctx.Layers.Lower(child))
	})

	t.Run("a departing anchor cannot acquire new layers", func(t *testing.T) {
		root := newFrameProbe()

		ctx := rasm.NewContext(root)
		defer ctx.Free()

		hint := newFrameProbe()
		popup := &layerProbe{destroy: func() {
			require.False(t, ctx.Layers.AddPassiveAt(hint, rasm.LayerHover, root))
		}}
		ctx.Popups.Open(rasm.InitBase(popup), root, nil)
		require.True(t, ctx.Layers.Remove(root))
		require.Nil(t, ctx.HoverLayer())
		require.Nil(t, hint.Parent())
	})

	t.Run("traversal retains peers when a callback moves the current layer", func(t *testing.T) {
		ctx := rasm.NewContext(nil)
		defer ctx.Free()

		a, b, c := newFrameProbe(), newFrameProbe(), newFrameProbe()
		require.True(t, ctx.Layers.Add(a))
		require.True(t, ctx.Layers.Add(b))
		require.True(t, ctx.Layers.Add(c))

		var seen []*rasm.Base

		for node := range ctx.Layers.All {
			seen = append(seen, node)
			if node == &a.Base {
				require.True(t, ctx.Layers.Raise(a))
			}
		}

		require.Len(t, seen, 3)
		require.Same(t, &a.Base, seen[0])
		require.Same(t, &b.Base, seen[1])
		require.Same(t, &c.Base, seen[2])
	})

	t.Run("one registry for window roles and app widgets", func(t *testing.T) {
		ctx := rasm.NewContext(nil)
		defer ctx.Free()

		root, header, app := newFrameProbe(), newFrameProbe(), newFrameProbe()
		touch, popup, hover := newFrameProbe(), newFrameProbe(), newFrameProbe()

		require.True(t, ctx.Layers.AddAt(root, rasm.LayerRoot))
		require.True(t, ctx.Layers.AddAt(header, rasm.LayerHeader))
		require.True(t, ctx.Layers.AddAt(app, rasm.AfterHeader))
		require.False(t, ctx.Layers.AddAt(newFrameProbe(), rasm.LayerHeader))
		require.Same(t, &root.Base, ctx.Root())
		require.Same(t, &header.Base, ctx.Header())
		ctx.Configure(160, 90)

		ctx.Focus = &root.Base
		require.True(t, ctx.Layers.AddAt(touch, rasm.LayerTouch, root))
		ctx.Layout()
		require.Equal(t, 160, touch.W)

		require.True(t, ctx.Layers.AddAt(popup, rasm.LayerPopup, touch))
		require.Same(t, &popup.Base, ctx.Popups.At(0))
		require.True(t, ctx.Layers.AddPassiveAt(hover, rasm.LayerHover, popup))
		require.Same(t, &hover.Base, ctx.HoverLayer())
		require.Equal(t, 40, hover.W)

		want := []*frameProbe{root, header, app, touch, popup, hover}

		var seen []*rasm.Base

		for node, pos := range ctx.Layers.All {
			got, index := ctx.Layers.Position(node)
			require.Equal(t, pos, got)
			require.Equal(t, 1, ctx.Layers.Len(pos))
			require.Same(t, node, ctx.Layers.At(pos, index))

			seen = append(seen, node)
		}

		require.Len(t, seen, len(want))

		for i, w := range want {
			require.Same(t, &w.Base, seen[i])
		}

		require.True(t, ctx.Layers.Remove(root))
		require.Nil(t, ctx.Root())
		require.Nil(t, ctx.HoverLayer())
		require.Zero(t, ctx.Popups.Len())
		require.Zero(t, ctx.Layers.Len(rasm.LayerTouch))
		require.True(t, ctx.Layers.Remove(header))
		require.Nil(t, ctx.Header())
		require.True(t, ctx.Layers.AddAt(header, rasm.LayerRoot))
		require.Same(t, &header.Base, ctx.Root())
	})

	t.Run("header changes during placement", func(t *testing.T) {
		ctx := rasm.NewContext(nil)
		defer ctx.Free()

		header := &viewportLeaf{height: 26}
		layer := &layerProbe{}

		layer.place = func() { ctx.SetHeader(rasm.InitBase(header)) }
		require.True(t, ctx.Layers.Add(rasm.InitBase(layer)))
		ctx.Configure(160, 70)
		require.Equal(t, 26, ctx.HeaderHeight())

		layer.place = header.Free
		layer.Relayout()
		ctx.Layout()
		require.Zero(t, ctx.HeaderHeight())
	})

	t.Run("keys follow raised layer without pointer movement", func(t *testing.T) {
		ctx := rasm.NewContext(nil)
		defer ctx.Free()

		a, b := &layerProbe{}, &layerProbe{}

		a.Meta.Flags, b.Meta.Flags = rasm.FlagInteractive, rasm.FlagInteractive
		require.True(t, ctx.Layers.Add(rasm.InitBase(a)))
		require.True(t, ctx.Layers.Add(rasm.InitBase(b)))
		ctx.Configure(160, 70)
		ctx.Motion(10, 10, 0)
		require.Same(t, &b.Base, ctx.Hover)

		require.True(t, ctx.Layers.Raise(a))
		ctx.Key("a", "a", 0)
		ctx.KeyRelease("a", 0)
		require.Equal(t, 1, a.keys)
		require.Zero(t, b.keys)
		require.Equal(t, 1, a.ups)
		require.Zero(t, b.ups)
	})

	t.Run("capture cannot sweep into a second layer", func(t *testing.T) {
		ctx := rasm.NewContext(nil)
		defer ctx.Free()

		left, right := &button.Button{String: "Left"}, &button.Button{String: "Right"}
		require.True(t, ctx.Layers.Add(left))
		require.True(t, ctx.Layers.Add(right))
		require.True(t, ctx.Layers.SetBounds(left, rasm.R(0, 0, 80, 40)))
		require.True(t, ctx.Layers.SetBounds(right, rasm.R(80, 0, 80, 40)))
		ctx.Configure(160, 40)

		ctx.Press(20, 10, 0)
		ctx.Motion(120, 10, 0)
		require.Same(t, &left.Base, ctx.Grab)
		require.Same(t, &right.Base, ctx.HitAt(120, 10))
		require.Nil(t, ctx.GrabHitAt(120, 10))
		ctx.Release(120, 10, 0)
	})

	t.Run("drag release does not select a covered menu", func(t *testing.T) {
		ctx := rasm.NewContext(newFrameProbe())
		defer ctx.Free()

		panel := &button.Button{String: "Drag"}
		require.True(t, ctx.Layers.AddAt(panel, rasm.AfterPopups))
		require.True(t, ctx.Layers.SetBounds(panel, rasm.R(0, 0, 70, 50)))
		ctx.Configure(160, 70)

		menu := &layerProbe{}
		ctx.Popups.Open(rasm.InitBase(menu), nil, nil)
		rasm.Arrange(menu, 0, 0, 100, 50, ctx.RD)
		ctx.Press(10, 10, 0)
		ctx.Motion(60, 10, 0)
		ctx.Release(60, 10, 0)
		require.Zero(t, menu.releases)

		ctx.Press(10, 10, 0)
		ctx.Motion(90, 10, 0)
		ctx.Release(90, 10, 0)
		require.Zero(t, menu.releases)
	})

	t.Run("only the menu anchor can drag to select", func(t *testing.T) {
		ctx := rasm.NewContext(nil)
		defer ctx.Free()

		a, b := &button.Button{String: "A"}, &button.Button{String: "B"}
		panel := rasm.Init(&column.Column{})
		require.True(t, panel.Add(a))
		require.True(t, panel.Add(b))
		require.True(t, ctx.Layers.AddAt(panel, rasm.AfterPopups))
		require.True(t, ctx.Layers.SetBounds(panel, rasm.R(0, 0, 70, 60)))
		ctx.Configure(160, 70)

		menu := &layerProbe{}
		ctx.Popups.Open(rasm.InitBase(menu), b, nil)
		rasm.Arrange(menu, 80, 0, 70, 60, ctx.RD)

		for i, anchor := range []*button.Button{a, b} {
			ctx.Press(10, anchor.Y+5, 0)
			require.Same(t, &anchor.Base, ctx.Grab)
			ctx.Motion(90, 10, 0)
			ctx.Release(90, 10, 0)
			require.Equal(t, i, menu.releases)
		}
	})

	t.Run("input follows position across popup and root", func(t *testing.T) {
		root := &button.Button{String: "Root"}

		ctx := rasm.NewContext(root)
		defer ctx.Free()

		var clicks int

		panel := &button.Button{String: "Panel", OnClick: func() { clicks++ }}
		require.True(t, ctx.Layers.AddAt(panel, rasm.BeforeRoot))
		ctx.Configure(240, 100)
		require.Same(t, &root.Base, ctx.HitAt(20, 10))
		require.True(t, ctx.Layers.SetPosition(panel, rasm.AfterPopups))

		popup := &button.Button{String: "Menu"}
		ctx.Popups.Open(popup, root, nil)
		rasm.Arrange(popup, 0, 0, 80, 40, ctx.RD)
		require.Same(t, &panel.Base, ctx.HitAt(20, 10))

		ctx.Press(160, 10, 0)
		ctx.Release(160, 10, 0)
		require.Equal(t, 1, clicks)

		require.True(t, ctx.Layers.SetPosition(panel, rasm.AfterTouch))
		require.Same(t, &popup.Base, ctx.HitAt(20, 10))
		require.True(t, ctx.Layers.Remove(popup))
		require.Zero(t, ctx.Popups.Len())
		require.Same(t, &panel.Base, ctx.HitAt(20, 10))
	})

	t.Run("placement registers another layer", func(t *testing.T) {
		ctx := rasm.NewContext(nil)
		defer ctx.Free()

		first, next := &layerProbe{}, newFrameProbe()

		first.place = func() {
			first.place = nil

			require.True(t, ctx.Layers.Add(next))
		}
		require.True(t, ctx.Layers.Add(rasm.InitBase(first)))
		ctx.Configure(160, 70)
		require.Equal(t, 160, next.W)
	})

	t.Run("wheel over noninteractive content", func(t *testing.T) {
		ctx := rasm.NewContext(nil)
		defer ctx.Free()

		panel := &layerProbe{}
		require.True(t, ctx.Layers.Add(rasm.InitBase(panel)))
		ctx.Configure(160, 70)
		ctx.Wheel(10, 10, 1, 0)
		require.Equal(t, 1, panel.wheel)
	})

	t.Run("focused layer is accessible", func(t *testing.T) {
		ctx := rasm.NewContext(nil)
		defer ctx.Free()

		panel := &button.Button{String: "Alert"}
		require.True(t, ctx.Layers.Add(panel))
		ctx.Configure(160, 70)
		require.True(t, ctx.TakeFocus(panel))
		a11y.SetWanted(ctx, true)

		nodes, focus := a11y.Tree(ctx, "")
		require.True(t, slices.ContainsFunc(nodes, func(n a11y.Node) bool {
			return n.ID == focus && n.Name == "Alert"
		}))
	})

	t.Run("lifted layer uses painted origin", func(t *testing.T) {
		ctx := rasm.NewContext(nil)
		defer ctx.Free()

		panel := &button.Button{String: "Drag"}
		require.True(t, ctx.Layers.Add(panel))
		require.True(t, ctx.Layers.SetBounds(panel, rasm.R(0, 0, 60, 30)))
		ctx.Configure(160, 70)

		ctx.Grab = &panel.Base
		ctx.SetDragOverlay(rasm.DragOverlay{Node: &panel.Base, X: 80})
		require.Nil(t, ctx.HitAt(10, 10))
		require.Same(t, &panel.Base, ctx.HitAt(90, 10))
	})

	t.Run("free repaints the exposed area", func(t *testing.T) {
		ctx := rasm.NewContext(nil)
		defer ctx.Free()

		panel := &button.Button{String: "Gone"}
		require.True(t, ctx.Layers.Add(panel))

		r := gpu.NewRaster(160, 70)
		_, err := ctx.Render(r, 160, 70, true)
		require.NoError(t, err)

		panel.Free()

		_, err = ctx.Render(r, 160, 70, false)
		require.NoError(t, err)

		partial := slices.Clone(r.Pixels())

		_, err = ctx.Render(r, 160, 70, true)
		require.NoError(t, err)
		require.True(t, slices.Equal(partial, r.Pixels()))
	})

	t.Run("independent roots resize and detach", func(t *testing.T) {
		ctx := rasm.NewContext(nil)
		defer ctx.Free()

		layer := newFrameProbe()
		layer.SetEvents(true)
		layer.SetViewEvents(true)

		var (
			widths []int
			views  int
		)

		rasm.On(layer, rasm.Handlers{
			Configure: func(_ rasm.Widget, w, _ int) { widths = append(widths, w) },
			View:      func(rasm.Widget) { views++ },
		})
		require.True(t, ctx.Layers.Add(layer))
		require.False(t, ctx.Layers.Add(layer))

		other := rasm.NewContext(nil)
		defer other.Free()

		require.False(t, other.Layers.Add(layer))

		r := gpu.NewRaster(120, 80)
		_, err := ctx.Render(r, 120, 80, false)
		require.NoError(t, err)
		require.Equal(t, [4]int{0, 0, 120, 80}, layer.drawN)
		require.Equal(t, 1, layer.frames)
		require.True(t, ctx.Layers.SetBounds(layer, rasm.R(4, 6, 40, 20)))

		_, err = ctx.Render(r, 120, 80, false)
		require.NoError(t, err)
		require.Equal(t, [4]int{4, 6, 40, 20}, layer.drawN)

		require.True(t, ctx.Layers.SetBounds(layer, rasm.Rect{}))
		ctx.Configure(160, 90)
		require.Equal(t, []int{120, 40, 160}, widths)
		require.Equal(t, 1, views)

		require.True(t, ctx.TakeFocus(layer))
		require.True(t, ctx.Layers.Remove(layer))
		require.Nil(t, ctx.Focus)
		require.Nil(t, layer.Ctx())
		require.Zero(t, layer.frees)
		require.False(t, ctx.Layers.Remove(layer))

		require.True(t, other.Layers.Add(layer))
		other.Free()
		require.Nil(t, layer.Ctx())
		require.Zero(t, layer.frees)
	})

	t.Run("stack order and passive input", func(t *testing.T) {
		root := rasm.Init(&button.Button{String: "Root"})
		ctx := rasm.NewContext(root)

		defer ctx.Free()

		var clicks int

		a := rasm.Init(&button.Button{String: "First"})
		b := rasm.Init(&button.Button{String: "Second", OnClick: func() { clicks++ }})
		hint := rasm.Init(&button.Button{String: "Passive"})

		require.False(t, ctx.Layers.Add(root))
		require.True(t, ctx.Layers.Add(a))
		require.True(t, ctx.Layers.Add(b))

		r := gpu.NewRaster(160, 60)
		_, err := ctx.Render(r, 160, 60, false)
		require.NoError(t, err)
		require.Same(t, &b.Base, ctx.HitAt(30, 20))

		before := slices.Clone(r.Pixels())

		require.True(t, ctx.Layers.Raise(a))

		_, err = ctx.Render(r, 160, 60, false)
		require.NoError(t, err)
		require.False(t, slices.Equal(before, r.Pixels()))
		require.Same(t, &a.Base, ctx.HitAt(30, 20))
		require.True(t, ctx.Layers.Lower(a))
		require.True(t, ctx.Layers.AddPassive(hint))

		_, err = ctx.Render(r, 160, 60, false)
		require.NoError(t, err)
		require.False(t, slices.Equal(before, r.Pixels()))
		require.Same(t, &b.Base, ctx.HitAt(30, 20))
		require.True(t, ctx.InspectAt(30, 20).IsWithin(&b.Base))
		require.True(t, ctx.Layers.Remove(hint))

		_, err = ctx.Render(r, 160, 60, false)
		require.NoError(t, err)
		require.True(t, slices.Equal(before, r.Pixels()))

		require.True(t, ctx.Layers.AddPassive(hint))
		ctx.Press(30, 20, 0)
		ctx.Release(30, 20, 0)
		require.Equal(t, 1, clicks)

		b.Free()
		require.False(t, ctx.Layers.Remove(b))
		require.Same(t, &a.Base, ctx.HitAt(30, 20))
	})

	t.Run("moving a layer repaints both bounds", func(t *testing.T) {
		ctx := rasm.NewContext(nil)
		defer ctx.Free()

		layer := &button.Button{String: "Move"}
		require.True(t, ctx.Layers.Add(layer))
		require.True(t, ctx.Layers.SetBounds(layer, rasm.R(4, 4, 70, 32)))

		r := gpu.NewRaster(320, 160)
		_, err := ctx.Render(r, 320, 160, false)
		require.NoError(t, err)
		require.True(t, ctx.Layers.SetBounds(layer, rasm.R(180, 90, 70, 32)))

		_, err = ctx.Render(r, 320, 160, false)
		require.NoError(t, err)
		require.Nil(t, ctx.HitAt(15, 15))
		require.Same(t, &layer.Base, ctx.HitAt(190, 100))

		partial := slices.Clone(r.Pixels())

		_, err = ctx.Render(r, 320, 160, true)
		require.NoError(t, err)
		require.True(t, slices.Equal(partial, r.Pixels()))
	})

	t.Run("callback removes a later layer", func(t *testing.T) {
		ctx := rasm.NewContext(nil)
		defer ctx.Free()

		a, b := newFrameProbe(), newFrameProbe()

		a.onFrame = func() { require.True(t, ctx.Layers.Remove(b)) }
		require.True(t, ctx.Layers.Add(a))
		require.True(t, ctx.Layers.Add(b))

		_, err := ctx.Render(gpu.NewRaster(120, 60), 120, 60, false)
		require.NoError(t, err)
		require.Zero(t, b.frames)
		require.Zero(t, b.draws)
	})
}

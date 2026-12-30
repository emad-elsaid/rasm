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

func TestLayerStack_Position(t *testing.T) {
	positions := []rasm.LayerPosition{
		rasm.BeforeRoot, rasm.LayerRoot, rasm.AfterRoot, rasm.LayerHeader,
		rasm.AfterHeader, rasm.LayerTouch, rasm.AfterTouch, rasm.LayerPopup,
		rasm.AfterPopups, rasm.LayerHover, rasm.AfterHover,
	}

	for _, pos := range positions {
		for _, passive := range []bool{false, true} {
			root, header, peer := newFrameProbe(), newFrameProbe(), newFrameProbe()
			ctx := rasm.NewContext(root)
			require.True(t, ctx.MountHeader(header, rasm.AfterRoot))

			inputMode := rasm.LayerInteractive
			if passive {
				inputMode = rasm.LayerPassive
			}
			require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: peer, Position: pos, Input: inputMode}))

			got, index := ctx.Layers.Position(peer)
			require.Equal(t, pos, got)
			var order []*rasm.Base

			for node := range ctx.Layers.All {
				order = append(order, node)
			}
			require.Same(t, &peer.Base, order[index])
			require.Same(t, &root.Base, ctx.Root())
			require.Same(t, &header.Base, ctx.Header())

			require.True(t, ctx.Layers.Remove(peer))
			require.Nil(t, peer.Ctx())
			require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: peer, Position: rasm.AfterHeader}))
			require.True(t, ctx.Layers.Remove(peer))
			require.False(t, ctx.Layers.Mount(rasm.Layer{Widget: peer, Position: rasm.LayerPosition(-1)}))
			ctx.Free()
		}
	}
}

func TestLayerStack_Mount(t *testing.T) {
	t.Run("external input policies", func(t *testing.T) {
		root := &button.Button{String: "Root"}
		ctx := rasm.NewContext(root)

		defer ctx.Free()

		blocker := rasm.InitBase(&layerProbe{})
		require.True(t, ctx.Layers.Mount(rasm.Layer{
			Widget: blocker, Position: rasm.AfterHover, Input: rasm.LayerBlock,
			Bounds: rasm.R(0, 0, 50, 50),
		}))
		ctx.Configure(100, 100)
		require.Nil(t, ctx.HitAt(10, 10))
		require.Same(t, &root.Base, ctx.HitAt(70, 10))
		require.True(t, ctx.Layers.Remove(blocker))

		grabber := &button.Button{String: "Grab"}
		require.True(t, ctx.Layers.Mount(rasm.Layer{
			Widget: grabber, Position: rasm.AfterHover, Input: rasm.LayerGrab,
			Bounds: rasm.R(0, 0, 50, 50),
		}))
		ctx.Layout()
		require.Same(t, &root.Base, ctx.HitAt(10, 10))
		ctx.Grab = &grabber.Base
		require.Same(t, &grabber.Base, ctx.GrabHitAt(10, 10))
		require.Nil(t, ctx.GrabHitAt(70, 10))
	})

	for _, departure := range []string{"remove", "anchor", "widget", "context"} {
		t.Run(departure, func(t *testing.T) {
			anchor := &button.Button{String: "Anchor"}
			w := &button.Button{String: "Layer"}
			ctx := rasm.NewContext(anchor)
			detached := 0
			places := 0

			require.True(t, ctx.Layers.Mount(rasm.Layer{
				Widget: w, Position: rasm.BeforeRoot, Anchor: anchor, Input: rasm.LayerPassive,
				Place: func(n *rasm.Base, rd *rasm.Renderer) {
					places++

					rasm.Arrange(n, float32(anchor.W/2), 5, 30, 20, rd)
				},
				OnDetach: func(n *rasm.Base) {
					detached++

					require.Same(t, &w.Base, n)

					_, index := ctx.Layers.Position(w)
					require.Equal(t, -1, index)
					require.Nil(t, n.Parent())
				},
			}))

			ctx.Configure(200, 100)
			require.Equal(t, 100, w.X)
			require.NotSame(t, &w.Base, ctx.HitAt(105, 10))

			first := places

			ctx.Configure(300, 100)
			require.Greater(t, places, first)
			require.Equal(t, 150, w.X)
			require.True(t, ctx.Layers.SetPosition(w, rasm.AfterHover))

			pos, index := ctx.Layers.Position(w)
			require.Equal(t, rasm.AfterHover, pos)
			require.GreaterOrEqual(t, index, 0)
			require.True(t, ctx.Layers.SetBounds(w, rasm.R(10, 15, 40, 25)))
			require.Equal(t, rasm.R(10, 15, 40, 25), ctx.Layers.Bounds(w))
			ctx.Layout()
			require.Equal(t, [4]int{10, 15, 40, 25}, [4]int{w.X, w.Y, w.W, w.H})
			require.True(t, ctx.Layers.SetBounds(w, rasm.Rect{}))
			ctx.Layout()
			require.Equal(t, 150, w.X)

			switch departure {
			case "remove":
				require.True(t, ctx.Layers.Remove(w))
			case "anchor":
				require.True(t, ctx.Layers.Remove(anchor))
			case "widget":
				w.Free()
			case "context":
				ctx.Free()
			}

			require.Equal(t, 1, detached)

			_, index = ctx.Layers.Position(w)
			require.Equal(t, -1, index)
			ctx.Free()
			require.Equal(t, 1, detached)
		})
	}

	t.Run("application group follows paint order independently of popups", func(t *testing.T) {
		root := newFrameProbe()
		ctx := rasm.NewContext(root)

		defer ctx.Free()

		var group rasm.LayerGroup

		a, b := newFrameProbe(), newFrameProbe()
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: a, Position: rasm.AfterRoot, Group: &group}))
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: b, Position: rasm.AfterHeader, Group: &group}))
		require.Same(t, &a.Base, ctx.Layers.GroupAt(&group, 0))
		require.Same(t, &b.Base, ctx.Layers.GroupAt(&group, 1))
		require.True(t, ctx.Layers.SetPosition(a, rasm.AfterHover))
		require.Same(t, &b.Base, ctx.Layers.GroupAt(&group, 0))
		require.Same(t, &a.Base, ctx.Layers.GroupAt(&group, 1))

		popup := newFrameProbe()
		ctx.Popups.Open(popup, root, nil)
		ctx.Popups.CloseAll()
		require.Same(t, &b.Base, ctx.Layers.GroupAt(&group, 0))
		require.Same(t, &a.Base, ctx.Layers.GroupAt(&group, 1))
	})

	t.Run("detach callbacks survive reentrant removal and remount", func(t *testing.T) {
		root := newFrameProbe()
		ctx := rasm.NewContext(root)

		defer ctx.Free()

		w := newFrameProbe()
		before, after := 0, 0

		require.True(t, ctx.Layers.Mount(rasm.Layer{
			Widget: w, Position: rasm.AfterRoot, Anchor: root,
			BeforeDetach: func(n *rasm.Base) {
				before++

				require.Same(t, &root.Base, n.Parent())
				ctx.Layers.Remove(w)
			},
			OnDetach: func(n *rasm.Base) {
				after++

				require.Nil(t, n.Parent())
				require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: w, Position: rasm.AfterHeader}))
			},
		}))
		require.True(t, ctx.Layers.Remove(w))

		require.Equal(t, 1, before)
		require.Equal(t, 1, after)

		_, index := ctx.Layers.Position(w)
		require.GreaterOrEqual(t, index, 0)
		require.True(t, ctx.Layers.Remove(w))
		require.Equal(t, 1, before)
		require.Equal(t, 1, after)
	})
}

func TestLayerStack_SetBounds(t *testing.T) {
	t.Run("moving a layer repaints both bounds", func(t *testing.T) {
		ctx := rasm.NewContext(nil)
		defer ctx.Free()

		layer := &button.Button{String: "Move"}
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: layer, Position: rasm.AfterHeader}))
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

	t.Run("keys follow the exposed root when the hovered layer moves", func(t *testing.T) {
		for _, childHover := range []bool{false, true} {
			t.Run(map[bool]string{false: "layer", true: "child"}[childHover], func(t *testing.T) {
				root := &layerProbe{}

				root.Meta.Flags = rasm.FlagInteractive

				ctx := rasm.NewContext(rasm.InitBase(root))

				defer ctx.Free()

				panel := rasm.Init(&column.Column{})
				child := &layerProbe{}

				child.Meta.Flags = rasm.FlagInteractive

				if childHover {
					require.True(t, panel.Add(rasm.InitBase(child)))
				} else {
					panel.SetEvents(true)
				}

				require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: panel, Position: rasm.AfterHeader}))
				require.True(t, ctx.Layers.SetBounds(panel, rasm.R(0, 0, 70, 50)))
				ctx.Configure(160, 70)
				ctx.Motion(10, 10, 0)

				if childHover {
					require.Same(t, &child.Base, ctx.Hover)
				} else {
					require.Same(t, &panel.Base, ctx.Hover)
				}

				require.True(t, ctx.Layers.SetBounds(panel, rasm.R(80, 0, 70, 50)))
				ctx.Layout()
				require.Same(t, &root.Base, ctx.HitAt(10, 10))
				ctx.Key("a", "a", 0)
				ctx.KeyRelease("a", 0)
				require.Equal(t, 1, root.keys)
				require.Equal(t, 1, root.ups)
				require.Zero(t, child.keys)
				require.Zero(t, child.ups)
			})
		}
	})
}

func TestLayerStack_Lower(t *testing.T) {
	t.Run("capture respects the boundary between header and body", func(t *testing.T) {
		header, body := &button.Button{String: "Header"}, &button.Button{String: "Body"}
		ctx := rasm.NewContext(body)

		defer ctx.Free()

		ctx.SetHeader(header)
		ctx.Configure(160, 100)
		ctx.Press(10, 5, 0)
		require.Same(t, &header.Base, ctx.Grab)
		ctx.Motion(10, body.Y+5, 0)
		require.Same(t, &body.Base, ctx.HitAt(10, body.Y+5))
		require.Nil(t, ctx.GrabHitAt(10, body.Y+5))
		ctx.Release(10, body.Y+5, 0)
	})

	t.Run("a popup cannot dismiss its own anchor during registration", func(t *testing.T) {
		root, hover, popup := newFrameProbe(), newFrameProbe(), newFrameProbe()

		ctx := rasm.NewContext(root)
		defer ctx.Free()

		require.True(t, ctx.MountHover(hover, rasm.LayerHover, root))
		require.False(t, ctx.Popups.AddAt(popup, rasm.LayerPopup, hover))
		require.Zero(t, popup.frees)
		require.Same(t, &hover.Base, ctx.HoverLayer())

		ctx.Popups.Open(popup, hover, nil)
		require.Zero(t, ctx.Popups.Len())
		require.Zero(t, popup.frees)
		require.True(t, ctx.Popups.AddAt(popup, rasm.LayerPopup, root))
		require.Nil(t, ctx.HoverLayer())
	})

	t.Run("header changes during placement", func(t *testing.T) {
		ctx := rasm.NewContext(nil)
		defer ctx.Free()

		header := &viewportLeaf{height: 26}
		layer := &layerProbe{}

		layer.place = func() { ctx.SetHeader(rasm.InitBase(header)) }
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: rasm.InitBase(layer), Position: rasm.AfterHeader}))
		ctx.Configure(160, 70)
		require.Equal(t, 26, ctx.HeaderHeight())

		layer.place = header.Free
		layer.Relayout()
		ctx.Layout()
		require.Zero(t, ctx.HeaderHeight())
	})

	t.Run("keys retain hovered child when geometry changes within its layer", func(t *testing.T) {
		ctx := rasm.NewContext(nil)
		defer ctx.Free()

		panel := rasm.Init(&column.Column{})
		child := &layerProbe{}

		child.Meta.Flags = rasm.FlagInteractive
		require.True(t, panel.Add(rasm.InitBase(child)))
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: panel, Position: rasm.AfterHeader}))
		ctx.Configure(160, 70)
		ctx.Motion(10, 10, 0)
		require.Same(t, &child.Base, ctx.Hover)

		rasm.Arrange(child, 80, 0, 40, 30, ctx.RD)
		require.NotSame(t, &child.Base, ctx.HitAt(10, 10))
		ctx.Key("a", "a", 0)
		ctx.KeyRelease("a", 0)
		require.Equal(t, 1, child.keys)
		require.Equal(t, 1, child.ups)
	})

	t.Run("capture cannot sweep into a second layer", func(t *testing.T) {
		ctx := rasm.NewContext(nil)
		defer ctx.Free()

		left, right := &button.Button{String: "Left"}, &button.Button{String: "Right"}
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: left, Position: rasm.AfterHeader}))
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: right, Position: rasm.AfterHeader}))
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
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: panel, Position: rasm.AfterPopups}))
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
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: panel, Position: rasm.AfterPopups}))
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

	t.Run("placement registers another layer", func(t *testing.T) {
		ctx := rasm.NewContext(nil)
		defer ctx.Free()

		first, next := &layerProbe{}, newFrameProbe()

		first.place = func() {
			first.place = nil

			require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: next, Position: rasm.AfterHeader}))
		}
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: rasm.InitBase(first), Position: rasm.AfterHeader}))
		ctx.Configure(160, 70)
		require.Equal(t, 160, next.W)
	})

	t.Run("wheel over noninteractive content", func(t *testing.T) {
		ctx := rasm.NewContext(nil)
		defer ctx.Free()

		panel := &layerProbe{}
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: rasm.InitBase(panel), Position: rasm.AfterHeader}))
		ctx.Configure(160, 70)
		ctx.Wheel(10, 10, 1, 0)
		require.Equal(t, 1, panel.wheel)
	})

	t.Run("focused layer is accessible", func(t *testing.T) {
		ctx := rasm.NewContext(nil)
		defer ctx.Free()

		panel := &button.Button{String: "Alert"}
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: panel, Position: rasm.AfterHeader}))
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
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: panel, Position: rasm.AfterHeader}))
		require.True(t, ctx.Layers.SetBounds(panel, rasm.R(0, 0, 60, 30)))
		ctx.Configure(160, 70)

		ctx.Grab = &panel.Base
		ctx.SetDragOverlay(rasm.DragOverlay{Node: &panel.Base, X: 80})
		require.Nil(t, ctx.HitAt(10, 10))
		require.Same(t, &panel.Base, ctx.HitAt(90, 10))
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
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: layer, Position: rasm.AfterHeader}))
		require.False(t, ctx.Layers.Mount(rasm.Layer{Widget: layer, Position: rasm.AfterHeader}))

		other := rasm.NewContext(nil)
		defer other.Free()

		require.False(t, other.Layers.Mount(rasm.Layer{Widget: layer, Position: rasm.AfterHeader}))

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

		require.True(t, other.Layers.Mount(rasm.Layer{Widget: layer, Position: rasm.AfterHeader}))
		other.Free()
		require.Nil(t, layer.Ctx())
		require.Zero(t, layer.frees)
	})
}

func TestLayerStack_Raise(t *testing.T) {
	t.Run("keys follow raised layer without pointer movement", func(t *testing.T) {
		ctx := rasm.NewContext(nil)
		defer ctx.Free()

		a, b := &layerProbe{}, &layerProbe{}

		a.Meta.Flags, b.Meta.Flags = rasm.FlagInteractive, rasm.FlagInteractive
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: rasm.InitBase(a), Position: rasm.AfterHeader}))
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: rasm.InitBase(b), Position: rasm.AfterHeader}))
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

	t.Run("stack order and passive input", func(t *testing.T) {
		root := rasm.Init(&button.Button{String: "Root"})
		ctx := rasm.NewContext(root)

		defer ctx.Free()

		var clicks int

		a := rasm.Init(&button.Button{String: "First"})
		b := rasm.Init(&button.Button{String: "Second", OnClick: func() { clicks++ }})
		hint := rasm.Init(&button.Button{String: "Passive"})

		require.False(t, ctx.Layers.Mount(rasm.Layer{Widget: root, Position: rasm.AfterHeader}))
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: a, Position: rasm.AfterHeader}))
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: b, Position: rasm.AfterHeader}))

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
		require.True(t, ctx.Layers.Mount(rasm.Layer{
			Widget: hint, Position: rasm.AfterHeader, Input: rasm.LayerPassive,
		}))

		_, err = ctx.Render(r, 160, 60, false)
		require.NoError(t, err)
		require.False(t, slices.Equal(before, r.Pixels()))
		require.Same(t, &b.Base, ctx.HitAt(30, 20))
		require.True(t, ctx.InspectAt(30, 20).IsWithin(&b.Base))
		require.True(t, ctx.Layers.Remove(hint))

		_, err = ctx.Render(r, 160, 60, false)
		require.NoError(t, err)
		require.True(t, slices.Equal(before, r.Pixels()))

		require.True(t, ctx.Layers.Mount(rasm.Layer{
			Widget: hint, Position: rasm.AfterHeader, Input: rasm.LayerPassive,
		}))
		ctx.Press(30, 20, 0)
		ctx.Release(30, 20, 0)
		require.Equal(t, 1, clicks)

		b.Free()
		require.False(t, ctx.Layers.Remove(b))
		require.Same(t, &a.Base, ctx.HitAt(30, 20))
	})

	t.Run("popup peers use shared ordering without crossing their anchor", func(t *testing.T) {
		root := newFrameProbe()

		ctx := rasm.NewContext(root)
		defer ctx.Free()

		a, b, child := newFrameProbe(), newFrameProbe(), newFrameProbe()
		require.True(t, ctx.Popups.AddAt(a, rasm.LayerPopup, root))
		require.True(t, ctx.Popups.AddAt(b, rasm.LayerPopup, root))

		var seen []*rasm.Base

		for node, pos := range ctx.Layers.All {
			if pos != rasm.LayerPopup {
				continue
			}

			seen = append(seen, node)
			if node == &a.Base {
				require.True(t, ctx.Layers.Raise(a))
			}
		}

		require.Len(t, seen, 2)
		require.Same(t, &b.Base, seen[1])
		require.Same(t, &a.Base, ctx.Popups.At(1))
		require.True(t, ctx.Layers.Lower(a))
		require.Same(t, &a.Base, ctx.Popups.At(0))

		require.True(t, ctx.Popups.AddAt(child, rasm.LayerPopup, b))
		require.False(t, ctx.Layers.Raise(b))
		require.False(t, ctx.Layers.Lower(child))
	})
}

func TestLayerStack_SetPosition(t *testing.T) {
	t.Run("position-only layer history does not affect movement", func(t *testing.T) {
		for _, initial := range []rasm.LayerPosition{rasm.AfterRoot, rasm.AfterHeader} {
			func() {
				root := newFrameProbe()
				ctx := rasm.NewContext(root)

				defer ctx.Free()

				owner, child := newFrameProbe(), newFrameProbe()
				require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: owner, Position: rasm.AfterRoot, Anchor: root}))
				require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: child, Position: initial, Anchor: owner}))

				if initial != rasm.AfterHeader {
					require.True(t, ctx.Layers.SetPosition(child, rasm.AfterHeader))
				}

				require.True(t, ctx.Layers.SetPosition(child, rasm.BeforeRoot))
			}()
		}
	})

	t.Run("a submenu follows its moved parent", func(t *testing.T) {
		root := newFrameProbe()
		ctx := rasm.NewContext(root)

		defer ctx.Free()

		parent, child := &layerProbe{}, &layerProbe{}
		ctx.Popups.Open(rasm.InitBase(parent), root, nil)
		require.True(t, ctx.Layers.SetPosition(parent, rasm.AfterHover))
		ctx.Popups.Open(rasm.InitBase(child), parent, nil)
		require.Same(t, &child.Base, ctx.Popups.At(1))
		require.False(t, ctx.Layers.SetPosition(child, rasm.BeforeRoot))
		ctx.Key("", "Down", 0)
		require.Equal(t, 1, child.keys)
		require.Zero(t, parent.keys)

		require.True(t, ctx.Layers.Remove(child))
		require.Same(t, &parent.Base, ctx.Popups.At(0))
	})

	t.Run("moving a layer preserves its registration and bounds", func(t *testing.T) {
		root, header, panel := newFrameProbe(), newFrameProbe(), newFrameProbe()
		ctx := rasm.NewContext(root)

		defer ctx.Free()

		ctx.SetHeader(header)
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: panel, Position: rasm.AfterHeader}))
		require.True(t, ctx.Layers.SetPosition(root, rasm.AfterHover))
		require.True(t, ctx.Layers.SetPosition(panel, rasm.LayerHeader))
		require.True(t, ctx.Layers.Lower(panel))
		pos, panelIndex := ctx.Layers.Position(panel)
		_, headerIndex := ctx.Layers.Position(header)

		require.Equal(t, rasm.LayerHeader, pos)
		require.Less(t, panelIndex, headerIndex)
		require.Same(t, &root.Base, ctx.Root())
		require.Same(t, &header.Base, ctx.Header())
		require.False(t, ctx.MountRoot(newFrameProbe(), rasm.LayerRoot))

		require.True(t, ctx.Layers.SetBounds(root, rasm.R(4, 0, 60, 16)))
		require.True(t, ctx.Layers.SetBounds(header, rasm.R(4, 20, 60, 16)))
		require.True(t, ctx.Layers.SetBounds(panel, rasm.R(4, 40, 60, 16)))

		ctx.Configure(160, 90)

		for i, w := range []*frameProbe{root, header, panel} {
			require.Equal(t, [4]int{4, i * 20, 60, 16}, [4]int{w.X, w.Y, w.W, w.H})
			require.True(t, ctx.Layers.SetBounds(w, rasm.Rect{}))
		}

		ctx.Layout()
		require.Equal(t, 24, ctx.HeaderHeight())
		require.Equal(t, 24, root.Y)
		require.Equal(t, 90, panel.H)
		ctx.SetHeader(nil)
		require.Nil(t, header.Ctx())
		require.Same(t, ctx, panel.Ctx())
	})

	t.Run("overlay lifecycle follows registration when peers share a position", func(t *testing.T) {
		root, touch, menu := newFrameProbe(), newFrameProbe(), newFrameProbe()
		hint, panel := newFrameProbe(), newFrameProbe()
		ctx := rasm.NewContext(root)

		defer ctx.Free()

		ctx.Focus = &root.Base
		require.True(t, ctx.MountTouch(touch, rasm.LayerTouch, root))
		ctx.Popups.Open(menu, touch, nil)
		require.True(t, ctx.MountHover(hint, rasm.LayerHover, menu))
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: panel, Position: rasm.AfterRoot, Anchor: root}))
		require.True(t, ctx.Layers.SetPosition(menu, rasm.AfterTouch))

		for i, w := range []*frameProbe{touch, menu, hint, panel} {
			require.True(t, ctx.Layers.SetPosition(w, rasm.LayerPopup))
			require.True(t, ctx.Layers.SetBounds(w, rasm.R(float32(i*30), 4, 20, 16)))
		}

		ctx.Configure(160, 90)
		for _, w := range []*frameProbe{touch, menu, hint, panel} {
			pos, index := ctx.Layers.Position(w)
			require.Equal(t, rasm.LayerPopup, pos)
			require.GreaterOrEqual(t, index, 0)
		}
		require.Equal(t, 1, ctx.Popups.Len())
		require.Same(t, &menu.Base, ctx.Popups.At(0))
		require.Same(t, &hint.Base, ctx.HoverLayer())
		require.Equal(t, 60, hint.X)
		require.Equal(t, 30, menu.X)
		require.Equal(t, 20, touch.W)

		ctx.HideTouchOverlay()
		require.Equal(t, 1, touch.frees)
		require.Equal(t, 1, menu.frees)
		require.Equal(t, 1, hint.frees)
		require.True(t, ctx.Layers.Remove(panel))
		require.Zero(t, panel.frees)
	})

	t.Run("input follows position across popup and root", func(t *testing.T) {
		root := &button.Button{String: "Root"}

		ctx := rasm.NewContext(root)
		defer ctx.Free()

		var clicks int

		panel := &button.Button{String: "Panel", OnClick: func() { clicks++ }}
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: panel, Position: rasm.BeforeRoot}))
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
}

func TestLayerStack_All(t *testing.T) {
	t.Run("traversal retains moved peers and skips removed peers", func(t *testing.T) {
		ctx := rasm.NewContext(nil)
		defer ctx.Free()

		a, b, c, d := newFrameProbe(), newFrameProbe(), newFrameProbe(), newFrameProbe()
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: a, Position: rasm.AfterHeader}))
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: b, Position: rasm.AfterHeader}))
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: c, Position: rasm.AfterHeader}))
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: d, Position: rasm.AfterHeader}))

		var seen []*rasm.Base

		for node := range ctx.Layers.All {
			seen = append(seen, node)
			if node == &a.Base {
				require.True(t, ctx.Layers.SetPosition(d, rasm.AfterHover))
				require.True(t, ctx.Layers.Remove(c))
			}
		}

		require.Len(t, seen, 3)
		require.Same(t, &a.Base, seen[0])
		require.Same(t, &b.Base, seen[1])
		require.Same(t, &d.Base, seen[2])
	})

	t.Run("one registry for all layers", func(t *testing.T) {
		ctx := rasm.NewContext(nil)
		defer ctx.Free()

		root, header, app := newFrameProbe(), newFrameProbe(), newFrameProbe()
		touch, popup, hover := newFrameProbe(), newFrameProbe(), newFrameProbe()

		require.True(t, ctx.MountRoot(root, rasm.LayerRoot))
		require.True(t, ctx.MountHeader(header, rasm.LayerHeader))
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: app, Position: rasm.AfterHeader}))
		require.False(t, ctx.MountHeader(newFrameProbe(), rasm.LayerHeader))
		require.Same(t, &root.Base, ctx.Root())
		require.Same(t, &header.Base, ctx.Header())
		ctx.Configure(160, 90)

		ctx.Focus = &root.Base
		require.True(t, ctx.MountTouch(touch, rasm.LayerTouch, root))
		ctx.Layout()
		require.Equal(t, 160, touch.W)

		require.True(t, ctx.Popups.AddAt(popup, rasm.LayerPopup, touch))
		require.Same(t, &popup.Base, ctx.Popups.At(0))
		require.True(t, ctx.MountHover(hover, rasm.LayerHover, popup))
		require.Same(t, &hover.Base, ctx.HoverLayer())
		require.Equal(t, 40, hover.W)

		want := []*frameProbe{root, header, app, touch, popup, hover}

		var seen []*rasm.Base

		for node, pos := range ctx.Layers.All {
			got, index := ctx.Layers.Position(node)
			require.Equal(t, pos, got)
			require.Equal(t, len(seen), index)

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
		_, index := ctx.Layers.Position(touch)
		require.Equal(t, -1, index)
		require.True(t, ctx.Layers.Remove(header))
		require.Nil(t, ctx.Header())
		require.True(t, ctx.MountRoot(header, rasm.LayerRoot))
		require.Same(t, &header.Base, ctx.Root())
	})
}

func TestLayerStack_Remove(t *testing.T) {
	t.Run("anchored layers detach for reuse when the anchor leaves", func(t *testing.T) {
		root := newFrameProbe()

		ctx := rasm.NewContext(root)
		defer ctx.Free()

		panel, notice := newFrameProbe(), newFrameProbe()
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: panel, Position: rasm.AfterRoot, Anchor: root}))
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: notice, Position: rasm.AfterHover, Anchor: panel, Input: rasm.LayerPassive}))
		require.Same(t, &panel.Base, notice.Parent())
		require.False(t, ctx.Layers.SetPosition(panel, rasm.AfterHover))

		require.True(t, ctx.Layers.Remove(root))
		require.Nil(t, panel.Parent())
		require.Nil(t, notice.Parent())
		_, index := ctx.Layers.Position(notice)
		require.Equal(t, -1, index)
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: notice, Position: rasm.AfterHeader}))
	})

	t.Run("a departing anchor cannot acquire new layers", func(t *testing.T) {
		root := newFrameProbe()

		ctx := rasm.NewContext(root)
		defer ctx.Free()

		hint := newFrameProbe()
		popup := &layerProbe{destroy: func() {
			require.False(t, ctx.MountHover(hint, rasm.LayerHover, root))
		}}
		ctx.Popups.Open(rasm.InitBase(popup), root, nil)
		require.True(t, ctx.Layers.Remove(root))
		require.Nil(t, ctx.HoverLayer())
		require.Nil(t, hint.Parent())
	})

	t.Run("free repaints the exposed area", func(t *testing.T) {
		ctx := rasm.NewContext(nil)
		defer ctx.Free()

		panel := &button.Button{String: "Gone"}
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: panel, Position: rasm.AfterHeader}))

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

	t.Run("callback removes a later layer", func(t *testing.T) {
		ctx := rasm.NewContext(nil)
		defer ctx.Free()

		a, b := newFrameProbe(), newFrameProbe()

		a.onFrame = func() { require.True(t, ctx.Layers.Remove(b)) }
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: a, Position: rasm.AfterHeader}))
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: b, Position: rasm.AfterHeader}))

		_, err := ctx.Render(gpu.NewRaster(120, 60), 120, 60, false)
		require.NoError(t, err)
		require.Zero(t, b.frames)
		require.Zero(t, b.draws)
	})
}

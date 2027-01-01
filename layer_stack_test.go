// SPDX-License-Identifier: GPL-3.0-or-later

package rasm_test

import (
	"slices"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/stretchr/testify/require"
)

type layerProbe struct {
	rasm.Base

	destroy  func()
	place    func()
	keys     int
	ups      int
	releases int
	wheels   int
	gestures int
	drops    int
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
	p.wheels++

	return 1
}

func (p *layerProbe) Gesture(*input.Event, int, float32) int {
	p.gestures++

	return 0
}

func (p *layerProbe) DropFiles([]string) bool {
	p.drops++

	return false
}

func TestLayerStack_Position(t *testing.T) {
	positions := []rasm.LayerPosition{
		rasm.BeforeRoot, rasm.LayerRoot, rasm.AfterRoot, rasm.LayerHeader,
		rasm.AfterHeader, rasm.LayerTouch, rasm.AfterTouch, rasm.LayerPopup,
		rasm.AfterPopups, rasm.LayerHover, rasm.AfterHover,
	}
	root, header := newFrameProbe(), newFrameProbe()
	ctx := rasm.NewContext(root)

	defer ctx.Free()

	ctx.SetHeader(header)
	require.True(t, ctx.Layers.SetPosition(header, rasm.AfterRoot))

	for _, pos := range positions {
		for _, mode := range []rasm.LayerInput{rasm.LayerInteractive, rasm.LayerPassive} {
			peer := newFrameProbe()
			require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: peer, Position: pos, Input: mode}))

			got, index := ctx.Layers.Position(peer)
			require.Equal(t, pos, got)

			var order []*rasm.Base

			for node := range ctx.Layers.All {
				order = append(order, node)
			}

			require.Same(t, &peer.Base, order[index])
			require.True(t, ctx.Layers.Remove(peer))
			require.Nil(t, peer.Ctx())
			require.False(t, ctx.Layers.Mount(rasm.Layer{Widget: peer, Position: rasm.LayerPosition(-1)}))
		}
	}

	require.Same(t, &root.Base, ctx.Root())
	require.Same(t, &header.Base, ctx.Header())
}

func TestLayerStack_Mount(t *testing.T) {
	t.Run("anchored modal stops input bubbling", func(t *testing.T) {
		root := &layerProbe{}

		root.Meta.Flags = rasm.FlagInteractive | rasm.FlagExtraButtons

		s := coretest.New(rasm.InitBase(root), 160, 70)

		defer s.Close()

		panel := &button.Button{String: "Modal"}
		require.True(t, s.Ctx.Layers.Mount(rasm.Layer{
			Widget: panel, Anchor: root, Position: rasm.AfterHeader, Input: rasm.LayerModal,
		}))
		s.Frame()
		require.Same(t, &panel.Base, s.Ctx.HitAt(10, 10))
		s.Button(10, 10, 2, false, 0)
		require.Nil(t, s.Ctx.Grab)
		s.Button(10, 10, 2, true, 0)
		s.Magnify(10, 10, 1, 0)
		s.Rotate(10, 10, 1, 0)

		s.Ctx.DropFiles(10, 10, []string{"file"})

		require.Zero(t, root.gestures)
		require.Zero(t, root.drops)

		require.True(t, s.Ctx.Layers.Remove(panel))
		s.Frame()
		s.Button(10, 10, 2, false, 0)
		require.Same(t, &root.Base, s.Ctx.Grab)
		s.Button(10, 10, 2, true, 0)
		s.Magnify(10, 10, 1, 0)
		s.Rotate(10, 10, 1, 0)

		s.Ctx.DropFiles(10, 10, []string{"file"})

		require.Equal(t, 2, root.gestures)
		require.Equal(t, 1, root.drops)
	})

	t.Run("modal revalidates anchor after edit callback", func(t *testing.T) {
		field := &textfield.TextField{}
		s := coretest.New(field, 160, 70)

		defer s.Close()

		anchor := &button.Button{}
		require.True(t, s.Ctx.Layers.Mount(rasm.Layer{Widget: anchor, Position: rasm.AfterRoot}))
		s.Frame()
		s.Ctx.FocusNode(field)
		s.Ctx.Key("x", "x", 0)

		field.OnChange = func(string) { require.True(t, s.Ctx.Layers.Remove(anchor)) }

		require.False(t, s.Ctx.Layers.Mount(rasm.Layer{
			Widget: &button.Button{}, Anchor: anchor, Position: rasm.AfterHeader, Input: rasm.LayerModal,
		}))
		require.Nil(t, s.Ctx.Layers.Modal())
	})

	t.Run("invalid modal anchor preserves pending edit", func(t *testing.T) {
		field := &textfield.TextField{}
		s := coretest.New(field, 160, 70)

		defer s.Close()

		s.Frame()
		s.Ctx.FocusNode(field)
		s.Ctx.IME.Event(rasm.ImeCompositionStart, nil)
		s.Ctx.IME.Event(rasm.ImeComposition, &rasm.ImeEvent{Composite: "文"})
		require.False(t, s.Ctx.Layers.Mount(rasm.Layer{
			Widget: &button.Button{}, Anchor: &button.Button{}, Position: rasm.AfterHeader, Input: rasm.LayerModal,
		}))
		require.Same(t, &field.Base, s.Ctx.Focus)
		require.Empty(t, field.Text)
	})

	t.Run("focus rechecks modal after popup placement", func(t *testing.T) {
		root := &button.Button{}
		s := coretest.New(root, 160, 70)

		defer s.Close()

		popup := &popupProbe{}
		s.Ctx.Popups.Open(rasm.InitBase(popup), root, nil)
		s.Frame()

		popup.placement = func() *rasm.PopupPlacement {
			popup.placement = nil

			require.True(t, s.Ctx.Layers.Mount(rasm.Layer{
				Widget: &button.Button{}, Position: rasm.AfterHeader, Input: rasm.LayerModal,
			}))

			return &rasm.PopupPlacement{}
		}
		require.False(t, s.Ctx.TakeFocus(popup))
		require.Nil(t, s.Ctx.Focus)
	})

	for _, gesture := range []string{"pending tap", "touch release", "pointer release"} {
		t.Run(gesture, func(t *testing.T) {
			root := &button.Button{String: "Root"}
			s := coretest.New(root, 160, 70)

			defer s.Close()

			clicks := 0
			panel := &button.Button{String: "Modal", OnClick: func() { clicks++ }}
			mount := func() {
				require.True(t, s.Ctx.Layers.Mount(rasm.Layer{
					Widget: panel, Position: rasm.AfterHeader, Input: rasm.LayerModal,
				}))
			}

			root.OnClick = mount

			s.Frame()

			if gesture == "pointer release" {
				s.Click(10, 10, 0)
			} else {
				s.Touch(1, input.TouchDown, 10, 10, 0)

				if gesture == "pending tap" {
					mount()
					s.Frame()
				}

				s.Touch(1, input.TouchUp, 10, 10, 0)
			}

			s.Frame()
			require.Zero(t, clicks)
			s.Touch(2, input.TouchDown, 10, 10, 0)
			s.Touch(2, input.TouchUp, 10, 10, 0)
			require.Equal(t, 1, clicks)
			s.Click(10, 10, 0)
			require.Equal(t, 2, clicks)
		})
	}

	t.Run("edit callback mounts modal", func(t *testing.T) {
		field := &textfield.TextField{}
		ctx := rasm.NewContext(field)

		defer ctx.Free()

		_, err := ctx.Render(gpu.NewRaster(160, 70), 160, 70, false)
		require.NoError(t, err)
		ctx.FocusNode(field)
		ctx.Key("x", "x", 0)

		inner := rasm.InitBase(&layerProbe{})

		field.OnChange = func(string) {
			require.True(
				t,
				ctx.Layers.Mount(rasm.Layer{Widget: inner, Position: rasm.AfterHeader, Input: rasm.LayerModal}),
			)
		}

		outer := rasm.InitBase(&layerProbe{})
		require.False(
			t,
			ctx.Layers.Mount(rasm.Layer{Widget: outer, Position: rasm.AfterHeader, Input: rasm.LayerModal}),
		)
		require.Same(t, inner, ctx.Layers.Modal())
	})

	t.Run("modal commits pending composition", func(t *testing.T) {
		field := &textfield.TextField{}
		ctx := rasm.NewContext(field)

		defer ctx.Free()

		_, err := ctx.Render(gpu.NewRaster(160, 70), 160, 70, false)
		require.NoError(t, err)
		ctx.FocusNode(field)
		ctx.IME.Event(rasm.ImeCompositionStart, nil)
		ctx.IME.Event(rasm.ImeComposition, &rasm.ImeEvent{Composite: "文"})

		layer := rasm.InitBase(&layerProbe{})
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: layer, Position: rasm.AfterHeader, Input: rasm.LayerModal}))
		require.Equal(t, "文", field.Text)
	})

	t.Run("modal isolates keyboard", func(t *testing.T) {
		root := &layerProbe{}

		root.Meta.Flags = rasm.FlagInteractive

		ctx := rasm.NewContext(rasm.InitBase(root))

		defer ctx.Free()

		ctx.TakeFocus(root)

		layer := &layerProbe{}
		rasm.InitBase(layer)
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: layer, Position: rasm.AfterHeader, Input: rasm.LayerModal}))

		_, err := ctx.Render(gpu.NewRaster(160, 70), 160, 70, false)
		require.NoError(t, err)
		require.Same(t, &layer.Base, ctx.Layers.Modal())
		require.False(t, ctx.TakeFocus(root))
		ctx.Key("", "Escape", 0)
		ctx.KeyRelease("Escape", 0)
		require.Zero(t, root.keys)
		require.Equal(t, 1, layer.keys)
		require.Zero(t, root.ups)

		require.Equal(t, 1, layer.ups)

		require.True(t, ctx.Layers.Remove(layer))
		require.Nil(t, ctx.Layers.Modal())
		require.True(t, ctx.TakeFocus(root))
	})

	t.Run("modal permits its children and anchored popup", func(t *testing.T) {
		root := &button.Button{String: "Root"}
		ctx := rasm.NewContext(root)

		defer ctx.Free()

		panel := rasm.Init(&column.Column{})
		a, b := &button.Button{String: "A"}, &button.Button{String: "B"}
		require.True(t, panel.Add(a))
		require.True(t, panel.Add(b))

		a.Meta.Flags |= rasm.FlagTabStop
		b.Meta.Flags |= rasm.FlagTabStop

		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: panel, Position: rasm.AfterHeader, Input: rasm.LayerModal}))

		_, err := ctx.Render(gpu.NewRaster(160, 70), 160, 70, false)
		require.NoError(t, err)
		require.True(t, ctx.TakeFocus(a))
		ctx.Key("", "Tab", 0)
		require.Same(t, &b.Base, ctx.Focus)
		require.Same(t, &a.Base, ctx.HitAt(a.X+1, a.Y+1))

		popup := &popupProbe{placement: func() *rasm.PopupPlacement {
			return &rasm.PopupPlacement{CaptureKeys: true}
		}}
		ctx.Popups.Open(rasm.InitBase(popup), b, nil)
		ctx.Key("", "Down", 0)
		require.Equal(t, 1, popup.keys)
	})

	t.Run("modal dismisses focused noncapturing popup", func(t *testing.T) {
		ctx := rasm.NewContext(&button.Button{})
		defer ctx.Free()

		panel := rasm.Init(&column.Column{})
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: panel, Position: rasm.AfterHeader, Input: rasm.LayerModal}))

		popup := rasm.Init(&button.Button{String: "popup"})

		popup.Meta.Flags |= rasm.FlagTabStop
		ctx.Popups.Open(popup, panel, nil)

		_, err := ctx.Render(gpu.NewRaster(160, 70), 160, 70, false)
		require.NoError(t, err)
		require.True(t, ctx.TakeFocus(popup))
		ctx.Key("", "Escape", 0)
		require.Zero(t, ctx.Popups.Len())
	})

	t.Run("modal blocks old popup and global bindings", func(t *testing.T) {
		root := &layerProbe{}

		root.Meta.Flags = rasm.FlagInteractive

		ctx := rasm.NewContext(rasm.InitBase(root))

		defer ctx.Free()

		popup := &popupProbe{placement: func() *rasm.PopupPlacement {
			return &rasm.PopupPlacement{CaptureKeys: true}
		}}
		ctx.Popups.Open(rasm.InitBase(popup), root, nil)

		calls := 0

		ctx.Tap = func(e rasm.Event) {
			if raw, ok := e.(rasm.RawEvent); ok && raw.Kind == rasm.EvCall {
				calls++
			}
		}
		ctx.Bind("ctrl+s", "save")

		panel := rasm.Init(&column.Column{})
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: panel, Position: rasm.AfterHeader, Input: rasm.LayerModal}))

		_, err := ctx.Render(gpu.NewRaster(160, 70), 160, 70, false)
		require.NoError(t, err)
		ctx.Key("s", "s", input.Ctrl)
		ctx.Wheel(10, 10, 1, 0)
		require.Zero(t, popup.keys)
		require.Zero(t, root.keys)
		require.Zero(t, root.wheels)
		require.Zero(t, calls)
	})

	t.Run("reentrant header replacement", func(t *testing.T) {
		ctx := rasm.NewContext(nil)
		defer ctx.Free()

		old, second, third := newFrameProbe(), newFrameProbe(), newFrameProbe()
		ctx.SetHeader(old)

		host := &rasm.HostFuncs{}

		host.RequestFunc = func() {
			host.RequestFunc = nil

			ctx.SetHeader(third)
		}
		ctx.Host = host
		ctx.SetHeader(second)

		require.Same(t, &third.Base, ctx.Header())
		require.Nil(t, old.Ctx())
		require.Nil(t, second.Ctx())

		count := 0
		for range ctx.Layers.All {
			count++
		}

		require.Equal(t, 1, count)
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

		blocker := rasm.InitBase(&layerProbe{})
		require.True(t, ctx.Layers.Mount(rasm.Layer{
			Widget: blocker, Position: rasm.AfterHover, Input: rasm.LayerBlock,
			Bounds: rasm.R(80, 0, 70, 60),
		}))
		ctx.Layout()
		ctx.Press(10, b.Y+5, 0)
		require.Same(t, &b.Base, ctx.Grab)
		ctx.Motion(90, 10, 0)
		ctx.Release(90, 10, 0)
		require.Equal(t, 1, menu.releases)
	})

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
		require.Equal(t, 1, ctx.Wheel(10, 10, 1, 0))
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

	t.Run("placement and detach lifecycle", func(t *testing.T) {
		for _, departure := range []string{"remove", "anchor", "widget", "context"} {
			t.Run(departure, func(t *testing.T) {
				anchor, layer := newFrameProbe(), newFrameProbe()
				ctx := rasm.NewContext(anchor)

				defer ctx.Free()

				places, detached := 0, 0

				require.True(t, ctx.Layers.Mount(rasm.Layer{
					Widget: layer, Position: rasm.BeforeRoot, Anchor: anchor, Input: rasm.LayerPassive,
					Place: func(n *rasm.Base, rd *rasm.Renderer) {
						places++

						rasm.Arrange(n, float32(anchor.W/2), 5, 30, 20, rd)
					},
					OnDetach: func(n *rasm.Base) {
						detached++

						require.Nil(t, n.Parent())

						_, index := ctx.Layers.Position(n)
						require.Equal(t, -1, index)
					},
				}))
				ctx.Configure(200, 100)
				require.Equal(t, 100, layer.X)
				require.NotSame(t, &layer.Base, ctx.HitAt(105, 10))

				first := places

				ctx.Configure(300, 100)
				require.Greater(t, places, first)
				require.Equal(t, 150, layer.X)

				switch departure {
				case "remove":
					require.True(t, ctx.Layers.Remove(layer))
				case "anchor":
					require.True(t, ctx.Layers.Remove(anchor))
				case "widget":
					layer.Free()
				case "context":
					ctx.Free()
				}

				require.Equal(t, 1, detached)
				ctx.Free()
				require.Equal(t, 1, detached)
			})
		}
	})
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
	t.Run("builtins and application layers", func(t *testing.T) {
		root, header, panel := newFrameProbe(), newFrameProbe(), newFrameProbe()
		ctx := rasm.NewContext(root)

		defer ctx.Free()

		ctx.SetHeader(header)
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: panel, Position: rasm.AfterHeader}))

		for i, w := range []*frameProbe{root, header, panel} {
			require.True(t, ctx.Layers.SetBounds(w, rasm.R(4, float32(i*20), 60, 16)))
		}

		ctx.Configure(160, 90)

		for i, w := range []*frameProbe{root, header, panel} {
			require.Equal(t, [4]int{4, i * 20, 60, 16}, [4]int{w.X, w.Y, w.W, w.H})
			require.True(t, ctx.Layers.SetBounds(w, rasm.Rect{}))
		}

		ctx.Layout()
		require.Equal(t, 24, ctx.HeaderHeight())
		require.Equal(t, 24, root.Y)
		require.Equal(t, 90, panel.H)
	})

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

		check := func() {
			partial := slices.Clone(r.Pixels())

			_, err = ctx.Render(r, 320, 160, true)
			require.NoError(t, err)
			require.True(t, slices.Equal(partial, r.Pixels()))
		}
		check()
		layer.Free()

		_, err = ctx.Render(r, 320, 160, false)
		require.NoError(t, err)
		check()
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
	root := &button.Button{String: "Root"}
	ctx := rasm.NewContext(root)

	defer ctx.Free()

	clicks := 0
	a := &button.Button{String: "First"}
	b := &button.Button{String: "Second", OnClick: func() { clicks++ }}
	hint := &button.Button{String: "Passive"}

	require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: a, Position: rasm.AfterHeader}))
	require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: b, Position: rasm.AfterHeader}))

	r := gpu.NewRaster(160, 60)
	_, err := ctx.Render(r, 160, 60, false)
	require.NoError(t, err)

	before := slices.Clone(r.Pixels())

	require.True(t, ctx.Layers.Raise(a))

	_, err = ctx.Render(r, 160, 60, false)
	require.NoError(t, err)
	require.False(t, slices.Equal(before, r.Pixels()))
	require.Same(t, &a.Base, ctx.HitAt(30, 20))
	require.True(t, ctx.Layers.Lower(a))
	require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: hint, Position: rasm.AfterHeader, Input: rasm.LayerPassive}))

	ctx.Press(30, 20, 0)
	ctx.Release(30, 20, 0)
	require.Equal(t, 1, clicks)
	require.Same(t, &b.Base, ctx.HitAt(30, 20))
	b.Free()
	require.False(t, ctx.Layers.Remove(b))
	require.Same(t, &a.Base, ctx.HitAt(30, 20))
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
	t.Run("same position preserves peer order", func(t *testing.T) {
		ctx := rasm.NewContext(newFrameProbe())
		defer ctx.Free()

		a, b := newFrameProbe(), newFrameProbe()
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: a, Position: rasm.AfterRoot}))
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: b, Position: rasm.AfterRoot}))

		_, before := ctx.Layers.Position(a)
		require.True(t, ctx.Layers.SetPosition(a, rasm.AfterRoot))

		_, after := ctx.Layers.Position(a)
		require.Equal(t, before, after)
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

	t.Run("overlay lifecycle follows registration when peers share a position", func(t *testing.T) {
		root, touch, menu := newFrameProbe(), newFrameProbe(), newFrameProbe()
		hint, panel := newFrameProbe(), newFrameProbe()
		ctx := rasm.NewContext(root)

		defer ctx.Free()

		ctx.Focus = &root.Base
		root.overlay = touch

		require.True(t, ctx.ShowTouchOverlay())
		require.Same(t, &touch.Base, ctx.TouchLayer())
		require.True(t, ctx.Layers.SetPosition(ctx.TouchLayer(), rasm.AfterTouch))
		ctx.Popups.Open(menu, touch, nil)

		menu.hint = hint
		ctx.Hover = &menu.Base
		ctx.StartHover(true)
		require.Same(t, &hint.Base, ctx.HoverLayer())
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
	t.Run("copied stack has no entries after removal", func(t *testing.T) {
		layer := newFrameProbe()
		ctx := rasm.NewContext(layer)

		defer ctx.Free()

		copied := ctx.Layers
		require.True(t, ctx.Layers.Remove(layer))
		require.Nil(t, copied.GroupAt(nil, 0))

		_, index := copied.Position(layer)
		require.Equal(t, -1, index)

		for range copied.All {
			t.Fatal("copied stack returned an entry")
		}
	})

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
}

func TestLayerStack_Remove(t *testing.T) {
	t.Run("removing root frees its modal once even during reentry", func(t *testing.T) {
		root := newFrameProbe()
		ctx := rasm.NewContext(root)

		defer ctx.Free()

		frees := 0
		tool := &layerProbe{destroy: func() {
			frees++

			ctx.EndModal()
			ctx.Layers.Remove(root)
		}}
		ctx.BeginModal(rasm.InitBase(tool))
		require.Same(t, &tool.Base, ctx.Modal)
		ctx.TakeFocus(tool)

		ctx.Grab = &tool.Base
		require.Same(t, &tool.Base, ctx.Focus)
		require.True(t, ctx.Layers.Remove(root))
		require.Nil(t, ctx.Modal)
		require.Nil(t, ctx.Focus)
		require.Nil(t, ctx.Grab)
		require.Nil(t, tool.Parent())
		require.Equal(t, 1, frees)
	})

	t.Run("anchored layers detach for reuse when the anchor leaves", func(t *testing.T) {
		root := newFrameProbe()

		ctx := rasm.NewContext(root)
		defer ctx.Free()

		panel, notice := newFrameProbe(), newFrameProbe()
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: panel, Position: rasm.AfterRoot, Anchor: root}))
		require.True(
			t,
			ctx.Layers.Mount(
				rasm.Layer{Widget: notice, Position: rasm.AfterHover, Anchor: panel, Input: rasm.LayerPassive},
			),
		)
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
			root.hint = hint
			ctx.Hover = &root.Base
			ctx.StartHover(true)
			require.Nil(t, ctx.HoverLayer())
		}}
		ctx.Popups.Open(rasm.InitBase(popup), root, nil)
		require.True(t, ctx.Layers.Remove(root))
		require.Nil(t, ctx.HoverLayer())
		require.Nil(t, hint.Parent())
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

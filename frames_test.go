// SPDX-License-Identifier: GPL-3.0-or-later

package rasm_test

import (
	"image"
	"math"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/hotkey"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/popover"
	"github.com/emad-elsaid/rasm/widgets/richtext"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textarea"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/emad-elsaid/rasm/widgets/viewport"
	"github.com/stretchr/testify/require"
)

type frameProbe struct {
	rasm.Base

	frames, draws, frees int
	drawN                [4]int
	onFrame              func()
	onOverlay            func()
	overlay              rasm.Widget
	hint                 *frameProbe
}

func (n *frameProbe) TouchOverlay() rasm.Widget {
	if n.onOverlay != nil {
		n.onOverlay()
	}

	return n.overlay
}

func (n *frameProbe) HasHoverOverlay() bool {
	return n.hint != nil
}

func (n *frameProbe) HoverOverlay(*rasm.Base, bool) rasm.HoverLayer {
	return n.hint
}

func (n *frameProbe) PlaceHover(rd *rasm.Renderer) {
	rasm.Arrange(n, 10, 10, 40, 20, rd)
}

func TestContext_UpdateFrames(t *testing.T) {
	t.Run("anchored layer outlives anchor visibility", func(t *testing.T) {
		ctx, anchor, r := frameRig(t)
		child := newFrameProbe()
		layer := rasm.Init(&column.Column{Content: []rasm.Widget{child}})
		require.True(t, ctx.Layers.AddAt(layer, rasm.AfterHeader, rasm.FillRole, anchor))
		anchor.SetLayoutVisible(false)

		_, err := ctx.Render(r, 300, 200, true)
		require.NoError(t, err)
		require.Positive(t, child.frames)

		before := child.frames
		child.RequestFrame(0)

		_, err = ctx.Render(r, 300, 200, false)
		require.NoError(t, err)
		require.Equal(t, before+1, child.frames)
	})

	ctx, n, r := frameRig(t)
	_, drawErr := ctx.Render(r, 300, 200, true)
	require.NoError(t, drawErr)
	require.Equal(t, 1, n.frames, "the first render frames")
	require.GreaterOrEqual(t, n.draws, 1)
	require.Equal(t, [4]int{n.X, n.Y, n.W, n.H}, n.drawN)

	// a second frame with nothing pending: no frame callback
	_, drawErr = ctx.Render(r, 300, 200, false)
	require.NoError(t, drawErr)
	require.Equal(t, 1, n.frames)

	n.RequestFrame(0)
	require.True(t, ctx.Animating())

	_, drawErr = ctx.Render(r, 300, 200, false)
	require.NoError(t, drawErr)
	require.Equal(t, 2, n.frames)
	require.False(t, ctx.Animating())

	n.Free()
	require.Equal(t, 1, n.frees)
}

func TestBase_RequestFrame(t *testing.T) {
	var (
		fire      []func()
		requested int
	)

	ctx, n, r := frameRig(t)
	ctx.SetHost(rasm.HostFuncs{
		RequestFunc:  func() { requested++ },
		CanSchedule_: true,
		AfterFunc: func(delay time.Duration, f func()) rasm.Timer {
			fire = append(fire, f)

			return nil
		},
	})

	_, drawErr := ctx.Render(r, 300, 200, true) // the first render ran its frame
	require.NoError(t, drawErr)

	before := n.frames
	n.RequestFrame(math.MaxInt64)
	n.RequestFrame(time.Millisecond)
	require.Len(t, fire, 2)

	// A due timer fires before the next frame renders.
	fire[len(fire)-1]()

	require.True(t, ctx.Animating())
	require.Positive(t, requested)

	_, drawErr = ctx.Render(r, 300, 200, false)
	require.NoError(t, drawErr)
	require.Equal(t, before+1, n.frames)

	// a demand frame requests the host right away
	requested = 0

	n.RequestFrame(0)
	require.Equal(t, 1, requested)
}

func TestContext_ShowTouchOverlay(t *testing.T) {
	t.Run("a literal layer mounts its fields once", func(t *testing.T) {
		ctx, owner, r := frameRig(t)
		layer := &fixedSidebar{}

		owner.overlay = layer
		ctx.Focus = &owner.Base
		require.True(t, ctx.ShowTouchOverlay())

		_, err := ctx.Render(r, 300, 200, true)
		require.NoError(t, err)
		require.Same(t, ctx, layer.title.Ctx())
		require.Equal(t, 1, layer.title.frames)

		ctx.HideTouchOverlay()
		require.Equal(t, 1, layer.title.destructions)
		require.False(t, ctx.ShowTouchOverlay())
		require.Equal(t, 1, layer.inits)
	})

	t.Run("provider redirects focus and installs another layer", func(t *testing.T) {
		ctx, owner, _ := frameRig(t)
		other, current := newFrameProbe(), newFrameProbe()
		rasm.As[*column.Column](ctx.Root()).Add(other)

		owner.overlay = newFrameProbe()
		other.overlay = current
		owner.onOverlay = func() {
			require.True(t, ctx.TakeFocus(other))
			require.True(t, ctx.ShowTouchOverlay())
		}

		ctx.Focus = &owner.Base
		require.False(t, ctx.ShowTouchOverlay())
		require.Nil(t, rasm.BaseOf(owner.overlay).Parent())
		require.Same(t, &other.Base, current.Parent())
		ctx.HideTouchOverlay()
		require.Equal(t, 1, current.frees)
	})

	t.Run("adding a control damages the frame", func(t *testing.T) {
		ctx, owner, r := frameRig(t)
		layer := rasm.Init(
			&column.Column{Content: []rasm.Widget{rasm.Init(&button.Button{String: "First"})}},
		)

		owner.overlay = layer
		ctx.Focus = &owner.Base
		require.True(t, ctx.ShowTouchOverlay())

		_, err := ctx.Render(r, 300, 200, true)
		require.NoError(t, err)

		before := slices.Clone(r.Pixels())

		layer.Add(rasm.Init(&button.Button{String: "Second"}))

		regions, err := ctx.Render(r, 300, 200, false)
		require.NoError(t, err)
		require.Positive(t, regions)
		require.False(t, slices.Equal(before, r.Pixels()))
	})

	t.Run("scale changes at fixed bounds", func(t *testing.T) {
		ctx, owner, r := frameRig(t)
		child := rasm.Init(&button.Button{String: "Scale"})

		owner.overlay = rasm.Init(&column.Column{Content: []rasm.Widget{child}})
		ctx.Focus = &owner.Base
		require.True(t, ctx.ShowTouchOverlay())

		_, err := ctx.Render(r, 300, 200, true)
		require.NoError(t, err)
		require.Equal(t, ctx.Unit(), child.H)
		ctx.SetScale(2)

		_, err = ctx.Render(r, 300, 200, false)
		require.NoError(t, err)
		require.Equal(t, ctx.Unit(), child.H)
	})

	t.Run("configuration and view notifications", func(t *testing.T) {
		ctx, owner, r := frameRig(t)
		child := rasm.Init(&button.Button{String: "Events"})
		child.SetEvents(true)
		child.SetViewEvents(true)

		var changes []int

		rasm.On(child, rasm.Handlers{
			Configure: func(_ rasm.Widget, w, _ int) { changes = append(changes, w) },
			View:      func(rasm.Widget) { changes = append(changes, -1) },
		})

		owner.overlay = rasm.Init(&column.Column{Content: []rasm.Widget{child}})
		ctx.Focus = &owner.Base
		require.True(t, ctx.ShowTouchOverlay())

		_, err := ctx.Render(r, 300, 200, true)
		require.NoError(t, err)

		_, err = ctx.Render(r, 250, 150, true)
		require.NoError(t, err)
		require.Equal(t, []int{300, -1, 250}, changes)
	})
}

func TestContext_DispatchTouchOverlay(t *testing.T) {
	for _, control := range []string{"number", "field in popover", "textarea", "viewport", "hotkey", "richtext"} {
		t.Run("preserve focus/"+control, func(t *testing.T) {
			ctx, owner, r := frameRig(t)

			var target rasm.Widget

			switch control {
			case "number":
				target = rasm.Init(&number.Number{Value: 1})
			case "field in popover":
				target = rasm.Init(&textfield.TextField{Text: "draft", Live: true})
			case "textarea":
				target = rasm.Init(&textarea.Textarea{Text: "draft"})
			case "viewport":
				target = rasm.Init(&viewport.Viewport{OnKey: func(*input.Event) int { return 1 }})
			case "hotkey":
				target = rasm.Init(&hotkey.Hotkey{})
			case "richtext":
				target = rasm.Init(&richtext.Richtext{Runs: []richtext.Run{{Text: "draft"}}})
			}

			owner.overlay = target
			if control == "field in popover" {
				owner.overlay = rasm.Init(&column.Column{
					Content: []rasm.Widget{
						rasm.Init(&popover.Popover{String: "Edit", Content: []rasm.Widget{target}}),
					},
				})
			}

			ctx.Focus = &owner.Base
			require.True(t, ctx.ShowTouchOverlay())

			_, err := ctx.Render(r, 300, 200, true)
			require.NoError(t, err)

			if control == "field in popover" {
				ctx.Touch(1, input.TouchDown, 10, 10, 0, 0)
				ctx.Touch(1, input.TouchUp, 10, 10, 0, 0)

				_, err = ctx.Render(r, 300, 200, false)
				require.NoError(t, err)
				require.Equal(t, 1, ctx.Popups.Len())
			}

			n := rasm.BaseOf(target)
			x, y := float32(n.X+n.W/2), float32(n.Y+n.H/2)
			require.Same(t, n, rasm.Hit(n, int(x), int(y)))
			ctx.Touch(2, input.TouchDown, x, y, 0, 0)
			ctx.Touch(2, input.TouchUp, x, y, 0, 0)
			require.Same(t, &owner.Base, ctx.Focus)
			require.Same(t, ctx, n.Ctx())
		})
	}

	t.Run("keyboard fallback ignores a lifted finger", func(t *testing.T) {
		ctx, owner, r := frameRig(t)
		clicks := 0
		under := rasm.Init(&button.Button{String: "Under", OnClick: func() { clicks++ }})
		rasm.As[*column.Column](ctx.Root()).Add(under)

		owner.overlay = rasm.Init(&button.Button{String: "Copy", OnClick: ctx.HideTouchOverlay})
		ctx.Focus = &owner.Base
		require.True(t, ctx.ShowTouchOverlay())

		_, err := ctx.Render(r, 300, 200, true)
		require.NoError(t, err)

		y := float32(under.Y + under.H/2)
		ctx.Touch(1, input.TouchDown, 10, y, 0, 0)
		ctx.Touch(1, input.TouchUp, 10, y, 0, 0)
		ctx.EndEdit(true)
		ctx.Key("", "Return", 0)
		require.Zero(t, clicks)
	})

	for _, action := range []string{"tap", "drag", "keyboard", "dismiss"} {
		t.Run("owned popup/"+action, func(t *testing.T) {
			ctx, owner, r := frameRig(t)
			choice := rasm.Init(&dropdown.Dropdown{Items: []string{"One", "Two"}, Initial: "One"})

			owner.overlay = rasm.Init(&column.Column{Content: []rasm.Widget{choice}})
			ctx.Focus = &owner.Base
			require.True(t, ctx.ShowTouchOverlay())

			_, err := ctx.Render(r, 300, 200, true)
			require.NoError(t, err)
			ctx.Touch(1, input.TouchDown, 10, 10, 0, 0)
			require.Equal(t, 1, ctx.Popups.Len())

			if action != "drag" {
				ctx.Touch(1, input.TouchUp, 10, 10, 0, 0)
			}

			_, err = ctx.Render(r, 300, 200, false)
			require.NoError(t, err)
			require.Equal(t, 1, ctx.Popups.Len())

			row := rasm.As[*menu.Menu](ctx.Popups.At(0)).RowRect(1)
			x, y := float32(row.Min.X+row.Dx()/2), float32(row.Min.Y+row.Dy()/2)

			switch action {
			case "tap":
				ctx.Touch(2, input.TouchDown, x, y, 0, 0)
				ctx.Touch(2, input.TouchUp, x, y, 0, 0)
			case "drag":
				ctx.Touch(1, input.TouchMove, x, y, 0, 0)
				ctx.Touch(1, input.TouchUp, x, y, 0, 0)
			case "keyboard":
				ctx.Key("", "Down", 0)
				ctx.Key("", "Return", 0)
			case "dismiss":
				ctx.Touch(2, input.TouchDown, 280, 180, 0, 0)
				ctx.Touch(2, input.TouchUp, 280, 180, 0, 0)
			}

			require.Zero(t, ctx.Popups.Len())
			require.Same(t, &owner.Base, ctx.Focus)
			require.Same(t, ctx, choice.Ctx())
			require.Equal(t, action != "dismiss", choice.Value == 1)
		})
	}

	t.Run("disabled overlay parent blocks its button", func(t *testing.T) {
		ctx, owner, r := frameRig(t)
		child := rasm.Init(&button.Button{
			String:  "Action",
			OnClick: func() { t.Error("clicked disabled overlay") },
		})
		layer := rasm.Init(&column.Column{Content: []rasm.Widget{child}})
		layer.SetEnabled(false)

		owner.overlay = layer
		ctx.Focus = &owner.Base
		require.True(t, ctx.ShowTouchOverlay())

		_, err := ctx.Render(r, 300, 200, true)
		require.NoError(t, err)
		require.Same(t, &child.Base, rasm.Hit(layer, 10, 10))
		ctx.Touch(1, input.TouchDown, 10, 10, 0, 0)
		ctx.Touch(1, input.TouchUp, 10, 10, 0, 0)
		require.Same(t, &owner.Base, ctx.Focus)
	})

	t.Run("disabled control blocks the underlying button", func(t *testing.T) {
		ctx, owner, r := frameRig(t)
		clicks := 0
		under := rasm.Init(&button.Button{String: "Under", OnClick: func() { clicks++ }})
		rasm.As[*column.Column](ctx.Root()).Add(under)

		layer := rasm.Init(&button.Button{String: "Disabled", OnClick: func() { clicks++ }})
		layer.SetEnabled(false)

		owner.overlay = layer
		ctx.Focus = &owner.Base
		require.True(t, ctx.ShowTouchOverlay())

		_, err := ctx.Render(r, 300, 200, true)
		require.NoError(t, err)

		y := float32(under.Y + under.H/2)
		ctx.Touch(1, input.TouchDown, 10, y, 0, 0)
		ctx.Touch(1, input.TouchUp, 10, y, 0, 0)
		require.Zero(t, clicks)
		require.Same(t, &owner.Base, ctx.Focus)
		require.Same(t, ctx, layer.Ctx())
		require.Nil(t, ctx.Grab)
	})

	t.Run("pointer grab follows motion outside", func(t *testing.T) {
		ctx, owner, r := frameRig(t)

		var moves []string

		view := rasm.Init(&viewport.Viewport{
			OnMove: func(e *input.Event) int {
				require.Equal(t, 320, e.X)

				moves = append(moves, "move")

				return 1
			},
		})
		view.SetEvents(true)
		rasm.On(view, rasm.Handlers{Motion: func(rasm.Widget, int, int, int) { moves = append(moves, "motion") }})

		owner.overlay = view
		ctx.Focus = &owner.Base
		require.True(t, ctx.ShowTouchOverlay())

		_, err := ctx.Render(r, 300, 200, true)
		require.NoError(t, err)
		ctx.Touch(1, input.TouchDown, 10, 10, 0, 0)
		ctx.Touch(1, input.TouchMove, 320, 10, 0, 0)
		ctx.Touch(1, input.TouchUp, 320, 10, 0, 0)
		require.Equal(t, []string{"move", "motion"}, moves)
		require.Nil(t, ctx.Grab)
	})

	t.Run("sweep stays inside the overlay", func(t *testing.T) {
		ctx, owner, r := frameRig(t)
		under := rasm.Init(&checkbox.Checkbox{Label: text.Text{String: "Under"}})
		rasm.As[*column.Column](ctx.Root()).Add(under)

		first := rasm.Init(&checkbox.Checkbox{Label: text.Text{String: "First"}})
		second := rasm.Init(&checkbox.Checkbox{Label: text.Text{String: "Second"}})
		blocked := rasm.Init(&checkbox.Checkbox{Label: text.Text{String: "Blocked"}})
		group := rasm.Init(&column.Column{Content: []rasm.Widget{blocked}})
		group.SetEnabled(false)

		owner.overlay = rasm.Init(&column.Column{Content: []rasm.Widget{first, group, second}})
		ctx.Focus = &owner.Base
		require.True(t, ctx.ShowTouchOverlay())

		_, err := ctx.Render(r, 300, 200, true)
		require.NoError(t, err)
		ctx.Touch(1, input.TouchDown, 10, 10, 0, 0)
		ctx.Touch(1, input.TouchMove, 10, 80, 0, 0)
		ctx.Touch(1, input.TouchUp, 10, 80, 0, 0)
		require.NotZero(t, first.Value)
		require.NotZero(t, second.Value)
		require.Zero(t, blocked.Value)
		require.Zero(t, under.Value)
	})
}

func TestContext_ForgetInput(t *testing.T) {
	t.Run("self-releasing overlay clears its pixels", func(t *testing.T) {
		ctx, owner, r := frameRig(t)
		layer := rasm.Init(&button.Button{String: "Close"})

		layer.OnClick = layer.Free
		owner.overlay = layer
		ctx.Focus = &owner.Base

		_, err := ctx.Render(r, 300, 200, true)
		require.NoError(t, err)

		background := slices.Clone(r.Pixels())

		require.True(t, ctx.ShowTouchOverlay())

		_, err = ctx.Render(r, 300, 200, false)
		require.NoError(t, err)
		ctx.Touch(1, input.TouchDown, 90, 50, 0, 0)

		_, err = ctx.Render(r, 300, 200, false)
		require.NoError(t, err)
		require.False(t, slices.Equal(background, r.Pixels()))

		ctx.Touch(1, input.TouchUp, 90, 50, 0, 0)

		_, err = ctx.Render(r, 300, 200, false)
		require.NoError(t, err)
		require.True(t, slices.Equal(background, r.Pixels()))
	})
}

func TestContext_NextFrameWake(t *testing.T) {
	ctx, first, r := frameRig(t)
	other, _, _ := frameRig(t)
	moving, last := newFrameProbe(), newFrameProbe()
	rasm.As[*column.Column](ctx.Root()).Add(moving)
	rasm.As[*column.Column](ctx.Root()).Add(last)

	var source, target []time.Duration

	record := func(delays *[]time.Duration) rasm.HostFuncs {
		return rasm.HostFuncs{
			CanSchedule_: true,
			AfterFunc: func(delay time.Duration, _ func()) rasm.Timer {
				*delays = append(*delays, delay)

				return nil
			},
		}
	}
	ctx.SetHost(record(&source))
	other.SetHost(record(&target))
	moving.RequestFrame(4 * time.Hour)
	last.RequestFrame(5 * time.Hour)

	var order []string

	first.onFrame = func() {
		order = append(order, "first")

		require.True(t, rasm.As[*column.Column](other.Root()).Add(moving))
		last.RequestFrame(2 * time.Hour)
	}
	last.onFrame = func() { order = append(order, "last") }

	_, err := ctx.Render(r, 300, 200, true)
	require.NoError(t, err)
	require.Equal(t, []string{"first", "last"}, order)
	require.Zero(t, moving.frames)
	require.Len(t, target, 1)
	require.InDelta(t, 4*time.Hour, target[0], float64(time.Second))
	require.NotEmpty(t, source)
	require.InDelta(t, 2*time.Hour, source[len(source)-1], float64(time.Second))
}

func TestContext_FrameNodes(t *testing.T) {
	t.Run("named overlay positions without overlays", func(t *testing.T) {
		root, popupPeer, menu, hoverPeer := newFrameProbe(), newFrameProbe(), newFrameProbe(), newFrameProbe()
		ctx := rasm.NewContext(root)

		defer ctx.Free()

		require.True(t, ctx.Layers.AddAt(popupPeer, rasm.LayerPopup, rasm.FillRole))
		require.True(t, ctx.Layers.AddAt(menu, rasm.AfterPopups, rasm.FillRole))
		require.True(t, ctx.Layers.AddAt(hoverPeer, rasm.LayerHover, rasm.FillRole))

		var frames []*rasm.Base

		for _, node := range []*frameProbe{root, popupPeer, menu, hoverPeer} {
			node.onFrame = func() { frames = append(frames, &node.Base) }
		}

		_, err := ctx.Render(gpu.NewRaster(320, 200), 320, 200, true)
		require.NoError(t, err)
		require.Equal(t, []*rasm.Base{&root.Base, &popupPeer.Base, &menu.Base, &hoverPeer.Base}, frames)
	})

	t.Run("hover precedes multiple popups without moving peers", func(t *testing.T) {
		root, first, second, hover := newFrameProbe(), newFrameProbe(), newFrameProbe(), newFrameProbe()
		peer := newFrameProbe()
		ctx := rasm.NewContext(root)

		defer ctx.Free()

		ctx.Popups.Open(first, root, nil)
		ctx.Popups.Open(second, first, nil)
		rasm.Arrange(first, 10, 10, 80, 60, ctx.RD)
		rasm.Arrange(second, 20, 20, 80, 60, ctx.RD)
		require.True(t, ctx.Layers.AddAt(peer, rasm.AfterPopups, rasm.FillRole))

		second.hint = hover
		ctx.Hover = &second.Base
		ctx.StartHover(true)
		require.Same(t, &hover.Base, ctx.HoverLayer())

		var frames []*rasm.Base

		for _, node := range []*frameProbe{root, first, second, peer, hover} {
			node.onFrame = func() { frames = append(frames, &node.Base) }
		}

		_, err := ctx.Render(gpu.NewRaster(320, 200), 320, 200, true)
		require.NoError(t, err)
		require.Equal(t, []*rasm.Base{&root.Base, &hover.Base, &first.Base, &peer.Base, &second.Base}, frames)
	})

	t.Run("named positions surround builtins and preserve frame order", func(t *testing.T) {
		root, header, touch := newFrameProbe(), newFrameProbe(), newFrameProbe()
		popup, hover := newFrameProbe(), newFrameProbe()
		back, body, app := newFrameProbe(), newFrameProbe(), newFrameProbe()
		handles, menu, front := newFrameProbe(), newFrameProbe(), newFrameProbe()
		popupPeer, hoverPeer := newFrameProbe(), newFrameProbe()

		root.overlay = touch
		popup.hint = hover

		ctx := rasm.NewContext(root)
		defer ctx.Free()

		require.True(t, ctx.Layers.AddAt(back, rasm.BeforeRoot, rasm.FillRole))
		require.True(t, ctx.Layers.AddAt(body, rasm.AfterRoot, rasm.FillRole))
		require.True(t, ctx.Layers.Add(app))
		require.True(t, ctx.Layers.AddAt(handles, rasm.AfterTouch, rasm.FillRole))
		require.True(t, ctx.Layers.AddAt(popupPeer, rasm.LayerPopup, rasm.FillRole))
		require.True(t, ctx.Layers.AddAt(menu, rasm.AfterPopups, rasm.FillRole))
		require.True(t, ctx.Layers.AddAt(hoverPeer, rasm.LayerHover, rasm.FillRole))
		require.True(t, ctx.Layers.AddPassiveAt(front, rasm.AfterHover, rasm.FillRole))

		ctx.SetHeader(newFrameProbe())
		ctx.SetHeader(header)

		ctx.Focus = &root.Base
		require.True(t, ctx.ShowTouchOverlay())
		ctx.Popups.Open(popup, touch, nil)
		rasm.Arrange(popup, 10, 10, 80, 60, ctx.RD)

		ctx.Hover = &popup.Base
		ctx.StartHover(true)

		var frames, draws []*rasm.Base

		for _, node := range []*frameProbe{back, root, body, header, app, touch, handles, popupPeer, popup, menu, hoverPeer, hover, front} {
			node.onFrame = func() { frames = append(frames, &node.Base) }
		}

		ctx.Trace = &rasm.Trace{Draw: func(n *rasm.Base, _ image.Rectangle) {
			draws = append(draws, n)
		}}
		ctx.Redraw()

		_, err := ctx.Render(gpu.NewRaster(320, 200), 320, 200, false)
		require.NoError(t, err)
		require.Equal(
			t,
			[]*rasm.Base{
				&back.Base, &root.Base, &body.Base, &header.Base, &app.Base, &touch.Base,
				&handles.Base, &popupPeer.Base, &hover.Base, &menu.Base, &hoverPeer.Base, &popup.Base, &front.Base,
			},
			frames,
		)
		require.Equal(
			t,
			[]*rasm.Base{
				&back.Base, &root.Base, &body.Base, &header.Base, &app.Base, &touch.Base,
				&handles.Base, &popupPeer.Base, &popup.Base, &menu.Base, &hoverPeer.Base, &hover.Base, &front.Base,
			},
			draws,
		)
	})

	t.Run("earlier callback moves listener into input-only modal", func(t *testing.T) {
		ctx, first, r := frameRig(t)
		later := newFrameProbe()
		root := rasm.As[*column.Column](ctx.Root())
		require.True(t, root.Add(later))

		tool := rasm.Init(&column.Column{})
		ctx.BeginModal(tool)

		first.onFrame = func() { require.True(t, tool.Add(later)) }

		_, err := ctx.Render(r, 300, 200, true)
		require.NoError(t, err)
		require.Same(t, tool.BaseWidget(), later.Parent())
		require.Zero(t, later.frames)
	})

	t.Run("input-only modal deadlines", func(t *testing.T) {
		ctx, owner, r := frameRig(t)
		tool := newFrameProbe()
		timers := 0

		ctx.SetHost(rasm.HostFuncs{
			CanSchedule_: true,
			AfterFunc: func(time.Duration, func()) rasm.Timer {
				timers++

				return nil
			},
		})
		tool.RequestFrame(time.Hour)
		ctx.BeginModal(tool)
		tool.RequestFrame(time.Minute)
		require.Zero(t, timers)

		owner.RequestFrame(2 * time.Hour)
		require.Equal(t, 1, timers)

		_, err := ctx.Render(r, 300, 200, true)
		require.NoError(t, err)
		require.Zero(t, tool.frames)
		require.Equal(t, 1, owner.frames)
		ctx.EndModal()
	})

	t.Run("touch overlay opened during frame", func(t *testing.T) {
		ctx, owner, r := frameRig(t)
		layer := newFrameProbe()

		owner.overlay = layer
		ctx.Focus = &owner.Base
		owner.onFrame = func() { require.True(t, ctx.ShowTouchOverlay()) }

		_, err := ctx.Render(r, 300, 200, true)
		require.NoError(t, err)
		require.Equal(t, [4]int{0, 0, 300, 200}, layer.drawN)
		require.True(t, ctx.Animating())

		_, err = ctx.Render(r, 300, 200, false)
		require.NoError(t, err)
		require.Equal(t, 1, layer.frames)
		require.False(t, ctx.Animating())
	})

	t.Run("touch overlay", func(t *testing.T) {
		ctx, owner, r := frameRig(t)
		layer := newFrameProbe()

		owner.overlay = layer
		ctx.Focus = &owner.Base
		require.True(t, ctx.ShowTouchOverlay())

		var sizes [][2]int

		layer.onFrame = func() { sizes = append(sizes, [2]int{layer.W, layer.H}) }

		_, err := ctx.Render(r, 300, 200, true)
		require.NoError(t, err)
		layer.RequestFrame(0)

		_, err = ctx.Render(r, 300, 200, false)
		require.NoError(t, err)

		_, err = ctx.Render(r, 250, 150, true)
		require.NoError(t, err)
		require.Equal(t, [][2]int{{300, 200}, {300, 200}, {250, 150}}, sizes)
	})

	t.Run("FreeDuringFrame", func(t *testing.T) {
		ctx, n, r := frameRig(t)
		other := newFrameProbe()
		rasm.As[*column.Column](ctx.Root()).Add(other)

		n.onFrame = other.Free

		_, drawErr := ctx.Render(r, 300, 200, true)
		require.NoError(t, drawErr)
		require.Zero(t, other.frames)
		require.Equal(t, 1, other.frees)
	})

	t.Run("IndependentContexts", func(t *testing.T) {
		var wg sync.WaitGroup

		frames := make([]int, 2)
		for g := range frames {
			wg.Go(func() {
				r := gpu.NewRaster(120, 80)
				root := rasm.Init(&column.Column{})
				ctx := rasm.NewContext(root)

				root.X, root.Y, root.W, root.H = 0, 0, 120, 80

				defer ctx.Free()

				for range 40 {
					n := newFrameProbe()

					n.onFrame = func() {
						frames[g]++
					}
					root.Add(n)

					n.X, n.Y, n.W, n.H = 0, 0, 20, 20

					ctx.Configure(120, 80)

					_, drawErr := ctx.Render(r, 120, 80, true)
					require.NoError(t, drawErr)
					n.Free()
				}
			})
		}

		wg.Wait()
		require.Positive(t, frames[0])
		require.Positive(t, frames[1])
	})

	t.Run("PopupChildFreeRuns", func(t *testing.T) {
		ctx := rasm.NewContext(rasm.Init(&column.Column{}))
		t.Cleanup(ctx.Free)

		pop := rasm.Init(&column.Column{})
		child := newFrameProbe()
		pop.Add(child)
		ctx.Popups.Open(pop, ctx.Root(), nil)
		require.Equal(t, 1, ctx.Popups.Len())
		ctx.Popups.CloseAll()

		require.Zero(t, ctx.Popups.Len())
		require.Equal(t, 1, child.frees, "a popup's children are freed, not detached")
	})
}

func newFrameProbe() *frameProbe {
	n := &frameProbe{}
	rasm.InitBase(n)

	return n
}

func (n *frameProbe) Layout(_ *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	return 40, 24
}

func (n *frameProbe) Frame() {
	n.frames++
	if n.onFrame != nil {
		n.onFrame()
	}
}

func (n *frameProbe) Draw(*rasm.Renderer) {
	n.draws++

	n.drawN = [4]int{n.X, n.Y, n.W, n.H}
}

func (n *frameProbe) Destroy() {
	n.frees++
}

func frameRig(t *testing.T) (*rasm.Context, *frameProbe, *gpu.Raster) {
	t.Helper()

	n := newFrameProbe()
	ctx := rasm.NewContext(rasm.Init(&column.Column{Content: []rasm.Widget{n}}))
	t.Cleanup(ctx.Free)
	ctx.Configure(300, 200)

	return ctx, n, gpu.NewRaster(300, 200)
}

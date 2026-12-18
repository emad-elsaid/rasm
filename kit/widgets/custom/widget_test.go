// SPDX-License-Identifier: GPL-3.0-or-later

package custom

import (
	"math"
	"sync"
	"testing"
	"time"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/stretchr/testify/require"
)

type customLog struct {
	events []kit.CustomEvent
	frames int
	draws  int
	frees  int
	drawN  [4]int
}

type customTestClass struct {
	w, h int
	customLog
	freed    *Custom
	onCancel func()
}

func (c *customTestClass) NaturalSize() (int, int) {
	return c.w, c.h
}

func (c *customTestClass) Event(_ *Custom, e *kit.CustomEvent) int {
	c.events = append(c.events, *e)
	if e.Type == kit.CustomTouch && e.TouchPhase == kit.TouchCancel && c.onCancel != nil {
		f := c.onCancel
		c.onCancel = nil
		f()
	}

	return 1
}

func (c *customTestClass) Frame(*Custom) {
	c.frames++
}

func (c *customTestClass) Draw(_ *Custom, _ *gpu.Raster, rect [4]int) {
	c.draws++
	c.drawN = rect
}

func (c *customTestClass) Free(n *Custom) {
	c.frees++
	c.freed = n
}

func newCustomRig(t *testing.T, cls customTestClass) (*kit.Context, *Custom, *customLog, *gpu.Raster) {
	t.Helper()
	r := gpu.NewRaster(300, 200)
	root := kit.InitBase(&kit.Base{Meta: kit.Metadata{Name: "roottest"}})
	ctx := kit.NewContext(root)
	root.X, root.Y, root.W, root.H = 0, 0, 300, 200
	n := New()
	root.Add(n)
	require.True(t, n.SetContent(&cls))
	w, h := kit.Natural(n, ctx.RD)
	n.X, n.Y, n.W, n.H = 0, 0, w, h
	ctx.Configure(300, 200)
	t.Cleanup(ctx.Free)

	return ctx, n, &cls.customLog, r
}

func customEvents(log *customLog, typ int) []kit.CustomEvent {
	var out []kit.CustomEvent

	for _, e := range log.events {
		if e.Type == typ {
			out = append(out, e)
		}
	}

	return out
}

func TestCustom_Content(t *testing.T) {
	cls := customTestClass{w: 40, h: 24}
	ctx, n, log, r := newCustomRig(t, cls)
	require.Equal(t, 40, n.W)
	require.Equal(t, 24, n.H)
	require.Equal(t, log, &n.Content().(*customTestClass).customLog)
	require.Equal(t, ctx, n.Ctx())

	ctx.Render(r, 300, 200, true)
	require.Equal(t, 1, log.frames, "the first render frames")
	require.GreaterOrEqual(t, log.draws, 1)
	require.Equal(t, [4]int{n.X, n.Y, n.W, n.H}, log.drawN)

	// a second frame with nothing pending: no frame callback
	ctx.Render(r, 300, 200, false)
	require.Equal(t, 1, log.frames)

	n.RequestFrame(0)
	require.True(t, ctx.Animating())
	ctx.Render(r, 300, 200, false)
	require.Equal(t, 2, log.frames)
	require.False(t, ctx.Animating())

	n.Free()
	require.Equal(t, 1, log.frees)
	require.Nil(t, n.Content())
}

func TestCustom_Measure(t *testing.T) {
	ctx, n, _, _ := newCustomRig(t, customTestClass{})
	require.Equal(t, 8*kit.Unit(), n.W)
	require.Equal(t, 8*kit.Unit(), n.H)
	_ = ctx
}

func TestCustom_HasFocus(t *testing.T) {
	ctx, n, log, _ := newCustomRig(t, customTestClass{w: 80, h: 50})
	x, y := n.X+10, n.Y+10

	require.Equal(t, 1, ctx.Press(x, y, 0))
	press := customEvents(log, kit.CustomPress)
	require.Len(t, press, 1)
	require.Equal(t, 1, press[0].Button)
	require.Equal(t, 1, press[0].Clicks)
	require.Equal(t, float32(10), press[0].X)
	require.Equal(t, float32(10), press[0].Y)
	require.Same(t, &n.Base, ctx.Focus)
	require.True(t, n.HasFocus())
	require.Len(t, customEvents(log, kit.CustomFocus), 1)

	// every motion, no drag threshold
	require.False(t, ctx.Dragging)
	require.Equal(t, 1, ctx.Motion(x+1, y+1, 0))
	motion := customEvents(log, kit.CustomMotion)
	require.Len(t, motion, 1)
	require.False(t, ctx.Dragging)

	// a host's pointer-left sentinel keeps the last position, no event
	require.Equal(t, 0, ctx.Motion(-100000, -100000, 0))
	require.Len(t, customEvents(log, kit.CustomMotion), 1)
	require.Same(t, &n.Base, ctx.Hover)

	// other buttons arrive as their own press/release
	require.Equal(t, 1, ctx.Button(x, y, 2, false, 0))
	require.Equal(t, 1, ctx.Button(x, y, 2, true, 0))
	press = customEvents(log, kit.CustomPress)
	require.Len(t, press, 2)
	require.Equal(t, 2, press[1].Button)
	require.NotZero(t, press[1].Mods&kit.Button2)
	rel := customEvents(log, kit.CustomRelease)
	require.Len(t, rel, 1)
	require.Equal(t, 2, rel[0].Button)

	// the context menu is button 3 on the grabbed custom node
	require.Equal(t, 1, ctx.ContextMenu(x, y, 0))
	press = customEvents(log, kit.CustomPress)
	require.Len(t, press, 3)
	require.Equal(t, 3, press[2].Button)

	require.Equal(t, 1, ctx.Release(x, y, 0))
	rel = customEvents(log, kit.CustomRelease)
	require.Len(t, rel, 2)
	require.Equal(t, 1, rel[1].Button)
	require.Nil(t, ctx.Grab)
}

func TestCustom_Press(t *testing.T) {
	ctx, n, log, _ := newCustomRig(t, customTestClass{w: 80, h: 50})
	x, y := n.X+10, n.Y+10
	ctx.Press(x, y, 0)
	ctx.Release(x, y, 0)
	ctx.Press(x, y, 0)
	press := customEvents(log, kit.CustomPress)
	require.Len(t, press, 2)
	require.Equal(t, 2, press[1].Clicks, "the second press is a double click")
	require.Nil(t, ctx.LastClickNode)

	ctx.EndEdit(true)
	require.Len(t, customEvents(log, kit.CustomBlur), 1)
	require.Nil(t, ctx.Focus)
}

func TestCustom_Key(t *testing.T) {
	ctx, n, log, _ := newCustomRig(t, customTestClass{w: 80, h: 50})
	x, y := n.X+5, n.Y+5
	ctx.Press(x, y, 0)

	require.Equal(t, 1, ctx.Key("a", "a", kit.Shift))
	keys := customEvents(log, kit.CustomKey)
	require.Len(t, keys, 1)
	require.Equal(t, "a", keys[0].Text)
	require.Equal(t, "a", keys[0].Keysym)
	require.Equal(t, kit.Shift, keys[0].Mods)

	require.Equal(t, 1, ctx.KeyRelease("a", kit.Shift))
	ups := customEvents(log, kit.CustomKeyUp)
	require.Len(t, ups, 1)
	require.Equal(t, "a", ups[0].Keysym)

	require.Equal(t, 1, ctx.Scroll(x, y, 0.5, -1.5, 0))
	wh := customEvents(log, kit.CustomWheel)
	require.Len(t, wh, 1)
	require.Equal(t, float32(0.5), wh[0].WheelX)
	require.Equal(t, float32(-1.5), wh[0].WheelY)

	require.Equal(t, 1, ctx.Magnify(x, y, 0.25, 0))
	mag := customEvents(log, kit.CustomMagnify)
	require.Len(t, mag, 1)
	require.Equal(t, float32(0.25), mag[0].Magnify)

	require.Equal(t, 1, ctx.Rotate(x, y, 12.5, 0))
	rot := customEvents(log, kit.CustomRotate)
	require.Len(t, rot, 1)
	require.Equal(t, float32(12.5), rot[0].Rotate)
	ctx.Release(x, y, 0)
}

func TestCustom_Wheel(t *testing.T) {
	ctx, n, log, _ := newCustomRig(t, customTestClass{w: 60, h: 40})
	x, y := n.X+5, n.Y+5
	require.Equal(t, 1, ctx.Wheel(x, y, -1, 0))
	wh := customEvents(log, kit.CustomWheel)
	require.Len(t, wh, 1)
	require.Equal(t, float32(-1), wh[0].WheelY)
}

func TestCustom_SetCursor(t *testing.T) {
	ctx, n, _, _ := newCustomRig(t, customTestClass{w: 60, h: 40})
	ctx.Motion(n.X+5, n.Y+5, 0)
	require.Same(t, &n.Base, ctx.Hover)
	n.SetCursor(kit.CursorHand)
	require.Equal(t, kit.CursorHand, ctx.Cursor)
	n.SetCursor(kit.CursorDefault)
	require.Equal(t, kit.CursorDefault, ctx.Cursor)
}

func TestCustom_TouchMode(t *testing.T) {
	t.Run("CancelLeavesNoNestedContact", func(t *testing.T) {
		ctx, n, log, _ := newCustomRig(t, customTestClass{w: 100, h: 100})
		n.SetTouch(kit.TouchModeRaw)
		n.Content().(*customTestClass).onCancel = func() {
			ctx.Touch(2, kit.TouchDown, 20, 20, time.Second, 0)
		}
		ctx.Touch(1, kit.TouchDown, 10, 10, time.Second, 0)
		ctx.CancelTouches()
		before := len(log.events)
		ctx.Touch(2, kit.TouchMove, 21, 20, 2*time.Second, 0)
		require.Len(t, log.events, before)
	})

	t.Run("CustomTouchModes", func(t *testing.T) {
		ctx, n, log, _ := newCustomRig(t, customTestClass{w: 100, h: 100})
		x, y := float32(n.X+20), float32(n.Y+20)

		require.Equal(t, kit.TouchModeScroll, n.TouchMode())
		n.SetTouch(kit.TouchModeRaw)
		require.Equal(t, kit.TouchModeRaw, n.TouchMode())

		require.Equal(t, 1, ctx.Touch(7, kit.TouchDown, x, y, 1000*time.Millisecond, 0))
		touch := customEvents(log, kit.CustomTouch)
		require.Len(t, touch, 1)
		require.Equal(t, 7, touch[0].TouchID)
		require.Equal(t, kit.TouchDown, touch[0].TouchPhase)
		require.Same(t, &n.Base, ctx.Focus, "the first raw contact takes the focus")

		ctx.Touch(7, kit.TouchMove, x+4, y, 1010*time.Millisecond, 0)
		ctx.Touch(7, kit.TouchUp, x+4, y, 1020*time.Millisecond, 0)
		touch = customEvents(log, kit.CustomTouch)
		require.Len(t, touch, 3)
		require.Equal(t, kit.TouchMove, touch[1].TouchPhase)
		require.Equal(t, kit.TouchUp, touch[2].TouchPhase)
	})

	t.Run("CustomPointerTouchMode", func(t *testing.T) {
		ctx, n, log, _ := newCustomRig(t, customTestClass{w: 100, h: 100})
		n.SetTouch(kit.TouchModePointer)
		x, y := float32(n.X+20), float32(n.Y+20)
		require.Equal(t, 1, ctx.Touch(1, kit.TouchDown, x, y, 1000*time.Millisecond, 0))
		require.Len(t, customEvents(log, kit.CustomPress), 1)
		ctx.Touch(1, kit.TouchMove, x+10, y, 1010*time.Millisecond, 0)
		require.NotEmpty(t, customEvents(log, kit.CustomMotion))
		ctx.Touch(1, kit.TouchUp, x+10, y, 1020*time.Millisecond, 0)
		require.NotEmpty(t, customEvents(log, kit.CustomRelease))
	})
}

func TestCustom_RunCustomFrame(t *testing.T) {
	var fire []func()
	var requested int
	cls := customTestClass{w: 20, h: 20}
	ctx, n, log, r := newCustomRig(t, cls)
	ctx.SetHost(kit.HostFuncs{
		RequestFunc:  func() { requested++ },
		CanSchedule_: true,
		AfterFunc: func(delay time.Duration, f func()) kit.Timer {
			fire = append(fire, f)

			return nil
		},
	})

	ctx.Render(r, 300, 200, true) // the first render ran its frame
	before := log.frames
	n.RequestFrame(math.MaxInt64)
	n.RequestFrame(time.Millisecond)
	require.Len(t, fire, 2)

	// A due timer fires before the next frame renders.
	fire[len(fire)-1]()

	require.True(t, ctx.Animating())
	require.Greater(t, requested, 0)
	ctx.Render(r, 300, 200, false)
	require.Equal(t, before+1, log.frames)

	// a demand frame requests the host right away
	requested = 0
	n.RequestFrame(0)
	require.Equal(t, 1, requested)
}

func TestCustom_SetContent(t *testing.T) {
	t.Run("CustomFreeFromNodeFree", func(t *testing.T) {
		cls := customTestClass{w: 20, h: 20}
		n := New()
		require.True(t, n.SetContent(&cls))
		n.Free()
		require.Equal(t, n, cls.freed)
	})

	// Each context walks only its own nodes and reads locked snapshots of the shared registry.
	t.Run("CustomNodesAcrossContextsAreRaceFree", func(t *testing.T) {
		var wg sync.WaitGroup

		frames := make([]frameCounter, 2)
		for g := range frames {
			wg.Go(func() {
				r := gpu.NewRaster(120, 80)
				root := column.New(column.Opt{}).BaseWidget()
				ctx := kit.NewContext(root)
				root.X, root.Y, root.W, root.H = 0, 0, 120, 80
				defer ctx.Free()

				for range 40 {
					n := New()
					n.SetContent(&frames[g])
					root.Add(n)
					n.X, n.Y, n.W, n.H = 0, 0, 20, 20
					ctx.Configure(120, 80)
					ctx.Render(r, 120, 80, true)
					n.Free()
				}
			})
		}
		wg.Wait()
		require.Positive(t, frames[0])
		require.Positive(t, frames[1])
	})

	t.Run("PopupChildFreeRuns", func(t *testing.T) {
		ctx := kit.NewContext(column.New(column.Opt{}))
		t.Cleanup(ctx.Free)
		cls := &customTestClass{}
		pop := column.New(column.Opt{})
		child := New()
		require.True(t, child.SetContent(cls))
		pop.Add(child)
		ctx.OpenPopup(pop, ctx.Root, nil)
		require.Equal(t, 1, ctx.PopupCount())
		ctx.ClosePopups()
		require.Zero(t, ctx.PopupCount())
		require.Equal(t, 1, cls.frees, "a popup's children are freed, not detached")
	})
}

func TestCustom_SetTouch(t *testing.T) {
	n := New()
	defer n.Free()
	require.True(t, n.SetContent(new(frameCounter)))
	n.SetTouch(kit.TouchModeRaw)
	require.Equal(t, kit.TouchModeScroll, n.TouchMode())
}

type frameCounter int

func (*frameCounter) NaturalSize() (int, int) {
	return 20, 20
}

func (f *frameCounter) Frame(*Custom) {
	(*f)++
}

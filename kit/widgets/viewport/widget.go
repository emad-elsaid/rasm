// SPDX-License-Identifier: GPL-3.0-or-later

// Package viewport embeds an external renderer in the widget tree.
package viewport

import (
	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
)

// Viewport composites a retained color target in ordinary widget draw order.
type Viewport struct {
	kit.Base
	opt        Opt
	target     gpu.Target
	unregister func()
	dirty      bool
}

// New creates a viewport that renders on first display, resize and Redraw.
func New(o Opt) *Viewport {
	v := &Viewport{opt: o}
	kit.InitBase(v)
	o.Apply(v)

	return v
}

// WidgetInfo requests captured pointer motion and precise wheel deltas.
func (v *Viewport) WidgetInfo() kit.Metadata {
	flags := kit.ClsInteractive | kit.ClsButtons
	if v.opt.OnMove != nil {
		flags |= kit.ClsDrags
	}

	return kit.Metadata{
		Name:  "viewport",
		Flags: flags,
		Caps:  kit.CapPointerGrab | kit.CapPreciseWheel,
	}
}

// Measure requests an eight-by-six unit drawing area.
func (*Viewport) Measure(rd *kit.Renderer) (int, int) {
	return 8 * rd.Unit(), 6 * rd.Unit()
}

// Redraw marks scene pixels stale and requests a UI repaint.
func (v *Viewport) Redraw() {
	v.dirty = true
	v.Invalidate()
}

// Frame updates the scene on first layout, resize or RequestFrame.
func (v *Viewport) Frame() {
	if v.opt.OnFrame != nil {
		v.opt.OnFrame()
	}
}

// Press focuses the viewport before dispatching a pointer press.
func (v *Viewport) Press(e *kit.InputEvent) int {
	if ctx := v.Ctx(); ctx != nil && v.opt.OnKey != nil {
		ctx.Focus = &v.Base
	}

	return dispatch(v.opt.OnPress, e)
}

// PointerMove forwards local motion including captured drags outside the viewport.
func (v *Viewport) PointerMove(e *kit.InputEvent) int {
	return dispatch(v.opt.OnMove, e)
}

// Release forwards the end of a pointer grab.
func (v *Viewport) Release(e *kit.InputEvent) int {
	return dispatch(v.opt.OnRelease, e)
}

// Wheel lets unhandled scroll events propagate to the parent.
func (v *Viewport) Wheel(e *kit.InputEvent) int {
	return dispatch(v.opt.OnWheel, e)
}

// Key forwards key presses while the viewport has focus.
func (v *Viewport) Key(e *kit.InputEvent) int {
	return dispatch(v.opt.OnKey, e)
}

// Draw composites the retained target or draws the fallback inside the widget clip.
func (v *Viewport) Draw(rd *kit.Renderer) {
	rect := kit.R(v.X, v.Y, v.W, v.H)
	if v.W <= 0 || v.H <= 0 || !rd.ClipVisible(rect) {
		return
	}
	rd.ClipPush(v.X, v.Y, v.W, v.H)
	defer rd.ClipPop()
	if err := v.composite(rd, rect); err != nil && v.opt.Fallback != nil {
		v.opt.Fallback(rd, rect, err)
	}
}

// Destroy releases the current target and detaches its scene exactly once.
func (v *Viewport) Destroy() {
	if v.target == nil {
		return
	}
	target := v.target
	v.unregister()
	v.target, v.unregister = nil, nil
	if v.opt.Close != nil {
		v.opt.Close(target.Device())
	}
	target.Close()
}

func (v *Viewport) composite(rd *kit.Renderer, rect kit.Rect) error {
	d := rd.Device()
	if v.target != nil && v.target.Device() != d {
		v.Destroy()
	}
	if d == nil || v.opt.Render == nil {
		return gpu.ErrNoDevice
	}
	if v.target == nil {
		target, err := d.NewTarget(v.W, v.H)
		if err != nil {
			return err
		}
		v.target, v.dirty = target, true
		v.unregister = d.OnClose(v.Destroy)
	}
	resized, err := v.target.Resize(v.W, v.H)
	if err != nil {
		return err
	}
	if resized || v.dirty {
		v.dirty = false
		if err := v.target.Render(v.opt.Render); err != nil {
			v.dirty = true

			return err
		}
	}

	return rd.DrawTarget(rect, v.target)
}

func dispatch(fn func(*kit.InputEvent) int, e *kit.InputEvent) int {
	if fn == nil {
		return 0
	}

	return fn(e)
}

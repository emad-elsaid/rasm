// SPDX-License-Identifier: GPL-3.0-or-later

// Package viewport embeds an external renderer in the widget tree.
package viewport

import (
	"image"

	"github.com/emad-elsaid/rasm/widgets/tooltip"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
)

// Viewport composites a retained color target in ordinary widget draw order.
type Viewport struct {
	rasm.Base
	tooltip.Support

	Render   gpu.RenderFunc
	Close    func(gpu.Device) // Detach scene resources and retire them via Device.Retire.
	Fallback func(*rasm.Renderer, image.Rectangle, error)

	OnFrame    func()
	OnPress    func(*input.Event) int
	OnMove     func(*input.Event) int
	OnRelease  func(*input.Event) int
	OnWheel    func(*input.Event) int
	OnKey      func(*input.Event) int
	target     gpu.Target
	unregister func()
	dirty      bool
}

// Init binds the viewport at its final address.
func (v *Viewport) Init() {
	rasm.InitBase(v)
}

// WidgetInfo requests captured pointer motion and precise wheel deltas.
func (v *Viewport) WidgetInfo() rasm.Metadata {
	flags := rasm.ClsInteractive | rasm.ClsButtons
	if v.OnMove != nil {
		flags |= rasm.ClsDrags
	}

	return rasm.Metadata{
		Name:  "viewport",
		Flags: flags,
		Caps:  rasm.CapPointerGrab | rasm.CapPreciseWheel,
	}
}

// LayoutWidget requests an eight-by-six unit drawing area.
func (v *Viewport) LayoutWidget(rd *rasm.Renderer, phase rasm.Phase, _ float32) (width, height float32) {
	if phase == rasm.PhaseArrange {
		rasm.AllowScrollTranslation(v)

		return 0, 0
	}

	return 8 * rd.LayoutUnit(), 6 * rd.LayoutUnit()
}

// InvalidateContent refreshes touch drag handling and marks the scene stale.
func (v *Viewport) InvalidateContent() {
	v.Meta.Flags = v.Meta.Flags&^rasm.ClsDrags | v.WidgetInfo().Flags&rasm.ClsDrags
	v.dirty = true
}

// Frame updates the scene on first layout, resize or RequestFrame.
func (v *Viewport) Frame() {
	if v.OnFrame != nil {
		v.OnFrame()
	}
}

// Press focuses keyboard-enabled scenes unless their layer preserves the editor's focus.
func (v *Viewport) Press(e *input.Event) int {
	if ctx := v.Ctx(); ctx != nil && v.OnKey != nil && !ctx.PreservesFocus(&v.Base) && !ctx.TakeFocus(v) {
		return 0
	}

	return dispatch(v.OnPress, e)
}

// PointerMove forwards local motion including captured drags outside the viewport.
func (v *Viewport) PointerMove(e *input.Event) int {
	return dispatch(v.OnMove, e)
}

// Release forwards the end of a pointer grab.
func (v *Viewport) Release(e *input.Event) int {
	return dispatch(v.OnRelease, e)
}

// Wheel lets unhandled scroll events propagate to the parent.
func (v *Viewport) Wheel(e *input.Event) int {
	return dispatch(v.OnWheel, e)
}

// Key forwards key presses while the viewport has focus.
func (v *Viewport) Key(e *input.Event) int {
	return dispatch(v.OnKey, e)
}

// Draw composites the retained target or draws the fallback inside the widget clip.
func (v *Viewport) Draw(rd *rasm.Renderer) {
	rect := rasm.Pixels(v.X, v.Y, v.W, v.H)
	if v.W <= 0 || v.H <= 0 || !rd.ClipVisible(rect) {
		return
	}

	rd.ClipPush(v.X, v.Y, v.W, v.H)

	defer rd.ClipPop()

	if err := v.composite(rd, rect); err != nil && v.Fallback != nil {
		v.Fallback(rd, rect, err)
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
	if v.Close != nil {
		v.Close(target.Device())
	}

	target.Close()
}

func (v *Viewport) composite(rd *rasm.Renderer, rect image.Rectangle) error {
	d := rd.Device()
	if v.target != nil && v.target.Device() != d {
		v.Destroy()
	}

	if d == nil || v.Render == nil {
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
		if err := v.target.Render(v.Render); err != nil {
			v.dirty = true

			return err
		}
	}

	return rd.DrawTarget(rect, v.target)
}

func dispatch(fn func(*input.Event) int, e *input.Event) int {
	if fn == nil {
		return 0
	}

	return fn(e)
}

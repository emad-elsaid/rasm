// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import "errors"

// shared: callers distinguish unavailable devices from invalid targets across backends.
var (
	// ErrNoDevice means the current renderer cannot composite native GPU targets.
	ErrNoDevice = errors.New("gpu: no native device")
	// ErrTarget means a target is closed, unrendered, in use or owned by a different device.
	ErrTarget = errors.New("gpu: invalid render target")
)

// Device is borrowed from a presenter and used only on its owning goroutine.
type Device interface {
	Backend() string
	NewTarget(width, height int) (Target, error)
	Retire(release func())
	// OnClose runs before native teardown and returns an idempotent unregister function.
	OnClose(release func()) func()
}

// Target retains premultiplied color pixels until resized, closed or its device is lost.
type Target interface {
	Device() Device
	Size() (width, height int)
	Resize(width, height int) (bool, error)
	Render(RenderFunc) error
	Close()
}

// Context exposes borrowed backend-specific commands for the duration of a render callback.
type Context interface {
	Device() Device
	Target() Target
}

// RenderFunc writes a complete target and returns any native rendering error.
type RenderFunc func(Context) error

// Device returns the attached native device, or nil for software and recording sinks.
func (r *Raster) Device() Device {
	if r != nil {
		if s := sinkFunc(r.sink); s != nil {
			return s.Device
		}
	}

	return nil
}

// DrawTarget composites the entire target with the current clip and the specified opacity.
func (r *Raster) DrawTarget(x, y, w, h float32, t Target, alpha float32) error {
	if r.Device() == nil {
		return ErrNoDevice
	}

	if w <= 0 || h <= 0 || !(alpha > 0) {
		return nil
	}

	if _, _, _, _, ok := r.clipBox(x, y, x+w, y+h); !ok || !r.emitClip() {
		return nil
	}

	s := sinkFunc(r.sink)
	if s == nil || s.DrawTargetFunc == nil {
		return ErrNoDevice
	}

	return s.DrawTargetFunc([4]float32{x, y, w, h}, t, min(alpha, 1))
}

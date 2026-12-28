// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

type sentinel string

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
	Render(draw RenderFunc) error
	Close()
}

// Context exposes borrowed backend-specific commands for the duration of a render callback.
type Context interface {
	Device() Device
	Target() Target
}

// RenderFunc writes a complete target and returns any native rendering error.
type RenderFunc func(Context) error

const (
	// ErrNoDevice means the current renderer cannot composite native GPU targets.
	ErrNoDevice sentinel = "gpu: no native device"
	// ErrTarget means a target is closed, unrendered, in use or owned by a different device.
	ErrTarget sentinel = "gpu: invalid render target"
	// ErrDmabufSize means the exported image must be resized for the current frame.
	ErrDmabufSize sentinel = "gpu: frame size differs from the dmabuf image"
)

func (e sentinel) Error() string {
	return string(e)
}

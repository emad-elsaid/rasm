// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"github.com/emad-elsaid/rasm/gpu/internal/egl"
)

// ErrNoRuntime means a native graphics client has no display owner.
const ErrNoRuntime sentinel = "gpu: missing runtime"

// Runtime coordinates displays for all GL and shader clients in a process.
type Runtime struct {
	Displays egl.Displays
}

// NewRuntime creates a GPU owner; share it across concurrent rendering contexts.
func NewRuntime() *Runtime {
	return new(Runtime)
}

// Close stops new EGL acquisitions without invalidating outstanding clients.
func (rt *Runtime) Close() {
	rt.Displays.Close()
}

// NewShaderCache creates a cache whose driver shares this runtime's displays.
func (rt *Runtime) NewShaderCache() ShaderCache {
	return ShaderCache{runtime: rt}
}

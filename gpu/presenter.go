// The GPU presenter contract: what a real render backend exposes to a host.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

// Presenter is a GPU consumer of the Sink stream. Frame boundaries are
// Sink.BeginFrame and Sink.EndFrame, so a Presenter drives exactly like
// SoftwareSink: attach Sink() to a Raster and render the frame.
//
// Close releases the rendering context and turns every callback into a
// no-op; the presenter must not be reused afterwards.
//
// The interface imports nothing, so it is valid in both js and native
// builds. gpu/backends/webgl, gpu/backends/gl and gpu/backends/vulkan
// implement it; the native backends reuse webgl's pure-Go frame Builder.
type Presenter interface {
	Backend
	Close()
}

// SPDX-License-Identifier: GPL-3.0-or-later

package vulkan

import (
	"slices"
	"syscall"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/internal/frame"
)

// Device borrows the presenter's Vulkan instance and logical device.
type Device struct{ b *Backend }

// Context lends a recording primary command buffer and an RGBA8 UNORM image in GENERAL layout.
type Context struct {
	target  gpu.Target
	surface *surface
}

type surface struct {
	b   *Backend
	tex *texture
}

// Backend identifies the native command API.
func (d *Device) Backend() string {
	return "vulkan"
}

// Handle returns the borrowed VkDevice.
func (d *Device) Handle() uint64 {
	return d.b.dev
}

// Instance returns the borrowed VkInstance.
func (d *Device) Instance() uint64 {
	return d.b.inst
}

// PhysicalDevice returns the adapter used for this device.
func (d *Device) PhysicalDevice() uint64 {
	return d.b.phys
}

// GraphicsQueueFamily returns the family used to submit the callback's commands.
func (d *Device) GraphicsQueueFamily() uint32 {
	return d.b.qfam
}

// InstanceProcAddr resolves an instance or physical-device command through Rasm's loader.
func (d *Device) InstanceProcAddr(name string) uintptr {
	p, err := syscall.BytePtrFromString(name)
	if err != nil || d.b.inst == 0 {
		return 0
	}

	return d.b.api.getInstProc(d.b.inst, p)
}

// EnabledExtensions returns copies of the extension names enabled at instance and device creation.
func (d *Device) EnabledExtensions() (instance, device []string) {
	return slices.Clone(d.b.instanceExts), slices.Clone(d.b.deviceExts)
}

// ProcAddr resolves a device command or returns zero if it is unavailable.
func (d *Device) ProcAddr(name string) uintptr {
	p, err := syscall.BytePtrFromString(name)
	if err != nil || d.b.dev == 0 {
		return 0
	}

	return d.b.api.getDeviceProc(d.b.dev, p)
}

// NewTarget creates a sampleable color attachment in physical pixels.
func (d *Device) NewTarget(w, h int) (gpu.Target, error) {
	return d.b.targets.NewTarget(w, h)
}

// Retire releases user resources after submitted commands finish.
func (d *Device) Retire(fn func()) {
	d.b.targets.Retire(fn)
}

// OnClose registers cleanup before the device and its target views are destroyed.
func (d *Device) OnClose(fn func()) func() {
	return d.b.targets.OnClose(fn)
}

// Device returns the owner of the command buffer.
func (c *Context) Device() gpu.Device {
	return c.target.Device()
}

// Target returns the attachment being rendered.
func (c *Context) Target() gpu.Target {
	return c.target
}

// CommandBuffer returns a recording VkCommandBuffer; leave it open and outside a render pass.
func (c *Context) CommandBuffer() uint64 {
	return c.surface.b.cmd
}

// Image returns the borrowed VkImage; restore GENERAL before returning.
func (c *Context) Image() uint64 {
	return c.surface.tex.image
}

// ImageView returns the color view for mip zero and layer zero.
func (c *Context) ImageView() uint64 {
	return c.surface.tex.view
}

func (b *Backend) newSurface(w, h int) (frame.Surface, error) {
	tex, err := b.makeTexture(w, h, false, vkImageUsageColorAttachment)
	if err != nil {
		return nil, err
	}

	return &surface{b, tex}, nil
}

func (s *surface) Render(t gpu.Target, fn gpu.RenderFunc) error {
	b := s.b
	if b.err != nil || !b.beginCommands() {
		return b.err
	}

	s.transition(s.tex.layout, vkImageLayoutGeneral)

	if err := fn(&Context{t, s}); err != nil {
		return err
	}

	s.transition(vkImageLayoutGeneral, vkImageLayoutShaderReadOnly)
	b.submitCommands()

	if b.err != nil {
		return b.err
	}

	s.tex.layout = vkImageLayoutShaderReadOnly

	return nil
}

func (s *surface) Release() {
	s.b.destroyTexture(s.tex)
}

func (s *surface) transition(from, to uint32) {
	b := s.b
	barrier := b.imageBarrier(s.tex.image, from, to)
	b.api.cmdPipelineBarrier(
		b.cmd,
		vkPipelineStageAllCommands,
		vkPipelineStageAllCommands,
		0,
		0,
		nil,
		0,
		nil,
		1,
		&barrier,
	)
}

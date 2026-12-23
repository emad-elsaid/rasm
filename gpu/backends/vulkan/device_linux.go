// SPDX-License-Identifier: GPL-3.0-or-later

package vulkan

import (
	"slices"
	"syscall"

	"github.com/emad-elsaid/rasm/gpu"
)

// Device borrows the presenter's Vulkan instance and logical device.
type Device struct{ b *Backend }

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

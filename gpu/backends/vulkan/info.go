// SPDX-License-Identifier: GPL-3.0-or-later

package vulkan

import "fmt"

// Info identifies the live Vulkan device and what it was able to open.
type Info struct {
	DeviceName      string
	APIVersion      uint32
	DriverVersion   uint32
	VendorID        uint32
	QueueFamily     uint32
	HeadlessSurface bool
	// Surface is true when an Xlib or Android surface is attached and Present
	// can reach a window.
	Surface bool
	// Validation is true when VK_LAYER_KHRONOS_validation was enabled.
	Validation bool
}

// String renders the device line used by demos and test logs.
func (i Info) String() string {
	return fmt.Sprintf(
		"Vulkan %d.%d.%d %s driver 0x%X vendor 0x%04X queue %d headless-surface %v surface %v validation %v",
		i.APIVersion>>22,
		i.APIVersion>>12&0x3FF,
		i.APIVersion&0xFFF,
		i.DeviceName,
		i.DriverVersion,
		i.VendorID,
		i.QueueFamily,
		i.HeadlessSurface,
		i.Surface,
		i.Validation,
	)
}

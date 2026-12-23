//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

package vulkan

// DmabufFormat is a DRM fourcc and the modifiers the device can render into AND export.
type DmabufFormat struct {
	Fourcc    uint32
	Modifiers []uint64
}

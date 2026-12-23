//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

package vulkan

// DmabufImage describes one exported render target.
type DmabufImage struct {
	Width, Height int
	Fourcc        uint32
	Modifier      uint64
	Planes        []DmabufPlane
}

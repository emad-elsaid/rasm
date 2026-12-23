//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

package vulkan

// DmabufPlane describes one plane; the caller must close its duplicate FD.
type DmabufPlane struct {
	FD             int
	Offset, Stride uint32
}

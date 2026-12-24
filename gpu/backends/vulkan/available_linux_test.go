//go:build linux && !js && !(android && arm64)

// SPDX-License-Identifier: GPL-3.0-or-later

package vulkan

func registerTestFunc(dst any, p uintptr) {
	registerFunc(dst, p)
}

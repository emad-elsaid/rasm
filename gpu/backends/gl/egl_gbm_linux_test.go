//go:build linux && !js

// The GBM display must be requested for the device that was opened.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package gl

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGBMDisplayIsBoundToTheOpenedDevice(t *testing.T) {
	var gotPlatform uint32
	var gotNative uintptr
	e := &eglState{}
	e.api.getPlatformDisplayEXT = func(platform uint32, native, _ uintptr) uintptr {
		gotPlatform, gotNative = platform, native

		return 0xD15
	}
	d, ok := e.gbmDisplay(0xDEF1CE)
	require.True(t, ok)
	require.Equal(t, uintptr(0xD15), d)
	require.Equal(t, uint32(eglPlatformGBMKHR), gotPlatform)
	require.Equal(t, uintptr(0xDEF1CE), gotNative, "passing 0 would let EGL pick another device")
}

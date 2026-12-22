//go:build !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package cocoa

import (
	"fmt"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

type graphics struct {
	lib             uintptr
	createRGB       func() uintptr
	releaseRGB      func(uintptr)
	provider        func(objc.ID) uintptr
	releaseProvider func(uintptr)
	image           func(int, int, int, int, int, uintptr, uint32, uintptr, uintptr, bool, int32) objc.ID
	releaseImage    func(objc.ID)
}

func (g *graphics) load() error {
	lib, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_LAZY)
	if err != nil {
		return fmt.Errorf("cocoa: load CoreGraphics: %w", err)
	}

	g.lib = lib
	purego.RegisterLibFunc(&g.createRGB, lib, "CGColorSpaceCreateDeviceRGB")
	purego.RegisterLibFunc(&g.releaseRGB, lib, "CGColorSpaceRelease")
	purego.RegisterLibFunc(&g.provider, lib, "CGDataProviderCreateWithCFData")
	purego.RegisterLibFunc(&g.releaseProvider, lib, "CGDataProviderRelease")
	purego.RegisterLibFunc(&g.image, lib, "CGImageCreate")
	purego.RegisterLibFunc(&g.releaseImage, lib, "CGImageRelease")

	return nil
}

//go:build !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package cocoa

import (
	"fmt"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
)

type graphics struct {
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
	purego.RegisterLibFunc(&g.createRGB, lib, "CGColorSpaceCreateDeviceRGB")
	purego.RegisterLibFunc(&g.releaseRGB, lib, "CGColorSpaceRelease")
	purego.RegisterLibFunc(&g.provider, lib, "CGDataProviderCreateWithCFData")
	purego.RegisterLibFunc(&g.releaseProvider, lib, "CGDataProviderRelease")
	purego.RegisterLibFunc(&g.image, lib, "CGImageCreate")
	purego.RegisterLibFunc(&g.releaseImage, lib, "CGImageRelease")

	return nil
}

// Present records a Metal submission or displays a software raster through Core Graphics.
func (w *Window) Present(_ []kit.Rect, r *gpu.Raster) {
	if !w.IsOpen() || r == nil || r.Width() == 0 || r.Height() == 0 {
		return
	}
	defer pool()()
	if w.backend != nil && r == w.raster {
		if err := w.backend.Err(); err != nil {
			w.gpuErr = err
			w.detachMetal()
			w.ctx.FullDirty = true
			w.Request()

			return
		}
		if !w.backend.Presented() {
			w.ctx.FullDirty = true
			w.Request()

			return
		}
		send(w.metalLayer, "setHidden:", false)
		w.frames++

		return
	}
	if w.metalLayer != 0 {
		send(w.metalLayer, "setHidden:", true)
	}
	pixels := r.Pixels()
	data := send(class("NSData"), "dataWithBytes:length:", &pixels[0], len(pixels)*4)
	g := &app.cg
	provider := g.provider(data)
	defer g.releaseProvider(provider)
	space := g.createRGB()
	defer g.releaseRGB(space)

	const littleEndianSkipFirst = 2<<12 | 6
	img := g.image(r.Width(), r.Height(), 8, 32, r.Width()*4, space, littleEndianSkipFirst, provider, 0, false, 0)
	if img == 0 {
		return
	}
	defer g.releaseImage(img)
	transaction := class("CATransaction")
	send(transaction, "begin")
	send(transaction, "setDisableActions:", true)
	send(w.layer, "setContents:", img)
	send(transaction, "commit")
	w.frames++
}

// RenderNow repaints the entire window synchronously.
func (w *Window) RenderNow() {
	w.render(true)
}

func (w *Window) render(full bool) {
	if !w.IsOpen() || w.drawing {
		return
	}
	w.drawing = true
	start := time.Now()
	defer pool()()
	defer func() { w.drawing = false }()
	w.pending.Store(false)
	if w.cb.OnFrame != nil && w.frame.Swap(false) {
		w.cb.OnFrame(w.cb.Data, w)
	}
	if !w.IsOpen() {
		return
	}
	if w.raster.Width() != w.width || w.raster.Height() != w.height {
		full = true
	}
	if w.ctx.Render(w.raster, w.width, w.height, full) != 0 || full {
		w.Present(nil, w.raster)
	}
	if w.ctx.Animating() || (w.frame.Load() && w.cb.OnFrame != nil) {
		w.Request()
	}
	w.pace(start)
}

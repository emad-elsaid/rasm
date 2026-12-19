// SPDX-License-Identifier: GPL-3.0-or-later

package win32

import (
	"time"
	"unsafe"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/gpu/backends/d3d11"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host/selection"
	"golang.org/x/sys/windows"
)

type bitmapHeader struct {
	size                                            uint32
	width, height                                   int32
	planes, bits                                    uint16
	compression, bytes, xppm, yppm, used, important uint32
}

type paintStruct struct {
	dc                   uintptr
	erase                int32
	dirty                rect
	restore, incremental int32
	reserved             [32]byte
}

// shared: GDI paints top-down BGRX client buffers with these system procedures.
var (
	beginPaint = user.NewProc("BeginPaint")
	endPaint   = user.NewProc("EndPaint")
	getDC      = user.NewProc("GetDC")
	releaseDC  = user.NewProc("ReleaseDC")
	stretch    = windows.NewLazySystemDLL("gdi32.dll").NewProc("StretchDIBits")
)

// RendererCandidates prefers Direct3D 11 when its system libraries are available.
func RendererCandidates() []selection.RendererOption {
	return []selection.RendererOption{
		{Name: selection.D3D11, Available: d3d11.Available()},
		{Name: selection.Software, Available: true},
	}
}

// Raster returns the window's drawing target.
func (w *Window) Raster() *gpu.Raster {
	return w.raster
}

// Renderer returns the renderer attached to the window's context.
func (w *Window) Renderer() *kit.Renderer {
	return w.ctx.RD
}

// RendererName identifies the active presenter, including software fallback.
func (w *Window) RendererName() string {
	if w.backend != nil {
		return selection.D3D11
	}

	return selection.Software
}

// GPUErr returns the last device or presentation failure.
func (w *Window) GPUErr() error {
	return w.gpuErr
}

// Frames counts successful presentations.
func (w *Window) Frames() int {
	return w.frames
}

// SetVSync enables or disables frame pacing and swap-chain synchronization.
func (w *Window) SetVSync(on bool) bool {
	w.paced.Store(on)
	w.wake()

	return true
}

// VSync reports whether frame pacing is enabled.
func (w *Window) VSync() bool {
	return w.paced.Load()
}

// Present displays the retained GPU frame or copies a software raster via GDI.
func (w *Window) Present(_ []kit.Rect, r *gpu.Raster) {
	if !w.active() || r == nil || w.minimized {
		return
	}
	if w.backend != nil && r == w.raster {
		w.presentGPU()

		return
	}
	dc, _, _ := getDC.Call(w.hwnd)
	if dc == 0 {
		return
	}
	defer func() { _, _, _ = releaseDC.Call(w.hwnd, dc) }()
	w.blit(dc, r)
}

// RenderNow redraws the entire client area synchronously.
func (w *Window) RenderNow() {
	w.render(true)
}

func (w *Window) paint() {
	var ps paintStruct
	dc, _, _ := beginPaint.Call(w.hwnd, uintptr(unsafe.Pointer(&ps)))
	defer func() { _, _, _ = endPaint.Call(w.hwnd, uintptr(unsafe.Pointer(&ps))) }()
	if dc == 0 || w.raster == nil || w.drawing || w.minimized {
		return
	}
	if w.frames == 0 || w.raster.Width() != w.width || w.raster.Height() != w.height {
		w.RenderNow()

		return
	}
	if w.backend == nil {
		w.blit(dc, w.raster)
	} else {
		w.presentGPU()
	}
}

func (w *Window) presentGPU() {
	if err := w.backend.Present(w.paced.Load() && w.syncFrame.Load()); err != nil {
		w.gpuErr = err
		w.detachGPU()
		w.ctx.FullDirty = true
		w.Request()

		return
	}
	w.frames++
}

func (w *Window) detachGPU() {
	if w.backend == nil {
		return
	}
	w.raster.DetachSink()
	w.backend.Close()
	w.backend = nil
}

func (w *Window) blit(dc uintptr, r *gpu.Raster) {
	pixels := r.Pixels()
	if len(pixels) == 0 {
		return
	}
	header := bitmapHeader{size: 40, width: int32(r.Width()), height: -int32(r.Height()), planes: 1, bits: 32}
	lines, _, _ := stretch.Call(
		dc,
		0,
		0,
		uintptr(w.width),
		uintptr(w.height),
		0,
		0,
		uintptr(r.Width()),
		uintptr(r.Height()),
		uintptr(unsafe.Pointer(&pixels[0])),
		uintptr(unsafe.Pointer(&header)),
		0,
		0xcc0020,
	)
	if int32(lines) > 0 {
		w.frames++
	}
}

func (w *Window) render(full bool) {
	if !w.active() || w.drawing {
		return
	}
	w.drawing = true
	defer func() { w.drawing = false }()
	w.pending.Store(false)
	w.next = time.Now().Add(time.Second / 60)
	if w.frame.Swap(false) && w.cb.OnFrame != nil {
		w.cb.OnFrame(w.cb.Data, w)
	}
	if !w.IsOpen() {
		return
	}
	full = full || w.raster.Width() != w.width || w.raster.Height() != w.height
	if w.ctx.Render(w.raster, w.width, w.height, full) != 0 || full {
		w.Present(nil, w.raster)
	}
	if w.ctx.Animating() && !w.frame.Load() {
		w.syncFrame.Store(true)
		w.Request()
	}
}

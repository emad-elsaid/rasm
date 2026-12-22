// SPDX-License-Identifier: GPL-3.0-or-later

package win32

import (
	"errors"
	"math"
	"time"
	"unsafe"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/d3d11"
	"github.com/emad-elsaid/rasm/host/selection"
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
func (w *Window) Renderer() *rasm.Renderer {
	return w.ctx.RD
}

// RendererName identifies the active presenter, including software fallback.
func (w *Window) RendererName() string {
	if w.backend != nil {
		return selection.D3D11
	}

	return selection.Software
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
func (w *Window) Present(_ []rasm.Rect, r *gpu.Raster) error {
	if !w.active() || r == nil || w.minimized {
		return nil
	}

	if w.backend != nil && r == w.raster {
		return w.presentGPU()
	}

	dc, _, _ := getDC.Call(w.hwnd)
	if dc == 0 {
		return errors.New("win32: cannot acquire window device context")
	}

	defer func() { _, _, _ = releaseDC.Call(w.hwnd, dc) }()

	return w.blit(dc, r)
}

// RenderNow redraws the entire client area synchronously.
func (w *Window) RenderNow() error {
	return w.render(true)
}

func (w *Window) frameResult(accelerated bool, err error) {
	if err == nil {
		return
	}

	if w.thread.failLoop != nil && (!accelerated || w.backend != nil) {
		w.thread.failLoop(err)

		return
	}

	w.ctx.ReportRenderError(err)
}

func (w *Window) paint() error {
	var ps paintStruct

	dc, _, _ := beginPaint.Call(w.hwnd, uintptr(unsafe.Pointer(&ps)))

	defer func() { _, _, _ = endPaint.Call(w.hwnd, uintptr(unsafe.Pointer(&ps))) }()

	if dc == 0 {
		return errors.New("win32: cannot begin paint")
	}

	if w.raster == nil || w.drawing || w.minimized {
		return nil
	}

	if w.frames == 0 || w.raster.Width() != w.width || w.raster.Height() != w.height {
		return w.RenderNow()
	}

	if w.backend == nil {
		return w.blit(dc, w.raster)
	}

	return w.presentGPU()
}

func (w *Window) presentGPU() error {
	if err := w.backend.Present(w.paced.Load() && w.syncFrame.Load()); err != nil {
		w.fallback()

		return err
	}

	w.frames++

	return nil
}

func (w *Window) fallback() {
	w.detachGPU()

	w.ctx.FullDirty = true
	w.Request()
}

func (w *Window) detachGPU() {
	if w.backend == nil {
		return
	}

	w.raster.DetachSink()
	w.backend.Close()

	w.backend = nil
}

func (w *Window) blit(dc uintptr, r *gpu.Raster) error {
	pixels := r.Pixels()
	if len(pixels) == 0 {
		return nil
	}

	width, height := r.Width(), r.Height()
	if width <= 0 || width > math.MaxInt32 || height <= 0 || height > math.MaxInt32 {
		return errors.New("win32: invalid bitmap dimensions")
	}

	header := bitmapHeader{size: 40, width: int32(width), height: -int32(height), planes: 1, bits: 32}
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

	if lines&0x80000000 != 0 {
		return errors.New("win32: cannot copy frame to window")
	}

	if lines > 0 {
		w.frames++
	}

	return nil
}

func (w *Window) render(full bool) error {
	if !w.active() || w.drawing {
		return nil
	}

	w.drawing = true

	defer func() { w.drawing = false }()

	w.pending.Store(false)

	w.next = time.Now().Add(time.Second / 60)
	if w.frame.Swap(false) && w.cb.OnFrame != nil {
		w.cb.OnFrame(w.cb.Data, w)
	}

	if !w.IsOpen() {
		return nil
	}

	full = full || w.raster.Width() != w.width || w.raster.Height() != w.height

	n, err := w.ctx.Render(w.raster, w.width, w.height, full)
	if err != nil {
		if w.backend != nil {
			w.fallback()
		}
	} else if n != 0 || full {
		err = w.Present(nil, w.raster)
	}

	if w.ctx.Animating() && !w.frame.Load() {
		w.syncFrame.Store(true)
		w.Request()
	}

	return err
}

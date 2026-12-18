// The common window contract: what any host toplevel offers applications and the shell. Platform hosts implement it behind the factory.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import (
	"time"

	"github.com/emad-elsaid/bui-go/gpu"
)

// HostWindow is one host toplevel: the Host seam, the Surface target and the
// event loop. Call sites that only open, drive or render a window take this.
type HostWindow interface {
	Host
	Surface

	Show()
	Close()
	Free()
	IsOpen() bool
	Run()
	RunFor(d time.Duration)
	Pump() int
	Running() bool
	Quit()

	GetSize() (w, h int)
	SetSize(width, height int)
	SetTitle(title string)

	Raster() *gpu.Raster
	Renderer() *Renderer
	RenderNow()
	RequestFrame(vsync bool)

	SetCallbacks(cb WindowCallbacks)
	Handle() uint32
	Frames() int

	// RendererName is the attached renderer, or software after a fallback.
	RendererName() string
	// GPUErr is the last attach or present failure that dropped the presenter.
	GPUErr() error

	WM(key string, a, b float64)
	WMGet(key string) (a, b float64, ok bool)
	SetProgress(state int, value float32) bool
}

// VSyncWindow optionally controls window frame pacing on the UI thread; compositors may still throttle presentation.
type VSyncWindow interface {
	// SetVSync reports whether the host accepted the requested pacing mode.
	SetVSync(on bool) bool
	// VSync reports whether the host paces frames, including presenter fallback.
	VSync() bool
}

// WindowCallbacks receives window events with Data passed through to each handler.
type WindowCallbacks struct {
	Data    any
	OnTimer func(data any, win HostWindow, id int)
	OnClose func(data any, win HostWindow) bool
	OnFrame func(data any, win HostWindow)
	OnFocus func(data any, win HostWindow, active bool)
	HitTest func(data any, win HostWindow, x, y int)
}

// Window areas returned by HitTest.
const (
	WindowAreaClient = iota
	WindowAreaDrag
	WindowAreaMin
	WindowAreaMax
	WindowAreaClose
)

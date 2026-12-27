// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import "image"

// Driver identifies a renderer by a lowercase key and probes it without opening a window.
type Driver interface {
	Name() string
	Probe() error
}

// Backend owns one rendering sink and its device resources.
type Backend interface {
	Sink() Sink
	Close()
}

// Offscreen copies a completed ARGB frame into caller-owned memory.
type Offscreen interface {
	Backend
	ReadFrame(dst []uint32) error
}

// OffscreenDriver opens a renderer without a native window.
type OffscreenDriver interface {
	Driver
	OpenOffscreen(rt *Runtime) (Offscreen, error)
}

// Readback also copies damaged regions into a shared presentation buffer.
type Readback interface {
	Offscreen
	FrameSize() (int, int)
	ReadFrameRegions(dst []uint32, regions [][4]int) error
}

// ReadbackDriver opens a shared-memory source at the initial frame size.
type ReadbackDriver interface {
	Driver
	OpenReadback(rt *Runtime, width, height int) (Readback, error)
}

// X11Surface presents directly to a borrowed Xlib window.
type X11Surface interface {
	Backend
	Present() error
	SetVSync(on bool) bool
}

// X11Driver opens a surface on the host's display, which must outlive the backend.
type X11Driver interface {
	Driver
	OpenX11(rt *Runtime, display uintptr, xid, visual uint32, width, height int) (X11Surface, error)
}

// Win32Surface presents a retained frame directly to a Win32 window.
type Win32Surface interface {
	Backend
	Present(vsync bool) error
}

// Win32Driver opens a surface for a borrowed window handle.
type Win32Driver interface {
	Driver
	OpenWin32(hwnd uintptr) (Win32Surface, error)
}

// AndroidSurface follows a borrowed native window across surface recreation.
type AndroidSurface interface {
	Offscreen
	SetAndroidWindow(window uintptr, screen, origin image.Point) error
	SurfaceAttached() bool
	Present() error
	Err() error
}

// AndroidDriver opens a renderer before the first native window is available.
type AndroidDriver interface {
	Driver
	OpenAndroid() (AndroidSurface, error)
}

// CocoaSurface submits frames to a Core Animation layer on the main thread.
type CocoaSurface interface {
	Backend
	SetDrawableSize(width, height int)
	SetDisplaySync(on bool)
	Presented() bool
	Err() error
}

// CocoaDriver returns a renderer and its autoreleased layer for the host to mount.
type CocoaDriver interface {
	Driver
	OpenCocoa() (CocoaSurface, uintptr, error)
}

// CanvasSurface retains undamaged pixels and reports browser context loss.
type CanvasSurface interface {
	Backend
	ContextLost() bool
	ContextLossEvent() string
}

// CanvasDriver opens a renderer on a DOM canvas element.
type CanvasDriver interface {
	Driver
	OpenCanvas(element any) (CanvasSurface, error)
}

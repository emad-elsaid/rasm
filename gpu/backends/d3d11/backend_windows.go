// SPDX-License-Identifier: GPL-3.0-or-later

// Package d3d11 renders the toolkit primitive stream to Direct3D 11 textures and Win32 swap chains.
package d3d11

import (
	"errors"
	"fmt"
	"syscall"
	"unsafe"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/internal/frame"
	"golang.org/x/sys/windows"
)

func systemProc(dll, name string) (*windows.Proc, error) {
	handle, err := windows.LoadLibraryEx(dll, 0, windows.LOAD_LIBRARY_SEARCH_SYSTEM32)
	if err != nil {
		return nil, err
	}

	lib := &windows.DLL{Name: dll, Handle: handle}

	proc, err := lib.FindProc(name)
	if err != nil {
		_ = lib.Release()
	}

	return proc, err
}

type object struct{ vtable *[115]uintptr }

// ID3D11DeviceContext vtable slots include IUnknown and ID3D11DeviceChild.
const (
	vsSetConstantBuffers   = 7
	psSetShaderResources   = 8
	psSetShader            = 9
	psSetSamplers          = 10
	vsSetShader            = 11
	draw                   = 13
	mapResource            = 14
	unmap                  = 15
	iaSetInputLayout       = 17
	iaSetVertexBuffers     = 18
	iaSetPrimitiveTopology = 24
	omSetRenderTargets     = 33
	omSetBlendState        = 35
	rsSetState             = 43
	rsSetViewports         = 44
	rsSetScissorRects      = 45
	copyResource           = 47
	updateSubresource      = 48
	clearRenderTargetView  = 50
	clearState             = 110
)

//go:uintptrescapes
func (o *object) call(slot int, args ...uintptr) uintptr {
	params := append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)
	result, _, _ := syscall.SyscallN(o.vtable[slot], params...)

	return result
}

func (o *object) release() {
	if o != nil {
		o.call(2)
	}
}

func check(op string, result uintptr) error {
	if result&0x80000000 != 0 {
		return fmt.Errorf("d3d11: %s failed (HRESULT %#08x)", op, result&0xffffffff)
	}

	return nil
}

type swapChainDesc struct {
	width, height, numerator, denominator, format, scanline, scaling uint32
	samples, quality, usage, buffers                                 uint32
	hwnd                                                             uintptr
	windowed, effect, flags                                          uint32
}

// Backend owns a device, its immediate context and a retained BGRA frame.
type Backend struct {
	createDevice, compileShader           *windows.Proc
	targets                               frame.Targets
	deferred                              *object
	device, context, swap                 *object
	target, view, staging                 *object
	width, height, limit                  int
	vs, ps, layout, constants, rasterizer *object
	blend, lcd, nearest, linear, white    *object
	vertices                              *object
	capacity                              int

	batch    frame.Builder
	sink     gpu.FuncSink
	atlas    *frame.GlyphAtlas
	pages    []page
	textures []texture
	images   *frame.Cache[imageKey, *object]
	err      error
}

// Available reports whether the system provides the required DLL entry points.
func Available() bool {
	var b Backend

	defer b.unload()

	return b.load() == nil
}

// New creates a hardware renderer for hwnd, or an offscreen renderer for zero.
func New(hwnd uintptr) (*Backend, error) {
	b := &Backend{atlas: frame.NewGlyphAtlas(0), images: frame.NewCache[imageKey, *object](0)}
	if err := b.load(); err != nil {
		b.unload()

		return nil, fmt.Errorf("d3d11: runtime or shader compiler unavailable: %w", err)
	}

	if err := b.open(hwnd); err != nil {
		b.Close()

		return nil, err
	}

	if err := b.pipeline(); err != nil {
		b.Close()

		return nil, err
	}

	b.white = b.upload(1, 1, []byte{255, 255, 255, 255})
	if err := b.err; err != nil {
		b.Close()

		return nil, err
	}

	b.sink = gpu.FuncSink{
		BeginFrameFunc: b.begin, EndFrameFunc: b.end, SampleFunc: b.sample,
		ScissorFunc: b.batch.Scissor, ClearRectFunc: b.batch.Clear, BorrowTriangles: true,
		TrianglesFunc: b.batch.Triangles, LinesFunc: b.batch.Lines, PointsFunc: b.batch.Points,
		SetTextResourcesFunc: b.batch.SetTextResources,
		FontFunc:             b.batch.SetFont, TextFunc: b.text, ImageFunc: b.image, MeshFunc: b.mesh,
	}
	b.targets.Bind(&b.sink, &b.batch, &Device{b}, b.limit, false, b.newSurface)

	return b, nil
}

// Sink accepts frames on the device's owning goroutine.
func (b *Backend) Sink() gpu.Sink {
	return &b.sink
}

// Err reports the first rendering failure or use after Close.
func (b *Backend) Err() error {
	return b.err
}

// Close releases all device resources and is safe to repeat.
func (b *Backend) Close() {
	b.targets.Close()
	b.deferred.release()

	if b.context != nil {
		b.context.call(clearState)
	}

	b.releaseTextures()
	b.releasePages()
	b.images.Each(func(_ imageKey, v *object) { v.release() })

	for _, o := range []*object{
		b.vertices, b.white, b.linear, b.nearest, b.lcd, b.blend, b.rasterizer,
		b.constants, b.layout, b.ps, b.vs, b.staging, b.view, b.target, b.swap, b.context, b.device,
	} {
		o.release()
	}

	b.unload()

	*b = Backend{err: errors.New("d3d11: backend closed")}
}

func (b *Backend) load() error {
	var err error

	b.createDevice, err = systemProc("d3d11.dll", "D3D11CreateDeviceAndSwapChain")
	if err != nil {
		return err
	}

	b.compileShader, err = systemProc("d3dcompiler_47.dll", "D3DCompile")

	return err
}

func (b *Backend) unload() {
	for _, proc := range []*windows.Proc{b.compileShader, b.createDevice} {
		if proc != nil {
			_ = proc.Dll.Release()
		}
	}
}

func (b *Backend) open(hwnd uintptr) error {
	const hardware, bgraSupport, sdkVersion = 1, 0x20, 7

	desc := swapChainDesc{format: bgra8, samples: 1, usage: 0x20, buffers: 2, hwnd: hwnd, windowed: 1}

	var (
		chain *swapChainDesc
		out   **object
	)

	if hwnd != 0 {
		chain, out = &desc, &b.swap
	}

	var level uint32

	levels := [...]uint32{0xb000, 0xa100, 0xa000}
	hr, _, _ := b.createDevice.Call(
		0,
		hardware,
		0,
		bgraSupport,
		uintptr(unsafe.Pointer(&levels[0])),
		uintptr(len(levels)),
		sdkVersion,
		uintptr(unsafe.Pointer(chain)),
		uintptr(unsafe.Pointer(out)),
		uintptr(unsafe.Pointer(&b.device)),
		uintptr(unsafe.Pointer(&level)),
		uintptr(unsafe.Pointer(&b.context)),
	)

	b.limit = 8192

	if level >= 0xb000 {
		b.limit = 16384
	}

	if err := check("create device", hr); err != nil || hwnd == 0 {
		return err
	}

	return b.disableFullscreen(hwnd)
}

func (b *Backend) disableFullscreen(hwnd uintptr) error {
	const getParent, makeWindowAssociation, noAltEnter = 6, 8, 2

	iid := windows.GUID{
		Data1: 0x7b7166ec,
		Data2: 0x21c7,
		Data3: 0x44ae,
		Data4: [8]byte{0xb2, 0x1a, 0xc9, 0xae, 0x32, 0x1a, 0xe3, 0x69},
	}

	var factory *object

	hr := b.swap.call(getParent, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&factory)))

	if err := check("get DXGI factory", hr); err != nil {
		return err
	}

	defer factory.release()

	return check("disable DXGI Alt+Enter", factory.call(makeWindowAssociation, hwnd, noAltEnter))
}

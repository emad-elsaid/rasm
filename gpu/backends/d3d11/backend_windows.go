// SPDX-License-Identifier: GPL-3.0-or-later

// Package d3d11 renders the toolkit primitive stream to Direct3D 11 textures and Win32 swap chains.
package d3d11

import (
	"errors"
	"fmt"
	"math"
	"runtime"
	"strings"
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
	images   *frame.Cache[frame.ImageKey, *object]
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
	b := &Backend{atlas: frame.NewGlyphAtlas(0), images: frame.NewCache[frame.ImageKey, *object](0)}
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
	b.images.Each(func(_ frame.ImageKey, v *object) { v.release() })

	for _, o := range []*object{
		b.vertices, b.white, b.linear, b.nearest, b.lcd, b.blend, b.rasterizer,
		b.constants, b.layout, b.ps, b.vs, b.staging, b.view, b.target, b.swap, b.context, b.device,
	} {
		o.release()
	}

	b.unload()

	*b = Backend{err: errors.New("d3d11: backend closed")}
}

// Present copies the retained GPU texture to the swap chain without CPU readback.
func (b *Backend) Present(vsync bool) error {
	if b.err != nil {
		return b.err
	}

	if b.swap == nil || b.target == nil {
		return errors.New("d3d11: no window frame")
	}

	iid := windows.GUID{
		Data1: 0x6f15aaf2,
		Data2: 0xd208,
		Data3: 0x4e89,
		Data4: [8]byte{0x9a, 0xb4, 0x48, 0x95, 0x35, 0xd3, 0x4f, 0x9c},
	}

	var back *object

	hr := b.swap.call(9, 0, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&back)))

	if err := check("get back buffer", hr); err != nil {
		b.err = err

		return err
	}

	b.context.call(copyResource, uintptr(unsafe.Pointer(back)), uintptr(unsafe.Pointer(b.target)))
	back.release()

	var interval uintptr

	if vsync {
		interval = 1
	}

	b.err = check("present", b.swap.call(8, interval, 0))

	return b.err
}

// ReadFrame returns the last completed frame as top-down premultiplied ARGB pixels.
func (b *Backend) ReadFrame() ([]uint32, error) {
	if b.err != nil {
		return nil, b.err
	}

	if b.target == nil {
		return nil, errors.New("d3d11: no frame")
	}

	if b.staging == nil {
		desc := surfaceDesc(b.width, b.height, bgra8)

		desc.usage, desc.cpu = 3, 0x20000
		b.staging = b.newTexture(desc)

		if b.err != nil {
			return nil, b.err
		}
	}

	b.context.call(copyResource, uintptr(unsafe.Pointer(b.staging)), uintptr(unsafe.Pointer(b.target)))

	var mapped mapping

	hr := b.context.call(mapResource, uintptr(unsafe.Pointer(b.staging)), 0, 1, 0, uintptr(unsafe.Pointer(&mapped)))

	if err := check("map readback", hr); err != nil {
		b.err = err

		return nil, err
	}

	defer b.context.call(unmap, uintptr(unsafe.Pointer(b.staging)), 0)

	out := make([]uint32, b.width*b.height)

	for y := range b.height {
		row := unsafe.Add(mapped.data, y*int(mapped.pitch))
		copy(out[y*b.width:], unsafe.Slice((*uint32)(row), b.width))
	}

	return out, nil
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

func (b *Backend) begin(w, h int) {
	if b.err != nil {
		return
	}

	if b.atlas.Stale(b.batch.TextResources()) {
		b.releasePages()
		b.atlas.Reset()
	}

	b.batch.Begin(w, h)
}

func (b *Backend) end() error {
	defer b.targets.End()
	defer b.releaseTextures()

	if b.err != nil || b.batch.Width() == 0 || b.batch.Height() == 0 {
		return b.Err()
	}

	if err := b.resize(b.batch.Width(), b.batch.Height()); err != nil {
		b.err = err

		return b.Err()
	}

	if len(b.batch.Draws()) == 0 {
		return b.Err()
	}

	b.updatePages()

	if err := b.uploadVertices(); err != nil {
		b.err = err

		return b.Err()
	}

	b.draw()

	return b.Err()
}

func (b *Backend) uploadVertices() error {
	data := b.batch.Data()
	draws := b.batch.Draws()
	n := len(data)

	for i := range draws {
		if draws[i].Kind == frame.DrawClear {
			draws[i].First, draws[i].Count = n/frame.VertexBytes, 3

			n += 3 * frame.VertexBytes
		}
	}

	if n <= 0 || n > 1<<30 {
		return errors.New("d3d11: invalid vertex buffer size")
	}

	if n > b.capacity {
		b.vertices.release()

		b.vertices = nil
		b.capacity = max(n, 64<<10)

		d := bufferDesc{bytes: frame.Uint32(b.capacity), usage: 2, bind: 1, cpu: 0x10000}
		hr := b.device.call(3, uintptr(unsafe.Pointer(&d)), 0, uintptr(unsafe.Pointer(&b.vertices)))

		if err := check("create vertex buffer", hr); err != nil {
			return err
		}
	}

	var mapped mapping

	hr := b.context.call(mapResource, uintptr(unsafe.Pointer(b.vertices)), 0, 4, 0, uintptr(unsafe.Pointer(&mapped)))

	if err := check("map dynamic vertices", hr); err != nil {
		return err
	}

	copy(unsafe.Slice((*byte)(mapped.data), n), data)

	for _, d := range draws {
		if d.Kind == frame.DrawClear {
			dst := unsafe.Add(mapped.data, d.First*frame.VertexBytes)
			b.clearTriangle((*[3][8]float32)(dst), d.Color)
		}
	}

	b.context.call(unmap, uintptr(unsafe.Pointer(b.vertices)), 0)

	stride, offset := uint32(frame.VertexBytes), uint32(0)
	b.context.call(
		iaSetVertexBuffers,
		0,
		1,
		uintptr(unsafe.Pointer(&b.vertices)),
		uintptr(unsafe.Pointer(&stride)),
		uintptr(unsafe.Pointer(&offset)),
	)

	return nil
}

func (b *Backend) clearTriangle(dst *[3][8]float32, c [4]float32) {
	for i := range dst {
		dst[i] = [8]float32{0, 0, c[0], c[1], c[2], c[3]}
	}

	dst[1][0] = float32(b.width * 2)
	dst[2][1] = float32(b.height * 2)
}

func (b *Backend) draw() {
	var (
		bound texture
		kind  frame.DrawKind
		clip  [4]int32
	)

	for _, d := range b.batch.Draws() {
		box, ok := b.scissor(d.Scissor)
		if !ok {
			continue
		}

		if box != clip {
			clip = box
			b.context.call(rsSetScissorRects, 1, uintptr(unsafe.Pointer(&clip)))
		}

		if kind != d.Kind || d.Kind == frame.DrawLCD {
			kind = d.Kind
			b.setBlend(d)
			if b.err != nil {
				break
			}
		}

		t := texture{b.white, b.nearest}
		if d.Texture <= frame.TargetSlot {
			t = texture{frame.Sample[*surface](&b.targets, d.Texture).sample, b.linear}
		} else if d.Texture != frame.BlankTexture {
			t = b.textures[d.Texture]
		}

		if bound.view != t.view {
			b.context.call(psSetShaderResources, 0, 1, uintptr(unsafe.Pointer(&t.view)))
		}

		if bound.sampler != t.sampler {
			b.context.call(psSetSamplers, 0, 1, uintptr(unsafe.Pointer(&t.sampler)))
		}

		bound = t

		b.context.call(draw, uintptr(d.Count), uintptr(d.First))
	}

	var empty *object

	b.context.call(psSetShaderResources, 0, 1, uintptr(unsafe.Pointer(&empty)))
}

func (b *Backend) setBlend(d frame.Draw) {
	var state *object

	switch d.Kind {
	case frame.DrawRounded:
		b.err = errors.New("d3d11: unexpected rounded box instances")

		return
	case frame.DrawTriangles:
		state = b.blend
	case frame.DrawClear:
		state = nil
	case frame.DrawLCD:
		state = b.lcd
	}

	b.context.call(omSetBlendState, uintptr(unsafe.Pointer(state)), uintptr(unsafe.Pointer(&d.Color)), 0xffffffff)
}

func (b *Backend) scissor(r [4]int) ([4]int32, bool) {
	x, y, w, h := r[0], r[1], r[2], r[3]
	if w <= 0 || h <= 0 {
		return [4]int32{0, 0, frame.Int32(b.width), frame.Int32(b.height)}, true
	}

	if x >= b.width || y >= b.height || x <= -w || y <= -h {
		return [4]int32{}, false
	}

	right, bottom := x+min(w, b.width-x), y+min(h, b.height-y)

	return [4]int32{frame.Int32(max(0, x)), frame.Int32(max(0, y)), frame.Int32(right), frame.Int32(bottom)}, true
}

func (b *Backend) compile(entry, profile string) (*object, error) {
	var code, diagnostics *object

	hr, _, _ := b.compileShader.Call(uintptr(unsafe.Pointer(unsafe.StringData(shader))), uintptr(len(shader)), 0, 0, 0,
		uintptr(unsafe.Pointer(unsafe.StringData(entry))), uintptr(unsafe.Pointer(unsafe.StringData(profile))),
		0, 0, uintptr(unsafe.Pointer(&code)), uintptr(unsafe.Pointer(&diagnostics)))

	defer diagnostics.release()

	if err := check("compile "+entry[:len(entry)-1], hr); err != nil {
		code.release()

		if diagnostics == nil {
			return nil, err
		}

		buf := make([]byte, min(diagnostics.call(4), 4096))
		move := windows.NewLazySystemDLL("kernel32.dll").NewProc("RtlMoveMemory")

		_, _, _ = move.Call(uintptr(unsafe.Pointer(unsafe.SliceData(buf))), diagnostics.call(3), uintptr(len(buf)))

		return nil, fmt.Errorf("%w: %s", err, strings.TrimRight(string(buf), "\x00\r\n"))
	}

	return code, nil
}

func (b *Backend) pipeline() error {
	if err := b.shaders(); err != nil {
		return err
	}

	r := rasterizerDesc{fill: 3, cull: 1, clip: 1, scissor: 1}
	hr := b.device.call(22, uintptr(unsafe.Pointer(&r)), uintptr(unsafe.Pointer(&b.rasterizer)))

	if err := check("create rasterizer", hr); err != nil {
		return err
	}

	if err := b.sampler(&b.nearest, 0); err != nil {
		return err
	}

	if err := b.sampler(&b.linear, 0x15); err != nil {
		return err
	}

	const one, inverseColor, inverseAlpha, blendFactor = 2, 4, 6, 14

	if err := b.blending(&b.blend, one, inverseAlpha); err != nil {
		return err
	}

	if err := b.blending(&b.lcd, blendFactor, inverseColor); err != nil {
		return err
	}

	constants := bufferDesc{bytes: 16, bind: 4}

	hr = b.device.call(3, uintptr(unsafe.Pointer(&constants)), 0, uintptr(unsafe.Pointer(&b.constants)))

	if err := check("create viewport buffer", hr); err != nil {
		return err
	}

	b.context.call(iaSetInputLayout, uintptr(unsafe.Pointer(b.layout)))
	b.context.call(iaSetPrimitiveTopology, 4) // Triangle list
	b.context.call(vsSetShader, uintptr(unsafe.Pointer(b.vs)), 0, 0)
	b.context.call(vsSetConstantBuffers, 0, 1, uintptr(unsafe.Pointer(&b.constants)))
	b.context.call(psSetShader, uintptr(unsafe.Pointer(b.ps)), 0, 0)
	b.context.call(rsSetState, uintptr(unsafe.Pointer(b.rasterizer)))

	return nil
}

func (b *Backend) shaders() error {
	vs, err := b.compile("geometry\x00", "vs_4_0\x00")
	if err != nil {
		return err
	}
	defer vs.release()

	ps, err := b.compile("shade\x00", "ps_4_0\x00")
	if err != nil {
		return err
	}
	defer ps.release()

	hr := b.device.call(12, vs.call(3), vs.call(4), 0, uintptr(unsafe.Pointer(&b.vs)))
	if err := check("create vertex shader", hr); err != nil {
		return err
	}

	hr = b.device.call(15, ps.call(3), ps.call(4), 0, uintptr(unsafe.Pointer(&b.ps)))
	if err := check("create pixel shader", hr); err != nil {
		return err
	}

	const float2, float4 = 16, 2

	layout := [...]inputElement{
		{name: unsafe.StringData("POSITION\x00"), format: float2, offset: frame.PosOffset},
		{name: unsafe.StringData("COLOR\x00"), format: float4, offset: frame.ColOffset},
		{name: unsafe.StringData("TEXCOORD\x00"), format: float2, offset: frame.UVOffset},
	}

	hr = b.device.call(
		11,
		uintptr(unsafe.Pointer(&layout[0])),
		uintptr(len(layout)),
		vs.call(3),
		vs.call(4),
		uintptr(unsafe.Pointer(&b.layout)),
	)
	runtime.KeepAlive(layout)

	return check("create input layout", hr)
}

func (b *Backend) sampler(dst **object, filter uint32) error {
	s := samplerDesc{filter: filter, u: 3, v: 3, w: 3, anisotropy: 1, comparison: 1}

	return check("create sampler", b.device.call(23, uintptr(unsafe.Pointer(&s)), uintptr(unsafe.Pointer(dst))))
}

func (b *Backend) blending(dst **object, srcFactor, dstFactor uint32) error {
	var d blendDesc

	t := &d.targets[0]

	t.enabled, t.src, t.dst, t.op = 1, srcFactor, dstFactor, 1
	t.srcAlpha, t.dstAlpha, t.opAlpha, t.mask = 2, 6, 1, 15

	return check("create blend state", b.device.call(20, uintptr(unsafe.Pointer(&d)), uintptr(unsafe.Pointer(dst))))
}

func (b *Backend) newSurface(w, h int) (frame.Surface, error) {
	if b.deferred == nil {
		hr := b.device.call(27, 0, uintptr(unsafe.Pointer(&b.deferred)))
		if err := check("create deferred context", hr); err != nil {
			return nil, err
		}
	}

	s := &surface{b: b}
	desc := surfaceDesc(w, h, bgra8)

	desc.bind = 0x20 | 8

	hr := b.device.call(5, uintptr(unsafe.Pointer(&desc)), 0, uintptr(unsafe.Pointer(&s.tex)))

	if err := check("create widget texture", hr); err != nil {
		return nil, err
	}

	hr = b.device.call(9, uintptr(unsafe.Pointer(s.tex)), 0, uintptr(unsafe.Pointer(&s.view)))
	if err := check("create widget color view", hr); err != nil {
		s.Release()

		return nil, err
	}

	hr = b.device.call(7, uintptr(unsafe.Pointer(s.tex)), 0, uintptr(unsafe.Pointer(&s.sample)))
	if err := check("create widget sampling view", hr); err != nil {
		s.Release()

		return nil, err
	}

	return s, nil
}

func (b *Backend) sample(x, y int) (uint32, bool) {
	if x < 0 || y < 0 || x >= b.width || y >= b.height {
		return 0, false
	}

	pixels, err := b.ReadFrame()
	if err != nil {
		return 0, false
	}

	return pixels[y*b.width+x], true
}

func (b *Backend) resize(w, h int) error {
	if w == b.width && h == b.height {
		return nil
	}

	if !frame.TextureFits(w, h, b.limit) {
		return errors.New("d3d11: invalid render size")
	}

	b.context.call(omSetRenderTargets, 0, 0, 0)
	b.staging.release()
	b.view.release()
	b.target.release()

	b.staging, b.view, b.target = nil, nil, nil
	if b.swap != nil {
		hr := b.swap.call(13, 0, uintptr(w), uintptr(h), bgra8, 0)
		if err := check("resize swap chain", hr); err != nil {
			return err
		}
	}

	d := surfaceDesc(w, h, bgra8)

	d.bind = 0x20
	b.target = b.newTexture(d)

	if b.err != nil {
		return b.err
	}

	hr := b.device.call(9, uintptr(unsafe.Pointer(b.target)), 0, uintptr(unsafe.Pointer(&b.view)))
	if err := check("create render target view", hr); err != nil {
		return err
	}

	b.width, b.height = w, h

	viewport := [6]float32{0, 0, float32(w), float32(h), 0, 1}

	var blank [4]float32

	b.context.call(rsSetViewports, 1, uintptr(unsafe.Pointer(&viewport)))
	b.context.call(omSetRenderTargets, 1, uintptr(unsafe.Pointer(&b.view)), 0)
	b.context.call(clearRenderTargetView, uintptr(unsafe.Pointer(b.view)), uintptr(unsafe.Pointer(&blank)))
	b.context.call(
		updateSubresource,
		uintptr(unsafe.Pointer(b.constants)),
		0,
		0,
		uintptr(unsafe.Pointer(&viewport[2])),
		0,
		0,
	)

	return nil
}

func (b *Backend) newTexture(d textureDesc) *object {
	if b.err != nil {
		return nil
	}

	var tex *object

	hr := b.device.call(5, uintptr(unsafe.Pointer(&d)), 0, uintptr(unsafe.Pointer(&tex)))

	b.err = check("create texture", hr)

	return tex
}

func (b *Backend) upload(w, h int, pixels []byte) *object {
	if !frame.TextureFits(w, h, b.limit) || len(pixels) < w*h*4 {
		return nil
	}

	tex, view := b.sampled(w, h)
	if tex == nil {
		return nil
	}

	b.context.call(
		updateSubresource,
		uintptr(unsafe.Pointer(tex)),
		0,
		0,
		uintptr(unsafe.Pointer(&pixels[0])),
		uintptr(w*4),
		0,
	)
	tex.release()

	return view
}

func (b *Backend) sampled(w, h int) (texture, resourceView *object) {
	d := surfaceDesc(w, h, rgba8)

	d.bind = 8

	tex := b.newTexture(d)

	if tex == nil {
		return nil, nil
	}

	var view *object

	hr := b.device.call(7, uintptr(unsafe.Pointer(tex)), 0, uintptr(unsafe.Pointer(&view)))

	if err := check("create shader resource view", hr); err != nil {
		tex.release()

		b.err = err

		return nil, nil
	}

	return tex, view
}

func (b *Backend) slot(view *object, nearest bool) int {
	if view == nil {
		return frame.BlankTexture
	}

	filter := b.linear
	if nearest {
		filter = b.nearest
	}

	b.textures = append(b.textures, texture{view, filter})

	return len(b.textures) - 1
}

func (b *Backend) releaseTextures() {
	for _, t := range b.textures {
		t.view.release()
	}

	b.textures = b.textures[:0]

	for i := range b.pages {
		b.pages[i].slot = -1
	}
}

func (b *Backend) releasePages() {
	for _, p := range b.pages {
		p.view.release()
		p.resource.release()
	}

	b.pages = nil
}

func (b *Backend) image(x, y, w, h float32, img *gpu.Pixmap, src *[4]float32, alpha float32, flags int) {
	uv, tint, ok := frame.ImageQuad(img, src, w, h, alpha)
	if !ok || !frame.TextureFits(img.W, img.H, b.limit) {
		return
	}

	view := b.imageView(img)
	if view == nil {
		return
	}

	slot := b.slot(view, flags&gpu.ImageNearest != 0)
	b.batch.TexturedQuad([4]float32{x, y, w, h}, uv, tint, slot)
}

func (b *Backend) imageView(img *gpu.Pixmap) *object {
	key := frame.ImageKeyOf(img, false)
	if view, found := b.images.Get(key); found {
		view.call(1) // AddRef for this frame

		return view
	}

	view := b.upload(img.W, img.H, frame.PixmapRGBA(img))
	if view == nil || img.Key == (gpu.PixmapKey{}) {
		return view
	}

	view.call(1)

	if old, evicted := b.images.Put(key, view); evicted {
		old.release()
	}

	return view
}

func (b *Backend) mesh(vertices []gpu.MeshVertex, indices []uint32, id *gpu.Texture, flags int, x, y float32) {
	if b.err != nil || len(vertices) == 0 || len(indices) < 3 {
		return
	}

	slot := frame.BlankTexture

	if id != nil {
		w, h, data, _, err := frame.MeshTexture(id, b.limit)
		if err != nil {
			b.err = fmt.Errorf("d3d11: %w", err)

			return
		}

		slot = b.slot(b.upload(w, h, frame.PremultiplyRGBA(data)), flags&gpu.MeshNearest != 0)
	}

	b.batch.Mesh(vertices, indices, slot, x, y)
}

func (b *Backend) text(x, y float32, s string, size float32, color [4]float32) {
	if s == "" || size <= 0 || color[3] <= 0 {
		return
	}

	if b.atlas.DrawGlyphs(&b.batch, x, y, s, size, color, b.pageSlot) {
		return
	}

	run, _ := b.batch.TextResources().PrepareText(b.batch.FontFamily(), b.batch.FontFlags(), size, s)
	_, w, h, ox, oy, ok := run.Mask()

	if !ok || !frame.TextureFits(w, h, b.limit) {
		return
	}

	slot := b.slot(b.upload(w, h, frame.TextRGBA(run)), true)

	x = float32(math.Floor(float64(x)+0.5)) - float32(ox)
	y = float32(math.Floor(float64(y)+0.5)) - float32(oy)
	b.batch.TextQuad([4]float32{x, y, float32(w), float32(h)}, color, slot)
}

func (b *Backend) pageSlot(i int, p *frame.AtlasPage) int {
	if i == len(b.pages) {
		tex, view := b.sampled(p.W, p.H)
		if tex == nil {
			return -1
		}

		b.pages = append(b.pages, page{tex, view, -1})
	}

	entry := &b.pages[i]
	if entry.slot < 0 {
		entry.view.call(1)

		entry.slot = b.slot(entry.view, true)
	}

	return entry.slot
}

func (b *Backend) updatePages() {
	for i, entry := range b.pages {
		p := b.atlas.Pages[i]
		x, y, w, h, dirty := p.DirtyRect()

		if !dirty {
			continue
		}

		box := [6]uint32{frame.Uint32(x), frame.Uint32(y), 0, frame.Uint32(x + w), frame.Uint32(y + h), 1}
		data := &p.Pix[(y*p.W+x)*4]
		b.context.call(updateSubresource, uintptr(unsafe.Pointer(entry.resource)), 0, uintptr(unsafe.Pointer(&box)),
			uintptr(unsafe.Pointer(data)), uintptr(p.W*4), 0)
		p.ClearDirty()
	}
}

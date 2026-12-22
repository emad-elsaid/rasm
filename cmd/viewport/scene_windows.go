// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"errors"
	"fmt"
	"math"
	"syscall"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/d3d11"
	"golang.org/x/sys/windows"
)

const hlsl = clay + `
cbuffer Camera : register(b0) { float4 rotation; float2 scale; };
struct Varying { float4 pos : SV_POSITION; float3 normal : NORMAL; };
Varying geometry(float2 xy : TEXCOORD0, float2 znx : TEXCOORD1, float2 nyz : TEXCOORD2) {
    Varying v;
    v.pos = project(orbit(float3(xy,znx.x)*2, rotation),scale);
    v.normal = orbit(float3(znx.y,nyz),rotation);
    return v;
}
float4 shade(Varying v) : SV_TARGET { return lightClay(v.normal); }
`

type com uintptr

func (o com) method(slot int) uintptr {
	table := **(***[115]uintptr)(unsafe.Pointer(&o))

	return table[slot]
}

//go:uintptrescapes
func (o com) call(slot int, args ...uintptr) uintptr {
	result, _, _ := syscall.SyscallN(o.method(slot), append([]uintptr{uintptr(o)}, args...)...)

	return result
}

func (o com) release() {
	if o != 0 {
		o.call(2)
	}
}

type scene struct {
	clearDepth                                                    func(com, com, uint32, float32, uint8)
	device, vs, ps, layout, vertices, uniforms, rasterizer, depth com
	width, height                                                 int
}

func newScene(ctx gpu.Context) (renderer, error) {
	c, ok := ctx.(*d3d11.Context)
	if !ok {
		return nil, errors.New("viewport: expected a D3D11 context")
	}

	device, ok := c.Device().(*d3d11.Device)
	if !ok {
		return nil, errors.New("viewport: expected a D3D11 device")
	}

	s := &scene{device: com(device.Handle())}
	context := com(c.DeviceContext())
	purego.RegisterFunc(&s.clearDepth, context.method(53))

	for _, init := range []func() error{s.shaders, s.buffers} {
		if err := init(); err != nil {
			s.close()

			return nil, err
		}
	}

	return s, nil
}

func checkHR(op string, hr uintptr) error {
	if hr&0x80000000 != 0 {
		return fmt.Errorf("viewport: %s: HRESULT %#x", op, hr&math.MaxUint32)
	}

	return nil
}

func compile(entry, profile string) (com, error) {
	compiler := windows.NewLazySystemDLL("d3dcompiler_47.dll").NewProc("D3DCompile")

	var code, diagnostics com

	hr, _, _ := compiler.Call(uintptr(unsafe.Pointer(unsafe.StringData(hlsl))), uintptr(len(hlsl)), 0, 0, 0,
		uintptr(unsafe.Pointer(unsafe.StringData(entry))), uintptr(unsafe.Pointer(unsafe.StringData(profile))),
		0, 0, uintptr(unsafe.Pointer(&code)), uintptr(unsafe.Pointer(&diagnostics)))

	defer diagnostics.release()

	return code, checkHR("compile "+entry[:len(entry)-1], hr)
}

func (s *scene) shaders() error {
	vs, err := compile("geometry\x00", "vs_4_0\x00")
	if err != nil {
		return err
	}
	defer vs.release()

	ps, err := compile("shade\x00", "ps_4_0\x00")
	if err != nil {
		return err
	}
	defer ps.release()

	hr := s.device.call(12, vs.call(3), vs.call(4), 0, uintptr(unsafe.Pointer(&s.vs)))
	if err := checkHR("vertex shader", hr); err != nil {
		return err
	}

	hr = s.device.call(15, ps.call(3), ps.call(4), 0, uintptr(unsafe.Pointer(&s.ps)))
	if err := checkHR("pixel shader", hr); err != nil {
		return err
	}

	var elements [3]struct {
		name                                     *byte
		index, format, slot, offset, class, step uint32
	}

	for i := range elements {
		e := &elements[i]

		e.name = unsafe.StringData("TEXCOORD\x00")
		e.index, e.format, e.offset = uint32(i), 37, uint32(i*4)
	}

	hr = s.device.call(
		11,
		uintptr(unsafe.Pointer(&elements)),
		3,
		vs.call(3),
		vs.call(4),
		uintptr(unsafe.Pointer(&s.layout)),
	)

	return checkHR("input layout", hr)
}

func (s *scene) buffers() error {
	size := uint64(len(mesh))
	if size > math.MaxUint32 {
		return errors.New("viewport: mesh exceeds the D3D11 buffer size limit")
	}

	desc := [6]uint32{uint32(size), 1, 1}
	data := struct {
		ptr          *byte
		pitch, slice uint32
	}{ptr: unsafe.StringData(mesh)}
	hr := s.device.call(
		3,
		uintptr(unsafe.Pointer(&desc)),
		uintptr(unsafe.Pointer(&data)),
		uintptr(unsafe.Pointer(&s.vertices)),
	)

	if err := checkHR("vertices", hr); err != nil {
		return err
	}

	desc = [6]uint32{32, 0, 4}
	hr = s.device.call(3, uintptr(unsafe.Pointer(&desc)), 0, uintptr(unsafe.Pointer(&s.uniforms)))

	if err := checkHR("camera", hr); err != nil {
		return err
	}

	raster := [10]uint32{0: 3, 1: 1, 6: 1}

	hr = s.device.call(22, uintptr(unsafe.Pointer(&raster)), uintptr(unsafe.Pointer(&s.rasterizer)))

	return checkHR("rasterizer", hr)
}

func (s *scene) resize(w, h int) error {
	if w < 1 || h < 1 || int64(w) > math.MaxUint32 || int64(h) > math.MaxUint32 {
		return errors.New("viewport: invalid depth texture size")
	}

	desc := [11]uint32{uint32(w), uint32(h), 1, 1, 55, 1, 8: 0x40}

	var texture, depth com

	hr := s.device.call(5, uintptr(unsafe.Pointer(&desc)), 0, uintptr(unsafe.Pointer(&texture)))

	if err := checkHR("depth texture", hr); err != nil {
		return err
	}

	defer texture.release()

	hr = s.device.call(10, uintptr(texture), 0, uintptr(unsafe.Pointer(&depth)))
	if err := checkHR("depth view", hr); err != nil {
		return err
	}

	s.depth.release()

	s.depth, s.width, s.height = depth, w, h

	return nil
}

func (s *scene) draw(ctx gpu.Context, cam camera) error {
	c, ok := ctx.(*d3d11.Context)
	if !ok {
		return errors.New("viewport: expected a D3D11 context")
	}

	w, h := ctx.Target().Size()

	if w != s.width || h != s.height {
		if err := s.resize(w, h); err != nil {
			return err
		}
	}

	d := com(c.DeviceContext())
	rt := c.RenderTargetView()
	bg := [4]float32{.095, .115, .15, 1}

	d.call(33, 1, uintptr(unsafe.Pointer(&rt)), uintptr(s.depth))
	d.call(50, rt, uintptr(unsafe.Pointer(&bg)))
	s.clearDepth(d, s.depth, 1, 1, 0)
	d.call(43, uintptr(s.rasterizer))

	d.call(48, uintptr(s.uniforms), 0, 0, uintptr(unsafe.Pointer(&cam)), 0, 0)
	d.call(7, 0, 1, uintptr(unsafe.Pointer(&s.uniforms)))
	d.call(11, uintptr(s.vs), 0, 0)
	d.call(9, uintptr(s.ps), 0, 0)

	step, offset := uint32(stride), uint32(0)

	d.call(17, uintptr(s.layout))
	d.call(
		18,
		0,
		1,
		uintptr(unsafe.Pointer(&s.vertices)),
		uintptr(unsafe.Pointer(&step)),
		uintptr(unsafe.Pointer(&offset)),
	)
	d.call(24, 4)
	d.call(13, uintptr(len(mesh)/stride), 0)

	return nil
}

func (s *scene) close() {
	for _, obj := range []com{s.depth, s.rasterizer, s.uniforms, s.vertices, s.layout, s.ps, s.vs} {
		obj.release()
	}
}

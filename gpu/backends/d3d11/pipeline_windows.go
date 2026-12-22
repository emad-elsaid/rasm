// SPDX-License-Identifier: GPL-3.0-or-later

package d3d11

import (
	"fmt"
	"runtime"
	"strings"
	"unsafe"

	"github.com/emad-elsaid/rasm/gpu/backends/internal/frame"
	"golang.org/x/sys/windows"
)

const shader = `
cbuffer View : register(b0) { float2 size; };
Texture2D image : register(t0);
SamplerState filtering : register(s0);
struct Varying {
    float4 pos : SV_POSITION;
    float4 color : COLOR;
    float2 uv : TEXCOORD;
};
Varying geometry(float2 pos : POSITION, float4 color : COLOR, float2 uv : TEXCOORD) {
    Varying v;
    v.pos = float4(pos / size * float2(2, -2) + float2(-1, 1), 0, 1);
    v.color = color;
    v.uv = uv;
    return v;
}
float4 shade(Varying v) : SV_TARGET {
    return image.Sample(filtering, v.uv) * v.color;
}`

type inputElement struct {
	name                                     *byte
	index, format, slot, offset, class, step uint32
}

type rasterizerDesc struct {
	fill, cull, ccw, bias             uint32
	clamp, slope                      float32
	clip, scissor, multisample, lines uint32
}

type samplerDesc struct {
	filter, u, v, w        uint32
	bias                   float32
	anisotropy, comparison uint32
	border                 [4]float32
	minLOD, maxLOD         float32
}

type blendDesc struct {
	coverage, independent uint32
	targets               [8]struct{ enabled, src, dst, op, srcAlpha, dstAlpha, opAlpha, mask uint32 }
}

type bufferDesc struct{ bytes, usage, bind, cpu, misc, stride uint32 }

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

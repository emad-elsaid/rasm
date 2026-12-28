// SPDX-License-Identifier: GPL-3.0-or-later

package d3d11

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
	targets               [8]blendTarget
}

type blendTarget struct {
	enabled, src, dst, op, srcAlpha, dstAlpha, opAlpha, mask uint32
}

type bufferDesc struct{ bytes, usage, bind, cpu, misc, stride uint32 }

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

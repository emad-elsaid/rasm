//go:build !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package metal

const shaders = `
#include <metal_stdlib>
using namespace metal;

struct Vertex {
    packed_float2 pos;
    packed_float4 color;
    packed_float2 uv;
};
struct Varying {
    float4 position [[position]];
    float4 color;
    float2 uv;
};
vertex Varying geometry(uint id [[vertex_id]],
                        const device Vertex *vertices [[buffer(0)]],
                        constant float2 &size [[buffer(1)]]) {
    Vertex v = vertices[id];
    float2 p = float2(v.pos) / size * float2(2, -2) + float2(-1, 1);
    return {float4(p, 0, 1), float4(v.color), float2(v.uv)};
}
fragment float4 shade(Varying in [[stage_in]], texture2d<float> image [[texture(0)]],
                      sampler filterState [[sampler(0)]]) {
    return in.color * image.sample(filterState, in.uv);
}
vertex float4 fullscreen(uint id [[vertex_id]]) {
    return float4(id == 1 ? 3.0 : -1.0, id == 2 ? 3.0 : -1.0, 0, 1);
}
fragment float4 replaceColor(constant float4 &color [[buffer(0)]]) {
    return color;
}`

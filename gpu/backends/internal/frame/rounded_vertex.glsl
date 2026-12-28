// SPDX-License-Identifier: GPL-3.0-or-later

layout(location = 0) in vec4 rect;
layout(location = 1) in vec4 shape;
layout(location = 2) in vec4 inner1;
layout(location = 3) in vec4 inner2;
layout(location = 4) in vec4 outline;
layout(location = 5) in vec4 emboss;

void main() {
    int flags = int(shape.w);
    u_box[0] = vec4(shape.xyz, float(flags & 16));
    u_box[1] = vec4(ivec4(flags) >> ivec4(0, 1, 2, 3) & 1);
    u_box[2] = inner1;
    u_box[3] = inner2;
    u_box[4] = outline;
    u_box[5] = emboss;

    vec2 extent = rect.zw * 0.5;
    vec2 corner = vec2(vertexID & 1, vertexID >> 1);
    vec2 p = mix(-extent - 0.5, extent + 0.5, corner);
    if (corner.y > 0.0 && emboss.a > 0.0)
        p.y += shape.z;
    local = vec4(p, extent);
    vec2 pos = (rect.xy + extent + p) / u_view * 2.0 - 1.0;
    gl_Position = vec4(pos.x, pos.y * ySign, 0.0, 1.0);
}

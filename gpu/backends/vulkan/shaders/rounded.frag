#version 450
// SPDX-License-Identifier: GPL-3.0-or-later
#extension GL_GOOGLE_include_directive : require

layout(location = 0) in vec4 local;
layout(location = 1) flat in vec4 u_box[6];
layout(location = 0) out vec4 color;

#include "../../internal/frame/rounded.glsl"

void main() {
    color = roundedBox(local.xy, local.zw);
}

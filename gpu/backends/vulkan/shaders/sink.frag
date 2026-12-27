#version 450
// SPDX-License-Identifier: GPL-3.0-or-later
#extension GL_GOOGLE_include_directive : require

layout(location = 0) in vec4 v_col;
layout(location = 1) in vec2 v_uv;

layout(binding = 0) uniform sampler2D u_tex;
layout(push_constant) uniform Box {
  layout(offset = 16) vec4 u_box[6];
};

#include "../../internal/frame/rounded.glsl"

layout(location = 0) out vec4 o_col;

void main() {
  if (v_col.a < -0.5) {
    o_col = roundedBox(v_uv, v_col.xy);
    return;
  }
  o_col = v_col * texture(u_tex, v_uv);
}

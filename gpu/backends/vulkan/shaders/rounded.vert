#version 450
// SPDX-License-Identifier: GPL-3.0-or-later
#extension GL_GOOGLE_include_directive : require

#define vertexID gl_VertexIndex
const float ySign = 1.0;
layout(push_constant) uniform Push { vec2 u_view; };
layout(location = 0) out vec4 local;
layout(location = 1) flat out vec4 u_box[6];

#include "../../internal/frame/rounded_vertex.glsl"

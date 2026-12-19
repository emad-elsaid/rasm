//go:build (linux && !android) || (js && wasm)

// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

const shaderVertex = `#version 300 es
void main() {
    vec2 p = vec2((gl_VertexID << 1) & 2, gl_VertexID & 2);
    gl_Position = vec4(p * 2.0 - 1.0, 0.0, 1.0);
}`

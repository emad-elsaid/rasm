// Shader modules, compiled from shaders/*.glsl with glslc:
// glslc --target-env=vulkan1.1 -O -o shaders/sink_vert.spv shaders/sink.vert
// glslc --target-env=vulkan1.1 -O -o shaders/sink_frag.spv shaders/sink.frag
//
// SPDX-License-Identifier: GPL-3.0-or-later
package vulkan

import _ "embed"

//go:embed shaders/sink_vert.spv
var vertSPV []byte

//go:embed shaders/sink_frag.spv
var fragSPV []byte

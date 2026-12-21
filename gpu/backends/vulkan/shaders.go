//go:build linux && !js

// Shader modules, compiled from shaders/sink.vert and sink.frag with glslc.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package vulkan

import _ "embed"

//go:generate glslc --target-env=vulkan1.1 -O -o shaders/sink_vert.spv shaders/sink.vert
//go:generate glslc --target-env=vulkan1.1 -O -o shaders/sink_frag.spv shaders/sink.frag

//go:embed shaders/sink_vert.spv
var vertSPV []byte // shared: every sink pipeline uses the same embedded vertex shader.

//go:embed shaders/sink_frag.spv
var fragSPV []byte // shared: every sink pipeline uses the same embedded fragment shader.

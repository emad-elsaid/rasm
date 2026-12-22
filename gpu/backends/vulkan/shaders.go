//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Shader modules, compiled from shaders/sink.vert and sink.frag with glslc.

package vulkan

//go:generate glslc --target-env=vulkan1.1 -O -o shaders/sink_vert.spv shaders/sink.vert
//go:generate glslc --target-env=vulkan1.1 -O -o shaders/sink_frag.spv shaders/sink.frag
//go:generate go run ../../../scripts/asset.go -- spirv_linux.go vertSPV=shaders/sink_vert.spv fragSPV=shaders/sink_frag.spv

//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Render pass, graphics pipeline, descriptor pool and samplers.

package vulkan

import (
	"github.com/emad-elsaid/rasm/gpu/backends/internal/frame"
)

func vertexInputState() pipelineVertexInputStateCreateInfo {
	binding := vertexInputBindingDescription{Binding: 0, Stride: frame.VertexBytes, InputRate: 0}
	attrs := [3]vertexInputAttributeDescription{
		{Location: 0, Binding: 0, Format: 103, Offset: frame.PosOffset},
		{Location: 1, Binding: 0, Format: 109, Offset: frame.ColOffset},
		{Location: 2, Binding: 0, Format: 103, Offset: frame.UVOffset},
	}

	return pipelineVertexInputStateCreateInfo{
		SType:                           stPipelineVertexInputState,
		VertexBindingDescriptionCount:   1,
		PVertexBindingDescriptions:      &binding,
		VertexAttributeDescriptionCount: 3,
		PVertexAttributeDescriptions:    &attrs[0],
	}
}

func boxInputState() pipelineVertexInputStateCreateInfo {
	binding := vertexInputBindingDescription{Stride: frame.RoundedBytes, InputRate: 1}

	var attrs [frame.RoundedVectors]vertexInputAttributeDescription

	for i := range attrs {
		attrs[i] = vertexInputAttributeDescription{Location: uint32(i), Format: 109, Offset: uint32(i * 16)}
	}

	return pipelineVertexInputStateCreateInfo{
		SType:                           stPipelineVertexInputState,
		VertexBindingDescriptionCount:   1,
		PVertexBindingDescriptions:      &binding,
		VertexAttributeDescriptionCount: frame.RoundedVectors,
		PVertexAttributeDescriptions:    &attrs[0],
	}
}

func pipelineState() graphicsPipelineCreateInfo {
	vin := vertexInputState()
	ia := pipelineInputAssemblyStateCreateInfo{
		SType: stPipelineInputAssemblyState, Topology: vkPrimitiveTriangleList,
	}

	vp := pipelineViewportStateCreateInfo{
		SType: stPipelineViewportState, ViewportCount: 1, ScissorCount: 1,
	}
	rs := pipelineRasterizationStateCreateInfo{
		SType:       stPipelineRasterizationState,
		PolygonMode: vkPolygonModeFill,
		CullMode:    vkCullModeNone,
		FrontFace:   vkFrontFaceCCW,
		LineWidth:   1,
	}
	ms := pipelineMultisampleStateCreateInfo{
		SType: stPipelineMultisampleState, RasterizationSamples: vkSampleCount1,
	}

	blend := pipelineColorBlendAttachmentState{
		BlendEnable:         1,
		SrcColorBlendFactor: vkBlendFactorOne,
		DstColorBlendFactor: vkBlendFactorOneMinusSrcAlpha,
		ColorBlendOp:        vkBlendOpAdd,
		SrcAlphaBlendFactor: vkBlendFactorOne,
		DstAlphaBlendFactor: vkBlendFactorOneMinusSrcAlpha,
		AlphaBlendOp:        vkBlendOpAdd,
		ColorWriteMask:      vkColorComponentRGBA,
	}
	cb := pipelineColorBlendStateCreateInfo{
		SType: stPipelineColorBlendState, AttachmentCount: 1, PAttachments: &blend,
	}

	dyn := [...]uint32{vkDynamicViewport, vkDynamicScissor, vkDynamicBlendConstants}
	ds := pipelineDynamicStateCreateInfo{
		SType: stPipelineDynamicState, DynamicStateCount: 2, PDynamicStates: &dyn[0],
	}

	return graphicsPipelineCreateInfo{
		SType:               stGraphicsPipelineCreateInfo,
		PVertexInputState:   &vin,
		PInputAssemblyState: &ia,
		PViewportState:      &vp,
		PRasterizationState: &rs,
		PMultisampleState:   &ms,
		PColorBlendState:    &cb,
		PDynamicState:       &ds,
	}
}

type descriptorPool struct {
	handle uint64
	live   int
}

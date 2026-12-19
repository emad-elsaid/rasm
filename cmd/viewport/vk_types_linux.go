// SPDX-License-Identifier: GPL-3.0-or-later

package main

import "unsafe"

// Vulkan ABI subset for the example's graphics pass.
type extent3D struct {
	Width, Height, Depth uint32
}

type memoryType struct {
	PropertyFlags, HeapIndex uint32
}

type memoryHeap struct {
	Size  uint64
	Flags uint32
}

type physicalDeviceMemoryProperties struct {
	MemoryTypeCount uint32
	MemoryTypes     [32]memoryType
	MemoryHeapCount uint32
	MemoryHeaps     [16]memoryHeap
}

type memoryRequirements struct {
	Size, Alignment uint64
	MemoryTypeBits  uint32
}

type memoryAllocateInfo struct {
	SType           uint32
	PNext           unsafe.Pointer
	AllocationSize  uint64
	MemoryTypeIndex uint32
}

type bufferCreateInfo struct {
	SType                                     uint32
	PNext                                     unsafe.Pointer
	Flags                                     uint32
	Size                                      uint64
	Usage, SharingMode, QueueFamilyIndexCount uint32
	PQueueFamilyIndices                       *uint32
}

type imageCreateInfo struct {
	SType                                     uint32
	PNext                                     unsafe.Pointer
	Flags, ImageType, Format                  uint32
	Extent                                    extent3D
	MipLevels, ArrayLayers, Samples, Tiling   uint32
	Usage, SharingMode, QueueFamilyIndexCount uint32
	PQueueFamilyIndices                       *uint32
	InitialLayout                             uint32
}

type componentMapping struct {
	R, G, B, A uint32
}

type imageSubresourceRange struct {
	AspectMask, BaseMipLevel, LevelCount, BaseArrayLayer uint32
	LayerCount                                           uint32
}

type imageViewCreateInfo struct {
	SType            uint32
	PNext            unsafe.Pointer
	Flags            uint32
	Image            uint64
	ViewType, Format uint32
	Components       componentMapping
	SubresourceRange imageSubresourceRange
}

type shaderModuleCreateInfo struct {
	SType    uint32
	PNext    unsafe.Pointer
	Flags    uint32
	CodeSize uintptr
	PCode    *uint32
}

type pipelineShaderStageCreateInfo struct {
	SType               uint32
	PNext               unsafe.Pointer
	Flags, Stage        uint32
	Module              uint64
	PName               *byte
	PSpecializationInfo unsafe.Pointer
}

type vertexInputBindingDescription struct {
	Binding, Stride, InputRate uint32
}

type vertexInputAttributeDescription struct {
	Location, Binding, Format, Offset uint32
}

type pipelineVertexInputStateCreateInfo struct {
	SType                                uint32
	PNext                                unsafe.Pointer
	Flags, VertexBindingDescriptionCount uint32
	PVertexBindingDescriptions           *vertexInputBindingDescription
	VertexAttributeDescriptionCount      uint32
	PVertexAttributeDescriptions         *vertexInputAttributeDescription
}

type pipelineInputAssemblyStateCreateInfo struct {
	SType                                   uint32
	PNext                                   unsafe.Pointer
	Flags, Topology, PrimitiveRestartEnable uint32
}

type vkViewport struct {
	X, Y, Width, Height float32
	MinDepth, MaxDepth  float32
}

type rect2D struct {
	Offset offset2D
	Extent extent2D
}

type offset2D struct {
	X, Y int32
}

type extent2D struct {
	Width, Height uint32
}

type pipelineViewportStateCreateInfo struct {
	SType                uint32
	PNext                unsafe.Pointer
	Flags, ViewportCount uint32
	PViewports           *vkViewport
	ScissorCount         uint32
	PScissors            *rect2D
}

type pipelineRasterizationStateCreateInfo struct {
	SType                                                                    uint32
	PNext                                                                    unsafe.Pointer
	Flags, DepthClampEnable, RasterizerDiscardEnable, PolygonMode            uint32
	CullMode, FrontFace, DepthBiasEnable                                     uint32
	DepthBiasConstantFactor, DepthBiasClamp, DepthBiasSlopeFactor, LineWidth float32
}

type pipelineMultisampleStateCreateInfo struct {
	SType                                            uint32
	PNext                                            unsafe.Pointer
	Flags, RasterizationSamples, SampleShadingEnable uint32
	MinSampleShading                                 float32
	PSampleMask                                      *uint32
	AlphaToCoverageEnable, AlphaToOneEnable          uint32
}

type pipelineColorBlendAttachmentState struct {
	BlendEnable, SrcColorBlendFactor, DstColorBlendFactor, ColorBlendOp    uint32
	SrcAlphaBlendFactor, DstAlphaBlendFactor, AlphaBlendOp, ColorWriteMask uint32
}

type pipelineColorBlendStateCreateInfo struct {
	SType                                          uint32
	PNext                                          unsafe.Pointer
	Flags, LogicOpEnable, LogicOp, AttachmentCount uint32
	PAttachments                                   *pipelineColorBlendAttachmentState
	BlendConstants                                 [4]float32
}

type pipelineDynamicStateCreateInfo struct {
	SType                    uint32
	PNext                    unsafe.Pointer
	Flags, DynamicStateCount uint32
	PDynamicStates           *uint32
}

type pushConstantRange struct {
	StageFlags, Offset, Size uint32
}

type pipelineLayoutCreateInfo struct {
	SType                  uint32
	PNext                  unsafe.Pointer
	Flags, SetLayoutCount  uint32
	PSetLayouts            *uint64
	PushConstantRangeCount uint32
	PPushConstantRanges    *pushConstantRange
}

type graphicsPipelineCreateInfo struct {
	SType               uint32
	PNext               unsafe.Pointer
	Flags, StageCount   uint32
	PStages             *pipelineShaderStageCreateInfo
	PVertexInputState   *pipelineVertexInputStateCreateInfo
	PInputAssemblyState *pipelineInputAssemblyStateCreateInfo
	PTessellationState  unsafe.Pointer
	PViewportState      *pipelineViewportStateCreateInfo
	PRasterizationState *pipelineRasterizationStateCreateInfo
	PMultisampleState   *pipelineMultisampleStateCreateInfo
	PDepthStencilState  *depthStencilState
	PColorBlendState    *pipelineColorBlendStateCreateInfo
	PDynamicState       *pipelineDynamicStateCreateInfo
	Layout, RenderPass  uint64
	Subpass             uint32
	BasePipelineHandle  uint64
	BasePipelineIndex   int32
}

type attachmentDescription struct {
	Flags, Format, Samples, LoadOp                        uint32
	StoreOp, StencilLoadOp, StencilStoreOp, InitialLayout uint32
	FinalLayout                                           uint32
}

type attachmentReference struct {
	Attachment, Layout uint32
}

type subpassDescription struct {
	Flags, PipelineBindPoint, InputAttachmentCount                  uint32
	PInputAttachments                                               *attachmentReference
	ColorAttachmentCount                                            uint32
	PColorAttachments, PResolveAttachments, PDepthStencilAttachment *attachmentReference
	PreserveAttachmentCount                                         uint32
	PPreserveAttachments                                            *uint32
}

type subpassDependency struct {
	SrcSubpass, DstSubpass, SrcStageMask, DstStageMask uint32
	SrcAccessMask, DstAccessMask, DependencyFlags      uint32
}

type renderPassCreateInfo struct {
	SType                  uint32
	PNext                  unsafe.Pointer
	Flags, AttachmentCount uint32
	PAttachments           *attachmentDescription
	SubpassCount           uint32
	PSubpasses             *subpassDescription
	DependencyCount        uint32
	PDependencies          *subpassDependency
}

type framebufferCreateInfo struct {
	SType                 uint32
	PNext                 unsafe.Pointer
	Flags                 uint32
	RenderPass            uint64
	AttachmentCount       uint32
	PAttachments          *uint64
	Width, Height, Layers uint32
}

type clearColorValue struct {
	Float32 [4]float32
}

type clearValue struct {
	Color clearColorValue
}

type renderPassBeginInfo struct {
	SType                   uint32
	PNext                   unsafe.Pointer
	RenderPass, Framebuffer uint64
	RenderArea              rect2D
	ClearValueCount         uint32
	PClearValues            *clearValue
}

type depthStencilState struct {
	SType                                        uint32
	PNext                                        unsafe.Pointer
	Flags, Test, Write, Compare, Bounds, Stencil uint32
	Front, Back                                  [7]uint32
	MinDepth, MaxDepth                           float32
}

//go:build linux && !js

// Render pass, graphics pipeline, descriptor pool and samplers.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package vulkan

import (
	"fmt"
	"syscall"
	"unsafe"

	"github.com/emad-elsaid/rasm/gpu/backends/internal/frame"
)

// init builds the render pass, pipeline, descriptor layout and resources.
func (b *Backend) init() error {
	rp, err := b.createRenderPass(vkImageLayoutTransferSrc, false)
	if err != nil {
		return err
	}

	b.renderPass = rp

	b.loadPass, err = b.createRenderPass(vkImageLayoutTransferSrc, true)
	if err != nil {
		return err
	}

	if err := b.createPipeline(); err != nil {
		return err
	}

	if err := b.initSamplers(); err != nil {
		return err
	}

	if err := b.initCommands(); err != nil {
		return err
	}

	b.onClose(b.destroySwapchain)
	b.onClose(b.destroyTarget)
	b.onClose(b.destroyBuffers)
	b.onClose(b.destroyTextures)

	blank, err := b.newTexture(1, 1, true)
	if err != nil {
		return err
	}

	b.blank = blank
	b.markDirty(blank, []byte{255, 255, 255, 255})

	if b.vboMin > 0 {
		return b.createVertexBuffer(b.vboMin)
	}

	return nil
}

// The shared graphics pipeline requires identical dependencies on every render target.
func (b *Backend) createRenderPass(final uint32, load bool) (uint64, error) {
	att := attachmentDescription{
		Format:        b.targetFmt,
		Samples:       vkSampleCount1,
		LoadOp:        vkAttachmentLoadClear,
		StoreOp:       vkAttachmentStoreStore,
		InitialLayout: vkImageLayoutUndefined,
		FinalLayout:   final,
	}
	if load {
		att.LoadOp = vkAttachmentLoadLoad
		att.InitialLayout = final
	}

	ref := attachmentReference{Attachment: 0, Layout: vkImageLayoutColorAttachment}
	sub := subpassDescription{
		PipelineBindPoint:    vkPipelineBindPointGraphics,
		ColorAttachmentCount: 1,
		PColorAttachments:    &ref,
	}
	deps := [2]subpassDependency{
		{
			SrcSubpass:    vkSubpassExternal,
			DstSubpass:    0,
			SrcStageMask:  vkPipelineStageAllCommands,
			DstStageMask:  vkPipelineStageColorOutput,
			SrcAccessMask: vkAccessMemoryWrite,
			DstAccessMask: vkAccessColorAttachmentRead | vkAccessColorAttachmentWrite,
		},
		{
			SrcSubpass:    0,
			DstSubpass:    vkSubpassExternal,
			SrcStageMask:  vkPipelineStageColorOutput,
			DstStageMask:  vkPipelineStageTransfer,
			SrcAccessMask: vkAccessColorAttachmentWrite,
			DstAccessMask: vkAccessTransferRead,
		},
	}
	ci := renderPassCreateInfo{
		SType:           stRenderPassCreateInfo,
		AttachmentCount: 1,
		PAttachments:    &att,
		SubpassCount:    1,
		PSubpasses:      &sub,
		DependencyCount: 2,
		PDependencies:   &deps[0],
	}

	var pass uint64

	if res := b.api.createRenderPass(b.dev, &ci, nil, &pass); res != 0 {
		return 0, fmt.Errorf("vulkan: render pass: %d", res)
	}

	b.onClose(func() { b.api.destroyRenderPass(b.dev, pass, nil) })

	return pass, nil
}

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

func (b *Backend) createPipelineLayout() error {
	a := b.api
	binding0 := descriptorSetLayoutBinding{
		Binding: 0, DescriptorType: vkDescriptorTypeCombinedImageSampler,
		DescriptorCount: 1, StageFlags: vkShaderStageFragment,
	}
	dl := descriptorSetLayoutCreateInfo{
		SType: stDescriptorSetLayoutCreateInfo, BindingCount: 1, PBindings: &binding0,
	}

	if res := a.createDescSetLayout(b.dev, &dl, nil, &b.descLayout); res != 0 {
		return fmt.Errorf("vulkan: descriptor set layout: %d", res)
	}

	b.onClose(func() { a.destroyDescSetLayout(b.dev, b.descLayout, nil) })

	pr := pushConstantRange{
		StageFlags: vkShaderStageVertex, Offset: 0, Size: pushBytes,
	}
	pl := pipelineLayoutCreateInfo{
		SType: stPipelineLayoutCreateInfo, SetLayoutCount: 1, PSetLayouts: &b.descLayout,
		PushConstantRangeCount: 1, PPushConstantRanges: &pr,
	}

	if res := a.createPipelineLayout(b.dev, &pl, nil, &b.layout); res != 0 {
		return fmt.Errorf("vulkan: pipeline layout: %d", res)
	}

	b.onClose(func() { a.destroyPipelineLayout(b.dev, b.layout, nil) })

	return nil
}

func (b *Backend) createPipeline() error {
	a := b.api
	gi := pipelineState()

	if err := b.createPipelineLayout(); err != nil {
		return err
	}

	vert, err := b.shaderModule(vertSPV)
	if err != nil {
		return err
	}
	defer a.destroyShaderModule(b.dev, vert, nil)

	frag, err := b.shaderModule(fragSPV)
	if err != nil {
		return err
	}
	defer a.destroyShaderModule(b.dev, frag, nil)

	main, _ := syscall.BytePtrFromString("main")
	stages := [2]pipelineShaderStageCreateInfo{
		{SType: stPipelineShaderStageCreateInfo, Stage: vkShaderStageVertex, Module: vert, PName: main},
		{SType: stPipelineShaderStageCreateInfo, Stage: vkShaderStageFragment, Module: frag, PName: main},
	}

	gi.StageCount = 2
	gi.PStages = &stages[0]
	gi.Layout = b.layout
	gi.RenderPass = b.renderPass

	if res := a.createGraphicsPipeline(b.dev, 0, 1, &gi, nil, &b.pipeline); res != 0 {
		return fmt.Errorf("vulkan: graphics pipeline: %d", res)
	}

	b.onClose(func() { a.destroyPipeline(b.dev, b.pipeline, nil) })

	return b.createLCDPipeline(&gi)
}

func (b *Backend) createLCDPipeline(gi *graphicsPipelineCreateInfo) error {
	a := b.api

	gi.PDynamicState.DynamicStateCount = 3

	blend := gi.PColorBlendState.PAttachments

	blend.SrcColorBlendFactor = vkBlendFactorConstantColor
	blend.DstColorBlendFactor = vkBlendFactorOneMinusSrcColor

	if res := a.createGraphicsPipeline(b.dev, 0, 1, gi, nil, &b.lcdPipeline); res != 0 {
		return fmt.Errorf("vulkan: LCD pipeline: %d", res)
	}

	b.onClose(func() { a.destroyPipeline(b.dev, b.lcdPipeline, nil) })

	return nil
}

// shaderModule uploads one SPIR-V blob.
func (b *Backend) shaderModule(code []byte) (uint64, error) {
	ci := shaderModuleCreateInfo{
		SType:    stShaderModuleCreateInfo,
		CodeSize: uintptr(len(code)),
		PCode:    (*uint32)(unsafe.Pointer(unsafe.SliceData(code))),
	}

	var mod uint64

	if res := b.api.createShaderModule(b.dev, &ci, nil, &mod); res != 0 {
		return 0, fmt.Errorf("vulkan: shader module: %d", res)
	}

	return mod, nil
}

type descriptorPool struct {
	handle uint64
	live   int
}

// texturePool grows independently of cache size because retired draws retain their sets.
func (b *Backend) texturePool() (*descriptorPool, error) {
	const poolSets = 256

	for _, p := range b.descPools {
		if p.live < poolSets {
			return p, nil
		}
	}

	poolSize := descriptorPoolSize{
		Type: vkDescriptorTypeCombinedImageSampler, DescriptorCount: poolSets,
	}
	pool := descriptorPoolCreateInfo{
		SType:         stDescriptorPoolCreateInfo,
		Flags:         vkDescriptorPoolFreeSet,
		MaxSets:       poolSets,
		PoolSizeCount: 1,
		PPoolSizes:    &poolSize,
	}
	p := new(descriptorPool)

	if res := b.api.createDescPool(b.dev, &pool, nil, &p.handle); res != 0 {
		return nil, fmt.Errorf("vulkan: descriptor pool: %d", res)
	}

	b.descPools = append(b.descPools, p)

	return p, nil
}

func (b *Backend) initSamplers() error {
	a := b.api

	for i, nearest := range []bool{true, false} {
		s := samplerCreateInfo{
			SType:        stSamplerCreateInfo,
			MagFilter:    vkFilterNearest,
			MinFilter:    vkFilterNearest,
			MipmapMode:   vkSamplerMipmapNearest,
			AddressModeU: vkSamplerAddressClampToEdge,
			AddressModeV: vkSamplerAddressClampToEdge,
			AddressModeW: vkSamplerAddressClampToEdge,
			MaxLod:       0,
		}
		if !nearest {
			s.MagFilter, s.MinFilter = vkFilterLinear, vkFilterLinear
		}

		if res := a.createSampler(b.dev, &s, nil, &b.samplers[i]); res != 0 {
			return fmt.Errorf("vulkan: sampler: %d", res)
		}

		sampler := b.samplers[i]
		b.onClose(func() { a.destroySampler(b.dev, sampler, nil) })
	}

	return nil
}

func (b *Backend) initCommands() error {
	a := b.api
	cp := commandPoolCreateInfo{SType: stCommandPoolCreateInfo, Flags: vkCommandPoolReset, QueueFamilyIndex: b.qfam}

	if res := a.createCommandPool(b.dev, &cp, nil, &b.cmdPool); res != 0 {
		return fmt.Errorf("vulkan: command pool: %d", res)
	}

	b.onClose(func() { a.destroyCommandPool(b.dev, b.cmdPool, nil) })

	alloc := commandBufferAllocateInfo{
		SType: stCommandBufferAllocateInfo, CommandPool: b.cmdPool,
		Level: vkCommandBufferPrimary, CommandBufferCount: 2,
	}
	cmds := [2]uint64{}

	if res := a.allocateCommandBufs(b.dev, &alloc, &cmds[0]); res != 0 {
		return fmt.Errorf("vulkan: command buffer: %d", res)
	}

	b.cmd, b.pcmd = cmds[0], cmds[1]

	fence := fenceCreateInfo{SType: stFenceCreateInfo}

	if res := a.createFence(b.dev, &fence, nil, &b.fence); res != 0 {
		return fmt.Errorf("vulkan: fence: %d", res)
	}

	b.onClose(func() { a.destroyFence(b.dev, b.fence, nil) })

	if res := a.createFence(b.dev, &fence, nil, &b.pfence); res != 0 {
		return fmt.Errorf("vulkan: present fence: %d", res)
	}

	b.onClose(func() { a.destroyFence(b.dev, b.pfence, nil) })

	return nil
}

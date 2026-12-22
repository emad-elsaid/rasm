// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	_ "embed"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/vulkan"
)

//go:embed clay.vert.spv
var vertSPV string // shared: immutable SPIR-V for the mesh vertex stage.

//go:embed clay.frag.spv
var fragSPV string // shared: immutable SPIR-V for the clay material.

const depthFormat = 124 // VK_FORMAT_D16_UNORM

type vkScene struct {
	vkAPI
	device                         *vulkan.Device
	dev                            uint64
	props                          physicalDeviceMemoryProperties
	pass, layout, pipeline         uint64
	buffer, vertices               uint64
	depth, attachment, storage, fb uint64
	view                           uint64
}

func newVulkan(d *vulkan.Device) (*vkScene, error) {
	s := &vkScene{device: d, dev: d.Handle()}
	if err := s.load(d); err != nil {
		return nil, err
	}

	for _, init := range []func() error{s.upload, s.createPass, s.createPipeline} {
		if err := init(); err != nil {
			s.close()

			return nil, err
		}
	}

	return s, nil
}

func vkCheck(op string, result int32) error {
	if result != 0 {
		return fmt.Errorf("viewport: Vulkan %s: %d", op, result)
	}

	return nil
}

func (s *vkScene) upload() error {
	addr := s.device.InstanceProcAddr("vkGetPhysicalDeviceMemoryProperties")
	if addr == 0 {
		return errors.New("viewport: missing vkGetPhysicalDeviceMemoryProperties")
	}

	var properties func(uint64, *physicalDeviceMemoryProperties)

	purego.RegisterFunc(&properties, addr)
	properties(s.device.PhysicalDevice(), &s.props)

	info := bufferCreateInfo{SType: 12, Size: uint64(len(mesh)), Usage: 0x80}

	var buffer uint64

	if err := vkCheck("vertex buffer", s.createBuffer(s.dev, &info, nil, &buffer)); err != nil {
		return err
	}

	s.buffer = buffer

	var req memoryRequirements

	s.bufferMemoryReqs(s.dev, s.buffer, &req)

	if err := s.allocate(req, 6, &s.vertices); err != nil {
		return err
	}

	if err := vkCheck("bind vertices", s.bindBufferMemory(s.dev, s.buffer, s.vertices, 0)); err != nil {
		return err
	}

	var ptr unsafe.Pointer

	if err := vkCheck("map vertices", s.mapMemory(s.dev, s.vertices, 0, info.Size, 0, &ptr)); err != nil {
		return err
	}

	copy(unsafe.Slice((*byte)(ptr), len(mesh)), mesh)
	s.unmapMemory(s.dev, s.vertices)

	return nil
}

func (s *vkScene) allocate(req memoryRequirements, flags uint32, dst *uint64) error {
	for i := range s.props.MemoryTypeCount {
		if req.MemoryTypeBits&(1<<i) == 0 || s.props.MemoryTypes[i].PropertyFlags&flags != flags {
			continue
		}

		info := memoryAllocateInfo{SType: 5, AllocationSize: req.Size, MemoryTypeIndex: i}

		var memory uint64

		if err := vkCheck("allocate", s.allocateMemory(s.dev, &info, nil, &memory)); err != nil {
			return err
		}

		*dst = memory

		return nil
	}

	return errors.New("viewport: no compatible Vulkan memory")
}

func (s *vkScene) createPass() error {
	attachments := [2]attachmentDescription{
		{Format: 37, Samples: 1, LoadOp: 1, StencilLoadOp: 2, StencilStoreOp: 1, InitialLayout: 1, FinalLayout: 1},
		{Format: depthFormat, Samples: 1, LoadOp: 1, StoreOp: 1, StencilLoadOp: 2, StencilStoreOp: 1, FinalLayout: 3},
	}
	sub := subpassDescription{
		ColorAttachmentCount: 1, PColorAttachments: &attachmentReference{Layout: 2},
		PDepthStencilAttachment: &attachmentReference{Attachment: 1, Layout: 3},
	}
	info := renderPassCreateInfo{
		SType:           38,
		AttachmentCount: 2,
		PAttachments:    &attachments[0],
		SubpassCount:    1,
		PSubpasses:      &sub,
	}

	var pass uint64

	if err := vkCheck("render pass", s.createRenderPass(s.dev, &info, nil, &pass)); err != nil {
		return err
	}

	s.pass = pass

	layout := pipelineLayoutCreateInfo{
		SType:                  30,
		PushConstantRangeCount: 1,
		PPushConstantRanges:    &pushConstantRange{StageFlags: 1, Size: 32},
	}

	var handle uint64

	if err := vkCheck("pipeline layout", s.createPipelineLayout(s.dev, &layout, nil, &handle)); err != nil {
		return err
	}

	s.layout = handle

	return nil
}

func (s *vkScene) createShader(code string, module *uint64) error {
	if len(code) == 0 || len(code)%4 != 0 {
		return errors.New("viewport: invalid SPIR-V size")
	}

	words := make([]uint32, len(code)/4)
	for i := range words {
		words[i] = binary.LittleEndian.Uint32([]byte(code[i*4 : i*4+4]))
	}

	info := shaderModuleCreateInfo{SType: 16, CodeSize: uintptr(len(code)), PCode: &words[0]}

	return vkCheck("shader", s.createShaderModule(s.dev, &info, nil, module))
}

func (s *vkScene) createPipeline() error {
	stages := [2]pipelineShaderStageCreateInfo{{Stage: 1}, {Stage: 16}}
	entry := [...]byte{'m', 'a', 'i', 'n', 0}

	for i, code := range [...]string{vertSPV, fragSPV} {
		stages[i].SType = 18
		stages[i].PName = &entry[0]

		if err := s.createShader(code, &stages[i].Module); err != nil {
			return err
		}

		defer s.destroyShaderModule(s.dev, stages[i].Module, nil)
	}

	dynamic := [2]uint32{0, 1}
	info := graphicsPipelineCreateInfo{
		SType:               28,
		StageCount:          2,
		PStages:             &stages[0],
		Layout:              s.layout,
		RenderPass:          s.pass,
		PVertexInputState:   vertexInputState(),
		PInputAssemblyState: &pipelineInputAssemblyStateCreateInfo{SType: 20, Topology: 3},
		PViewportState:      &pipelineViewportStateCreateInfo{SType: 22, ViewportCount: 1, ScissorCount: 1},
		PRasterizationState: &pipelineRasterizationStateCreateInfo{SType: 23, LineWidth: 1},
		PMultisampleState:   &pipelineMultisampleStateCreateInfo{SType: 24, RasterizationSamples: 1},
		PDepthStencilState:  &depthStencilState{SType: 25, Test: 1, Write: 1, Compare: 1},
		PColorBlendState: &pipelineColorBlendStateCreateInfo{
			SType:           26,
			AttachmentCount: 1,
			PAttachments:    &pipelineColorBlendAttachmentState{ColorWriteMask: 15},
		},
		PDynamicState: &pipelineDynamicStateCreateInfo{
			SType:             27,
			DynamicStateCount: 2,
			PDynamicStates:    &dynamic[0],
		},
	}

	var pipeline uint64

	if err := vkCheck("pipeline", s.createGraphicsPipeline(s.dev, 0, 1, &info, nil, &pipeline)); err != nil {
		return err
	}

	s.pipeline = pipeline

	return nil
}

func vertexInputState() *pipelineVertexInputStateCreateInfo {
	attrs := [3]vertexInputAttributeDescription{
		{Location: 0, Format: 78}, {Location: 1, Format: 78, Offset: 4}, {Location: 2, Format: 78, Offset: 8},
	}

	return &pipelineVertexInputStateCreateInfo{
		SType:                           19,
		VertexBindingDescriptionCount:   1,
		PVertexBindingDescriptions:      &vertexInputBindingDescription{Stride: stride},
		VertexAttributeDescriptionCount: 3,
		PVertexAttributeDescriptions:    &attrs[0],
	}
}

func (s *vkScene) resize(view uint64, w, h uint32) error {
	s.releaseDepth()

	if err := s.createDepth(w, h); err != nil {
		return err
	}

	views := [2]uint64{view, s.attachment}
	fb := framebufferCreateInfo{
		SType:           37,
		RenderPass:      s.pass,
		AttachmentCount: 2,
		PAttachments:    &views[0],
		Width:           w,
		Height:          h,
		Layers:          1,
	}

	var framebuffer uint64

	if err := vkCheck("framebuffer", s.createFramebuffer(s.dev, &fb, nil, &framebuffer)); err != nil {
		return err
	}

	s.fb, s.view = framebuffer, view

	return nil
}

func (s *vkScene) createDepth(w, h uint32) error {
	image := imageCreateInfo{
		SType:       14,
		ImageType:   1,
		Format:      depthFormat,
		Extent:      extent3D{w, h, 1},
		MipLevels:   1,
		ArrayLayers: 1,
		Samples:     1,
		Usage:       0x20,
	}

	var depth uint64

	if err := vkCheck("depth image", s.createImage(s.dev, &image, nil, &depth)); err != nil {
		return err
	}

	s.depth = depth

	var req memoryRequirements

	s.imageMemoryReqs(s.dev, s.depth, &req)

	if err := s.allocate(req, 1, &s.storage); err != nil {
		return err
	}

	if err := vkCheck("bind depth", s.bindImageMemory(s.dev, s.depth, s.storage, 0)); err != nil {
		return err
	}

	info := imageViewCreateInfo{
		SType:            15,
		Image:            s.depth,
		ViewType:         1,
		Format:           depthFormat,
		SubresourceRange: imageSubresourceRange{AspectMask: 2, LevelCount: 1, LayerCount: 1},
	}

	var attachment uint64

	if err := vkCheck("depth view", s.createImageView(s.dev, &info, nil, &attachment)); err != nil {
		return err
	}

	s.attachment = attachment

	return nil
}

func (s *vkScene) draw(ctx gpu.Context, cam camera) error {
	c, ok := ctx.(*vulkan.Context)
	if !ok {
		return gpu.ErrNoDevice
	}

	w, h := ctx.Target().Size()
	if w <= 0 || w > math.MaxInt32 || h <= 0 || h > math.MaxInt32 {
		return errors.New("viewport: invalid Vulkan target size")
	}

	count := len(mesh) / stride
	if count < 1 || count > math.MaxInt32 {
		return errors.New("viewport: invalid Vulkan vertex count")
	}

	if s.view != c.ImageView() {
		if err := s.resize(c.ImageView(), uint32(w), uint32(h)); err != nil {
			return err
		}
	}

	cmd := c.CommandBuffer()
	area := rect2D{Extent: extent2D{uint32(w), uint32(h)}}

	var clears [2]clearValue

	clears[0].Color.Float32 = [4]float32{.095, .115, .15, 1}
	clears[1].Color.Float32[0] = 1

	begin := renderPassBeginInfo{
		SType:           43,
		RenderPass:      s.pass,
		Framebuffer:     s.fb,
		RenderArea:      area,
		ClearValueCount: 2,
		PClearValues:    &clears[0],
	}

	s.cmdBeginRenderPass(cmd, &begin, 0)
	s.cmdBindPipeline(cmd, 0, s.pipeline)
	s.cmdSetViewport(cmd, 0, 1, &vkViewport{Width: float32(w), Height: float32(h), MaxDepth: 1})
	s.cmdSetScissor(cmd, 0, 1, &area)

	s.cmdBindVertexBuffers(cmd, 0, 1, &s.buffer, new(uint64))
	s.cmdPushConstants(cmd, s.layout, 1, 0, 32, &cam)
	s.cmdDraw(cmd, uint32(count), 1, 0, 0)
	s.cmdEndRenderPass(cmd)

	return nil
}

func (s *vkScene) releaseDepth() {
	s.destroyFramebuffer(s.dev, s.fb, nil)
	s.destroyImageView(s.dev, s.attachment, nil)
	s.destroyImage(s.dev, s.depth, nil)
	s.freeMemory(s.dev, s.storage, nil)

	s.fb, s.attachment, s.depth, s.storage, s.view = 0, 0, 0, 0, 0
}

func (s *vkScene) close() {
	if s.device.Handle() == 0 {
		return
	}

	s.releaseDepth()
	s.destroyPipeline(s.dev, s.pipeline, nil)
	s.destroyPipelineLayout(s.dev, s.layout, nil)
	s.destroyRenderPass(s.dev, s.pass, nil)
	s.destroyBuffer(s.dev, s.buffer, nil)
	s.freeMemory(s.dev, s.vertices, nil)
}

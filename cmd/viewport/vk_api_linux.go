// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/emad-elsaid/bui-go/gpu/backends/vulkan"
)

type vkAPI struct {
	createShaderModule     func(uint64, *shaderModuleCreateInfo, unsafe.Pointer, *uint64) int32
	destroyShaderModule    func(uint64, uint64, unsafe.Pointer)
	createRenderPass       func(uint64, *renderPassCreateInfo, unsafe.Pointer, *uint64) int32
	destroyRenderPass      func(uint64, uint64, unsafe.Pointer)
	createFramebuffer      func(uint64, *framebufferCreateInfo, unsafe.Pointer, *uint64) int32
	destroyFramebuffer     func(uint64, uint64, unsafe.Pointer)
	createPipelineLayout   func(uint64, *pipelineLayoutCreateInfo, unsafe.Pointer, *uint64) int32
	destroyPipelineLayout  func(uint64, uint64, unsafe.Pointer)
	createGraphicsPipeline func(uint64, uint64, uint32, *graphicsPipelineCreateInfo,
		unsafe.Pointer, *uint64) int32
	destroyPipeline  func(uint64, uint64, unsafe.Pointer)
	createBuffer     func(uint64, *bufferCreateInfo, unsafe.Pointer, *uint64) int32
	destroyBuffer    func(uint64, uint64, unsafe.Pointer)
	bufferMemoryReqs func(uint64, uint64, *memoryRequirements)
	createImage      func(uint64, *imageCreateInfo, unsafe.Pointer, *uint64) int32
	destroyImage     func(uint64, uint64, unsafe.Pointer)
	imageMemoryReqs  func(uint64, uint64, *memoryRequirements)
	bindImageMemory  func(uint64, uint64, uint64, uint64) int32
	bindBufferMemory func(uint64, uint64, uint64, uint64) int32
	createImageView  func(uint64, *imageViewCreateInfo, unsafe.Pointer, *uint64) int32
	destroyImageView func(uint64, uint64, unsafe.Pointer)
	allocateMemory   func(uint64, *memoryAllocateInfo, unsafe.Pointer, *uint64) int32
	freeMemory       func(uint64, uint64, unsafe.Pointer)
	mapMemory        func(uint64, uint64, uint64, uint64, uint32, *unsafe.Pointer) int32
	unmapMemory      func(uint64, uint64)

	cmdBeginRenderPass   func(uint64, *renderPassBeginInfo, uint32)
	cmdEndRenderPass     func(uint64)
	cmdBindPipeline      func(uint64, uint32, uint64)
	cmdBindVertexBuffers func(uint64, uint32, uint32, *uint64, *uint64)
	cmdDraw              func(uint64, uint32, uint32, uint32, uint32)
	cmdSetViewport       func(uint64, uint32, uint32, *vkViewport)
	cmdSetScissor        func(uint64, uint32, uint32, *rect2D)
	cmdPushConstants     func(uint64, uint64, uint32, uint32, uint32, unsafe.Pointer)
}

func (a *vkAPI) load(d *vulkan.Device) error {
	for name, fn := range map[string]any{
		"vkCreateShaderModule":          &a.createShaderModule,
		"vkDestroyShaderModule":         &a.destroyShaderModule,
		"vkCreateRenderPass":            &a.createRenderPass,
		"vkDestroyRenderPass":           &a.destroyRenderPass,
		"vkCreateFramebuffer":           &a.createFramebuffer,
		"vkDestroyFramebuffer":          &a.destroyFramebuffer,
		"vkCreatePipelineLayout":        &a.createPipelineLayout,
		"vkDestroyPipelineLayout":       &a.destroyPipelineLayout,
		"vkCreateGraphicsPipelines":     &a.createGraphicsPipeline,
		"vkDestroyPipeline":             &a.destroyPipeline,
		"vkCreateBuffer":                &a.createBuffer,
		"vkDestroyBuffer":               &a.destroyBuffer,
		"vkGetBufferMemoryRequirements": &a.bufferMemoryReqs,
		"vkCreateImage":                 &a.createImage,
		"vkDestroyImage":                &a.destroyImage,
		"vkGetImageMemoryRequirements":  &a.imageMemoryReqs,
		"vkBindImageMemory":             &a.bindImageMemory,
		"vkBindBufferMemory":            &a.bindBufferMemory,
		"vkCreateImageView":             &a.createImageView,
		"vkDestroyImageView":            &a.destroyImageView,
		"vkAllocateMemory":              &a.allocateMemory,
		"vkFreeMemory":                  &a.freeMemory,
		"vkMapMemory":                   &a.mapMemory,
		"vkUnmapMemory":                 &a.unmapMemory,
		"vkCmdBeginRenderPass":          &a.cmdBeginRenderPass,
		"vkCmdEndRenderPass":            &a.cmdEndRenderPass,
		"vkCmdBindPipeline":             &a.cmdBindPipeline,
		"vkCmdBindVertexBuffers":        &a.cmdBindVertexBuffers,
		"vkCmdDraw":                     &a.cmdDraw,
		"vkCmdSetViewport":              &a.cmdSetViewport,
		"vkCmdSetScissor":               &a.cmdSetScissor,
		"vkCmdPushConstants":            &a.cmdPushConstants,
	} {
		addr := d.ProcAddr(name)
		if addr == 0 {
			return fmt.Errorf("vulkan: missing %s", name)
		}
		purego.RegisterFunc(fn, addr)
	}

	return nil
}

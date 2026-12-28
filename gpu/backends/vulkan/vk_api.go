//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Load Vulkan on demand without cgo. Instance and
// device entry points are resolved with vkGetInstanceProcAddr, as the
// loader contract requires.

package vulkan

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"

	"github.com/emad-elsaid/rasm/gpu/backends/internal/frame"
)

//go:generate go run ../../../scripts/vkbindings.go

// api is the Vulkan function table the presenter calls.
type api struct {
	deviceReady bool

	// loader and instance
	createInstance func(*instanceCreateInfo, unsafe.Pointer, *uint64) int32
	enumInstExt    func(*byte, *uint32, *extensionProperties) int32
	enumInstLayers func(*uint32, *layerProperties) int32
	enumVersion    func(*uint32) int32
	getInstProc    func(uint64, *byte) uintptr

	enumeratePhysicalDevices func(uint64, *uint32, *uint64) int32
	physicalDeviceProperties func(uint64, *physicalDeviceProperties)
	queueFamilyProperties    func(uint64, *uint32, *queueFamilyProperties)
	memoryProperties         func(uint64, *physicalDeviceMemoryProperties)
	createDevice             func(uint64, *deviceCreateInfo, unsafe.Pointer, *uint64) int32
	destroyInstance          func(uint64, unsafe.Pointer)
	getDeviceProc            func(uint64, *byte) uintptr
	destroySurface           func(uint64, uint64, unsafe.Pointer)
	createHeadlessSurface    func(uint64, *headlessSurfaceCreateInfoEXT, unsafe.Pointer, *uint64) int32
	createXlibSurface        func(uint64, *xlibSurfaceCreateInfoKHR, unsafe.Pointer, *uint64) int32
	createAndroidSurface     func(uint64, *androidSurfaceCreateInfoKHR, unsafe.Pointer, *uint64) int32
	surfaceSupport           func(uint64, uint32, uint64, *uint32) int32
	surfaceCapabilities      func(uint64, uint64, *surfaceCapabilities) int32
	surfaceFormats           func(uint64, uint64, *uint32, *surfaceFormat) int32
	surfacePresentModes      func(uint64, uint64, *uint32, *uint32) int32
	createDebugMessenger     func(uint64, *debugUtilsMessengerCreateInfoEXT, unsafe.Pointer, *uint64) int32
	destroyDebugMessenger    func(uint64, uint64, unsafe.Pointer)
	enumDeviceExt            func(uint64, *byte, *uint32, *extensionProperties) int32
	formatProps2             func(uint64, uint32, *formatProperties2)
	imageFormatProps2        func(uint64, *physicalDeviceImageFormatInfo2, *imageFormatProperties2) int32
	physicalProps2           func(uint64, *physicalDeviceProperties2)

	// device
	destroyDevice          func(uint64, unsafe.Pointer)
	deviceWaitIdle         func(uint64) int32
	getDeviceQueue         func(uint64, uint32, uint32, *uint64)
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

	createCommandPool     func(uint64, *commandPoolCreateInfo, unsafe.Pointer, *uint64) int32
	destroyCommandPool    func(uint64, uint64, unsafe.Pointer)
	allocateCommandBufs   func(uint64, *commandBufferAllocateInfo, *uint64) int32
	resetCommandBuffer    func(uint64, uint32) int32
	beginCommandBuffer    func(uint64, *commandBufferBeginInfo) int32
	endCommandBuffer      func(uint64) int32
	cmdBeginRenderPass    func(uint64, *renderPassBeginInfo, uint32)
	cmdEndRenderPass      func(uint64)
	cmdBindPipeline       func(uint64, uint32, uint64)
	cmdBindVertexBuffers  func(uint64, uint32, uint32, *uint64, *uint64)
	cmdBindDescriptorSets func(uint64, uint32, uint64, uint32, uint32,
		*uint64, uint32, *uint32)
	cmdDraw               func(uint64, uint32, uint32, uint32, uint32)
	cmdSetViewport        func(uint64, uint32, uint32, *viewport)
	cmdSetScissor         func(uint64, uint32, uint32, *rect2D)
	cmdSetBlendConstants  func(uint64, *[4]float32)
	cmdClearAttachments   func(uint64, uint32, *clearAttachment, uint32, *clearRect)
	cmdCopyImageToBuffer2 func(uint64, *copyImageToBufferInfo2)
	cmdCopyBufferToImage2 func(uint64, *copyBufferToImageInfo2)
	cmdPipelineBarrier    func(uint64, uint32, uint32, uint32, uint32, unsafe.Pointer,
		uint32, unsafe.Pointer, uint32, *imageMemoryBarrier)
	cmdPushConstants func(uint64, uint64, uint32, uint32, uint32, *float32)

	createFence   func(uint64, *fenceCreateInfo, unsafe.Pointer, *uint64) int32
	destroyFence  func(uint64, uint64, unsafe.Pointer)
	waitForFences func(uint64, uint32, *uint64, uint32, uint64) int32
	resetFences   func(uint64, uint32, *uint64) int32
	queueSubmit   func(uint64, uint32, *submitInfo, uint64) int32
	queueWaitIdle func(uint64) int32

	createSampler       func(uint64, *samplerCreateInfo, unsafe.Pointer, *uint64) int32
	destroySampler      func(uint64, uint64, unsafe.Pointer)
	createDescSetLayout func(uint64, *descriptorSetLayoutCreateInfo,
		unsafe.Pointer, *uint64) int32
	destroyDescSetLayout func(uint64, uint64, unsafe.Pointer)
	createDescPool       func(uint64, *descriptorPoolCreateInfo, unsafe.Pointer, *uint64) int32
	destroyDescPool      func(uint64, uint64, unsafe.Pointer)
	allocateDescSets     func(uint64, *descriptorSetAllocateInfo, *uint64) int32
	updateDescSets       func(uint64, uint32, *writeDescriptorSet, uint32, unsafe.Pointer)
	freeDescSets         func(uint64, uint64, uint32, *uint64) int32
	createSwapchain      func(uint64, *swapchainCreateInfo, unsafe.Pointer, *uint64) int32
	destroySwapchain     func(uint64, uint64, unsafe.Pointer)
	getSwapchainImages   func(uint64, uint64, *uint32, *uint64) int32
	acquireNextImage     func(uint64, uint64, uint64, uint64, uint64, *uint32) int32
	queuePresent         func(uint64, *presentInfo) int32
	cmdCopyImage2        func(uint64, *copyImageInfo2)
	cmdBlitImage2        func(uint64, *blitImageInfo2)
	createSemaphore      func(uint64, *semaphoreCreateInfo, unsafe.Pointer, *uint64) int32
	destroySemaphore     func(uint64, uint64, unsafe.Pointer)

	getMemoryFd               func(uint64, *memoryGetFdInfoKHR, *int32) int32
	getImageModifierProps     func(uint64, uint64, *imageDrmFormatModifierPropertiesEXT) int32
	getImageSubresourceLayout func(uint64, uint64, *imageSubresource, *subresourceLayout)
}

type deviceEntry struct {
	name string
	dst  any
}

// loadVulkan opens the loader and binds the entry points it exports.
func loadVulkan() (*api, uintptr, error) {
	lib, err := openLoader()
	if err != nil {
		return nil, 0, fmt.Errorf("%w: %w", ErrNoVulkan, err)
	}

	a := &api{}

	bind := func(name string, dst any, required bool) error {
		p, err := loaderSymbol(lib, name)
		if err != nil || p == 0 {
			if required {
				return fmt.Errorf("%w: missing %s", ErrNoVulkan, name)
			}

			return nil
		}

		registerFunc(dst, p)

		return nil
	}
	for _, f := range []struct {
		name string
		dst  any
	}{
		{"vkCreateInstance", &a.createInstance},
		{"vkEnumerateInstanceExtensionProperties", &a.enumInstExt},
		{"vkEnumerateInstanceLayerProperties", &a.enumInstLayers},
		{"vkGetInstanceProcAddr", &a.getInstProc},
	} {
		if err := bind(f.name, f.dst, true); err != nil {
			closeLoader(lib)

			return nil, 0, err
		}
	}

	_ = bind("vkEnumerateInstanceVersion", &a.enumVersion, false)

	return a, lib, nil
}

// bindInstance resolves the instance-level entries.
func (a *api) bindInstance(inst uint64) error {
	resolve := func(name string) uintptr {
		cs, err := syscall.BytePtrFromString(name)
		if err != nil {
			return 0
		}

		return a.getInstProc(inst, cs)
	}
	for _, f := range []struct {
		name string
		dst  any
		req  bool
	}{
		{"vkGetInstanceProcAddr", &a.getInstProc, true},
		{"vkDestroyInstance", &a.destroyInstance, true},
		{"vkEnumeratePhysicalDevices", &a.enumeratePhysicalDevices, true},
		{"vkGetPhysicalDeviceProperties", &a.physicalDeviceProperties, true},
		{"vkGetPhysicalDeviceQueueFamilyProperties", &a.queueFamilyProperties, true},
		{"vkGetPhysicalDeviceMemoryProperties", &a.memoryProperties, true},
		{"vkCreateDevice", &a.createDevice, true},
		{"vkGetDeviceProcAddr", &a.getDeviceProc, true},
		{"vkCreateHeadlessSurfaceEXT", &a.createHeadlessSurface, false},
		{"vkDestroySurfaceKHR", &a.destroySurface, false},
		{"vkCreateXlibSurfaceKHR", &a.createXlibSurface, false},
		{"vkCreateAndroidSurfaceKHR", &a.createAndroidSurface, false},
		{"vkGetPhysicalDeviceSurfaceSupportKHR", &a.surfaceSupport, false},
		{"vkGetPhysicalDeviceSurfaceCapabilitiesKHR", &a.surfaceCapabilities, false},
		{"vkGetPhysicalDeviceSurfaceFormatsKHR", &a.surfaceFormats, false},
		{"vkGetPhysicalDeviceSurfacePresentModesKHR", &a.surfacePresentModes, false},
		{"vkCreateDebugUtilsMessengerEXT", &a.createDebugMessenger, false},
		{"vkDestroyDebugUtilsMessengerEXT", &a.destroyDebugMessenger, false},
		{"vkEnumerateDeviceExtensionProperties", &a.enumDeviceExt, false},
		{"vkGetPhysicalDeviceFormatProperties2", &a.formatProps2, false},
		{"vkGetPhysicalDeviceImageFormatProperties2", &a.imageFormatProps2, false},
		{"vkGetPhysicalDeviceProperties2", &a.physicalProps2, false},
	} {
		p := resolve(f.name)
		if p == 0 {
			if f.req {
				return fmt.Errorf("%w: missing %s", ErrNoVulkan, f.name)
			}

			continue
		}

		registerFunc(f.dst, p)
	}

	return nil
}

// bindDevice resolves the device-level entries.
func (a *api) bindDevice(dev uint64) error {
	resolve := func(name string) uintptr {
		cs, err := syscall.BytePtrFromString(name)
		if err != nil {
			return 0
		}

		return a.getDeviceProc(dev, cs)
	}

	for _, group := range [][]deviceEntry{a.resourceEntries(), a.commandEntries()} {
		for _, f := range group {
			p := resolve(f.name)
			if p == 0 {
				return fmt.Errorf("%w: missing %s", ErrNoVulkan, f.name)
			}

			registerCommand(a, f.dst, p)
		}
	}

	for _, f := range []deviceEntry{
		{"vkCreateSwapchainKHR", &a.createSwapchain},
		{"vkDestroySwapchainKHR", &a.destroySwapchain},
		{"vkGetSwapchainImagesKHR", &a.getSwapchainImages},
		{"vkAcquireNextImageKHR", &a.acquireNextImage},
		{"vkQueuePresentKHR", &a.queuePresent},

		{"vkGetMemoryFdKHR", &a.getMemoryFd},
		{"vkGetImageDrmFormatModifierPropertiesEXT", &a.getImageModifierProps},
		{"vkGetImageSubresourceLayout", &a.getImageSubresourceLayout},
	} {
		if p := resolve(f.name); p != 0 {
			registerFunc(f.dst, p)
		}
	}

	a.deviceReady = true

	return nil
}

func (a *api) resourceEntries() []deviceEntry {
	return []deviceEntry{
		{"vkDestroyDevice", &a.destroyDevice},
		{"vkDeviceWaitIdle", &a.deviceWaitIdle},
		{"vkGetDeviceQueue", &a.getDeviceQueue},

		{"vkCreateShaderModule", &a.createShaderModule},
		{"vkDestroyShaderModule", &a.destroyShaderModule},
		{"vkCreateRenderPass", &a.createRenderPass},
		{"vkDestroyRenderPass", &a.destroyRenderPass},
		{"vkCreateFramebuffer", &a.createFramebuffer},
		{"vkDestroyFramebuffer", &a.destroyFramebuffer},
		{"vkCreatePipelineLayout", &a.createPipelineLayout},
		{"vkDestroyPipelineLayout", &a.destroyPipelineLayout},
		{"vkCreateGraphicsPipelines", &a.createGraphicsPipeline},
		{"vkDestroyPipeline", &a.destroyPipeline},

		{"vkCreateBuffer", &a.createBuffer},
		{"vkDestroyBuffer", &a.destroyBuffer},
		{"vkGetBufferMemoryRequirements", &a.bufferMemoryReqs},
		{"vkCreateImage", &a.createImage},
		{"vkDestroyImage", &a.destroyImage},
		{"vkGetImageMemoryRequirements", &a.imageMemoryReqs},
		{"vkBindImageMemory", &a.bindImageMemory},
		{"vkBindBufferMemory", &a.bindBufferMemory},
		{"vkCreateImageView", &a.createImageView},
		{"vkDestroyImageView", &a.destroyImageView},
		{"vkAllocateMemory", &a.allocateMemory},
		{"vkFreeMemory", &a.freeMemory},
		{"vkMapMemory", &a.mapMemory},
		{"vkUnmapMemory", &a.unmapMemory},
	}
}

func (a *api) commandEntries() []deviceEntry {
	return []deviceEntry{
		{"vkCreateCommandPool", &a.createCommandPool},
		{"vkDestroyCommandPool", &a.destroyCommandPool},
		{"vkAllocateCommandBuffers", &a.allocateCommandBufs},
		{"vkResetCommandBuffer", &a.resetCommandBuffer},
		{"vkBeginCommandBuffer", &a.beginCommandBuffer},
		{"vkEndCommandBuffer", &a.endCommandBuffer},

		{"vkCmdBeginRenderPass", &a.cmdBeginRenderPass},
		{"vkCmdEndRenderPass", &a.cmdEndRenderPass},
		{"vkCmdBindPipeline", &a.cmdBindPipeline},
		{"vkCmdBindVertexBuffers", &a.cmdBindVertexBuffers},
		{"vkCmdBindDescriptorSets", &a.cmdBindDescriptorSets},
		{"vkCmdDraw", &a.cmdDraw},
		{"vkCmdSetViewport", &a.cmdSetViewport},
		{"vkCmdSetScissor", &a.cmdSetScissor},
		{"vkCmdSetBlendConstants", &a.cmdSetBlendConstants},
		{"vkCmdClearAttachments", &a.cmdClearAttachments},
		{"vkCmdCopyImageToBuffer2", &a.cmdCopyImageToBuffer2},
		{"vkCmdCopyBufferToImage2", &a.cmdCopyBufferToImage2},
		{"vkCmdCopyImage2", &a.cmdCopyImage2},
		{"vkCmdBlitImage2", &a.cmdBlitImage2},
		{"vkCmdPipelineBarrier", &a.cmdPipelineBarrier},
		{"vkCmdPushConstants", &a.cmdPushConstants},

		{"vkCreateFence", &a.createFence},
		{"vkDestroyFence", &a.destroyFence},
		{"vkWaitForFences", &a.waitForFences},
		{"vkResetFences", &a.resetFences},
		{"vkQueueSubmit", &a.queueSubmit},
		{"vkQueueWaitIdle", &a.queueWaitIdle},
		{"vkCreateSampler", &a.createSampler},
		{"vkDestroySampler", &a.destroySampler},
		{"vkCreateSemaphore", &a.createSemaphore},
		{"vkDestroySemaphore", &a.destroySemaphore},

		{"vkCreateDescriptorSetLayout", &a.createDescSetLayout},
		{"vkDestroyDescriptorSetLayout", &a.destroyDescSetLayout},
		{"vkCreateDescriptorPool", &a.createDescPool},
		{"vkDestroyDescriptorPool", &a.destroyDescPool},
		{"vkAllocateDescriptorSets", &a.allocateDescSets},
		{"vkUpdateDescriptorSets", &a.updateDescSets},
		{"vkFreeDescriptorSets", &a.freeDescSets},
	}
}

func (a *api) createWithExtensions(ci *instanceCreateInfo, inst *uint64, list []string) int32 {
	raw := extensionPointers(list)

	ci.EnabledExtensionCount, ci.PPEnabledExtensionNames = frame.Uint32(len(raw)), nil

	if len(raw) > 0 {
		ci.PPEnabledExtensionNames = &raw[0]
	}

	res := a.createInstance(ci, nil, inst)

	runtime.KeepAlive(raw)

	return res
}

func (a *api) checkHeadless(inst uint64) bool {
	if a.createHeadlessSurface == nil {
		return false
	}

	hs := headlessSurfaceCreateInfoEXT{SType: stHeadlessSurfaceCreateInfoEXT}

	var surface uint64

	if res := a.createHeadlessSurface(inst, &hs, nil, &surface); res != 0 || surface == 0 {
		return false
	}

	a.destroySurface(inst, surface, nil)

	return true
}

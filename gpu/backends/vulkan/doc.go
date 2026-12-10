// Package vulkan is a headless Vulkan presenter of the gpu.Sink stream.
//
// Phase H3 spike: the loader is purego, the device is headless and the frame
// is read back through vkCmdCopyImageToBuffer2. There is no window, swapchain
// or surface, so it runs on a machine without a display and inside tests.
//
// Geometry comes from webgl's frame Builder, the same one the native GL
// backend consumes: interleaved pixels and premultiplied RGBA. Text stays on
// the software path until the glyph atlas lands, and Capabilities says so.
//
// Two driver facts shaped this file. First, the Vulkan 1.0 copy entry points
// are unusable on Mesa 26.3.1 (ANV): vkCmdCopyBufferToImage faults inside
// blorp and vkCmdCopyImageToBuffer copies nothing, while the 1.3 *2 variants
// work. The presenter therefore requires Vulkan 1.3 and records only *2
// copies. Second, VK_EXT_headless_surface is advertised by the loader but
// Mesa fails vkCreateHeadlessSurfaceEXT with VK_ERROR_EXTENSION_NOT_PRESENT,
// so the frame path is an offscreen image plus a readback copy.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package vulkan

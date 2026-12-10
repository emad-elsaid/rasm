// Package vulkan is a Vulkan presenter of the gpu.Sink stream.
//
// Phase H3: the loader is purego and frames render into an offscreen RGBA8
// image that is read back through vkCmdCopyImageToBuffer2. There is no
// surface or swapchain yet, so it runs on a machine without a display and
// inside tests.
//
// Geometry comes from webgl's frame Builder, the same one the native GL
// backend consumes: interleaved pixels and premultiplied RGBA. Text uses the
// same software glyph atlas as the GL backend: gpu.PrepareText lays out the
// run, its coverage mask is uploaded as a premultiplied texture and drawn as
// a snapped textured quad. Capabilities.Text reports whether that path is
// available (Config.NoText disables it).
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

// SPDX-License-Identifier: GPL-3.0-or-later

// Package vulkan is a Vulkan presenter of the gpu.Sink stream.
//
// Linux uses purego and Android ARM64 uses native calls to libvulkan.so.
// SetAndroidWindow renders directly into acquired swapchain images. Without
// an Android window, frames render into an offscreen 8-bit color
// image that is read back through vkCmdCopyImageToBuffer2. With Config.Display
// (an Xlib Display*) the instance also enables VK_KHR_surface and
// VK_KHR_xlib_surface, the device enables VK_KHR_swapchain and Present copies
// the offscreen frame into the acquired swapchain image before
// vkQueuePresentKHR. The offscreen target follows the swapchain format (RGBA8
// when offered, else BGRA8) so that copy is a byte copy. Without a display the
// backend stays headless. Android posts the readback through its Activity looper.
//
// Geometry comes from the shared internal frame Builder, the same one the native GL
// backend consumes: interleaved pixels and premultiplied RGBA. Draws are
// batched by texture, scissor and rounded box style. A descriptor or scissor is set only when it
// changes, and contiguous ranges merge into one vkCmdDraw. Config.VertexBytes
// optionally presizes the mapped vertex buffer. Text uses the same
// software glyph atlas as the GL backend: text.Resources.PrepareText lays out the run,
// its coverage mask is uploaded as a premultiplied texture and drawn as a
// snapped textured quad. Config.NoText disables the text path.
//
// Config.Validation enables VK_LAYER_KHRONOS_validation when the loader has
// it and on desktop prints warnings/errors through VK_EXT_debug_utils; without the layer
// the option is ignored (Info.Validation stays false).
//
// Wayland presentation is not wired: vkCreateWaylandSurfaceKHR needs the
// wl_display* and wl_surface* objects of the compositor connection, and the
// pinned pure-Go client (rajveermalviya/go-wayland) is a protocol
// implementation with object ids only, so those pointers do not exist to
// hand to the driver.
//
// Two driver facts shaped this file. First, the Vulkan 1.0 copy entry points
// are unusable on Mesa 26.3.1 (ANV): vkCmdCopyBufferToImage faults inside
// blorp and vkCmdCopyImageToBuffer copies nothing, while the 1.3 *2 variants
// work. The presenter therefore requires Vulkan 1.3 and records only *2
// copies. Second, VK_EXT_headless_surface is advertised by the loader but
// Mesa fails vkCreateHeadlessSurfaceEXT with VK_ERROR_EXTENSION_NOT_PRESENT,
// so the frame path is an offscreen image plus a readback copy.
//
// Each mesh draw retains its texture generation through EndFrame.
// Volatile pixmaps (Key == 0) must stay unchanged until EndFrame.
package vulkan

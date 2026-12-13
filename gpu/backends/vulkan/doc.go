// Package vulkan is a Vulkan presenter of the gpu.Sink stream.
//
// Phase H3: the loader is purego and frames render into an offscreen RGBA8
// image that is read back through vkCmdCopyImageToBuffer2. With Config.Display
// (an Xlib Display*) the instance also enables VK_KHR_surface and
// VK_KHR_xlib_surface, the device enables VK_KHR_swapchain and Present copies
// the offscreen frame into the acquired swapchain image before
// vkQueuePresentKHR. The offscreen target follows the swapchain format (RGBA8
// when offered, else BGRA8) so that copy is a byte copy. Without a display the
// backend stays headless and inside tests.
//
// Geometry comes from the shared internal frame Builder, the same one the native GL
// backend consumes: interleaved pixels and premultiplied RGBA. Draws are
// batched by (texture, scissor): a descriptor or scissor is set only when it
// changes, and contiguous ranges merge into one vkCmdDraw. Config.VertexBytes
// presizes the mapped vertex buffer (1 MiB default). Text uses the same
// software glyph atlas as the GL backend: gpu.PrepareText lays out the run,
// its coverage mask is uploaded as a premultiplied texture and drawn as a
// snapped textured quad. Capabilities.Text reports whether that path is
// available (Config.NoText disables it).
//
// Config.Validation enables VK_LAYER_KHRONOS_validation when the loader has
// it and prints warnings/errors through VK_EXT_debug_utils; without the layer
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
// Uploads are recorded per texture and drawn at EndFrame, so a volatile
// pixmap (Key == 0) or an updated gpu texture must keep its contents until
// EndFrame; two draws of one frame show the later contents in both.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package vulkan

// Config and errors shared by every build; Linux code is tagged.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package vulkan

import (
	"errors"
	"fmt"
)

// Constructor and readback errors. Linux wraps them with loader or driver
// detail (missing symbol, VkResult, device name).
var (
	// ErrUnsupported is returned by the non-Linux stub.
	ErrUnsupported = errors.New("vulkan: backend requires linux")
	// ErrNoVulkan means libvulkan.so.1 could not be loaded or bound.
	ErrNoVulkan = errors.New("vulkan: cannot load libvulkan")
	// ErrNoInstance means vkCreateInstance refused the requested version or
	// extensions, typically because no ICD is installed.
	ErrNoInstance = errors.New("vulkan: cannot create instance")
	// ErrNoDevice means the instance exposed no usable graphics device.
	ErrNoDevice = errors.New("vulkan: no headless device")
	// ErrNoQueue means no queue family supports graphics.
	ErrNoQueue = errors.New("vulkan: no graphics queue family")
	// ErrNoMemory means no device memory type matched the requested flags.
	ErrNoMemory = errors.New("vulkan: no matching memory type")
	// ErrNoFrame means there is no frame to read back.
	ErrNoFrame = errors.New("vulkan: no frame rendered")
	// ErrNoVersion means the device lacks the Vulkan 1.3 copy commands the
	// presenter records (the 1.0 entry points are broken on some drivers).
	ErrNoVersion = errors.New("vulkan: device needs Vulkan 1.3")
	// ErrShortBuffer means the readback destination is too small.
	ErrShortBuffer = errors.New("vulkan: readback buffer too small")
	// ErrNoSurface means the instance lacks VK_KHR_surface or the platform
	// surface extension, so no window can be presented.
	ErrNoSurface = errors.New("vulkan: no window surface support")
	// ErrNoWindowSurface means no window surface is attached.
	ErrNoWindowSurface = errors.New("vulkan: no window surface")
	// ErrNoPresent means VK_KHR_swapchain is unavailable or no queue
	// family can present to the surface.
	ErrNoPresent = errors.New("vulkan: no present support")
	// ErrPresent means vkQueuePresentKHR failed.
	ErrPresent = errors.New("vulkan: cannot present")
	// ErrNoFormat means the swapchain offered no 8-bit UNORM surface format
	// the readback path can unpack.
	ErrNoFormat = errors.New("vulkan: no supported surface format")
)

// Config presizes the offscreen target and bounds the texture caches.
// Sink.BeginFrame sets the real frame size, so the zero value is valid.
type Config struct {
	// Width and Height size the offscreen target before the first frame.
	Width, Height int

	// NoText disables the software-glyph text path. Capabilities.Text is
	// then false and the Text callback stays nil, so the stream skips text
	// instead of silently dropping it.
	NoText bool

	// MaxTextures bounds each texture cache (images, text). Zero uses
	// defaultMaxTextures.
	MaxTextures int

	// AtlasSize is the glyph-atlas page side in pixels; zero uses the
	// shared default. Small pages force page rollover, 1 disables packing
	// (runs fall back to the whole-run mask).
	AtlasSize int

	// VertexBytes presizes the mapped vertex buffer so a steady frame does
	// not reallocate it mid-stream. Zero uses defaultVertexBytes; a frame
	// that outgrows it grows the buffer once.
	VertexBytes int

	// Validation enables VK_LAYER_KHRONOS_validation when the loader has it,
	// with a debug-utils messenger on stderr. Absent layer: skipped quietly.
	Validation bool

	// Display is an Xlib Display* and Window is the window id on that
	// display. When Display is non-zero the instance enables VK_KHR_surface
	// and VK_KHR_xlib_surface, creates a surface for Window and Present
	// blits the last frame into a VK_KHR_swapchain image. Zero keeps the
	// backend headless and Present reports ErrNoWindowSurface.
	Display uintptr
	Window  uintptr
}

// defaultMaxTextures caps the cached image textures.
const defaultMaxTextures = 256

// defaultVertexBytes presizes the mapped vertex buffer (32k vertices).
const defaultVertexBytes = 1 << 20

// Info identifies the live Vulkan device and what it was able to open.
type Info struct {
	DeviceName      string
	APIVersion      uint32
	DriverVersion   uint32
	VendorID        uint32
	QueueFamily     uint32
	HeadlessSurface bool
	// Surface is true when a VK_KHR_xlib_surface is attached and Present
	// can reach a window.
	Surface bool
	// Validation is true when VK_LAYER_KHRONOS_validation was enabled.
	Validation bool
}

// String renders the device line used by demos and test logs.
func (i Info) String() string {
	return fmt.Sprintf("Vulkan %d.%d.%d %s vendor 0x%04X queue %d headless-surface %v surface %v validation %v",
		i.APIVersion>>22, i.APIVersion>>12&0x3FF, i.APIVersion&0xFFF,
		i.DeviceName, i.VendorID, i.QueueFamily, i.HeadlessSurface, i.Surface, i.Validation)
}

// ErrDmabufSize reports a frame whose size differs from the selected dmabuf image.
var ErrDmabufSize = errors.New("vulkan: frame size differs from the dmabuf image")

// ErrDmabufFrame is what ReadFrame returns while a dmabuf image is the target.
var ErrDmabufFrame = errors.New("vulkan: frame is in a dmabuf image")

// ErrNoDmabuf reports a device or driver without dmabuf export support.
var ErrNoDmabuf = errors.New("vulkan: dmabuf export unsupported")

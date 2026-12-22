// SPDX-License-Identifier: GPL-3.0-or-later

// Config and errors shared by every build; Linux code is tagged.

package vulkan

import "fmt"

type sentinel string

func (e sentinel) Error() string {
	return string(e)
}

const (
	// ErrUnsupported is returned by the non-Linux stub.
	ErrUnsupported sentinel = "vulkan: backend requires linux"
	// ErrNoVulkan means libvulkan.so.1 could not be loaded or bound.
	ErrNoVulkan sentinel = "vulkan: cannot load libvulkan"
	// ErrNoInstance means vkCreateInstance refused the requested version or
	// extensions, typically because no ICD is installed.
	ErrNoInstance sentinel = "vulkan: cannot create instance"
	// ErrNoDevice means the instance exposed no usable graphics device.
	ErrNoDevice sentinel = "vulkan: no headless device"
	// ErrNoQueue means no queue family supports graphics.
	ErrNoQueue sentinel = "vulkan: no graphics queue family"
	// ErrNoMemory means no device memory type matched the requested flags.
	ErrNoMemory sentinel = "vulkan: no matching memory type"
	// ErrNoFrame means there is no frame to read back.
	ErrNoFrame sentinel = "vulkan: no frame rendered"
	// ErrNoVersion means the device lacks the Vulkan 1.3 copy commands the
	// presenter records (the 1.0 entry points are broken on some drivers).
	ErrNoVersion sentinel = "vulkan: device needs Vulkan 1.3"
	// ErrShortBuffer means the readback destination is too small.
	ErrShortBuffer sentinel = "vulkan: readback buffer too small"
	// ErrNoSurface means the instance lacks VK_KHR_surface or the platform
	// surface extension, so no window can be presented.
	ErrNoSurface sentinel = "vulkan: no window surface support"
	// ErrNoWindowSurface means no window surface is attached.
	ErrNoWindowSurface sentinel = "vulkan: no window surface"
	// ErrNoPresent means VK_KHR_swapchain is unavailable or no queue
	// family can present to the surface.
	ErrNoPresent sentinel = "vulkan: no present support"
	// ErrPresent means vkQueuePresentKHR failed.
	ErrPresent sentinel = "vulkan: cannot present"
	// ErrNoFormat means the swapchain offered no 8-bit UNORM surface format
	// the readback path can unpack.
	ErrNoFormat sentinel = "vulkan: no supported surface format"
)

// Config presizes the offscreen target and bounds the texture caches.
// Sink.BeginFrame sets the real frame size, so the zero value is valid.
type Config struct {
	// Width and Height size the offscreen target before the first frame.
	Width, Height int

	// NoText disables the software-glyph text path, leaving TextFunc nil.
	NoText bool

	// MaxTextures bounds each image, mesh and text cache; zero uses 256.
	MaxTextures int

	// AtlasSize sets the glyph page side in pixels; zero uses 512 and one forces whole-run masks.
	AtlasSize int
	// AtlasBytes budgets resident glyph pages; zero uses 8 MiB.
	AtlasBytes int

	// VertexBytes presizes the mapped vertex buffer; zero allocates on the first upload.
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

const (
	// ErrDmabufSize reports a frame whose size differs from the selected dmabuf image.
	ErrDmabufSize sentinel = "vulkan: frame size differs from the dmabuf image"
	// ErrDmabufFrame is what ReadFrame returns while a dmabuf image is the target.
	ErrDmabufFrame sentinel = "vulkan: frame is in a dmabuf image"
	// ErrNoDmabuf reports a device or driver without dmabuf export support.
	ErrNoDmabuf sentinel = "vulkan: dmabuf export unsupported"
)

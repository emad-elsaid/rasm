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
}

// defaultMaxTextures caps the cached image textures.
const defaultMaxTextures = 256

// Info identifies the live Vulkan device and what it was able to open.
type Info struct {
	DeviceName      string
	APIVersion      uint32
	DriverVersion   uint32
	VendorID        uint32
	QueueFamily     uint32
	HeadlessSurface bool
}

// String renders the device line used by demos and test logs.
func (i Info) String() string {
	return fmt.Sprintf("Vulkan %d.%d.%d %s vendor 0x%04X queue %d headless-surface %v",
		i.APIVersion>>22, i.APIVersion>>12&0x3FF, i.APIVersion&0xFFF,
		i.DeviceName, i.VendorID, i.QueueFamily, i.HeadlessSurface)
}

// SPDX-License-Identifier: GPL-3.0-or-later

package d3d11

import (
	"errors"
	"unsafe"

	"github.com/emad-elsaid/rasm/gpu/backends/internal/frame"
	"golang.org/x/sys/windows"
)

const (
	rgba8 = 28
	bgra8 = 87
)

type textureDesc struct {
	width, height, mips, layers, format, samples, quality uint32
	usage, bind, cpu, misc                                uint32
}

type mapping struct {
	data         unsafe.Pointer
	pitch, depth uint32
}

// Present copies the retained GPU texture to the swap chain without CPU readback.
func (b *Backend) Present(vsync bool) error {
	if b.err != nil {
		return b.err
	}

	if b.swap == nil || b.target == nil {
		return errors.New("d3d11: no window frame")
	}

	iid := windows.GUID{
		Data1: 0x6f15aaf2,
		Data2: 0xd208,
		Data3: 0x4e89,
		Data4: [8]byte{0x9a, 0xb4, 0x48, 0x95, 0x35, 0xd3, 0x4f, 0x9c},
	}

	var back *object

	hr := b.swap.call(9, 0, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&back)))

	if err := check("get back buffer", hr); err != nil {
		b.err = err

		return err
	}

	b.context.call(copyResource, uintptr(unsafe.Pointer(back)), uintptr(unsafe.Pointer(b.target)))
	back.release()

	var interval uintptr

	if vsync {
		interval = 1
	}

	b.err = check("present", b.swap.call(8, interval, 0))

	return b.err
}

// ReadFrame returns the last completed frame as top-down premultiplied ARGB pixels.
func (b *Backend) ReadFrame() ([]uint32, error) {
	if b.err != nil {
		return nil, b.err
	}

	if b.target == nil {
		return nil, errors.New("d3d11: no frame")
	}

	if b.staging == nil {
		desc := surfaceDesc(b.width, b.height, bgra8)

		desc.usage, desc.cpu = 3, 0x20000
		b.staging = b.newTexture(desc)

		if b.err != nil {
			return nil, b.err
		}
	}

	b.context.call(copyResource, uintptr(unsafe.Pointer(b.staging)), uintptr(unsafe.Pointer(b.target)))

	var mapped mapping

	hr := b.context.call(mapResource, uintptr(unsafe.Pointer(b.staging)), 0, 1, 0, uintptr(unsafe.Pointer(&mapped)))

	if err := check("map readback", hr); err != nil {
		b.err = err

		return nil, err
	}

	defer b.context.call(unmap, uintptr(unsafe.Pointer(b.staging)), 0)

	out := make([]uint32, b.width*b.height)

	for y := range b.height {
		row := unsafe.Add(mapped.data, y*int(mapped.pitch))
		copy(out[y*b.width:], unsafe.Slice((*uint32)(row), b.width))
	}

	return out, nil
}

func (b *Backend) sample(x, y int) (uint32, bool) {
	if x < 0 || y < 0 || x >= b.width || y >= b.height {
		return 0, false
	}

	pixels, err := b.ReadFrame()
	if err != nil {
		return 0, false
	}

	return pixels[y*b.width+x], true
}

func (b *Backend) resize(w, h int) error {
	if w == b.width && h == b.height {
		return nil
	}

	if !frame.TextureFits(w, h, b.limit) {
		return errors.New("d3d11: invalid render size")
	}

	b.context.call(omSetRenderTargets, 0, 0, 0)
	b.staging.release()
	b.view.release()
	b.target.release()

	b.staging, b.view, b.target = nil, nil, nil
	if b.swap != nil {
		hr := b.swap.call(13, 0, uintptr(w), uintptr(h), bgra8, 0)
		if err := check("resize swap chain", hr); err != nil {
			return err
		}
	}

	d := surfaceDesc(w, h, bgra8)

	d.bind = 0x20
	b.target = b.newTexture(d)

	if b.err != nil {
		return b.err
	}

	hr := b.device.call(9, uintptr(unsafe.Pointer(b.target)), 0, uintptr(unsafe.Pointer(&b.view)))
	if err := check("create render target view", hr); err != nil {
		return err
	}

	b.width, b.height = w, h

	viewport := [6]float32{0, 0, float32(w), float32(h), 0, 1}

	var blank [4]float32

	b.context.call(rsSetViewports, 1, uintptr(unsafe.Pointer(&viewport)))
	b.context.call(omSetRenderTargets, 1, uintptr(unsafe.Pointer(&b.view)), 0)
	b.context.call(clearRenderTargetView, uintptr(unsafe.Pointer(b.view)), uintptr(unsafe.Pointer(&blank)))
	b.context.call(
		updateSubresource,
		uintptr(unsafe.Pointer(b.constants)),
		0,
		0,
		uintptr(unsafe.Pointer(&viewport[2])),
		0,
		0,
	)

	return nil
}

func (b *Backend) newTexture(d textureDesc) *object {
	if b.err != nil {
		return nil
	}

	var tex *object

	hr := b.device.call(5, uintptr(unsafe.Pointer(&d)), 0, uintptr(unsafe.Pointer(&tex)))

	b.err = check("create texture", hr)

	return tex
}

func surfaceDesc(w, h int, format uint32) textureDesc {
	return textureDesc{width: frame.Uint32(w), height: frame.Uint32(h), mips: 1, layers: 1, format: format, samples: 1}
}

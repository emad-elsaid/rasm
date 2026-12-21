// SPDX-License-Identifier: GPL-3.0-or-later

package imbuf

import (
	"bytes"
	"image"
	"image/draw"
)

func rasterFormat(name string) int {
	switch name {
	case "png":
		return ImagePNG
	case "jpeg":
		return ImageJPEG
	case "bmp":
		return ImageBMP
	case "tiff":
		return ImageTIFF
	case "gif":
		return ImageGIF
	case "webp":
		return ImageWebP
	}

	return ImageRaster
}

func decodeRaster(data []byte, plan ImagePlan) (*ImBuf, error) {
	img, name, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, ErrDecode
	}

	if name == "gif" && img.Bounds() != image.Rect(0, 0, plan.IW, plan.IH) {
		canvas := image.NewNRGBA(image.Rect(0, 0, plan.IW, plan.IH))
		draw.Draw(canvas, img.Bounds(), img, img.Bounds().Min, draw.Src)

		img = canvas
	}

	return copyRaster(img, name == "png" || name == "bmp"), nil
}

// FromImage copies an image into a premultiplied ARGB buffer.
func FromImage(img image.Image) *ImBuf {
	return copyRaster(img, false)
}

func copyRaster(img image.Image, precise bool) *ImBuf {
	if img == nil {
		return nil
	}

	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	ib := NewImBuf(w, h, 1)

	if ib == nil {
		return nil
	}

	nrgba, ok := img.(*image.NRGBA)
	if !ok {
		nrgba = image.NewNRGBA(image.Rect(0, 0, w, h))
		draw.Draw(nrgba, nrgba.Bounds(), img, b.Min, draw.Src)
	}

	for y := range h {
		row := nrgba.Pix[y*nrgba.Stride:]
		if !precise {
			Premultiply(ib.Rect[y*w:(y+1)*w], row, w)

			continue
		}

		for x := range w {
			ib.Rect[y*w+x] = Premul16(row[x*4], row[x*4+1], row[x*4+2], row[x*4+3])
		}
	}

	return ib
}

// Premul16 converts straight channels to ARGB using 16-bit intermediates.
func Premul16(r, g, b, a uint8) uint32 {
	if a == 0 {
		return 0
	}

	a16 := uint32(a) * 0x10201
	m := func(c uint8) uint32 { return ((uint32(c) * a16) / 0xFFFF) >> 8 }

	return uint32(a)<<24 | m(r)<<16 | m(g)<<8 | m(b)
}

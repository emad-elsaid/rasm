// SPDX-License-Identifier: GPL-3.0-or-later

// Package all bundles specialized codecs and imports standard raster formats.
package all

import (
	_ "image/jpeg"
	_ "image/png"

	"github.com/emad-elsaid/rasm/gpu/imbuf"
	"github.com/emad-elsaid/rasm/gpu/imbuf/gif"
	"github.com/emad-elsaid/rasm/gpu/imbuf/hdr"
	"github.com/emad-elsaid/rasm/gpu/imbuf/pnm"
	"github.com/emad-elsaid/rasm/gpu/imbuf/qoi"
	"github.com/emad-elsaid/rasm/gpu/imbuf/svg"
	"github.com/emad-elsaid/rasm/gpu/imbuf/tga"
	"github.com/emad-elsaid/rasm/gpu/imbuf/webp"
	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
)

// Decoders returns every specialized imbuf decoder.
func Decoders() []imbuf.Decoder {
	return []imbuf.Decoder{
		gif.Decoder(), webp.Decoder(), hdr.Decoder(), pnm.Decoder(),
		qoi.Decoder(), svg.Decoder(), tga.Decoder(),
	}
}

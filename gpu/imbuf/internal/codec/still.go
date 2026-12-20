// SPDX-License-Identifier: GPL-3.0-or-later

// Package codec shares helpers among specialized image decoders.
package codec

import "github.com/emad-elsaid/rasm/gpu/imbuf"

// RegisterStill adapts a single-frame decoder with an intrinsic pixel size.
func RegisterStill(
	format int,
	detect func([]byte) bool,
	probe func([]byte) (int, int, bool),
	decode func([]byte) *imbuf.ImBuf,
) {
	imbuf.RegisterDecoder(format, imbuf.Decoder{
		Detect: detect,
		Probe: func(data []byte) (imbuf.ImageInfo, bool) {
			w, h, ok := probe(data)

			return imbuf.ImageInfo{Width: w, Height: h}, ok
		},
		Decode: func(data []byte, _ imbuf.ImagePlan) (*imbuf.ImBuf, error) {
			return decode(data), nil
		},
	})
}

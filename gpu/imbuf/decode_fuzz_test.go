// Fuzz the image decoder: arbitrary bytes must not panic, whatever the
// format sniffing decides.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package imbuf

import "testing"

func FuzzDecode(f *testing.F) {
	// tiny valid files per format, plus noise
	f.Add([]byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a})
	f.Add([]byte("qoif\x00\x00\x00\x01\x00\x00\x00\x01\x04\x00\x00\x00\x00\x00\x00\x00\x00\x01"))
	f.Add([]byte("P6\n1 1\n255\n\x00\x00\x00"))
	f.Add([]byte{'T', 'G', 'A', ' '})
	f.Add([]byte("#?RADIANCE\nFORMAT=32-bit_rle_rgbe\n\n-Y 1 +X 1\n"))
	f.Add([]byte("GIF89a"))
	f.Add(make([]byte, 0))
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = Decode(data, 64, 64)
		_, _ = DecodeFrame(data, 0, 64, 64)
		_, _ = Probe(data)
	})
}

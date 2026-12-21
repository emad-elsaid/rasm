// SPDX-License-Identifier: GPL-3.0-or-later

package imbuf_test

import (
	"bytes"
	"image"
	"os"
	"path/filepath"
	"testing"

	"github.com/emad-elsaid/rasm/gpu/imbuf"
	"github.com/emad-elsaid/rasm/gpu/imbuf/all"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/bmp"
	"golang.org/x/image/tiff"
)

func TestDecoders_Probe(t *testing.T) {
	set := imbuf.NewDecoders(all.Decoders()...)

	img := image.NewRGBA(image.Rect(0, 0, 3, 2))

	var bitmap, tagged bytes.Buffer

	require.NoError(t, bmp.Encode(&bitmap, img))
	require.NoError(t, tiff.Encode(&tagged, img, nil))

	const webp = "RIFF\x1c\x00\x00\x00WEBPVP8L\x0f\x00\x00\x00/\x00\x00\x00\x00\x07\x10\xfd\x8f\xfe\x07\"\xa2\xff\x01\x00"

	cases := []struct {
		name   string
		data   []byte
		format int
		w, h   int
		frames int
	}{
		{"png", testPNG(t, 3, 2), imbuf.ImagePNG, 3, 2, 1},
		{"jpeg", testJPEG(t), imbuf.ImageJPEG, 8, 8, 1},
		{"gif", testGIF(t), imbuf.ImageGIF, 2, 2, 2},
		{"bmp", bitmap.Bytes(), imbuf.ImageBMP, 3, 2, 1},
		{"tiff", tagged.Bytes(), imbuf.ImageTIFF, 3, 2, 1},
		{"webp", []byte(webp), imbuf.ImageWebP, 1, 1, 1},
		{"hdr", []byte("#?RGBE\n\n-Y 1 +X 1\n\xff\x00\x00\x88"), imbuf.ImageHDR, 1, 1, 1},
		{"pnm", []byte("P5\n1 1\n255\n\xff"), imbuf.ImagePNM, 1, 1, 1},
		{
			"qoi",
			[]byte("qoif\x00\x00\x00\x01\x00\x00\x00\x01\x03\x00\xc0\x00\x00\x00\x00\x00\x00\x00\x01"),
			imbuf.ImageQOI,
			1,
			1,
			1,
		},
		{"svg", []byte(`<svg width="3" height="2"></svg>`), imbuf.ImageSVG, 3, 2, 1},
		{"tga", []byte{2: 3, 12: 1, 14: 1, 16: 8, 18: 255}, imbuf.ImageTGA, 1, 1, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			info, ok := set.Probe(tc.data)
			require.True(t, ok)
			require.Equal(t, tc.format, info.Format)
			require.Equal(t, tc.w, info.Width)
			require.Equal(t, tc.h, info.Height)
			require.Equal(t, tc.frames, info.Frames)
			require.Equal(t, tc.name, imbuf.ImageFormatName(tc.format))
			require.Equal(t, tc.format, set.DetectFormat(tc.data))

			ib := decodeOK(t, tc.data)

			require.Equal(t, tc.format, ib.Format())
			require.Equal(t, tc.frames, ib.Frames)
		})
	}

	_, ok := set.Probe([]byte("not an image"))
	require.False(t, ok)
}

func TestDecoders_ProbeFile(t *testing.T) {
	set := imbuf.NewDecoders(all.Decoders()...)

	t.Run("ProbeFile", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "a.png")
		require.NoError(t, os.WriteFile(path, testPNG(t, 5, 3), 0o644))

		info, ok := set.ProbeFile(path)
		require.True(t, ok)
		require.Equal(t, imbuf.ImagePNG, info.Format)
		require.Equal(t, 5, info.Width)
		require.Equal(t, 3, info.Height)

		_, ok = set.ProbeFile(filepath.Join(t.TempDir(), "missing.png"))
		require.False(t, ok)
	})

	t.Run("ProbeFileNeverReadsPastItsCeiling", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "big.bin")
		f, err := os.Create(path)
		require.NoError(t, err)
		require.NoError(t, f.Truncate(imbuf.ImBufMaxProbeBytes*4)) // a sparse file: no real allocation
		require.NoError(t, f.Close())

		_, ok := set.ProbeFile(path)
		require.False(t, ok)

		_, err = set.LoadFileLimit(path, 0, 0, 1024)
		require.ErrorIs(t, err, imbuf.ErrFileTooLarge)
	})
}

func TestTIFFOrientation(t *testing.T) {
	for _, hdr := range [][]byte{
		{'I', 'I', 42, 0, 255, 255, 255, 255},
		{'M', 'M', 0, 42, 255, 255, 255, 255},
		{'I', 'I', 42, 0, 0, 0, 0, 128},
	} {
		require.NotPanics(t, func() { require.Equal(t, 1, imbuf.TIFFOrientation(hdr)) })
	}
}

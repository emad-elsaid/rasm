// Tests for the ImBuf decode, fit, texture and animation paths.
// SPDX-License-Identifier: GPL-3.0-or-later
package imbuf

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestProbe(t *testing.T) {
	cases := []struct {
		name   string
		data   []byte
		format int
		w, h   int
		frames int
	}{
		{"png", testPNG(t, 3, 2), ImagePNG, 3, 2, 1},
		{"jpeg", testJPEG(t), ImageJPEG, 8, 8, 1},
		{"gif", testGIF(t), ImageGIF, 2, 2, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			info, ok := Probe(tc.data)
			require.True(t, ok)
			require.Equal(t, tc.format, info.Format)
			require.Equal(t, tc.w, info.Width)
			require.Equal(t, tc.h, info.Height)
			require.Equal(t, tc.frames, info.Frames)
			require.Equal(t, tc.name, ImageFormatName(tc.format))
			require.Equal(t, tc.format, DetectFormat(tc.data))
		})
	}
	_, ok := Probe([]byte("not an image"))
	require.False(t, ok)
}

func TestProbeFile(t *testing.T) {
	t.Run("ProbeFile", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "a.png")
		require.NoError(t, os.WriteFile(path, testPNG(t, 5, 3), 0o644))
		info, ok := ProbeFile(path)
		require.True(t, ok)
		require.Equal(t, ImagePNG, info.Format)
		require.Equal(t, 5, info.Width)
		require.Equal(t, 3, info.Height)
		_, ok = ProbeFile(filepath.Join(t.TempDir(), "missing.png"))
		require.False(t, ok)
	})

	t.Run("ProbeFileNeverReadsPastItsCeiling", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "big.bin")
		f, err := os.Create(path)
		require.NoError(t, err)
		require.NoError(t, f.Truncate(ImBufMaxProbeBytes*4)) // a sparse file: no real allocation
		require.NoError(t, f.Close())
		_, ok := ProbeFile(path)
		require.False(t, ok)
		_, err = LoadFileLimit(path, 0, 0, 1024)
		require.ErrorIs(t, err, ErrFileTooLarge)
	})
}

func TestTIFFOrientation(t *testing.T) {
	for _, hdr := range [][]byte{
		{'I', 'I', 42, 0, 255, 255, 255, 255},
		{'M', 'M', 0, 42, 255, 255, 255, 255},
		{'I', 'I', 42, 0, 0, 0, 0, 128},
	} {
		require.NotPanics(t, func() { require.Equal(t, 1, TIFFOrientation(hdr)) })
	}
}

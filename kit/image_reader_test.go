// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"testing"

	"github.com/emad-elsaid/bui-go/gpu/imbuf"
	"github.com/stretchr/testify/require"
)

func TestSetImageReaderServesSourcesWithoutAFilesystem(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 4, 3))))
	SetImageReader(func(p string) ([]byte, error) {
		if p == "mem:a.png" {
			return buf.Bytes(), nil
		}
		return nil, errors.New("missing")
	})
	t.Cleanup(func() { SetImageReader(nil) })

	ib, _ := imageDecodeFile("mem:a.png", imbuf.ImageFit{})
	require.NotNil(t, ib)
	require.Equal(t, 4, ib.SrcX)

	ib, _ = imageDecodeFile("mem:none.png", imbuf.ImageFit{})
	require.Nil(t, ib)
}

func TestSetImageReaderProbesSizeAndFrames(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 40, 30))))
	SetImageReader(func(p string) ([]byte, error) { return buf.Bytes(), nil })
	t.Cleanup(func() { SetImageReader(nil) })

	info, ok := ImageProbeFile("mem:sized.png")
	require.True(t, ok)
	require.Equal(t, [2]int{40, 30}, [2]int{info.Width, info.Height})
}

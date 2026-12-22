// SPDX-License-Identifier: GPL-3.0-or-later

// SVG tests: the CSS size, the vector flag, rasterizing at the fit size,
// transparency outside the shapes.

package svg

import (
	"testing"

	"github.com/emad-elsaid/rasm/gpu/imbuf"

	"github.com/stretchr/testify/require"
)

const svgRectRed = `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10">` +
	`<rect x="2" y="2" width="6" height="6" fill="#ff0000"/></svg>`

func TestProbeSVG(t *testing.T) {
	set := imbuf.NewDecoders(Decoder())

	require.Equal(t, imbuf.ImageSVG, set.DetectFormat([]byte(svgRectRed)))

	info, ok := set.Probe([]byte(svgRectRed))
	require.True(t, ok)
	require.Equal(t, imbuf.ImageSVG, info.Format)
	require.Equal(t, 10, info.Width)
	require.Equal(t, 10, info.Height)
	require.Equal(t, 1, info.Frames)
	require.NotZero(t, info.Flags&imbuf.ImageInfoVector)

	ib, err := set.Decode([]byte(svgRectRed), 0, 0)
	require.NoError(t, err)
	require.NotNil(t, ib)
	require.Equal(t, 10, ib.X)
	require.Equal(t, 10, ib.Y)
	require.Equal(t, uint32(0xFFFF0000), ib.Pixels(0)[5*10+5], "the rect's center")
	require.Equal(t, uint32(0), ib.Pixels(0)[0], "transparent outside")
	require.Equal(t, uint32(0), ib.Pixels(0)[9*10+9])
}

func TestDecodeSVG(t *testing.T) {
	set := imbuf.NewDecoders(Decoder())

	t.Run("SVGDecodeScaled", func(t *testing.T) {
		// contain into 5 x 5: decodes at 5 x 5, never upscaled
		ib, err := set.Decode([]byte(svgRectRed), 5, 5)
		require.NoError(t, err)
		require.NotNil(t, ib)
		require.Equal(t, 5, ib.X)
		require.Equal(t, 5, ib.Y)
		require.Equal(t, uint32(0xFFFF0000), ib.Pixels(0)[2*5+2])
		require.Equal(t, uint32(0), ib.Pixels(0)[0])

		// a vector in a fill box rasterizes above its own size
		f := imbuf.ImageFit{Fit: imbuf.FitFill, BoxW: 20, BoxH: 20, PosX: 0.5, PosY: 0.5}

		ib, err = set.DecodeFit([]byte(svgRectRed), f)
		require.NoError(t, err)
		require.NotNil(t, ib)
		require.Equal(t, 20, ib.X)
		require.Equal(t, uint32(0xFFFF0000), ib.Pixels(0)[10*20+10])
		require.Equal(t, uint32(0), ib.Pixels(0)[0])
	})

	t.Run("SVGUnitsAndViewBoxOnly", func(t *testing.T) {
		cm := `<svg xmlns="http://www.w3.org/2000/svg" width="1cm" height="1cm" viewBox="0 0 10 10">` +
			`<rect x="2" y="2" width="6" height="6" fill="#ff0000"/></svg>`
		info, ok := set.Probe([]byte(cm))
		require.True(t, ok)
		require.Equal(t, 38, info.Width, "1cm is 96/2.54 px, ceilinged")
		require.Equal(t, 38, info.Height)

		ib, err := set.Decode([]byte(cm), 0, 0)
		require.NoError(t, err)
		require.NotNil(t, ib)
		require.Equal(t, 38, ib.X)
		require.Equal(t, uint32(0xFFFF0000), ib.Pixels(0)[19*38+19])

		// no width/height: the viewBox's size, no ratio
		only := `<svg viewBox="0 0 4 2"><rect width="4" height="2" fill="#00ff00"/></svg>`

		info, ok = set.Probe([]byte(only))
		require.True(t, ok)
		require.Equal(t, 4, info.Width)
		require.Equal(t, 2, info.Height)
		require.NotZero(t, info.Flags&imbuf.ImageInfoNoWidth)
		require.NotZero(t, info.Flags&imbuf.ImageInfoNoHeight)
		require.Zero(t, info.Flags&imbuf.ImageInfoNoRatio)

		ib, err = set.Decode([]byte(only), 0, 0)
		require.NoError(t, err)
		require.NotNil(t, ib)
		require.Equal(t, 4, ib.X)
		require.Equal(t, 2, ib.Y)
		require.Equal(t, uint32(0xFF00FF00), ib.Pixels(0)[0])
		require.Equal(t, uint32(0xFF00FF00), ib.Pixels(0)[3*1+1])
	})

	t.Run("SVGHalfOpacityIsPremultiplied", func(t *testing.T) {
		half := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4" viewBox="0 0 4 4">` +
			`<rect width="4" height="4" fill="#ff0000" fill-opacity="0.5"/></svg>`
		ib, err := set.Decode([]byte(half), 0, 0)
		require.NoError(t, err)
		require.NotNil(t, ib)

		px := ib.Pixels(0)[5]
		require.InDelta(t, 128, int(px>>24), 2, "alpha 0.5")
		require.InDelta(t, 128, int(px>>16&0xFF), 2, "red premultiplied, not 255")
		require.Zero(t, px&0xFF)
	})

	t.Run("SVGRejectsNonSVG", func(t *testing.T) {
		// "<svg" alone is not enough: the document must parse
		bad := []byte("<svg><g></svg>")
		require.NotEqual(t, imbuf.ImageSVG, set.DetectFormat(bad))

		_, err := set.Decode(bad, 0, 0)
		require.Error(t, err)

		require.NotEqual(t, imbuf.ImageSVG, set.DetectFormat([]byte("<html><body>hi</body></html>")))
		require.NotEqual(t, imbuf.ImageSVG, set.DetectFormat([]byte("not xml at all")))
	})

	t.Run("SVGDefaultStretches", func(t *testing.T) {
		// Missing preserveAspectRatio stretches the image.
		svg := []byte(
			`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="20" viewBox="0 0 10 20"><rect width="10" height="20" fill="#ff0000"/></svg>`,
		)
		ib := decodeSVG(svg, 20, 20)
		require.NotNil(t, ib)
		require.NotZero(t, ib.Pixels(0)[0]>>24, "stretch fills the top-left")
		require.NotZero(t, ib.Pixels(0)[19*20+19]>>24, "stretch fills the bottom-right")

		meet := []byte(
			`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="20" viewBox="0 0 10 20" preserveAspectRatio="xMidYMid meet"><rect width="10" height="20" fill="#ff0000"/></svg>`,
		)
		mb := decodeSVG(meet, 20, 20)
		require.NotNil(t, mb)
		require.Zero(t, mb.Pixels(0)[0]>>24, "meet letterboxes the top")
	})
}

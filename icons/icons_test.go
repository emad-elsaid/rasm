// SPDX-License-Identifier: GPL-3.0-or-later

package icons

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIcon_Name(t *testing.T) {
	seen := make(map[string]bool)

	for _, icon := range append(allSVGs(), Collection(), Minus(), New(), Redo(), Search(), Undo()) {
		name := icon.Name()
		require.NotEmpty(t, name)
		require.False(t, seen[name], "duplicate icon %s", name)

		seen[name] = true
	}
}

func TestCache_Bitmap(t *testing.T) {
	var a, b Cache

	white := [4]float32{1, 1, 1, 1}
	p := a.Bitmap(Checkmark(), 16, white, 0)
	require.NotNil(t, p)
	require.Same(t, p, a.Bitmap(Checkmark(), 16, white, 0))
	require.NotSame(t, p, b.Bitmap(Checkmark(), 16, white, 0))
}

func TestIcon_SVGBitmapWithBorder(t *testing.T) {
	require.Len(t, allSVGs(), 781)

	// Catalog dimensions and ARGB pixels from the original SVG renderer.
	for _, tc := range []struct {
		size   int
		border uint8
		want   string
	}{
		{16, 0, "9309ddfaecf804eeed3659394a154c76124c25ca1a4f8410ab2909a19835adb4"},
		{37, 168, "20b52e92551e0a26fbd85567aeda64de6be7ceb602c436b2e3fea2304ab412d7"},
	} {
		t.Run(fmt.Sprintf("%dpx", tc.size), func(t *testing.T) {
			h := sha256.New()

			for _, icon := range allSVGs() {
				p := icon.SVGBitmapWithBorder(tc.size, [4]float32{0.6, 0.371, 0.9, 1}, tc.border)
				require.NotNil(t, p, icon.Name())
				require.NoError(t, binary.Write(h, binary.LittleEndian, [2]uint32{uint32(p.W), uint32(p.H)}))
				require.NoError(t, binary.Write(h, binary.LittleEndian, p.PX))
			}

			require.Equal(t, tc.want, fmt.Sprintf("%x", h.Sum(nil)))
		})
	}
}

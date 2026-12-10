// SPDX-License-Identifier: GPL-3.0-or-later
package gpu

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSoftwareBackendCapabilities(t *testing.T) {
	r := NewRaster(4, 4)
	b := NewSoftwareSink(r)
	require.True(t, b.Capabilities().Triangles)
	require.True(t, b.Capabilities().Text)
	b.NoText = true
	require.False(t, b.Capabilities().Text)
}

// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPixmapKey_WithFrame(t *testing.T) {
	base := NewPixmapKey()
	next := base.WithFrame(2)
	require.Equal(t, 2, next.frame)
	require.Equal(t, base, next.WithFrame(0))
	require.NotSame(t, next.buffer, NewPixmapKey().WithFrame(2).buffer)
	require.Zero(t, PixmapKey{}.WithFrame(2))
}

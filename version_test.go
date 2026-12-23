// SPDX-License-Identifier: GPL-3.0-or-later
package rasm

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestVersionInt(t *testing.T) {
	require.Equal(t, 100, VersionInt())
	require.True(t, VersionAtLeast(0, 1, 0))
	require.False(t, VersionAtLeast(0, 1, 1))
}

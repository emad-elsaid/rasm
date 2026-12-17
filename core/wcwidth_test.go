// Tests for the string utilities, against the C behavior.
// SPDX-License-Identifier: GPL-3.0-or-later
package core

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWcwidthOrError(t *testing.T) {
	require.Equal(t, 1, wcwidthOrError('a'))
	require.Equal(t, 2, wcwidthOrError('中'))     // CJK
	require.Equal(t, 2, wcwidthOrError(0x1F600)) // emoji

	require.Equal(t, 0, wcwidthOrError(0x0300)) // combining grave
	require.Equal(t, 0, wcwidthOrError(0))      // NUL
	require.Equal(t, -1, wcwidthOrError(0x01))  // control

	require.Equal(t, 1, wcwidthOrError(0x00AD)) // soft hyphen: excluded from the table
	require.Equal(t, 0, wcwidthOrError(0xFEFF)) // zero-width no-break space
	require.Equal(t, 1, wcwidthOrError(0x2328)) // just outside 0x2329
	require.Equal(t, 2, wcwidthOrError(0x2329)) // left-pointing angle bracket
}

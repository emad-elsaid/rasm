// SPDX-License-Identifier: GPL-3.0-or-later

package a11y

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLinks_ID(t *testing.T) {
	var a, b Links

	first, next := a.ID(0), a.ID(1)
	require.Same(t, first.token, next.token)
	require.NotEqual(t, first.item, next.item)
	require.Equal(t, first, a.ID(0))
	require.NotSame(t, first.token, b.ID(0).token)
}

// SPDX-License-Identifier: GPL-3.0-or-later

package a11y

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/stretchr/testify/require"
)

func TestLinks_ID(t *testing.T) {
	a, b := new(rasm.Base), new(rasm.Base)
	first, next := Of(a).ID(0), Of(a).ID(1)
	require.Same(t, first.token, next.token)
	require.NotEqual(t, first.item, next.item)
	require.Equal(t, first, Of(a).ID(0))
	require.NotSame(t, first.token, Of(b).ID(0).token)
}

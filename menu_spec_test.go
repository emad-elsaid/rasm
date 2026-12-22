// SPDX-License-Identifier: GPL-3.0-or-later

// Tests for the kernel capabilities and the exported kernel API.

package rasm

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMenuSpecCopy(t *testing.T) {
	items := []MenuItem{{
		Text: "A",
		Fn:   func(any) {},
		Sub:  []MenuItem{{Text: "B"}},
	}}
	cp := MenuSpecCopy(items)
	require.Equal(t, items[0].Text, cp[0].Text)
	require.Len(t, cp[0].Sub, 1)

	cp[0].Sub[0].Text = "changed"
	require.Equal(t, "B", items[0].Sub[0].Text) // a deep copy
}

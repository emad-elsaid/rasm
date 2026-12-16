// The multi-drag collection reset is kernel state (Context.forget is
// unexported), so this test stays with the kernel.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestForgetClearsMultiDrag(t *testing.T) {
	root := NewColumn().BaseWidget()
	ctx := NewContext(root)
	n := NewBox().BaseWidget()
	root.Add(n)
	ctx.Multi = []*Node{n}
	ctx.MultiStart = []float64{1}
	ctx.forget(n)
	require.Empty(t, ctx.Multi)
}

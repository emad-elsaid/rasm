// SPDX-License-Identifier: GPL-3.0-or-later

// Tests for the input rules.

package rasm

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestContext_StartDragToggle(t *testing.T) {
	root := newTestStack()
	ctx := NewContext(root)

	defer ctx.Free()

	root.Meta.DragGroup = DragGroupToggle
	ctx.StartDragToggle(DragGroupToggle, 1)
	require.Zero(t, ctx.dragToggleApply(&root.Base))
}

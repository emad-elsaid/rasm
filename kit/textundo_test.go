// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTextUndoStack(t *testing.T) {
	u := NewTextUndo()
	_, _, ok := u.Undo(-1)
	require.False(t, ok) // nothing pushed yet

	u.Push("hello", 1)
	u.Push("hello world", 5)

	text, cursor, ok := u.Undo(-1)
	require.True(t, ok)
	require.Equal(t, "hello", text)
	require.Equal(t, 1, cursor)

	_, _, ok = u.Undo(-1)
	require.False(t, ok) // cannot step before the first state

	text, _, ok = u.Undo(1)
	require.True(t, ok)
	require.Equal(t, "hello world", text)

	// a push clears the redo history
	_, _, ok = u.Undo(-1)
	require.True(t, ok)
	u.Push("hello!", 6)
	_, _, ok = u.Undo(1)
	require.False(t, ok) // redo was pruned
	text, _, ok = u.Undo(-1)
	require.True(t, ok)
	require.Equal(t, "hello", text)
}

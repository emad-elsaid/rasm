// SPDX-License-Identifier: GPL-3.0-or-later
package rasm

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTextUndo_Undo(t *testing.T) {
	t.Run("TextUndoStack", func(t *testing.T) {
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
	})

	t.Run("TextUndoZeroValue", func(t *testing.T) {
		var u TextUndo

		_, _, ok := u.Undo(-1)
		require.False(t, ok)
		require.NotPanics(t, func() { u.Push("a", 0) })
		u.Push("ab", 1)

		text, _, ok := u.Undo(-1)
		require.True(t, ok)
		require.Equal(t, "a", text)
	})
}

func TestTextUndo_Push(t *testing.T) {
	u := NewTextUndo()
	u.Push("a", 0)
	u.Push("ab", 0)
	u.Push("abc", 0)

	backing := u.states[:3:3]
	u.Undo(-1)
	u.Undo(-1)
	u.Push("x", 1)
	require.Equal(t, "", backing[2].text, "the discarded state keeps no string")

	text, _, ok := u.Undo(-1)
	require.True(t, ok)
	require.Equal(t, "a", text)
}

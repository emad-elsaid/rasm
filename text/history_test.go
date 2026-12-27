// SPDX-License-Identifier: GPL-3.0-or-later

package text

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestHistory_Undo(t *testing.T) {
	t.Run("HistoryStack", func(t *testing.T) {
		u := NewHistory()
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

	t.Run("HistoryZeroValue", func(t *testing.T) {
		var u History

		_, _, ok := u.Undo(-1)
		require.False(t, ok)
		require.NotPanics(t, func() { u.Push("a", 0) })
		u.Push("ab", 1)

		text, _, ok := u.Undo(-1)
		require.True(t, ok)
		require.Equal(t, "a", text)
	})
}

func TestHistory_Push(t *testing.T) {
	t.Run("LargeSnapshots", func(t *testing.T) {
		h := NewHistory()
		value := strings.Repeat("a", 4<<20)

		for i := range 5 {
			h.Push(value, i)
		}

		undo, redo := h.Depth()
		require.Equal(t, 3, undo)
		require.Zero(t, redo)

		_, cursor, ok := h.Undo(-1)
		require.True(t, ok)
		require.Equal(t, 3, cursor)
		h.Push("b", 1)

		undo, redo = h.Depth()
		require.Equal(t, 3, undo)
		require.Zero(t, redo)

		h.Push(strings.Repeat("x", 16<<20), 8)

		text, cursor, ok := h.Undo(-1)
		require.True(t, ok)
		require.Equal(t, "b", text)
		require.Equal(t, 1, cursor)

		_, _, ok = h.Undo(-1)
		require.False(t, ok)

		_, cursor, ok = h.Undo(1)
		require.True(t, ok)
		require.Equal(t, 8, cursor)
	})

	u := NewHistory()
	u.Push("a", 0)
	u.Push("ab", 0)
	u.Push("abc", 0)

	backing := u.states[:3:3]
	u.Undo(-1)
	u.Undo(-1)
	u.Push("x", 1)
	require.Empty(t, backing[2].text, "the discarded state keeps no string")

	text, _, ok := u.Undo(-1)
	require.True(t, ok)
	require.Equal(t, "a", text)
}

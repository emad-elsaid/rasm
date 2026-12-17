// Tests for the string utilities, against the C behavior.
// SPDX-License-Identifier: GPL-3.0-or-later
package core

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStrCursorStepNextUTF8(t *testing.T) {
	t.Run("CursorStepNextPrev", func(t *testing.T) {
		s := "héllo" // é is two bytes
		pos, ok := StrCursorStepNextUTF8(s, 0)
		require.True(t, ok)
		require.Equal(t, 1, pos)
		pos, ok = StrCursorStepNextUTF8(s, pos)
		require.True(t, ok)
		require.Equal(t, 3, pos)
		_, ok = StrCursorStepNextUTF8(s, len(s))
		require.False(t, ok)

		pos, ok = StrCursorStepPrevUTF8(s, 3)
		require.True(t, ok)
		require.Equal(t, 1, pos)
		_, ok = StrCursorStepPrevUTF8(s, 0)
		require.False(t, ok)
	})

	t.Run("CursorStepSkipsZeroWidth", func(t *testing.T) {
		s := "e\u0301x" // e + combining acute + x
		pos, _ := StrCursorStepNextUTF8(s, 0)
		require.Equal(t, 3, pos) // the combining mark is stepped over
		pos, _ = StrCursorStepPrevUTF8(s, 3)
		require.Equal(t, 0, pos) // and back over it
	})

	// A position inside a multibyte rune steps to the next rune start, and
	// back to the leading byte; upstream's byte scan does the same.
	t.Run("CursorStepInteriorOfMultibyte", func(t *testing.T) {
		s := "héllo"
		p, ok := StrCursorStepNextUTF8(s, 2) // the é continuation byte
		require.True(t, ok)
		require.Equal(t, 3, p)
		p, ok = StrCursorStepPrevUTF8(s, 2)
		require.True(t, ok)
		require.Equal(t, 1, p)
	})

	// Malformed UTF-8 decodes as one-byte replacement runes: every step
	// makes progress toward the matching end and never leaves the bounds.
	t.Run("CursorStepMalformedUTF8", func(t *testing.T) {
		for _, s := range []string{"\xff\xfea", "\xe2\x82", "\x80a", "a\x80", "\xc3"} {
			for pos := 0; pos < len(s); {
				next, ok := StrCursorStepNextUTF8(s, pos)
				require.True(t, ok, "next %q at %d", s, pos)
				require.Greater(t, next, pos, "next %q at %d", s, pos)
				require.LessOrEqual(t, next, len(s))
				pos = next
			}

			for pos := len(s); pos > 0; {
				next, ok := StrCursorStepPrevUTF8(s, pos)
				require.True(t, ok, "prev %q at %d", s, pos)
				require.Less(t, next, pos, "prev %q at %d", s, pos)
				require.GreaterOrEqual(t, next, 0)
				pos = next
			}
			start, end := StrCursorStepBoundsUTF8(s, len(s)/2)
			require.GreaterOrEqual(t, start, 0)
			require.LessOrEqual(t, end, len(s))
			require.LessOrEqual(t, start, end)
		}
		// concrete upstream byte-walk parity for the invalid lead bytes
		p, _ := StrCursorStepNextUTF8("\xff\xfea", 0)
		require.Equal(t, 1, p)
		p, _ = StrCursorStepPrevUTF8("\xff\xfea", 3)
		require.Equal(t, 2, p)
	})
}

func TestStrCursorStepUTF8(t *testing.T) {
	// word jump forward lands on the delimiter
	require.Equal(t, 3, StrCursorStepUTF8("foo bar", 0, CursorDirNext, CursorJumpDelim, true))
	// from the space, a word jump back lands at the start of "foo"
	require.Equal(t, 0, StrCursorStepUTF8("foo bar", 3, CursorDirPrev, CursorJumpDelim, true))
	// no init step: the delimiter run alone is stepped
	require.Equal(t, 3, StrCursorStepUTF8("foo bar", 0, CursorDirNext, CursorJumpDelim, false))
	// jump all runs to the end
	require.Equal(t, 7, StrCursorStepUTF8("foo bar", 0, CursorDirNext, CursorJumpAll, true))
}

func TestStrCursorStepBoundsUTF8(t *testing.T) {
	t.Run("CursorStepBounds", func(t *testing.T) {
		start, end := StrCursorStepBoundsUTF8("foo bar baz", 4) // inside "bar"
		require.Equal(t, 4, start)
		require.Equal(t, 7, end)
		start, end = StrCursorStepBoundsUTF8("foo bar", 2) // inside "foo"
		require.Equal(t, 0, start)
		require.Equal(t, 3, end)
		// at a space: the adjacent word wins, the white-space run never does
		start, end = StrCursorStepBoundsUTF8("foo bar", 3)
		require.Equal(t, 0, start)
		require.Equal(t, 3, end)
	})

	// Positions outside [0, len] are clamped, never panicked on, and the
	// result is always inside the range.
	t.Run("CursorStepOutOfBounds", func(t *testing.T) {
		s := "héllo" // len 6, é at bytes 1..2
		for _, pos := range []int{-1, -7, len(s) + 1, len(s) + 9} {
			p, ok := StrCursorStepNextUTF8(s, pos)
			require.GreaterOrEqual(t, p, 0, "next(%d)", pos)
			require.LessOrEqual(t, p, len(s), "next(%d)", pos)
			if pos < 0 {
				require.True(t, ok, "next(%d)", pos)
				require.Equal(t, 1, p, "next(%d)", pos)
			} else {
				require.False(t, ok, "next(%d)", pos)
				require.Equal(t, len(s), p, "next(%d)", pos)
			}

			p, ok = StrCursorStepPrevUTF8(s, pos)
			require.GreaterOrEqual(t, p, 0, "prev(%d)", pos)
			require.LessOrEqual(t, p, len(s), "prev(%d)", pos)
			if pos < 0 {
				require.False(t, ok, "prev(%d)", pos)
				require.Equal(t, 0, p, "prev(%d)", pos)
			} else {
				require.True(t, ok, "prev(%d)", pos)
				require.Equal(t, 5, p, "prev(%d)", pos)
			}
		}

		// the jumping and bounds helpers take the same clamped contract
		for _, dir := range []CursorJumpDirection{CursorDirPrev, CursorDirNext} {
			for _, jump := range []CursorJump{CursorJumpNone, CursorJumpDelim, CursorJumpAll} {
				for _, pos := range []int{-4, 0, len(s), len(s) + 4} {
					p := StrCursorStepUTF8(s, pos, dir, jump, true)
					require.GreaterOrEqual(t, p, 0)
					require.LessOrEqual(t, p, len(s))
				}
			}
		}
		require.Equal(t, len(s), StrCursorStepUTF8(s, len(s)+3, CursorDirNext, CursorJumpDelim, true))
		require.Equal(t, 0, StrCursorStepUTF8(s, -3, CursorDirPrev, CursorJumpDelim, true))

		start, end := StrCursorStepBoundsUTF8("foo bar baz", -5)
		require.Equal(t, 0, start)
		require.Equal(t, 3, end)
		start, end = StrCursorStepBoundsUTF8("foo bar baz", 99)
		require.Equal(t, 8, start)
		require.Equal(t, 11, end)

		// an empty string has nothing to step over
		p, ok := StrCursorStepNextUTF8("", -1)
		require.False(t, ok)
		require.Equal(t, 0, p)
		p, ok = StrCursorStepPrevUTF8("", 1)
		require.False(t, ok)
		require.Equal(t, 0, p)
		start, end = StrCursorStepBoundsUTF8("", 3)
		require.Equal(t, 0, start)
		require.Equal(t, 0, end)
	})
}

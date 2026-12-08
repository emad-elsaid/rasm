// Tests for the string utilities, against the C behavior.
// SPDX-License-Identifier: GPL-3.0-or-later
package core

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStrCasecmp(t *testing.T) {
	require.Zero(t, StrCasecmp("hello", "HELLO"))
	require.Negative(t, StrCasecmp("abc", "abd"))
	require.Positive(t, StrCasecmp("B", "a")) // case-insensitive: 'b' > 'a'
	require.Negative(t, StrCasecmp("ab", "abc"))
	require.Positive(t, StrCasecmp("abc", "ab"))
}

func TestStrcasecmpNatural(t *testing.T) {
	// digit runs compare numerically: file2 < file10
	require.Negative(t, StrcasecmpNatural("file2", "file10"))
	require.Positive(t, StrcasecmpNatural("file10", "file2"))
	// equal apart from case: falls back to plain strcmp, uppercase first
	require.Negative(t, StrcasecmpNatural("Cube.001", "cube.001"))
	// more leading zeros sort after, as the tie breaker
	require.Positive(t, StrcasecmpNatural("a01b", "a1b"))
	require.Negative(t, StrcasecmpNatural("a1b", "a01b"))
	// "foo.bar" comes before "foo 1.bar"
	require.Negative(t, StrcasecmpNatural("foo.bar", "foo 1.bar"))
	// case-only difference falls back to plain comparison
	require.Negative(t, StrcasecmpNatural("ABC", "abc"))
	// a shorter prefix sorts in front
	require.Negative(t, StrcasecmpNatural("foo", "foo 1.bar"))
}

func TestStrFormatByteUnit(t *testing.T) {
	require.Equal(t, "0 B", StrFormatByteUnit(0, true))
	require.Equal(t, "999 B", StrFormatByteUnit(999, false))
	// order 1 formats with zero decimals: 1.5 rounds to 2, as the C does
	require.Equal(t, "2 KiB", StrFormatByteUnit(1536, false))
	require.Equal(t, "2 KB", StrFormatByteUnit(1500, true))
	// one decimal is kept even when the fraction is zero
	require.Equal(t, "2.0 MiB", StrFormatByteUnit(2*1024*1024, false))
	require.Equal(t, "2.5 MiB", StrFormatByteUnit(2621440, false))
	// fractions are stripped to the shortest form
	require.Equal(t, "1.5 GiB", StrFormatByteUnit(int64(1.5*1024*1024*1024), false))
	require.Equal(t, "1.0 TiB", StrFormatByteUnit(1024*1024*1024*1024, false))
	require.Equal(t, "-1.0 MiB", StrFormatByteUnit(-1024*1024, false))
	require.Equal(t, "-1 KiB", StrFormatByteUnit(-1024, false))
}

func TestWcwidth(t *testing.T) {
	require.Equal(t, 1, wcwidthOrError('a'))
	require.Equal(t, 2, wcwidthOrError('中'))     // CJK
	require.Equal(t, 2, wcwidthOrError(0x1F600)) // emoji
	require.Equal(t, 0, wcwidthOrError(0x0300))  // combining grave
	require.Equal(t, 0, wcwidthOrError(0))       // NUL
	require.Equal(t, -1, wcwidthOrError(0x01))   // control
	require.Equal(t, 1, wcwidthOrError(0x00AD))  // soft hyphen: excluded from the table
	require.Equal(t, 0, wcwidthOrError(0xFEFF))  // zero-width no-break space
	require.Equal(t, 1, wcwidthOrError(0x2328))  // just outside 0x2329
	require.Equal(t, 2, wcwidthOrError(0x2329))  // left-pointing angle bracket
}

func TestCursorStepNextPrev(t *testing.T) {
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
}

func TestCursorStepSkipsZeroWidth(t *testing.T) {
	s := "e\u0301x" // e + combining acute + x
	pos, _ := StrCursorStepNextUTF8(s, 0)
	require.Equal(t, 3, pos) // the combining mark is stepped over
	pos, _ = StrCursorStepPrevUTF8(s, 3)
	require.Equal(t, 0, pos) // and back over it
}

func TestCursorStepDelim(t *testing.T) {
	// word jump forward lands on the delimiter
	require.Equal(t, 3, StrCursorStepUTF8("foo bar", 0, CursorDirNext, CursorJumpDelim, true))
	// from the space, a word jump back lands at the start of "foo"
	require.Equal(t, 0, StrCursorStepUTF8("foo bar", 3, CursorDirPrev, CursorJumpDelim, true))
	// no init step: the delimiter run alone is stepped
	require.Equal(t, 3, StrCursorStepUTF8("foo bar", 0, CursorDirNext, CursorJumpDelim, false))
	// jump all runs to the end
	require.Equal(t, 7, StrCursorStepUTF8("foo bar", 0, CursorDirNext, CursorJumpAll, true))
}

func TestCursorStepBounds(t *testing.T) {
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
}

func TestStrCasecmpSignedBytes(t *testing.T) {
	// C char is signed: 0xC3 < 'z'
	require.Less(t, StrCasecmp("é", "z"), 0)
	require.Greater(t, StrCasecmp("z", "é"), 0)
	require.Less(t, StrcasecmpNatural("é", "z"), 0)
}

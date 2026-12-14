// Tests for the string utilities, against the C behavior.
// SPDX-License-Identifier: GPL-3.0-or-later
package core

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStrCasecmp(t *testing.T) {
	require.Zero(t, StrCasecmp("hello", "HELLO"))
	require.Zero(t, StrCasecmp("Éclair", "éCLAIR"))
	require.Positive(t, StrCasecmp("foo\x00z", "foo\x00a"))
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
	require.Positive(t, StrcasecmpNatural("foo\x00z", "foo\x00a"))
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

// Positions outside [0, len] are clamped, never panicked on, and the
// result is always inside the range.
func TestCursorStepOutOfBounds(t *testing.T) {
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
}

// A position inside a multibyte rune steps to the next rune start, and
// back to the leading byte; upstream's byte scan does the same.
func TestCursorStepInteriorOfMultibyte(t *testing.T) {
	s := "héllo"
	p, ok := StrCursorStepNextUTF8(s, 2) // the é continuation byte
	require.True(t, ok)
	require.Equal(t, 3, p)
	p, ok = StrCursorStepPrevUTF8(s, 2)
	require.True(t, ok)
	require.Equal(t, 1, p)
}

// Malformed UTF-8 decodes as one-byte replacement runes: every step
// makes progress toward the matching end and never leaves the bounds.
func TestCursorStepMalformedUTF8(t *testing.T) {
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
}

func TestStrCasecmpSignedBytes(t *testing.T) {
	// C char is signed: 0xC3 < 'z'
	require.Less(t, StrCasecmp("é", "z"), 0)
	require.Greater(t, StrCasecmp("z", "é"), 0)
	require.Less(t, StrcasecmpNatural("é", "z"), 0)
}

func TestStrCasecmpPreservesMalformedUTF8(t *testing.T) {
	require.NotZero(t, StrCasecmp("\xff", "\xef\xbf\xbd"))
}

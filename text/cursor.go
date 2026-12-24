// SPDX-License-Identifier: GPL-3.0-or-later

package text

import (
	"strings"
	"unicode/utf8"

	"github.com/go-text/typesetting/segmenter"
)

// CursorJumpDirection selects forward or backward movement through text.
type CursorJumpDirection int

// Cursor directions select the preceding or following character.
const (
	CursorDirPrev CursorJumpDirection = iota
	CursorDirNext
)

// CursorJump controls how far a cursor step travels.
type CursorJump int

// Jump modes select a single step, a delimiter run or the rest of the string.
const (
	CursorJumpNone CursorJump = iota
	CursorJumpDelim
	CursorJumpAll
)

// Lower categories take priority over whitespace when expanding a selection.
type delimType int

const (
	delimNone delimType = iota
	delimAlphanumeric
	delimPunct
	delimBrace
	delimOperator
	delimQuote
	delimOther
	delimWhitespace
)

func cursorDelimType(uch rune) delimType {
	switch uch {
	case ',', '.', 0x2026, 0x3002, 0xFF0C, 0xFF61: // punctuation
		return delimPunct
	case '{', '}', '[', ']', '(', ')', 0x3010, 0x3011, 0xFF08, 0xFF09: // braces
		return delimBrace
	case '+', '-', '=', '~', '%', '/', '<', '>', '^', '*', '&', '|',
		0x2014, 0x300A, 0x300B, 0xFF0F, 0xFF5E: // operators
		return delimOperator
	case '\'', '"', '`', 0xB4, 0x2018, 0x2019, 0x201C, 0x201D: // quotes
		return delimQuote
	case ' ', '\t', '\n':
		return delimWhitespace
	case '\\', '@', '#', '$', ':', ';', '?', '!',
		0xA3, 0x80, 0x3001, 0xFF01, 0xFF64, 0xFF65, 0xFF1A, 0xFF1B, 0xFF1F:
		return delimOther
	default:
		return delimAlphanumeric
	}
}

// Cursor positions are byte offsets clamped to [0, len(str)].

// cursorClampPos maps any position into [0, len(str)].
func cursorClampPos(str string, pos int) int {
	if pos < 0 {
		return 0
	}

	if pos > len(str) {
		return len(str)
	}

	return pos
}

// cursorDelimAt decodes the character at byte pos and categorizes it.
func cursorDelimAt(str string, pos int) delimType {
	if pos < 0 || pos >= len(str) {
		return delimNone
	}

	r, _ := utf8.DecodeRuneInString(str[pos:])

	return cursorDelimType(r)
}

func graphemeWindow(s string, pos, radius int) (int, int) {
	a, b := max(0, pos-radius), pos+min(radius, len(s)-pos)
	for limit := max(0, a-utf8.UTFMax+1); a > limit && !utf8.RuneStart(s[a]); {
		a--
	}

	for limit := b + min(utf8.UTFMax-1, len(s)-b); b < limit && !utf8.RuneStart(s[b]); {
		b++
	}

	// Regional indicator pairing depends on parity from the start of the run.
	start := a
	for start > 0 {
		r, n := utf8.DecodeLastRuneInString(s[:start])
		if r < 0x1f1e6 || r > 0x1f1ff {
			break
		}

		start -= n
	}

	a -= (a - start) % 8

	return a, b
}

func repairWindow(s string) []byte {
	window := []byte(s)
	for i := 0; i < len(s); {
		r, n := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && n == 1 {
			window[i] = 0
		}

		i += n
	}

	return window
}

func graphemeEdge(s string, pos int, forward bool) (int, bool) {
	var seg segmenter.Segmenter

	for radius := 16; ; radius *= 2 {
		a, b := graphemeWindow(s, pos, radius)
		window := s[a:b]

		if seg.InitWithString(window) != nil && seg.InitWithBytes(repairWindow(window)) != nil {
			return pos, false
		}

		seen := 0

		for it := seg.GraphemeIterator(); it.Next(); {
			g := it.Grapheme()
			start := a + g.OffsetInBytes
			end := start + g.LengthInBytes

			if end < pos || forward && end == pos {
				seen++

				continue
			}

			// Expand past a truncated cluster and its first context-sensitive break.
			shortPrefix := a > 0 && seen < 2
			shortSuffix := forward && end == b && b < len(s)

			if shortPrefix || shortSuffix {
				break
			}

			if forward {
				return end, true
			}

			return start, true
		}
	}
}

// StrCursorStepNextUTF8 advances by one extended grapheme cluster.
func StrCursorStepNextUTF8(str string, pos int) (int, bool) {
	pos = cursorClampPos(str, pos)
	if pos >= len(str) {
		return pos, false
	}

	if str[pos] == '\r' && pos+1 < len(str) && str[pos+1] == '\n' {
		return pos + 2, true
	}

	if str[pos] >= utf8.RuneSelf || pos+1 < len(str) && str[pos+1] >= utf8.RuneSelf {
		if next, ok := graphemeEdge(str, pos, true); ok {
			return next, true
		}
	}

	_, size := utf8.DecodeRuneInString(str[pos:])

	return pos + size, true
}

// StrCursorStepPrevUTF8 steps back by one extended grapheme cluster.
func StrCursorStepPrevUTF8(str string, pos int) (int, bool) {
	pos = cursorClampPos(str, pos)
	if pos <= 0 {
		return pos, false
	}

	if pos >= 2 && str[pos-2:pos] == "\r\n" {
		return pos - 2, true
	}

	if str[pos-1] >= utf8.RuneSelf || pos >= 2 && str[pos-2] >= utf8.RuneSelf {
		if prev, ok := graphemeEdge(str, pos, false); ok {
			return prev, true
		}
	}

	_, size := utf8.DecodeLastRuneInString(str[:pos])

	return pos - size, true
}

// StrCursorStepUTF8 moves by character, delimiter run or to a string boundary from a clamped byte offset.
func StrCursorStepUTF8(str string, pos int, direction CursorJumpDirection, jump CursorJump, useInitStep bool) int {
	pos = cursorClampPos(str, pos)

	if jump == CursorJumpDelim {
		a, b, ok := unicodeSpan(str, pos, direction)
		if ok {
			if direction == CursorDirPrev {
				return a
			}

			return b
		}
	}

	switch direction {
	case CursorDirNext:
		return cursorForward(str, pos, jump, useInitStep)
	case CursorDirPrev:
		return cursorBackward(str, pos, jump, useInitStep)
	}

	return pos
}

func cursorForward(str string, pos int, jump CursorJump, useInitStep bool) int {
	if useInitStep {
		pos, _ = StrCursorStepNextUTF8(str, pos)
	}

	if jump == CursorJumpNone {
		return pos
	}

	// jump between special characters: see cursorDelimType
	delim := delimNone
	if pos < len(str) {
		delim = cursorDelimAt(str, pos)
	}

	for pos < len(str) {
		next, ok := StrCursorStepNextUTF8(str, pos)
		if !ok {
			break // unlikely but just in case
		}

		pos = next
		if pos == len(str) {
			break
		}

		if jump != CursorJumpAll && delim != cursorDelimAt(str, pos) {
			break
		}
	}

	return pos
}

func cursorBackward(str string, pos int, jump CursorJump, useInitStep bool) int {
	posOrig := pos

	if useInitStep {
		pos, _ = StrCursorStepPrevUTF8(str, pos)
	}

	if jump == CursorJumpNone {
		return pos
	}

	delim := delimNone

	if pos > 0 {
		r, _ := utf8.DecodeLastRuneInString(str[:pos])

		delim = cursorDelimType(r)
	}

	for pos > 0 {
		posPrev := pos
		prev, ok := StrCursorStepPrevUTF8(str, pos)

		if !ok {
			break
		}

		pos = prev
		if jump != CursorJumpAll && delim != cursorDelimAt(str, pos) {
			// left only: compensate for index/change in direction
			if posOrig-pos >= 1 {
				pos = posPrev
			}

			break
		}
	}

	return pos
}

func unicodeSpan(s string, pos int, dir CursorJumpDirection) (int, int, bool) {
	start := strings.LastIndexByte(s[:pos], '\n') + 1
	line, _, _ := strings.Cut(s[start:], "\n")

	if utf8.RuneCountInString(line) == len(line) {
		return 0, 0, false
	}

	var seg segmenter.Segmenter

	if seg.InitWithString(line) != nil {
		return 0, 0, false
	}

	at := pos - start
	if dir == CursorDirPrev {
		at--
	}

	for it := seg.WordIterator(); it.Next(); {
		word := it.Word()
		a, b := word.OffsetInBytes, word.OffsetInBytes+word.LengthInBytes

		if at >= a && at < b {
			return start + a, start + b, true
		}

		if a > at {
			break
		}
	}

	for it := seg.GraphemeIterator(); it.Next(); {
		g := it.Grapheme()
		a, b := g.OffsetInBytes, g.OffsetInBytes+g.LengthInBytes

		if at >= a && at < b && g.Text[0] >= utf8.RuneSelf {
			return start + a, start + b, true
		}
	}

	return 0, 0, false
}

// StrCursorStepBoundsUTF8 returns word bounds around a clamped byte offset, favoring words over whitespace.
func StrCursorStepBoundsUTF8(str string, pos int) (start, end int) {
	pos = cursorClampPos(str, pos)
	if a, b, ok := unicodeSpan(str, pos, CursorDirNext); ok {
		return a, b
	}

	prev, next := delimNone, delimNone

	if pos > 0 {
		r, _ := utf8.DecodeLastRuneInString(str[:pos])

		prev = cursorDelimType(r)
	}

	if pos < len(str) {
		next = cursorDelimAt(str, pos)
	}

	start, end = pos, pos

	if prev != delimNone {
		if prev <= next || next == delimNone {
			// expand backward if we are between similar content
			start = StrCursorStepUTF8(str, start, CursorDirPrev, CursorJumpDelim, false)
		}
	}

	if next != delimNone {
		if next <= prev || prev == delimNone {
			// expand forward if we are between similar content
			end = StrCursorStepUTF8(str, end, CursorDirNext, CursorJumpDelim, false)
		}
	}

	return start, end
}

// Step advances by one grapheme or word.
func Step(s string, pos int, next, word bool) int {
	dir := CursorDirPrev
	if next {
		dir = CursorDirNext
	}

	jump := CursorJumpNone
	if word {
		jump = CursorJumpDelim
	}

	return StrCursorStepUTF8(s, pos, dir, jump, true)
}

// DeleteSurrounding applies the IME byte window through the editor's normal key path.
func DeleteSurrounding(s string, caret int, anchor *int, before, after int, key func(string) bool) bool {
	caret = cursorClampPos(s, caret)

	a := caret - min(caret, max(before, 0))
	b := caret + min(len(s)-caret, max(after, 0))

	*anchor = -1

	changed := false

	for pos := caret; pos > a; {
		pos = Step(s, pos, false, false)
		if pos < a {
			break
		}

		if !key("BackSpace") {
			return changed
		}

		changed = true
	}

	for pos := caret; pos < b; {
		pos = Step(s, pos, true, false)
		if pos > b {
			break
		}

		if !key("Delete") {
			return changed
		}

		changed = true
	}

	return changed
}

// Selection orders an anchor and caret, reporting whether they span any text.
func Selection(anchor, caret int) (start, end int, ok bool) {
	if anchor < 0 || anchor == caret {
		return 0, 0, false
	}

	return min(anchor, caret), max(anchor, caret), true
}

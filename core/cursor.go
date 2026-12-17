// UTF-8 cursor stepping, Blender's text-editing cursor rules.
// Faithful port of upstream core/intern/string_cursor_utf8.c; the utf32
// variants are unused by the kit and not ported.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import "unicode/utf8"

// CursorJumpDirection is eStrCursorJumpDirection.
type CursorJumpDirection int

// Cursor directions select the preceding or following character.
const (
	CursorDirPrev CursorJumpDirection = iota
	CursorDirNext
)

// CursorJump is eStrCursorJumpType.
type CursorJump int

// Jump modes select a single step, a delimiter run or the rest of the string.
const (
	CursorJumpNone CursorJump = iota
	CursorJumpDelim
	CursorJumpAll
)

// delimType is the category of a character, cursor_delim_type_unicode.
// The order prioritizes expansion direction: white-space hugs nothing.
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
		// not quite true, but ok for now, as the C says
		return delimAlphanumeric
	}
}

// Cursor positions are byte offsets into str, valid in [0, len(str)].
// Every exported helper clamps an out-of-range position into that range
// and never returns a position outside it. Upstream asserts the range
// in debug builds and is undefined outside it, so clamping is Go's
// defined behavior for malformed public input. ok is false only when no
// step is possible: next at the end, prev at the start.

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

// StrCursorStepNextUTF8 is BLI_str_cursor_step_next_utf8: pos advances
// past one character, then past any zero-width characters. A negative
// pos is clamped to the start, so the step still advances one character.
func StrCursorStepNextUTF8(str string, pos int) (int, bool) {
	pos = cursorClampPos(str, pos)
	if pos >= len(str) {
		return pos, false
	}

	next := pos
	for {
		_, size := utf8.DecodeRuneInString(str[next:])
		next += size
		if next >= len(str) {
			break
		}
		nextRune, _ := utf8.DecodeRuneInString(str[next:])
		if nextRune == 0 || wcwidthOrError(nextRune) != 0 {
			break
		}
	}

	return min(next, len(str)), true
}

// StrCursorStepPrevUTF8 is BLI_str_cursor_step_prev_utf8: pos steps back
// one character, then past any zero-width characters. A NUL is
// zero-width and stepped over, as upstream (no NUL check backwards).
// A pos past the end is clamped to the end and steps back from there.
func StrCursorStepPrevUTF8(str string, pos int) (int, bool) {
	pos = cursorClampPos(str, pos)
	if pos <= 0 {
		return pos, false
	}

	prev := pos
	for {
		_, size := utf8.DecodeLastRuneInString(str[:prev])
		prev -= size
		if prev == 0 {
			break
		}
		r, _ := utf8.DecodeRuneInString(str[prev:]) // the char we landed on
		if wcwidthOrError(r) != 0 {
			break
		}
	}

	return prev, true
}

// StrCursorStepUTF8 is BLI_str_cursor_step_utf8: moves the cursor one
// character, or one delimiter run (a word). pos is clamped into
// [0, len(str)] first, and the result is always inside that range.
func StrCursorStepUTF8(str string, pos int, direction CursorJumpDirection, jump CursorJump, useInitStep bool) int {
	pos = cursorClampPos(str, pos)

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
		delim = cursorDelimAt(str, pos-1)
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

// StrCursorStepBoundsUTF8 is BLI_str_cursor_step_bounds_utf8: the word
// bounds around a position; each side expands only when it is the
// smaller category, so white-space never wins over a word. pos is
// clamped into [0, len(str)] first.
func StrCursorStepBoundsUTF8(str string, pos int) (start, end int) {
	pos = cursorClampPos(str, pos)
	prev, next := delimNone, delimNone
	if pos > 0 {
		prev = cursorDelimAt(str, pos-1)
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

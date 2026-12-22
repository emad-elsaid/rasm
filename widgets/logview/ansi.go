// SPDX-License-Identifier: GPL-3.0-or-later

package logview

import (
	"strconv"
	"strings"

	"github.com/emad-elsaid/rasm"
)

type line struct {
	text  string
	spans []span
}

type span struct {
	start int
	color [4]uint8
	bold  bool
}

func parseLine(s string) line {
	if !strings.Contains(s, "\x1b[") {
		return line{text: s}
	}

	var (
		plain strings.Builder
		spans []span
	)

	style := span{}

	for {
		before, rest, found := strings.Cut(s, "\x1b[")
		plain.WriteString(before)

		if !found {
			break
		}

		end := strings.IndexFunc(rest, func(r rune) bool { return r >= 0x40 && r <= 0x7e })
		if end < 0 {
			plain.WriteString(rest)

			break
		}

		if rest[end] == 'm' {
			style.apply(rest[:end])

			style.start = plain.Len()
			spans = append(spans, style)
		}

		s = rest[end+1:]
	}

	return line{text: plain.String(), spans: spans}
}

func (s *span) apply(params string) {
	palette := [16]uint32{
		0x000000, 0xcc3333, 0x33aa55, 0xccaa33, 0x3366cc, 0xaa44aa, 0x33aaaa, 0xcccccc,
		0x777777, 0xff6666, 0x66ff88, 0xffff66, 0x6699ff, 0xff77ff, 0x66ffff, 0xffffff,
	}

	fields := strings.Split(params, ";")
	for i := range fields {
		code, err := strconv.Atoi(fields[i])
		if err != nil && fields[i] != "" {
			continue
		}

		switch {
		case code == 0:
			*s = span{}
		case code == 1 || code == 22:
			s.bold = code == 1
		case code == 39:
			s.color = [4]uint8{}
		case code == 38 || code == 48:
			return
		case code >= 30 && code <= 37, code >= 90 && code <= 97:
			index := code - 30
			if code >= 90 {
				index = code - 90 + 8
			}

			rgb := palette[index]

			s.color = [4]uint8{uint8(rgb >> 16 & 0xff), uint8(rgb >> 8 & 0xff), uint8(rgb & 0xff), 255}
		}
	}
}

func (l line) draw(rd *rasm.Renderer, r rasm.Rect) {
	style := span{}

	for i := 0; i <= len(l.spans) && r.W() > 0; i++ {
		end := len(l.text)
		if i < len(l.spans) {
			end = l.spans[i].start
		}

		color := style.color
		if color[3] == 0 {
			color = rd.Theme.Text
		}

		text := l.text[style.start:end]
		rd.TextInPad(r, text, color, rasm.AlignLeft, style.bold, 0)

		if i < len(l.spans) {
			r.Xmin += rasm.IRound(rd.TextWidth(text, style.bold))

			style = l.spans[i]
		}
	}
}

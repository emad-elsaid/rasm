// SPDX-License-Identifier: GPL-3.0-or-later

package richtext

import (
	"math"
	"sort"
	"strings"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/core"
	"github.com/emad-elsaid/rasm/gpu"
)

type layout struct {
	limit, width, height int
	family               string
	size                 float32
	mode                 gpu.TextMode
	generation           *gpu.TextGeneration
	lines                []line
}

type line struct {
	start, end, top, height int
	width, size             float32
	parts                   []fragment
}

type fragment struct {
	start, end     int
	run            int
	family         string
	flags          int
	size, x, width float32
}

func (w *Richtext) wrap(rd *rasm.Renderer, limit int) *layout {
	p := &w.page
	size, family := rd.FontSize(), rd.FontFamily()
	mode, gen := rd.TextMode(), rd.TextResources().TextGeneration()
	sameFont := p.size == size && p.family == family && p.mode == mode && p.generation == gen

	if sameFont && p.limit == limit && len(p.lines) > 0 {
		return p
	}

	*p = layout{limit: limit, size: size, family: family, mode: mode, generation: gen}

	row := line{size: size}
	run, end := 0, 0

	var word []fragment

	for start := 0; start < len(w.text); {
		if w.text[start] == '\n' {
			p.finish(&row, start+1)

			start++

			continue
		}

		stop := wordEnd(w.text, start)

		word = word[:0]

		for start < stop {
			for start >= end {
				end += len(w.runs[run].Text)
				run++
			}

			f := p.style(w.runs[run-1])

			f.start, f.end, f.run = start, min(stop, end), run-1
			f.width = f.measure(rd, w.text, f.end)
			word = append(word, f)
			start = f.end
		}

		p.place(rd, &row, w.text, word)
	}

	p.finish(&row, len(w.text))

	return p
}

func wordEnd(text string, start int) int {
	if text[start] == ' ' || text[start] == '\t' {
		return start + 1
	}

	if n := strings.IndexAny(text[start:], " \t\n"); n >= 0 {
		return start + n
	}

	return len(text)
}

func (p *layout) style(r Run) fragment {
	f := fragment{family: p.family, flags: int(p.mode), size: p.size}
	if r.Bold {
		f.flags |= gpu.FontBold
	}

	if r.Italic {
		f.flags |= gpu.FontItalic
	}

	if r.Code {
		f.family = "monospace"
	}

	if r.Scale > 0 {
		f.size = max(1, p.size*r.Scale)
	}

	return f
}

func (p *layout) finish(row *line, next int) {
	row.top = p.height
	row.height = max(1, rasm.IRound(row.size*1.45))

	p.height += row.height

	p.width = max(p.width, int(math.Ceil(float64(row.width))))
	p.lines = append(p.lines, *row)
	*row = line{start: next, end: next, size: p.size}
}

func (p *layout) place(rd *rasm.Renderer, row *line, text string, word []fragment) {
	var width float32

	for _, f := range word {
		width += f.width
	}

	limit := float32(p.limit)
	if limit > 0 && row.width > 0 && row.width+width > limit {
		p.finish(row, word[0].start)
	}

	for _, f := range word {
		for f.start < f.end {
			part := f
			if limit > 0 && row.width+f.width > limit {
				part.end = f.fit(rd, text, limit-row.width)
				if part.end == part.start && row.width > 0 {
					p.finish(row, part.start)

					continue
				}

				if part.end == part.start {
					part.end, _ = core.StrCursorStepNextUTF8(text[:f.end], f.start)
				}

				part.width = part.measure(rd, text, part.end)
			}

			part.x = row.width
			row.parts = append(row.parts, part)

			row.width += part.width

			row.size = max(row.size, part.size)
			row.end = part.end
			f.start = part.end

			if f.start < f.end {
				p.finish(row, f.start)
			}
		}
	}
}

func (f fragment) display(text string, end int) string {
	s := text[f.start:end]
	if s == "\t" {
		return "    "
	}

	return s
}

func (f fragment) measure(rd *rasm.Renderer, text string, end int) float32 {
	width, _ := rd.MeasureText(f.family, f.flags, f.size, f.display(text, end))

	return width
}

// fit searches successively larger prefixes to bound work on long unbroken words.
func (f fragment) fit(rd *rasm.Renderer, text string, available float32) int {
	var stops []int

	for pos := f.start; pos < f.end; {
		pos, _ = core.StrCursorStepNextUTF8(text[:f.end], pos)
		stops = append(stops, pos)

		n := len(stops)

		if n&(n-1) == 0 && f.measure(rd, text, pos) > available {
			break
		}
	}

	i := sort.Search(len(stops), func(i int) bool {
		return f.measure(rd, text, stops[i]) > available
	})
	if i == 0 {
		return f.start
	}

	return stops[i-1]
}

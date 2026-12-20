// SPDX-License-Identifier: GPL-3.0-or-later

package codeeditor

import (
	"go/scanner"
	"go/token"
	"slices"
	"unicode/utf8"

	"github.com/emad-elsaid/bui-go/kit/widgets/textarea"
)

func (w *CodeEditor) refresh() {
	w.choices = nil
	if w.diagnose != nil {
		w.diagnostics = slices.Clone(w.diagnose(w.TextValue()))
	}
	w.style()
}

func (w *CodeEditor) style() {
	s := w.TextValue()
	highlight := w.highlight
	if highlight == nil {
		highlight = goSpans
	}

	spans := slices.Clone(highlight(s))
	for _, d := range w.diagnostics {
		spans = append(
			spans,
			textarea.TextSpan{Start: d.Start, End: d.End, HasBg: true, Bg: [4]float32{1, 0.1, 0.1, 0.4}},
		)
	}

	valid := spans[:0]
	for _, span := range spans {
		if span.Start >= span.End || !boundary(s, span.Start) || !boundary(s, span.End) {
			continue
		}
		if w.end > 0 && span.End > w.start {
			if span.Start < w.end {
				continue
			}
			delta := w.end - w.start - len("…")
			span.Start -= delta
			span.End -= delta
		}
		valid = append(valid, span)
	}
	textarea.TextareaSetSpans(&w.Textarea, valid)
}

func boundary(s string, i int) bool {
	return i == len(s) || i >= 0 && i < len(s) && utf8.RuneStart(s[i])
}

func goSpans(s string) []textarea.TextSpan {
	file := token.NewFileSet().AddFile("", -1, len(s))
	var scan scanner.Scanner
	scan.Init(file, []byte(s), func(token.Position, string) {}, scanner.ScanComments)
	var spans []textarea.TextSpan

	for {
		pos, tok, lit := scan.Scan()
		start := file.Offset(pos)
		span := textarea.TextSpan{Start: start, End: start + len(lit), HasFg: true}

		switch {
		case tok == token.EOF:
			return spans
		case tok.IsKeyword():
			span.Fg = [4]float32{0.55, 0.6, 1, 1}
		case tok == token.COMMENT:
			span.Fg = [4]float32{0.4, 0.7, 0.45, 1}
		case tok.IsLiteral() && tok != token.IDENT:
			span.Fg = [4]float32{1, 0.65, 0.35, 1}
		default:
			continue
		}
		spans = append(spans, span)
	}
}

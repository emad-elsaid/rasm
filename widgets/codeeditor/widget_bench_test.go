// SPDX-License-Identifier: GPL-3.0-or-later

package codeeditor

import (
	"strings"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/textarea"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(&CodeEditor{Text: "package main"})
	})
}

func BenchmarkCodeEditor_Style(b *testing.B) {
	spans := make([]textarea.TextSpan, 10000)
	for i := range spans {
		spans[i] = textarea.TextSpan{Start: 3 * i, End: 3*i + 1, HasColor: true}
	}

	w := rasm.Init(&CodeEditor{
		Text:      strings.Repeat("a\r\n", len(spans)),
		Highlight: func(string) []textarea.TextSpan { return spans },
	})
	w.Fold(0, len(spans)-2)
	b.ReportAllocs()

	for b.Loop() {
		w.style()
	}
}

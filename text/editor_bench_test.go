// SPDX-License-Identifier: GPL-3.0-or-later

package text

import (
	"runtime"
	"strings"
	"testing"
)

type hitMetrics struct {
	fonts *Resources
	run   bool
}

func BenchmarkEditor_Key(b *testing.B) {
	for _, tc := range []struct {
		name string
		size int
		keys int
	}{
		{"Paste1MiB", 1 << 20, 0},
		{"Type4096", 0, 4096},
		{"Paste256KiBThenType256", 256 << 10, 256},
	} {
		b.Run(tc.name, func(b *testing.B) {
			paste := strings.Repeat("x", tc.size)
			start := liveTextHeap()

			var ed *Editor

			for b.Loop() {
				ed = NewEditor("", false)
				if paste != "" {
					ed.Key(nil, nil, paste, "Paste", 0)
				}

				for range tc.keys {
					ed.Key(nil, nil, "a", "", 0)
				}
			}

			b.ReportMetric((liveTextHeap()-start)/(1<<20), "MiB-retained")
			runtime.KeepAlive(ed)
			runtime.KeepAlive(paste)
		})
	}
}

func (m hitMetrics) TextLayout(s string, _ bool) *Run {
	if !m.run {
		return nil
	}

	return m.fonts.Layout("", 0, 14, s)
}

func (m hitMetrics) TextWidth(s string, _ bool) float32 {
	w, _ := m.fonts.MeasureText("", 0, 14, s)

	return w
}

func BenchmarkEditor_IndexAt(b *testing.B) {
	ed := NewEditor(strings.Repeat("ae\u0301", 128), false)

	ed.Mask = '•'

	for _, name := range []string{"Run", "WidthOnly"} {
		b.Run(name, func(b *testing.B) {
			m := &hitMetrics{fonts: NewResources(), run: name == "Run"}
			px := ed.MaskedWidth(m, len(ed.Text), ed.MaskString())

			if px <= 0 || ed.IndexAt(m, px) != len(ed.Text) {
				b.Fatal("expected a hit at the end of the masked line")
			}

			for b.Loop() {
				ed.IndexAt(m, px)
			}
		})
	}
}

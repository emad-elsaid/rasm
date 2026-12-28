// SPDX-License-Identifier: GPL-3.0-or-later

package textarea

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
)

func BenchmarkTaDrawLineSpans(b *testing.B) {
	for _, name := range []string{"Highlighted", "MixedScript"} {
		b.Run(name, func(b *testing.B) {
			ctx := rasm.NewContext(&Textarea{})
			b.Cleanup(ctx.Free)
			ctx.SetTheme("dark")
			ctx.SetFontSize(15)

			const rows, width, height = 42, 461, 24

			r := gpu.NewRaster(2*width, rows*height)
			buffer := gpu.NewCommandBuffer()
			r.AttachSink(buffer)

			rd := ctx.RD
			rd.BeginFrame(r, 2*width, rows*height)

			defer rd.EndFrame()

			var (
				lines [2 * rows]string
				spans [2 * rows][]TextSpan
			)

			for i := range lines {
				index := 120 + 500*(i/rows) + i%rows

				lines[i] = editorLine(index)

				if name == "MixedScript" {
					lines[i] = "    let label = \"سلام e\u0301 אבג " + strconv.Itoa(index) + `";`
				}

				spans[i] = editorHighlights(lines[i], name == "MixedScript")
			}

			draw := func() {
				buffer.Reset()

				for i, line := range lines {
					x, y := (i/rows)*width, (i%rows)*height
					bounds := rasm.Pixels(x, y, width, height)
					rd.ClipPush(x+2, y+2, width-4, height-4)
					taDrawLineSpans(rd, nil, line, spans[i], 0, float32(x+rd.Pad()), bounds, rd.Theme.Textfield.Text)
					rd.ClipPop()
				}
			}
			draw()
			b.ReportAllocs()

			for b.Loop() {
				draw()
			}

			b.ReportMetric(float64(len(textCommands(buffer))), "text/frame")
		})
	}
}

func editorLine(i int) string {
	n := strconv.Itoa(i)

	return [...]string{
		"pub fn render_item_" + n + "(cx: &mut Context, value: u64) -> AnyElement {",
		`    let label = format!("item {}", value + ` + n + ");",
		"    if value % 2 == 0 { return div().child(label).into_any(); }",
		"    // render " + n + " rows with syntax highlighting",
		"    let offset = self.scroll_top + " + n + " as f32 * LINE_HEIGHT;",
		"    cx.notify();",
		"    div().flex().gap_2().child(Label::new(label)).into_any()",
		"}",
	}[i%8]
}

func editorHighlights(s string, mixed bool) []TextSpan {
	var spans []TextSpan

	offset := 0
	comment := false

	for word := range strings.FieldsSeq(s) {
		start := offset + strings.Index(s[offset:], word)
		end := start + len(word)

		comment = comment || strings.HasPrefix(word, "//")

		ink := uint32(0xd6deeb)

		switch {
		case mixed && start >= strings.IndexByte(s, '"'):
			start, ink = offset, 0xa5d6a7
		case comment:
			ink = 0x6a7a94
		case slices.Contains([]string{"pub", "fn", "let", "if", "return", "as", "mut"}, word):
			ink = 0xc792ea
		case strings.Contains(word, `"`):
			ink = 0xa5d6a7
		case word[0] >= '0' && word[0] <= '9':
			ink = 0xf2a272
		case strings.Contains(word, "("):
			ink = 0x82aaff
		}

		spans = append(spans, TextSpan{Start: start, End: end, HasColor: true, Color: colors.ARGB(0xff000000 | ink)})
		offset = end
	}

	return spans
}

func BenchmarkTextarea_Key(b *testing.B) {
	for _, count := range []int{10, 1000, 10000} {
		b.Run(strconv.Itoa(count), func(b *testing.B) {
			w := rasm.Init(&Textarea{Text: strings.Repeat("سلام abc السلام عليكم 123\n", count)})
			w.SetHTML(true)

			ctx := rasm.NewContext(w)
			b.Cleanup(ctx.Free)
			ctx.Configure(140, 160)
			ctx.FocusNode(w)
			SetCaret(w, 0)

			left, right := input.Event{Keysym: "Left"}, input.Event{Keysym: "Right"}

			b.Run("Arrows", func(b *testing.B) {
				for b.Loop() {
					w.Key(&left)
					w.Key(&right)
				}
			})
			b.Run("Edit", func(b *testing.B) {
				for b.Loop() {
					Insert(w, 0, "a")
					Delete(w, 0, 1)
				}
			})
		})
	}
}

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(&Textarea{Text: "One\nTwo\nThree"})
	})
}

// SPDX-License-Identifier: GPL-3.0-or-later

package textarea

import (
	"strconv"
	"strings"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/input"
)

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

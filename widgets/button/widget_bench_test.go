// SPDX-License-Identifier: GPL-3.0-or-later

package button

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(&Button{Caption: text.Text{Text: "Open"}})
	})
	b.Run("click", func(b *testing.B) {
		coretest.MeasureWidget(b, func() rasm.Widget {
			return rasm.Init(&Button{Caption: text.Text{Text: "Open"}, OnClick: func() {}})
		})
	})
}

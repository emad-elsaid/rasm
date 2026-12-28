// SPDX-License-Identifier: GPL-3.0-or-later

package button

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		return New("Open", Opt{})
	})
	b.Run("click", func(b *testing.B) {
		coretest.MeasureWidget(b, func() rasm.Widget {
			return New("Open", Opt{OnClick: func() {}})
		})
	})
}

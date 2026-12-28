// SPDX-License-Identifier: GPL-3.0-or-later

package toggle

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(&Toggle{Label: text.Text{String: "Enabled"}, Value: 1})
	})
}

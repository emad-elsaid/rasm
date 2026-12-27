// SPDX-License-Identifier: GPL-3.0-or-later

package idselector

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
)

func BenchmarkWidget(b *testing.B) {
	items := []string{"One", "Two", "Three"}

	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(&IDSelector{InitialItems: items, Initial: "Two"})
	})
}

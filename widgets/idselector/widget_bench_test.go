// SPDX-License-Identifier: GPL-3.0-or-later

package idselector

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/textfield"
)

func BenchmarkWidget(b *testing.B) {
	items := []string{"One", "Two", "Three"}

	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(&IDSelector{Browse: dropdown.Dropdown{Items: items}, Name: textfield.TextField{Text: "Two"}})
	})
}

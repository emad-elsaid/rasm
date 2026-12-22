// SPDX-License-Identifier: GPL-3.0-or-later

package table

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
)

func BenchmarkWidget(b *testing.B) {
	items := []string{"One", "Two", "Three"}
	columns := []Column[string]{{Title: "Name", Text: func(s string) string { return s }}}

	coretest.MeasureWidget(b, func() rasm.Widget {
		return New(columns, items, Opt{})
	})
}

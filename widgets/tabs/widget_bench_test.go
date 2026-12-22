// SPDX-License-Identifier: GPL-3.0-or-later

package tabs

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/label"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		return New([]Tab{{Title: "Scene", Page: label.New("Scene", label.Opt{})}}, Opt{})
	})
}

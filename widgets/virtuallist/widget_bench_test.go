// SPDX-License-Identifier: GPL-3.0-or-later

package virtuallist

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		return New(1000, func(int) rasm.Widget { return text.New("Scene", text.Opt{}) }, Opt{})
	})
}

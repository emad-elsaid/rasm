// SPDX-License-Identifier: GPL-3.0-or-later

package flex

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/textline"
)

func BenchmarkWidget(b *testing.B) {
	content := func() *textline.TextLine { return textline.New("Scene") }

	coretest.MeasureWidget(b, func() rasm.Widget {
		return New(Opt{}, content(), content())
	})
}

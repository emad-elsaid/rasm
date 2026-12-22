// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"github.com/emad-elsaid/rasm/widgets/logview"
	"github.com/emad-elsaid/rasm/widgets/text"
)

type console struct {
	log    *logview.LogView
	prompt *text.Text
}

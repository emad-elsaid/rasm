// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"github.com/emad-elsaid/rasm/widgets/logview"
	"github.com/emad-elsaid/rasm/widgets/textfield"
)

type console struct {
	log    *logview.LogView
	prompt *textfield.TextField
}

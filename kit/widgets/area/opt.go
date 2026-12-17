// SPDX-License-Identifier: GPL-3.0-or-later

package area

import (
	"github.com/emad-elsaid/bui-go/kit"
)

// Opt configures the optional header and common widget properties.
type Opt struct {
	kit.Opt
	Header []kit.Widget // nil: no header region
}

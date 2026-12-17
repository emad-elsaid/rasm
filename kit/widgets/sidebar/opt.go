// SPDX-License-Identifier: GPL-3.0-or-later

package sidebar

import (
	"github.com/emad-elsaid/bui-go/kit"
)

// Opt configures category selection and change notifications.
type Opt struct {
	kit.Opt
	Current  int // active category index
	OnChange func(index int)
}

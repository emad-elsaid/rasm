// SPDX-License-Identifier: GPL-3.0-or-later

package toast

import (
	"time"

	"github.com/emad-elsaid/rasm"
)

// Opt sets the icon, lifetime and dismissal callback of a notification.
type Opt struct {
	rasm.Opt
	Icon      string
	Duration  time.Duration
	OnDismiss func()
}

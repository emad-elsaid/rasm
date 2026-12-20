// SPDX-License-Identifier: GPL-3.0-or-later

package toast

import (
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
)

// Opt sets the icon, lifetime and dismissal callback of a notification.
type Opt struct {
	rasm.Opt
	Icon      *icons.Icon
	Duration  time.Duration
	OnDismiss func()
}

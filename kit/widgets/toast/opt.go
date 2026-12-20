// SPDX-License-Identifier: GPL-3.0-or-later

package toast

import (
	"time"

	"github.com/emad-elsaid/bui-go/kit"
)

// Opt sets the icon, lifetime and dismissal callback of a notification.
type Opt struct {
	kit.Opt
	Icon      string
	Duration  time.Duration
	OnDismiss func()
}

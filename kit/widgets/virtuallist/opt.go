// SPDX-License-Identifier: GPL-3.0-or-later

package virtuallist

import "github.com/emad-elsaid/bui-go/kit"

// Opt configures the initial position and pixel estimates for a VirtualList.
type Opt struct {
	kit.Opt
	Height    int  // Natural viewport height in pixels; zero uses eight units.
	Estimate  int  // Estimated row height in pixels; zero uses one unit.
	FollowEnd bool // Start at the bottom and follow growth until the user scrolls away.
}

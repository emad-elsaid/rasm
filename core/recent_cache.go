// SPDX-License-Identifier: GPL-3.0-or-later

package core

import "sync"

// RecentCache tracks when each item was last selected.
type RecentCache struct {
	Mu               sync.Mutex
	LogicalTimeByStr map[string]int
}

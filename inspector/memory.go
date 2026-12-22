// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"time"

	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/list"
)

type memory struct {
	next                time.Time
	heap, cache, decode *label.Label
	census              *list.List
	baseline            map[string]int
}

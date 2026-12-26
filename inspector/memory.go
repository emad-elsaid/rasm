// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"time"

	"github.com/emad-elsaid/rasm/widgets/list"
	"github.com/emad-elsaid/rasm/widgets/text"
)

type memory struct {
	next                time.Time
	heap, cache, decode *text.Text
	census              *list.List
	baseline            map[string]int
}

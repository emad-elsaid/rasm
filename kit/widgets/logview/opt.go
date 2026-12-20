// SPDX-License-Identifier: GPL-3.0-or-later

package logview

import "github.com/emad-elsaid/bui-go/kit"

// Opt sets a preferred height in rows (default ten) and initial substring filter.
type Opt struct {
	kit.Opt
	Rows   int
	Limit  int // Maximum records to retain; nonpositive keeps all.
	Filter string
}

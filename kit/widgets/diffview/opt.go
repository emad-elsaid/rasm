// SPDX-License-Identifier: GPL-3.0-or-later

package diffview

import "github.com/emad-elsaid/bui-go/kit"

// Mode selects how changed lines share rows.
type Mode int

// Unified stacks edits; SideBySide pairs deletions with subsequent additions.
const (
	Unified Mode = iota
	SideBySide
)

// Opt configures the layout and preferred height in rows (default ten).
type Opt struct {
	kit.Opt
	Mode Mode
	Rows int
}

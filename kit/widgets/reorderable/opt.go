// SPDX-License-Identifier: GPL-3.0-or-later

package reorderable

import "github.com/emad-elsaid/bui-go/kit"

// Opt configures the stack and reports committed moves in zero-based child indices.
type Opt struct {
	kit.StackOpt
	OnMove func(from, to int)
}

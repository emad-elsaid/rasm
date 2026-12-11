// Helpers the popover constructors share.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package popover

import (
	. "github.com/emad-elsaid/bui-go/ui/core"

	"github.com/emad-elsaid/bui-go/kit"
)

func newNode(o Opts, typ string) *kit.Node { return NewNode(o, typ) }

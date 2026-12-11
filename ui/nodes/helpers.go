// Helpers the node editor constructors share.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package nodes

import (
	. "github.com/emad-elsaid/bui-go/ui/core"

	"github.com/emad-elsaid/bui-go/kit"
)

func newNode(o Opts, typ string) *kit.Node { return NewNode(o, typ) }

func onOff(v bool) float64 {
	if v {
		return 1
	}
	return 0
}

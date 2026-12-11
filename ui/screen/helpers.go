// Helpers the screen constructors share.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package screen

import (
	. "github.com/emad-elsaid/bui-go/ui/core"

	"github.com/emad-elsaid/bui-go/kit"
)

func newNode(o Opts, typ string) *kit.Node { return NewNode(o, typ) }

func newStack(typ string, o StackOpts, children []*kit.Node) *kit.Node {
	return NewStack(typ, o, children)
}

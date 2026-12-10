// SPDX-License-Identifier: GPL-3.0-or-later
package ui

import (
	_ "github.com/emad-elsaid/bui-go/builtin"
	"github.com/emad-elsaid/bui-go/kit"
)

func findDescendant(n *kit.Node, typ string) *kit.Node {
	if n == nil {
		return nil
	}
	for _, c := range n.Kids {
		if c.Type() == typ {
			return c
		}
		if d := findDescendant(c, typ); d != nil {
			return d
		}
	}
	return nil
}

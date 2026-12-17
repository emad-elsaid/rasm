// The coretest package: holds helpers shared by the ui package tests.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package coretest

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui/core"
)

// Bind creates a context for root and connects UI event handlers.
func Bind(root *kit.Node) *kit.Context {
	ctx := kit.NewContext(root)
	core.Bind(ctx)

	return ctx
}

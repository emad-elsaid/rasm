// The coretest package: holds helpers shared by the ui package tests.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package coretest

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui/core"
)

func Bind(root *kit.Node) *kit.Context {
	ctx := kit.NewContext(root)
	core.Bind(ctx)
	return ctx
}

func OnOff(v bool) float64 {
	if v {
		return 1
	}
	return 0
}

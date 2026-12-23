// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// A11yHooks define the accessibility lifecycle callbacks.
type A11yHooks struct {
	NodeFree func(n *Base)
	CtxFree  func(ctx *Context)
	Forget   func(ctx *Context, subtree *Base)
	Publish  func(ctx *Context, title string)
}

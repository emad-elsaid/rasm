// SPDX-License-Identifier: GPL-3.0-or-later

package a11y

// Hooks define the accessibility lifecycle callbacks.
type Hooks struct {
	NodeFree func(n Source)
	CtxFree  func(ctx Context)
	Forget   func(ctx Context, subtree Source)
	Publish  func(ctx Context, title string)
}

// Controls plugin: registers button, checkbox, toggle, decorator and
// radio with the kit registry at init.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package controls

import "github.com/emad-elsaid/bui-go/kit"

func init() {
	kit.RegisterClass(buttonClass)
	kit.RegisterClass(checkboxClass)
	kit.RegisterClass(toggleClass)
	kit.RegisterClass(decoratorClass)
	kit.RegisterClass(radioClass)
}

// SPDX-License-Identifier: GPL-3.0-or-later

package textarea

import "github.com/emad-elsaid/bui-go/kit"

// Opt configures a multiline text field.
type Opt struct {
	kit.Opt
	Rows     int // natural height in lines; 0 keeps the kit's 8
	OnChange func(value string)
}

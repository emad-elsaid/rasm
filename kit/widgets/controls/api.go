// SPDX-License-Identifier: GPL-3.0-or-later

package controls

import "github.com/emad-elsaid/bui-go/kit"

// NewRadio creates a Radio node.
func NewRadio() *Radio {
	w := &Radio{}
	kit.InitBase(w, &w.LabelText, &w.Scalar)

	return w
}

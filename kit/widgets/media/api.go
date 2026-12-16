// SPDX-License-Identifier: GPL-3.0-or-later

package media

import "github.com/emad-elsaid/bui-go/kit"

// NewImage creates a Image node.
func NewImage() *Image {
	w := &Image{}
	kit.InitBase(w)

	return w
}

// NewVideo creates a Video node.
func NewVideo() *Video {
	w := &Video{}
	kit.InitBase(w)

	return w
}

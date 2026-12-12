// SPDX-License-Identifier: GPL-3.0-or-later

package media

import "github.com/emad-elsaid/bui-go/kit"

// ImageClass returns the Image class.
func ImageClass() *kit.Class { return imageClass }

// NewImage creates a Image node.
func NewImage() *kit.Node { return kit.NewNode(imageClass) }

// VideoClass returns the Video class.
func VideoClass() *kit.Class { return videoClass }

// NewVideo creates a Video node.
func NewVideo() *kit.Node { return kit.NewNode(videoClass) }

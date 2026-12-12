// SPDX-License-Identifier: GPL-3.0-or-later

package filebrowser

import "github.com/emad-elsaid/bui-go/kit"

// FilebrowserClass returns the Filebrowser class.
func FilebrowserClass() *kit.Class { return fbFileBrowserClass }

// NewFilebrowser creates a Filebrowser node.
func NewFilebrowser() *kit.Node { return kit.NewNode(fbFileBrowserClass) }

// FilelistClass returns the Filelist class.
func FilelistClass() *kit.Class { return fbListClass }

// NewFilelist creates a Filelist node.
func NewFilelist() *kit.Node { return kit.NewNode(fbListClass) }

// FsmenuClass returns the Fsmenu class.
func FsmenuClass() *kit.Class { return fbPlacesClass }

// NewFsmenu creates a Fsmenu node.
func NewFsmenu() *kit.Node { return kit.NewNode(fbPlacesClass) }

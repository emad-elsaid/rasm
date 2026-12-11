// The builtin package: registers the standard kit widget set; applications import it once.
// SPDX-License-Identifier: GPL-3.0-or-later

package builtin

import (
	_ "github.com/emad-elsaid/bui-go/kit/widgets/coloreditors"
	_ "github.com/emad-elsaid/bui-go/kit/widgets/colorpicker"
	_ "github.com/emad-elsaid/bui-go/kit/widgets/controls"
	_ "github.com/emad-elsaid/bui-go/kit/widgets/filebrowser"
	_ "github.com/emad-elsaid/bui-go/kit/widgets/lists"
	_ "github.com/emad-elsaid/bui-go/kit/widgets/media"
	_ "github.com/emad-elsaid/bui-go/kit/widgets/menus"
	_ "github.com/emad-elsaid/bui-go/kit/widgets/meter"
	_ "github.com/emad-elsaid/bui-go/kit/widgets/nodeedit"
	_ "github.com/emad-elsaid/bui-go/kit/widgets/number"
	_ "github.com/emad-elsaid/bui-go/kit/widgets/panel"
	_ "github.com/emad-elsaid/bui-go/kit/widgets/screen"
	_ "github.com/emad-elsaid/bui-go/kit/widgets/text"
)

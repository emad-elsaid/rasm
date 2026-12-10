//go:build js && wasm

// The browser host bundle: importing it registers the canvas window factory.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package host

import _ "github.com/emad-elsaid/bui-go/kit/host/wasm"

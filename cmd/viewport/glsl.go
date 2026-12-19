//go:build linux || (js && wasm)

// SPDX-License-Identifier: GPL-3.0-or-later

package main

import _ "embed"

//go:embed clay.vert
var vertex string // shared: immutable vertex shader source.

//go:embed clay.frag
var fragment string // shared: immutable fragment shader source.

const (
	arrayBuffer  = 0x8892
	renderbuffer = 0x8d41
	framebuffer  = 0x8d40
)

//go:build !linux && !(js && wasm)

// Non-Linux, non-browser builds have no platform window host: kit.NewWindow
// returns ErrNoHost until a host bundle is built for them.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package host

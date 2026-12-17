// Typed access to a node's package extension state.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import "github.com/emad-elsaid/bui-go/kit"

// ExtOf returns n's extension stored as *T, or nil.
func ExtOf[T any](n *kit.Node) *T {
	v, _ := Ext(n).(*T)

	return v
}

// SetExtMerged stores s, or calls merge(existing, s) when *T exists.
func SetExtMerged[T any](n *kit.Node, s *T, merge func(*T, *T)) {
	if n == nil || s == nil {
		return
	}
	if merge == nil {
		SetExt(n, s)

		return
	}
	if old := ExtOf[T](n); old != nil {
		merge(old, s)

		return
	}
	SetExt(n, s)
}

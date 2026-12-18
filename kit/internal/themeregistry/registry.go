// SPDX-License-Identifier: GPL-3.0-or-later

// Package themeregistry stores named theme definitions in registration order.
package themeregistry

import "strings"

// Limit bounds both the registry and a single batch of definitions.
const Limit = 64

// Registry preserves the first position of each case-insensitive name.
type Registry[T interface{ Name() string }] []T

// Register replaces a matching definition even when the registry is full.
func (r *Registry[T]) Register(d T) bool {
	if i := r.index(d.Name()); i >= 0 {
		(*r)[i] = d

		return true
	}
	if len(*r) >= Limit {
		return false
	}
	*r = append(*r, d)

	return true
}

// Lookup returns the zero value for an unknown name.
func (r Registry[T]) Lookup(name string) T {
	return r.At(r.index(name))
}

// At returns the zero value for an invalid index.
func (r Registry[T]) At(i int) T {
	if i < 0 || i >= len(r) {
		var zero T

		return zero
	}

	return r[i]
}

func (r Registry[T]) index(name string) int {
	for i, d := range r {
		if strings.EqualFold(d.Name(), name) {
			return i
		}
	}

	return -1
}

// SPDX-License-Identifier: GPL-3.0-or-later

// Package themeregistry stores named theme definitions in registration order.
package themeregistry

import (
	"strings"
	"unicode"
)

// Registry preserves the first position of each case-insensitive name.
type Registry[T interface{ Name() string }] struct {
	values []T
	index  map[string]int
}

// Len counts distinct names.
func (r *Registry[T]) Len() int {
	return len(r.values)
}

// Register replaces a matching definition in place or appends a new name.
func (r *Registry[T]) Register(d T) {
	key := Fold(d.Name())
	if i, ok := r.index[key]; ok {
		r.values[i] = d

		return
	}

	if r.index == nil {
		r.index = make(map[string]int)
	}

	r.index[key] = len(r.values)
	r.values = append(r.values, d)
}

// Lookup returns the zero value for an unknown name.
func (r Registry[T]) Lookup(name string) T {
	if i, ok := r.index[Fold(name)]; ok {
		return r.values[i]
	}

	var zero T

	return zero
}

// At returns the zero value for an invalid index.
func (r Registry[T]) At(i int) T {
	if i < 0 || i >= len(r.values) {
		var zero T

		return zero
	}

	return r.values[i]
}

// Fold maps each strings.EqualFold equivalence class to its smallest rune.
func Fold(name string) string {
	return strings.Map(func(r rune) rune {
		first := r
		for next := unicode.SimpleFold(r); next != r; next = unicode.SimpleFold(next) {
			first = min(first, next)
		}

		return first
	}, name)
}

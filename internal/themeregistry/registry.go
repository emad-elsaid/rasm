// SPDX-License-Identifier: GPL-3.0-or-later

// Package themeregistry parses and indexes named theme definitions in registration order.
package themeregistry

import (
	"strings"
	"unicode"
)

// Registry preserves the first position of each case-insensitive name.
type Registry struct {
	values []*Definition
	index  map[string]int
}

// Len counts distinct names.
func (r *Registry) Len() int {
	return len(r.values)
}

// Register replaces a matching definition in place or appends a new name.
func (r *Registry) Register(d *Definition) {
	key := fold(d.Name)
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

// Lookup returns nil for an unknown name.
func (r *Registry) Lookup(name string) *Definition {
	if i, ok := r.index[fold(name)]; ok {
		return r.values[i]
	}

	return nil
}

// At returns nil for an invalid index.
func (r *Registry) At(i int) *Definition {
	if i < 0 || i >= len(r.values) {
		return nil
	}

	return r.values[i]
}

// fold maps each strings.EqualFold equivalence class to its smallest rune.
func fold(name string) string {
	return strings.Map(func(r rune) rune {
		first := r
		for next := unicode.SimpleFold(r); next != r; next = unicode.SimpleFold(next) {
			first = min(first, next)
		}

		return first
	}, name)
}

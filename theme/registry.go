// SPDX-License-Identifier: GPL-3.0-or-later

package theme

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"unicode"
)

type sentinel string

func (e sentinel) Error() string {
	return string(e)
}

// ErrBadTheme identifies invalid theme input.
const ErrBadTheme sentinel = "bad theme"

// Registry holds an independent set of named themes; the zero value is empty.
type Registry struct {
	mu             sync.Mutex
	values         []*Definition
	index          map[string]int
	added, ignored int
}

// NewRegistry creates an empty registry for application-local themes.
func NewRegistry() *Registry {
	return &Registry{}
}

// Count returns the number of registered names, excluding built-in presets.
func (r *Registry) Count() int {
	r.mu.Lock()
	defer r.mu.Unlock()

	return len(r.values)
}

// Added counts registrations and replacements in the last JSON load.
func (r *Registry) Added() int {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.added
}

// Ignored counts unrecognized or invalid keys in the last JSON load.
func (r *Registry) Ignored() int {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.ignored
}

// NameAt returns the registered name at i or an empty string outside the registry.
func (r *Registry) NameAt(i int) string {
	if d := r.definitionAt(i); d != nil {
		return d.Name
	}

	return ""
}

// At returns a copy of the palette at i or nil outside the registry.
func (r *Registry) At(i int) *Theme {
	d := r.definitionAt(i)
	if d == nil {
		return nil
	}

	t := d.Palette

	return &t
}

// LoadJSON registers themes in file order, leaving existing definitions intact on error.
func (r *Registry) LoadJSON(data []byte) error {
	var ignored int

	parsed, err := parse(data, &ignored)

	r.mu.Lock()

	r.ignored = ignored
	r.added = len(parsed)

	for _, d := range parsed {
		r.register(d)
	}

	r.mu.Unlock()

	return err
}

// LoadFile reads a bounded JSON theme file into this registry.
func (r *Registry) LoadFile(path string) error {
	if path == "" {
		return fmt.Errorf("theme file %q: %w", path, os.ErrNotExist)
	}

	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("theme file %q: %w", path, err)
	}

	defer func() { _ = f.Close() }()

	if st, statErr := f.Stat(); statErr == nil && st.Mode().IsRegular() && st.Size() > MaxJSON {
		return fmt.Errorf("%w: %q is too large", ErrBadTheme, path)
	}

	data, err := io.ReadAll(io.LimitReader(f, MaxJSON+1))
	if err != nil {
		return fmt.Errorf("theme file %q: %w", path, err)
	}

	if len(data) > MaxJSON {
		return fmt.Errorf("%w: %q is too large", ErrBadTheme, path)
	}

	return r.LoadJSON(data)
}

// Lookup returns a snapshot of a named definition, or nil if absent.
func (r *Registry) Lookup(name string) *Definition {
	r.mu.Lock()
	defer r.mu.Unlock()

	if i, ok := r.index[fold(name)]; ok {
		d := *r.values[i]

		return &d
	}

	return nil
}

func (r *Registry) definitionAt(i int) *Definition {
	r.mu.Lock()
	defer r.mu.Unlock()

	if i < 0 || i >= len(r.values) {
		return nil
	}

	return r.values[i]
}

func (r *Registry) register(d *Definition) {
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

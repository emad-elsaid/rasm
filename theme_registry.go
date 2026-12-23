// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"fmt"
	"io"
	"os"
	"sync"

	"github.com/emad-elsaid/rasm/internal/themeregistry"
)

// ErrBadTheme is returned for a theme file that cannot be read or parsed.
const ErrBadTheme sentinel = "bad theme"

// ThemeRegistry holds an independent set of named themes; the zero value is empty.
type ThemeRegistry struct {
	mu             sync.Mutex
	defs           themeregistry.Registry
	added, ignored int
}

// NewThemeRegistry creates an empty registry for application-local themes.
func NewThemeRegistry() *ThemeRegistry {
	return &ThemeRegistry{}
}

// Count returns the number of registered names, excluding built-in presets.
func (r *ThemeRegistry) Count() int {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.defs.Len()
}

// Added counts registrations and replacements in the last JSON load.
func (r *ThemeRegistry) Added() int {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.added
}

// Ignored counts unrecognized or invalid keys in the last JSON load.
func (r *ThemeRegistry) Ignored() int {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.ignored
}

// NameAt returns the registered name at i or an empty string outside the registry.
func (r *ThemeRegistry) NameAt(i int) string {
	if d := r.definitionAt(i); d != nil {
		return d.Name
	}

	return ""
}

// At returns a copy of the palette at i or nil outside the registry.
func (r *ThemeRegistry) At(i int) *Theme {
	d := r.definitionAt(i)
	if d == nil {
		return nil
	}

	t := d.Palette

	return &t
}

// Apply copies a registered theme or built-in preset into ctx.
func (r *ThemeRegistry) Apply(ctx *Context, name string) bool {
	if ctx == nil {
		return false
	}

	if d := r.lookup(name); d != nil {
		ctx.applyTheme(d.Palette, d, d.Light)

		return true
	}

	return ctx.SetTheme(name)
}

// LoadJSON registers themes in file order, leaving existing definitions intact on error.
func (r *ThemeRegistry) LoadJSON(data []byte) error {
	var ignored int

	parsed, err := themeregistry.Parse(data, &ignored, ErrBadTheme)

	r.mu.Lock()

	r.ignored = ignored
	r.added = len(parsed)

	for _, d := range parsed {
		r.defs.Register(d)
	}

	r.mu.Unlock()

	return err
}

// LoadFile reads a bounded JSON theme file into this registry.
func (r *ThemeRegistry) LoadFile(path string) error {
	if path == "" {
		return fmt.Errorf("theme file %q: %w", path, os.ErrNotExist)
	}

	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("theme file %q: %w", path, err)
	}

	defer func() { _ = f.Close() }()

	if st, err := f.Stat(); err == nil && st.Mode().IsRegular() && st.Size() > themeregistry.MaxJSON {
		return fmt.Errorf("%w: %q is too large", ErrBadTheme, path)
	}

	data, err := io.ReadAll(io.LimitReader(f, themeregistry.MaxJSON+1))
	if err != nil {
		return fmt.Errorf("theme file %q: %w", path, err)
	}

	if len(data) > themeregistry.MaxJSON {
		return fmt.Errorf("%w: %q is too large", ErrBadTheme, path)
	}

	return r.LoadJSON(data)
}

func (r *ThemeRegistry) definitionAt(i int) *themeregistry.Definition {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.defs.At(i)
}

func (r *ThemeRegistry) lookup(name string) *themeregistry.Definition {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.defs.Lookup(name)
}

// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import (
	"strings"
	"sync"

	"github.com/emad-elsaid/bui-go/kit/internal/themeregistry"
)

// shared: package-level theme APIs use one process-wide registry.
// shared: package-level theme operations follow the process-wide active preset.
var defaultThemes = &ThemeRegistry{onRegister: func(d *themeDef) {
	if active := activeThemeDef(); active != nil && strings.EqualFold(active.name, d.name) {
		applyThemeDef(d)
	}
}}

// ThemeRegistry holds an independent set of named themes; the zero value is empty.
type ThemeRegistry struct {
	mu             sync.Mutex
	defs           themeregistry.Registry[*themeDef]
	added, ignored int
	onRegister     func(*themeDef)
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
		return d.name
	}

	return ""
}

// At returns a copy of the palette at i or nil outside the registry.
func (r *ThemeRegistry) At(i int) *Theme {
	d := r.definitionAt(i)
	if d == nil {
		return nil
	}
	t := d.theme

	return &t
}

func (r *ThemeRegistry) definitionAt(i int) *themeDef {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.defs.At(i)
}

func (r *ThemeRegistry) lookup(name string) *themeDef {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.defs.Lookup(name)
}

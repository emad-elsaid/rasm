// The class registry: a thread-safe name table so an application or an
// external plugin package can add widgets without editing kit.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import "sync"

// Registry is a table of widget classes by name.
type Registry struct {
	mu      sync.RWMutex
	classes []*Class
}

// NewRegistry returns an empty registry, isolated from the default one.
func NewRegistry() *Registry { return &Registry{} }

// Plugin registers its classes into a registry.
type Plugin interface {
	Register(*Registry)
}

// Use runs p against r.
func (r *Registry) Use(p Plugin) {
	if p != nil {
		p.Register(r)
	}
}

// Clone copies the registered classes into a new registry.
func (r *Registry) Clone() *Registry {
	out := NewRegistry()
	r.mu.RLock()
	defer r.mu.RUnlock()
	out.classes = append(out.classes, r.classes...)
	return out
}

// Register adds cls, replacing any class with the same name.
func (r *Registry) Register(cls *Class) {
	if cls == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, c := range r.classes {
		if c.Name == cls.Name {
			r.classes[i] = cls // a re-registration replaces, never silently ignores
			return
		}
	}
	r.classes = append(r.classes, cls)
}

// Class returns the class named name, or nil when unknown or internal.
func (r *Registry) Class(name string) *Class {
	if internalClassNames[name] {
		return nil
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, c := range r.classes {
		if c.Name == name {
			return c
		}
	}
	return nil
}

// Len reports the number of registered classes.
func (r *Registry) Len() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.classes)
}

// NewNode is BK_node_new against this registry: nil when unknown.
func (r *Registry) NewNode(name string) *Node {
	cls := r.Class(name)
	if cls == nil {
		return nil
	}
	return NewNodeOfClass(cls)
}

// internalClassNames are built by pointer only; the C keeps them out of
// g_classes, so BK_node_new cannot construct them.
var internalClassNames = map[string]bool{
	"picker": true, "eyedropper": true, "hsv_circle": true, "hsv_square": true,
	"hue_strip": true, "value_strip": true, "popover_panel": true,
	"menu": true, "pie": true, "filelist": true, "fsmenu": true,
}

// defaultRegistry backs RegisterClass, ClassFind and NewNode.
var defaultRegistry = NewRegistry()

// RegisterClass adds a class to the default registry.
func RegisterClass(cls *Class) { defaultRegistry.Register(cls) }

// DefaultRegistry returns the process-wide registry used by NewNode.
func DefaultRegistry() *Registry { return defaultRegistry }

// ClassFind is bk_class_find against the default registry.
func ClassFind(name string) *Class { return defaultRegistry.Class(name) }

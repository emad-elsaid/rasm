// Tests for the class registry: isolation, replacement, hidden classes and
// concurrent access.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"fmt"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func probeClass(name string) *Class {
	return NewClassFromFuncs(&Funcs{Name: name})
}

func TestRegistryIsolation(t *testing.T) {
	r := NewRegistry()
	custom := probeClass("plugin-only")
	r.Register(custom)

	require.Same(t, custom, r.Class("plugin-only"))
	require.Nil(t, ClassFind("plugin-only"))
	require.Nil(t, NewNode("plugin-only"))
}

func TestRegistryLookupAndNewNode(t *testing.T) {
	r := NewRegistry()
	c := probeClass("probe")
	r.Register(c)

	require.Same(t, c, r.Class("probe"))
	require.Nil(t, r.Class("absent"))

	n := r.NewNode("probe")
	require.NotNil(t, n)
	require.Same(t, c, n.Class)
	require.Equal(t, "probe", n.Type())
	require.True(t, n.Visible())
	require.True(t, n.Enabled())
	require.Nil(t, r.NewNode("absent"))
}

func TestRegistryDuplicateReplaces(t *testing.T) {
	r := NewRegistry()
	first, second := probeClass("dup"), probeClass("dup")
	r.Register(first)
	r.Register(second)

	require.Equal(t, 1, r.Len())
	require.Same(t, second, r.Class("dup"))
	require.Same(t, second, r.NewNode("dup").Class)
	require.Nil(t, ClassFind("dup"))
}

func TestRegistryHidesInternalNames(t *testing.T) {
	for name := range internalClassNames {
		t.Run(name, func(t *testing.T) {
			r := NewRegistry()
			r.Register(probeClass(name))
			require.Nil(t, r.Class(name))
			require.Nil(t, r.NewNode(name))
			require.Nil(t, ClassFind(name))
			require.Nil(t, NewNode(name))
		})
	}
}

func TestRegistryDefaultHasBuiltins(t *testing.T) {
	for _, name := range []string{"column", "row", "label", "button", "number", "text", "panel", "list"} {
		require.NotNilf(t, ClassFind(name), "%s is registered by init", name)
		n := NewNode(name)
		require.NotNilf(t, n, name)
		require.Equal(t, name, n.Type())
	}
}

func TestClassIdentityByName(t *testing.T) {
	orig := ClassFind("column")
	repl := NewClass(columnBehaviour{}, ClassMeta{Name: "column"})
	n := NewNodeOfClass(repl)
	require.True(t, sameClass(n, orig))
	require.True(t, sameClass(n, repl))
	require.False(t, sameClass(n, ClassFind("row")))
	require.False(t, sameClass(nil, orig))
}

func TestContextRegistry(t *testing.T) {
	r := NewRegistry()
	r.Register(probeClass("context-probe"))
	ctx := NewContextWithRegistry(NewNode("column"), r)
	defer ctx.Free()

	require.Same(t, r, ctx.Registry)
	n := ctx.NewNode("context-probe")
	require.NotNil(t, n)
	require.Equal(t, "context-probe", n.Type())
	require.Nil(t, ctx.NewNode("absent"))
	require.Same(t, defaultRegistry, NewContext(NewNode("column")).Registry)
}

func TestRegistryPluginAndClone(t *testing.T) {
	r := NewRegistry()
	r.Use(nil)
	r.Register(nil)
	require.Zero(t, r.Len())

	r.Use(probePlugin{})
	require.NotNil(t, r.Class("probe-plugin"))
	require.Nil(t, ClassFind("probe-plugin"))

	clone := r.Clone()
	require.NotNil(t, clone.Class("probe-plugin"))
	clone.Register(probeClass("clone-only"))
	require.Nil(t, r.Class("clone-only"))
	require.Same(t, defaultRegistry, DefaultRegistry())
}

type probePlugin struct{}

func (probePlugin) Register(r *Registry) { r.Register(probeClass("probe-plugin")) }

func TestRegistryConcurrent(t *testing.T) {
	r := NewRegistry()
	stable := probeClass("stable")
	r.Register(stable)

	errs := make(chan string, 1)
	fail := func(msg string) {
		select {
		case errs <- msg:
		default:
		}
	}

	var reader sync.WaitGroup
	done := make(chan struct{})
	reader.Add(1)
	go func() {
		defer reader.Done()
		for {
			select {
			case <-done:
				return
			default:
			}
			if r.Class("stable") != stable {
				fail("stable lookup changed")
				return
			}
		}
	}()

	var writers sync.WaitGroup
	for g := 0; g < 8; g++ {
		writers.Add(1)
		go func(g int) {
			defer writers.Done()
			for i := 0; i < 50; i++ {
				name := fmt.Sprintf("concurrent-%d-%d", g, i)
				r.Register(probeClass(name))
				if got := r.Class(name); got == nil || got.Name != name {
					fail("lookup after register failed: " + name)
					return
				}
			}
		}(g)
	}
	writers.Wait()
	close(done)
	reader.Wait()

	select {
	case msg := <-errs:
		t.Fatal(msg)
	default:
	}
	for g := 0; g < 8; g++ {
		for i := 0; i < 50; i++ {
			name := fmt.Sprintf("concurrent-%d-%d", g, i)
			require.NotNilf(t, r.Class(name), name)
		}
	}
}

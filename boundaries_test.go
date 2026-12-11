// SPDX-License-Identifier: GPL-3.0-or-later

package bui_test

import (
	"encoding/json"
	"os/exec"
	"path"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const module = "github.com/emad-elsaid/bui-go"

type pkg struct {
	ImportPath string
	Imports    []string
}

func moduleImports(t *testing.T) map[string][]string {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not available")
	}
	out, err := exec.Command("go", "list", "-e", "-json", "./...").Output()
	require.NoError(t, err)
	dec := json.NewDecoder(strings.NewReader(string(out)))
	graph := map[string][]string{}
	for dec.More() {
		var p pkg
		require.NoError(t, dec.Decode(&p))
		rel := strings.TrimPrefix(strings.TrimPrefix(p.ImportPath, module), "/")
		for _, imp := range p.Imports {
			if imp == module || strings.HasPrefix(imp, module+"/") {
				graph[rel] = append(graph[rel], strings.TrimPrefix(strings.TrimPrefix(imp, module), "/"))
			}
		}
		if _, ok := graph[rel]; !ok {
			graph[rel] = nil
		}
	}
	return graph
}

var widgetAllowed = []string{"kit", "core", "gpu", "gpu/imbuf", "kit/anim", "kit/theme", "kit/icons"}

func allows(allowed []string, imp string) bool {
	for _, a := range allowed {
		if a == imp || strings.HasSuffix(a, "/") && strings.HasPrefix(imp, a) {
			return true
		}
	}
	return false
}

func TestBoundaries(t *testing.T) {
	graph := moduleImports(t)
	rules := []struct {
		name      string
		match     func(p string) bool
		allowed   []string
		forbidden []string
	}{
		{"core", func(p string) bool { return p == "core" }, []string{}, nil},
		{"gpu", func(p string) bool { return p == "gpu" }, []string{}, nil},
		{"gpu/imbuf", func(p string) bool { return p == "gpu/imbuf" }, []string{"gpu"}, nil},
		{"gpu/backends", func(p string) bool { return strings.HasPrefix(p, "gpu/backends/") }, []string{"gpu", "gpu/backends/internal/dl", "gpu/backends/internal/frame"}, nil},
		{"kit/anim", func(p string) bool { return p == "kit/anim" }, []string{"core"}, nil},
		{"kit/theme", func(p string) bool { return p == "kit/theme" }, []string{}, nil},
		{"kit/icons", func(p string) bool { return p == "kit/icons" }, []string{"gpu"}, nil},
		{"kit", func(p string) bool { return p == "kit" }, []string{"core", "gpu", "gpu/imbuf", "kit/anim", "kit/theme", "kit/icons"}, nil},
		{"kit/widgets", func(p string) bool { return strings.HasPrefix(p, "kit/widgets/") }, widgetAllowed, nil},
		{"kit/host", func(p string) bool { return p == "kit/host" || strings.HasPrefix(p, "kit/host/") }, []string{"kit", "core", "gpu", "gpu/backends/", "kit/host/"}, nil},
		{"kit/shell,a11y", func(p string) bool { return p == "kit/shell" || p == "kit/a11y" }, []string{"kit"}, nil},
		{"ui", func(p string) bool { return p == "ui" || strings.HasPrefix(p, "ui/") }, nil, []string{"cmd", "docs", "builtin", "kit/host/x11", "kit/host/wayland"}},
		{"builtin", func(p string) bool { return p == "builtin" }, nil, []string{"ui", "cmd", "docs"}},
	}
	for _, r := range rules {
		t.Run(r.name, func(t *testing.T) {
			checked := 0
			for p, imps := range graph {
				if !r.match(p) {
					continue
				}
				checked++
				for _, imp := range imps {
					if r.allowed != nil {
						require.True(t, allows(r.allowed, imp), "%s imports %s", p, imp)
					}
					for _, f := range r.forbidden {
						require.False(t, imp == f || path.Dir(imp) == f || strings.HasPrefix(imp, f+"/"), "%s imports %s", p, imp)
					}
				}
			}
			require.NotZero(t, checked)
		})
	}
}

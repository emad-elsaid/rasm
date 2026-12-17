// SPDX-License-Identifier: GPL-3.0-or-later

package bui_test

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const module = "github.com/emad-elsaid/bui-go"

type pkg struct {
	ImportPath string
	Imports    []string
}

func moduleImports(t *testing.T, env ...string) map[string][]string {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not available")
	}
	cmd := exec.Command("go", "list", "-json", "./...")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	cmd.Env = append(os.Environ(), "GOFLAGS=")
	cmd.Env = append(cmd.Env, env...)
	out, err := cmd.Output()
	require.NoError(t, err, "%s", stderr.String())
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

// Intra-widget imports are intentional and the compiler prevents cycles;
// these rules enforce the important seams, not an exhaustive allowlist.
var widgetAllowed = []string{
	"kit",
	"core",
	"gpu",
	"gpu/imbuf",
	"kit/anim",
	"kit/theme",
	"kit/icons",
	"kit/widgets/",
	"internal/orderedjson",
}

func allows(allowed []string, imp string) bool {
	for _, a := range allowed {
		if a == imp || strings.HasSuffix(a, "/") && strings.HasPrefix(imp, a) {
			return true
		}
	}

	return false
}

func forbids(forbidden []string, imp string) bool {
	for _, prefix := range forbidden {
		if imp == prefix || strings.HasPrefix(imp, prefix+"/") {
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
		{
			"gpu/backends",
			func(p string) bool { return strings.HasPrefix(p, "gpu/backends/") },
			[]string{"gpu", "gpu/backends/internal/dl", "gpu/backends/internal/frame"},
			nil,
		},
		{"kit/anim", func(p string) bool { return p == "kit/anim" }, []string{"core"}, nil},
		{"kit/theme", func(p string) bool { return p == "kit/theme" }, []string{}, nil},
		{"kit/icons", func(p string) bool { return p == "kit/icons" }, []string{"gpu"}, nil},
		{
			"kit",
			func(p string) bool { return p == "kit" },
			[]string{"core", "gpu", "gpu/imbuf", "kit/anim", "kit/theme", "kit/icons", "internal/orderedjson"},
			nil,
		},
		{"kit/widgets", func(p string) bool { return strings.HasPrefix(p, "kit/widgets/") }, widgetAllowed, nil},
		{
			"kit/host",
			func(p string) bool { return p == "kit/host" || strings.HasPrefix(p, "kit/host/") },
			[]string{"kit", "core", "gpu", "gpu/backends/", "kit/host/"},
			nil,
		},
		{"kit/shell,a11y", func(p string) bool { return p == "kit/shell" || p == "kit/a11y" }, []string{"kit"}, nil},
		{"kit/templates", func(p string) bool { return p == "kit/templates" }, widgetAllowed, nil},
		{
			"kit/app",
			func(p string) bool { return p == "kit/app" },
			[]string{"kit", "gpu", "kit/host", "kit/a11y", "kit/widgets/"},
			nil,
		},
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

					require.False(t, forbids(r.forbidden, imp), "%s imports %s", p, imp)
				}
			}
			require.NotZero(t, checked)
		})
	}
}

func TestComponentsDoNotImportRuntime(t *testing.T) {
	for _, target := range []struct {
		name string
		env  []string
	}{
		{"native", []string{"GOOS=" + runtime.GOOS, "GOARCH=" + runtime.GOARCH}},
		{"wasm", []string{"GOOS=js", "GOARCH=wasm"}},
	} {
		t.Run(target.name, func(t *testing.T) {
			checkComponentImports(t, moduleImports(t, target.env...))
		})
	}
}

func checkComponentImports(t *testing.T, graph map[string][]string) {
	require.Contains(t, graph, "kit")
	require.Contains(t, graph, "kit/widgets/controls")

	for root := range graph {
		require.False(t, root == "ui" || strings.HasPrefix(root, "ui/"), "parallel widget API: %s", root)
		if !strings.HasPrefix(root, "kit/widgets/") && root != "kit/templates" && root != "kit" {
			continue
		}
		t.Run(root, func(t *testing.T) {
			seen := map[string]bool{}
			var visit func(string, []string)
			visit = func(p string, chain []string) {
				if seen[p] {
					return
				}
				seen[p] = true
				chain = append(chain, p)
				require.Contains(t, graph, p, "missing dependency: %s", strings.Join(chain, " -> "))
				require.False(t, p == "kit/app" || strings.HasPrefix(p, "kit/app/") || p == "kit/host" ||
					strings.HasPrefix(p, "kit/host/") || strings.HasPrefix(p, "gpu/backends/"),
					"runtime dependency: %s", strings.Join(chain, " -> "))

				for _, dep := range graph[p] {
					visit(dep, chain)
				}
			}
			visit(root, nil)
		})
	}
}

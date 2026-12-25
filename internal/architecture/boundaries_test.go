// SPDX-License-Identifier: GPL-3.0-or-later

package architecture

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type pkg struct {
	ImportPath string   `json:"ImportPath"`
	Imports    []string `json:"Imports"`
	Deps       []string `json:"Deps"`
}

func moduleImports(t *testing.T, env ...string) map[string][]string {
	t.Helper()

	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not available")
	}

	cmd := exec.CommandContext(t.Context(), "go", "list", "-json=ImportPath,Imports,Deps", "./...")

	cmd.Dir = "../.."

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
		isWidget := rel == "widgets" || strings.HasPrefix(rel, "widgets/")

		if rel == "" || isWidget || rel == "app" || rel == "docs/examples/hello" {
			for _, dep := range p.Deps {
				if !lightweight(rel, dep) {
					t.Errorf("%s pulls in %s; keep optional capabilities behind explicit imports", p.ImportPath, dep)

					break
				}
			}
		}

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

func checkImports(tb testing.TB, root string, imports []string) {
	tb.Helper()

	allowed := boundaries(root)
	require.NotNil(tb, allowed, "unclassified package: %s", root)

	for _, dep := range imports {
		require.True(tb, allows(allowed, dep), "%s imports %s", root, dep)
	}
}

func TestBoundaries(t *testing.T) {
	t.Run("unused icon artwork", func(t *testing.T) {
		out, err := filepath.Abs(filepath.Join(t.TempDir(), "hello.wasm"))
		require.NoError(t, err)

		cmd := exec.CommandContext(t.Context(), "go", "build", "-ldflags=-s -w")

		cmd.Args = append(cmd.Args, "-o", out, "./docs/examples/hello")
		cmd.Dir = "../.."

		cmd.Env = append(os.Environ(), "GOFLAGS=", "GOOS=js", "GOARCH=wasm")

		log, err := cmd.CombinedOutput()
		require.NoError(t, err, "%s", log)

		data, err := os.ReadFile(filepath.Clean(out))

		require.NoError(t, err)
		require.True(t, bytes.Contains(data, []byte("RIGHTARROW")))
		require.False(t, bytes.Contains(data, []byte("OUTLINER_COLLECTION")))
	})

	for _, target := range []struct {
		name string
		env  []string
	}{
		{"native", []string{"GOOS=" + runtime.GOOS, "GOARCH=" + runtime.GOARCH}},
		{"android", []string{"GOOS=android", "GOARCH=arm64", "CGO_ENABLED=0"}},
		{"wasm", []string{"GOOS=js", "GOARCH=wasm"}},
		{"macos", []string{"GOOS=darwin", "GOARCH=arm64", "CGO_ENABLED=0"}},
		{"windows", []string{"GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=0"}},
	} {
		t.Run(target.name, func(t *testing.T) {
			graph := moduleImports(t, target.env...)
			require.Contains(t, graph, "")
			require.Contains(t, graph, "widgets/button")

			for root, imports := range graph {
				checkImports(t, root, imports)
				require.False(t, root == "ui" || strings.HasPrefix(root, "ui/"), "parallel widget API: %s", root)

				if !strings.HasPrefix(root, "widgets/") && root != "widgets" && root != "" {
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
						require.True(t, componentDependency(p),
							"runtime dependency: %s", strings.Join(chain, " -> "))

						for _, dep := range graph[p] {
							visit(dep, chain)
						}
					}
					visit(root, nil)
				})
			}
		})
	}
}

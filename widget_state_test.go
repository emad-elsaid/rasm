// SPDX-License-Identifier: GPL-3.0-or-later
package rasm

import (
	"go/importer"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBase_SetViewEvents(t *testing.T) {
	root := newTestStack()
	ctx := NewContext(root)
	n := InitBase(newScrollTestWidget())
	root.Add(n)

	var configure int

	ctx.Tap = func(e Event) {
		node, kind, ref, a, b := rawOf(e)

		_ = node
		_ = kind
		_ = ref
		_ = a
		_ = b

		if kind == EvView {
			configure++
		}
	}

	n.SetViewEvents(true)

	// A scroll change emits exactly one EvView.
	Layout(n, CtxRenderer(ctx), Tight(100, 20)).At(CtxRenderer(ctx), 0, 0)

	n.configured = true

	ctx.viewsCheck()
	require.Equal(t, 1, configure)
	ViewScroll(n, 0, 5)
	ctx.viewsCheck()
	require.Equal(t, 2, configure)
	ctx.viewsCheck() // no change: no event
	require.Equal(t, 2, configure)
}

func kernelTypes(t *testing.T) *types.Package {
	t.Helper()

	cmd := exec.CommandContext(t.Context(), "go", "list", "-export", "-f", "{{.ImportPath}} {{.Export}}", ".")
	out, err := cmd.Output()
	require.NoError(t, err)

	path, archive, ok := strings.Cut(strings.TrimSpace(string(out)), " ")
	require.True(t, ok)

	imp := importer.ForCompiler(token.NewFileSet(), "gc", func(string) (io.ReadCloser, error) {
		return os.Open(filepath.Clean(archive))
	})
	pkg, err := imp.Import(path)
	require.NoError(t, err)

	return pkg
}

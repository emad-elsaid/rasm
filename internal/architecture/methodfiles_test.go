// SPDX-License-Identifier: GPL-3.0-or-later

package architecture

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMethodFiles(t *testing.T) {
	t.Chdir("../..")

	files := token.NewFileSet()
	structs := map[string][]string{}

	var methods []method

	walkGoFiles(t, func(path string) {
		file, err := parser.ParseFile(files, path, nil, parser.SkipObjectResolution)
		require.NoError(t, err)

		methods = append(methods, methodFiles(file, path, structs)...)
	})

	for _, m := range methods {
		pos := files.PositionFor(m.name.Pos(), false)
		paths := structs[m.receiver]

		if len(paths) > 0 && !slices.Contains(paths, pos.Filename) {
			t.Errorf(
				"%s: %s.%s outside struct file (%s)",
				pos,
				filepath.Base(m.receiver),
				m.name,
				strings.Join(paths, ", "),
			)
		}
	}
}

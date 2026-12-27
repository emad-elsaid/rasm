// SPDX-License-Identifier: GPL-3.0-or-later

package coretest

import (
	"testing"

	"github.com/emad-elsaid/rasm"

	"github.com/stretchr/testify/require"
)

type findWidget struct {
	rasm.Base
	name string
}

func (w *findWidget) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: w.name}
}

func TestFindWidget(t *testing.T) {
	label := rasm.InitBase(&findWidget{name: "label"})
	deep := rasm.InitBase(&findWidget{name: "label"})
	column := rasm.InitBase(&findWidget{name: "column"})
	column.Add(deep)

	root := rasm.InitBase(&findWidget{name: "column"})
	root.Add(column)
	root.Add(label)

	isLabel := func(n *rasm.Base) bool { return n.Meta.Name == "label" }
	isMissing := func(n *rasm.Base) bool { return n.Meta.Name == "missing" }

	require.Nil(t, FindWidget(nil, isLabel))
	require.Nil(t, FindWidget(label, isLabel), "the root itself is excluded")
	require.Same(t, deep, FindWidget(root, isLabel))
	require.Same(t, deep, FindWidget(column, isLabel))
	require.Nil(t, FindWidget(root, isMissing))
}

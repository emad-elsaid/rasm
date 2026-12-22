// SPDX-License-Identifier: GPL-3.0-or-later

package rasm_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"

	"github.com/stretchr/testify/require"
)

func TestOnOff(t *testing.T) {
	require.InDelta(t, 1.0, rasm.OnOff(true), 0)
	require.InDelta(t, 0.0, rasm.OnOff(false), 0)
}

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
	root.Add(label)
	root.Add(column)

	isLabel := func(n *rasm.Base) bool { return n.Meta.Name == "label" }
	isMissing := func(n *rasm.Base) bool { return n.Meta.Name == "missing" }

	require.Nil(t, rasm.FindWidget(nil, isLabel))
	require.Nil(t, rasm.FindWidget(label, isLabel), "the root itself is excluded")
	require.Same(t, label, rasm.FindWidget(root, isLabel))
	require.Same(t, deep, rasm.FindWidget(column, isLabel))
	require.Nil(t, rasm.FindWidget(root, isMissing))
}

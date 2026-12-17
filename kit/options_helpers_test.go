// SPDX-License-Identifier: GPL-3.0-or-later

package kit_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"

	"github.com/stretchr/testify/require"
)

func TestOneOption(t *testing.T) {
	require.Equal(t, "", kit.OneOption[string](nil))
	require.Equal(t, "one", kit.OneOption([]string{"one"}))
	require.Panics(t, func() { kit.OneOption([]string{"one", "two"}) })
}

func TestOnOff(t *testing.T) {
	require.Equal(t, 1.0, kit.OnOff(true))
	require.Equal(t, 0.0, kit.OnOff(false))
}

type findWidget struct {
	kit.Base
	name string
}

func (w *findWidget) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: w.name}
}

func TestFindWidget(t *testing.T) {
	label := kit.InitBase(&findWidget{name: "label"})
	deep := kit.InitBase(&findWidget{name: "label"})
	column := kit.InitBase(&findWidget{name: "column"})
	column.Add(deep)
	root := kit.InitBase(&findWidget{name: "column"})
	root.Add(label)
	root.Add(column)

	isLabel := func(n *kit.Base) bool { return n.Meta.Name == "label" }
	isMissing := func(n *kit.Base) bool { return n.Meta.Name == "missing" }
	require.Nil(t, kit.FindWidget(nil, isLabel))
	require.Nil(t, kit.FindWidget(label, isLabel), "the root itself is excluded")
	require.Same(t, label, kit.FindWidget(root, isLabel))
	require.Same(t, deep, kit.FindWidget(column, isLabel))
	require.Nil(t, kit.FindWidget(root, isMissing))
}

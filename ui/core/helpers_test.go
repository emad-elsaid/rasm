// SPDX-License-Identifier: GPL-3.0-or-later

package core_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui/core"
	"github.com/stretchr/testify/require"
)

func TestOneOption(t *testing.T) {
	require.Equal(t, "", core.OneOption[string](nil))
	require.Equal(t, "one", core.OneOption([]string{"one"}))
	require.Panics(t, func() { core.OneOption([]string{"one", "two"}) })
}

func TestOnOff(t *testing.T) {
	require.Equal(t, 1.0, core.OnOff(true))
	require.Equal(t, 0.0, core.OnOff(false))
}

func TestFindClass(t *testing.T) {
	label := kit.NewLabel()
	deep := kit.NewLabel()
	column := kit.NewColumn()
	column.Add(deep)
	root := kit.NewColumn()
	root.Add(label)
	root.Add(column)

	require.Nil(t, core.FindClass(nil, label.Class))
	require.Nil(t, core.FindClass(label, label.Class), "the root itself is excluded")
	require.Same(t, label, core.FindClass(root, label.Class))
	require.Same(t, deep, core.FindClass(column, label.Class))
	require.Nil(t, core.FindClass(root, kit.SeparatorClass()))
}

type extState struct {
	n int
}

type otherState struct {
	n int
}

func TestExtOf(t *testing.T) {
	n := kit.NewLabel()
	require.Nil(t, core.ExtOf[extState](n))
	require.Nil(t, core.ExtOf[extState](nil))

	core.SetExt(n, &otherState{1})
	require.Nil(t, core.ExtOf[extState](n), "a different stored type is not a match")
}

func TestSetExtMerged(t *testing.T) {
	n := kit.NewLabel()
	merge := func(old, next *extState) { old.n = next.n*10 + old.n }
	core.SetExtMerged(n, &extState{1}, merge)
	require.Equal(t, 1, core.ExtOf[extState](n).n)

	core.SetExtMerged(n, &extState{2}, merge)
	require.Equal(t, 21, core.ExtOf[extState](n).n, "merge receives the existing value first")

	core.SetExtMerged(n, &extState{3}, nil)
	require.Equal(t, 3, core.ExtOf[extState](n).n, "a nil merge replaces the value")

	core.SetExtMerged(nil, &extState{1}, nil)
	core.SetExtMerged[extState](n, nil, nil)
}

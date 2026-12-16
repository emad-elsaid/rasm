// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

type baseOfTestWidget struct{ Base }

func TestBaseOfNilWidget(t *testing.T) {
	var widget *baseOfTestWidget
	require.Nil(t, baseOf(widget))
	require.Nil(t, constructedBase(widget))
	require.False(t, SetPropNum(widget, "value", 1))
}

func TestBaseOfWidget(t *testing.T) {
	widget := &baseOfTestWidget{}
	require.Same(t, &widget.Base, baseOf(widget))
}

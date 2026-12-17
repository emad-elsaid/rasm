// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

type baseOfTestWidget struct{ Base }

func TestBaseOfNilWidget(t *testing.T) {
	var widget *baseOfTestWidget
	require.Nil(t, BaseOf(widget))
	require.Nil(t, constructedBase(widget))
	require.Nil(t, As[*baseOfTestWidget](widget))
}

func TestBaseOfWidget(t *testing.T) {
	widget := &baseOfTestWidget{}
	require.Same(t, &widget.Base, BaseOf(widget))
}

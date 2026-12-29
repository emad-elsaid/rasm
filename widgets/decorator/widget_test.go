// SPDX-License-Identifier: GPL-3.0-or-later

package decorator

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/stretchr/testify/require"
)

func TestDecorator_Layout(t *testing.T) {
	rd := rasm.NewRenderer()
	d := rasm.Init(&Decorator{})
	w, h := rasm.Layout(d, rd, rasm.Loose(0)).Preferred()
	require.InDelta(t, rd.Unit(), w, 0)
	require.InDelta(t, rd.Unit(), h, 0)
}

func TestDecorator_Init(t *testing.T) {
	t.Run("InitialValue", func(t *testing.T) {
		dec := rasm.Init(&Decorator{Value: 1})

		require.Equal(t, "decorator", dec.Type())
		require.InDelta(t, 1, dec.Value, 1e-9)
	})
}

// SPDX-License-Identifier: GPL-3.0-or-later

package theme

import (
	"image/color"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseColor(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  color.NRGBA
		ok    bool
	}{
		{"rgb", "#aB3", color.NRGBA{170, 187, 51, 255}, true},
		{"rgba", "#1234", color.NRGBA{17, 34, 51, 68}, true},
		{"rgba transparent", "#fff0", color.NRGBA{255, 255, 255, 0}, true},
		{"rrggbb", "#012aFE", color.NRGBA{1, 42, 254, 255}, true},
		{"rrggbbaa", "#012aFE80", color.NRGBA{1, 42, 254, 128}, true},
		{"rrggbbaa transparent", "#12345600", color.NRGBA{18, 52, 86, 0}, true},
		{"empty", "", color.NRGBA{}, false},
		{"hash only", "#", color.NRGBA{}, false},
		{"missing hash", "abc", color.NRGBA{}, false},
		{"short", "#12", color.NRGBA{}, false},
		{"five digits", "#12345", color.NRGBA{}, false},
		{"seven digits", "#1234567", color.NRGBA{}, false},
		{"too long", "#123456789", color.NRGBA{}, false},
		{"invalid digit", "#12g", color.NRGBA{}, false},
		{"invalid final digit", "#1234567z", color.NRGBA{}, false},
		{"leading space", " #fff", color.NRGBA{}, false},
		{"trailing space", "#fff ", color.NRGBA{}, false},
		{"unicode", "#é12", color.NRGBA{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ink, ok := ParseColor(tt.input)
			require.Equal(t, tt.ok, ok)
			require.Equal(t, tt.want, ink)
		})
	}
}

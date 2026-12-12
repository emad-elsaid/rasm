// SPDX-License-Identifier: GPL-3.0-or-later

package theme

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseColor(t *testing.T) {
	tests := []struct {
		name  string
		input string
		color [4]uint8
		ok    bool
	}{
		{"rgb", "#aB3", [4]uint8{170, 187, 51, 255}, true},
		{"rgba", "#1234", [4]uint8{17, 34, 51, 68}, true},
		{"rgba transparent", "#fff0", [4]uint8{255, 255, 255, 0}, true},
		{"rrggbb", "#012aFE", [4]uint8{1, 42, 254, 255}, true},
		{"rrggbbaa", "#012aFE80", [4]uint8{1, 42, 254, 128}, true},
		{"rrggbbaa transparent", "#12345600", [4]uint8{18, 52, 86, 0}, true},
		{"empty", "", [4]uint8{}, false},
		{"hash only", "#", [4]uint8{}, false},
		{"missing hash", "abc", [4]uint8{}, false},
		{"short", "#12", [4]uint8{}, false},
		{"five digits", "#12345", [4]uint8{}, false},
		{"seven digits", "#1234567", [4]uint8{}, false},
		{"too long", "#123456789", [4]uint8{}, false},
		{"invalid digit", "#12g", [4]uint8{}, false},
		{"invalid final digit", "#1234567z", [4]uint8{}, false},
		{"leading space", " #fff", [4]uint8{}, false},
		{"trailing space", "#fff ", [4]uint8{}, false},
		{"unicode", "#é12", [4]uint8{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			color, ok := ParseColor(tt.input)
			require.Equal(t, tt.ok, ok)
			require.Equal(t, tt.color, color)
		})
	}
}

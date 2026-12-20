// SPDX-License-Identifier: GPL-3.0-or-later

package autocomplete

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/emad-elsaid/bui-go/kit/widgets/textarea"
	"github.com/stretchr/testify/require"
)

func TestAutocomplete_Key(t *testing.T) {
	for _, tc := range []struct {
		name, prefix, token, key, want string
	}{
		{"mention", "你好　", "@é", "Return", "你好　@Élodie "},
		{"command", "", "/h", "Tab", "/help "},
		{"email", "name", "@é", "", "name@é"},
		{"escape", "", "/h", "Escape", "/h"},
		{"pointer", "", "/h", "click", "/help "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var submitted, changed string
			editor := textarea.Opt{
				OnSubmit: func(s string) { submitted = s },
				OnChange: func(s string) { changed = s },
			}
			w := New("", Opt{
				Opt: editor,
				Suggest: func(trigger rune, query string) []string {
					if trigger == '@' && query == "é" {
						return []string{"Éric", "Élodie"}
					}
					if trigger == '/' && query == "h" {
						return []string{"help"}
					}

					return nil
				},
			})
			s := coretest.New(w, 420, 180)
			defer s.Close()
			s.Frame()
			s.Ctx.FocusNode(w)
			s.Key(tc.prefix+tc.token, "", 0)
			s.Frame()
			if tc.key != "" {
				require.Equal(t, 1, s.Ctx.PopupCount())
			}

			switch tc.key {
			case "click":
				p := s.Ctx.Popup(0)
				s.Click(p.X+p.W/2, p.Y+p.H/2, 0)
			case "":
			default:
				if tc.key == "Return" {
					s.Key("", "Down", 0)
				}
				s.Key("", tc.key, 0)
			}
			require.Equal(t, tc.want, w.TextValue())
			require.Equal(t, tc.want, changed)
			require.Empty(t, submitted)
			require.Zero(t, s.Ctx.PopupCount())
			require.Same(t, w.BaseWidget(), s.Ctx.Focus)
			s.Key("", "Return", 0)
			require.Equal(t, tc.want, submitted)
		})
	}
}

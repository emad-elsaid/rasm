// SPDX-License-Identifier: GPL-3.0-or-later

package autocomplete

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/stretchr/testify/require"
)

func TestAutocomplete_Key(t *testing.T) {
	t.Run("IME result refreshes suggestions", func(t *testing.T) {
		w := &Autocomplete{Suggestions: func(trigger rune, query string) []string {
			require.Equal(t, '@', trigger)
			require.Equal(t, "李", query)

			return []string{"李明"}
		}}
		s := coretest.New(w, 420, 180)

		defer s.Close()

		s.Frame()
		s.Ctx.FocusNode(w)
		s.Ctx.IME.Event(rasm.ImeCompositionStart, nil)
		s.Ctx.IME.Event(rasm.ImeComposition, &rasm.ImeEvent{Result: "@李"})
		s.Ctx.IME.Event(rasm.ImeCompositionEnd, nil)
		s.Frame()

		require.Equal(t, "@李", w.TextValue())
		require.Equal(t, 1, s.Ctx.Popups.Len())
		s.Key("", "Tab", 0)
		require.Equal(t, "@李明 ", w.TextValue())
	})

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

			w := rasm.Init(&Autocomplete{
				OnSubmit: func(s string) { submitted = s },
				OnChange: func(s string) { changed = s },
				Suggestions: func(trigger rune, query string) []string {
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
				require.Equal(t, 1, s.Ctx.Popups.Len())
			}

			switch tc.key {
			case "click":
				p := s.Ctx.Popups.At(0)
				s.Click(p.Box().X+p.Box().W/2, p.Box().Y+p.Box().H/2, 0)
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
			require.Zero(t, s.Ctx.Popups.Len())
			require.Same(t, w.BaseWidget(), s.Ctx.Focus)
			s.Key("", "Return", 0)
			require.Equal(t, tc.want, submitted)
		})
	}
}

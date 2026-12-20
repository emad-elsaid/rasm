// SPDX-License-Identifier: GPL-3.0-or-later

package textarea

import "github.com/emad-elsaid/bui-go/kit"

// Opt configures a multiline text field.
type Opt struct {
	kit.Opt
	Rows         int // natural height in lines; 0 keeps the kit's 8
	OnChange     func(value string)
	OnSubmit     func(value string)       // Return submits instead of inserting a newline when set.
	SubmitMods   int                      // Exact modifiers for submission, e.g. kit.Ctrl; zero means plain Return.
	OnPasteImage func(kit.ClipboardImage) // Prefer an available image to text on Ctrl+V.
	OnDropFiles  func(paths []string)     // Local paths dropped over the field.
}

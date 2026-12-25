// SPDX-License-Identifier: GPL-3.0-or-later

package textarea

import "github.com/emad-elsaid/rasm"

// Opt configures a multiline text field.
type Opt struct {
	rasm.Opt
	Tooltip      rasm.Widget
	Rows         int // natural height in lines; 0 keeps Rasm's 8
	OnChange     func(value string)
	OnSubmit     func(value string)        // Return submits instead of inserting a newline when set.
	SubmitMods   int                       // Exact modifiers for submission, e.g. input.Ctrl; zero means plain Return.
	OnPasteImage func(rasm.ClipboardImage) // Prefer an available image to text on Ctrl+V.
	OnDropFiles  func(paths []string)      // Local paths dropped over the field.
}

// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"image/color"
	"regexp"
	"strings"

	"github.com/emad-elsaid/rasm/widgets/textarea"
)

const literals = `"(?:\\.|[^"\\\n])*"|'(?:\\.|[^'\\\n])*'|` + "`[^`]*`" +
	`|\b(?:0[xX][\da-fA-F_]+|\d[\d_]*(?:\.\d+)?(?:[eE][+-]?\d+)?)\b|[\pL_][\pL\pN_]*`

// shared: compile each language's token pattern once for all highlight passes.
var (
	code       = regexp.MustCompile(`//[^\n]*|(?s:/\*.*?(?:\*/|$))|` + literals)
	script     = regexp.MustCompile(`#[^\n]*|(?s:""".*?"""|'''.*?''')|` + literals)
	jsonTokens = regexp.MustCompile(literals)
)

func language(ext string) (string, *regexp.Regexp) {
	switch strings.ToLower(ext) {
	case ".go":
		return "Go", code
	case ".c", ".h", ".cpp", ".cc", ".hpp":
		return "C / C++", code
	case ".js", ".jsx", ".mjs":
		return "JavaScript", code
	case ".ts", ".tsx":
		return "TypeScript", code
	case ".rs":
		return "Rust", code
	case ".py":
		return "Python", script
	case ".sh", ".bash":
		return "Shell", script
	case ".json":
		return "JSON", jsonTokens
	case "":
		return "Auto", code
	default:
		return "Plain Text", nil
	}
}

func highlight(ext, src string) (string, []textarea.TextSpan) {
	lang, tokens := language(ext)
	if tokens == nil {
		return lang, nil
	}

	var spans []textarea.TextSpan

	for _, loc := range tokens.FindAllStringIndex(src, -1) {
		start, end := loc[0], loc[1]
		word := src[start:end]

		var fg color.NRGBA

		switch word {
		case "if", "else", "elif", "for", "in", "range",
			"return", "break", "continue", "switch", "case", "default",
			"while", "do", "try", "catch", "except", "finally", "raise", "throw",
			"defer", "go", "select", "chan", "fallthrough",
			"yield", "await", "async", "match", "loop", "fi", "then", "done":
			fg = color.NRGBA{255, 135, 163, 255}
		case "func", "fn", "function", "def", "class", "type", "struct",
			"const", "var", "let", "mut", "static", "interface", "enum",
			"package", "import", "from", "export", "as", "use",
			"pub", "public", "private", "new", "impl", "trait", "typedef",
			"void", "map", "string", "int", "float", "float64", "bool", "char", "byte", "error":
			fg = color.NRGBA{143, 186, 255, 255}
		case "true", "false", "nil", "null", "True", "False", "None", "undefined", "self", "this":
			fg = color.NRGBA{204, 163, 255, 255}
		default:
			switch {
			case word[0] == '/' || word[0] == '#':
				fg = color.NRGBA{135, 166, 176, 255}
			case word[0] == '"' || word[0] == '\'' || word[0] == '`':
				fg = color.NRGBA{176, 214, 135, 255}
				if tokens == jsonTokens && strings.HasPrefix(strings.TrimLeft(src[end:], " \t"), ":") {
					fg = color.NRGBA{143, 199, 255, 255}
				}
			case word[0] >= '0' && word[0] <= '9':
				fg = color.NRGBA{255, 179, 107, 255}
			case end < len(src) && src[end] == '(':
				fg = color.NRGBA{115, 217, 217, 255}
			default:
				continue
			}
		}

		spans = append(spans, textarea.TextSpan{Start: start, End: end, Color: fg, HasColor: true})
	}

	return lang, spans
}

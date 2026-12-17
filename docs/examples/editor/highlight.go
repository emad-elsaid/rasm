// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"regexp"
	"strings"

	"github.com/emad-elsaid/bui-go/kit/widgets/textarea"
)

const literals = `"(?:\\.|[^"\\\n])*"|'(?:\\.|[^'\\\n])*'|` + "`[^`]*`" +
	`|\b(?:0[xX][\da-fA-F_]+|\d[\d_]*(?:\.\d+)?(?:[eE][+-]?\d+)?)\b|[\pL_][\pL\pN_]*`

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
		var fg [4]float32

		switch word {
		case "if",
			"else",
			"elif",
			"for",
			"in",
			"range",
			"return",
			"break",
			"continue",
			"switch",
			"case",
			"default",
			"while",
			"do",
			"try",
			"catch",
			"except",
			"finally",
			"raise",
			"throw",
			"defer",
			"go",
			"select",
			"chan",
			"fallthrough",
			"yield",
			"await",
			"async",
			"match",
			"loop",
			"fi",
			"then",
			"done":
			fg = [4]float32{1, .53, .64, 1}
		case "func",
			"fn",
			"function",
			"def",
			"class",
			"type",
			"struct",
			"const",
			"var",
			"let",
			"mut",
			"static",
			"interface",
			"enum",
			"package",
			"import",
			"from",
			"export",
			"as",
			"use",
			"pub",
			"public",
			"private",
			"new",
			"impl",
			"trait",
			"typedef",
			"void",
			"map",
			"string",
			"int",
			"float",
			"float64",
			"bool",
			"char",
			"byte",
			"error":
			fg = [4]float32{.56, .73, 1, 1}
		case "true", "false", "nil", "null", "True", "False", "None", "undefined", "self", "this":
			fg = [4]float32{.8, .64, 1, 1}
		default:
			switch {
			case word[0] == '/' || word[0] == '#':
				fg = [4]float32{.53, .65, .69, 1}
			case word[0] == '"' || word[0] == '\'' || word[0] == '`':
				fg = [4]float32{.69, .84, .53, 1}
				if tokens == jsonTokens && strings.HasPrefix(strings.TrimLeft(src[end:], " \t"), ":") {
					fg = [4]float32{.56, .78, 1, 1}
				}
			case word[0] >= '0' && word[0] <= '9':
				fg = [4]float32{1, .7, .42, 1}
			case end < len(src) && src[end] == '(':
				fg = [4]float32{.45, .85, .85, 1}
			default:
				continue
			}
		}
		spans = append(spans, textarea.TextSpan{Start: start, End: end, Fg: fg, HasFg: true})
	}

	return lang, spans
}

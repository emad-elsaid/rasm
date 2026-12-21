// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"regexp"
	"slices"
	"strings"
)

// shared: the Blender catalog contains bare hex colors.
var svgColorAttr = regexp.MustCompile(`(fill|stroke)="([0-9a-fA-F]{3}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})"`)

func sanitizeSVG(s string) string {
	s = svgColorAttr.ReplaceAllString(s, `$1="#$2"`) // "fff" -> "#fff"

	var (
		out   strings.Builder
		stack []string
	)

	i := 0
	for i < len(s) {
		if s[i] != '<' {
			out.WriteByte(s[i])

			i++

			continue
		}

		j := strings.IndexByte(s[i:], '>')
		if j < 0 {
			break
		}

		tag := s[i : i+j+1]

		i += j + 1

		if strings.HasPrefix(tag, "<?") || strings.HasPrefix(tag, "<!") {
			out.WriteString(tag)

			continue
		}

		if strings.HasPrefix(tag, "</") {
			name := strings.TrimSpace(strings.TrimSuffix(tag[2:], ">"))
			if len(stack) > 0 && stack[len(stack)-1] == name {
				stack = stack[:len(stack)-1]

				out.WriteString(tag)
			}

			continue // an orphan end tag is dropped
		}

		name := tag[1:]
		if k := strings.IndexAny(name, " \t\n\r/"); k >= 0 {
			name = name[:k]
		}

		if !strings.HasSuffix(tag, "/>") {
			stack = append(stack, name)
		}

		out.WriteString(tag)
	}

	for _, s := range slices.Backward(stack) {
		out.WriteString("</" + s + ">")
	}

	return out.String()
}

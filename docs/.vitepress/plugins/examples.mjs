// Expands "::: example <name>" into the usage region and its render.
// Fenced code blocks are skipped, so the directive can be documented.
export function examplesPlugin() {
  return {
    name: 'bui-docs-examples',
    enforce: 'pre',
    transform(code, id) {
      if (!id.split('?')[0].endsWith('.md')) return null
      const lines = code.split('\n')
      const out = []
      let fenceChar = ''
      let fenceLen = 0
      let changed = false

      for (let i = 0; i < lines.length; i++) {
        const line = lines[i]
        const fence = line.match(/^\s*(`{3,}|~{3,})/)
        if (fence) {
          const char = fence[1][0]
          if (!fenceChar) {
            fenceChar = char
            fenceLen = fence[1].length
          } else if (char === fenceChar && fence[1].length >= fenceLen) {
            fenceChar = ''
            fenceLen = 0
          }
          out.push(line)
          continue
        }

        if (!fenceChar) {
          const open = line.match(/^::: example ([a-z0-9-]+)( static)?\s*$/)
          if (open && i + 1 < lines.length && /^:::\s*$/.test(lines[i + 1])) {
            const name = open[1]
            const rendered = open[2]
              ? `<RenderedImage name="${name}" static />`
              : `<RenderedImage name="${name}" />`
            out.push(
              '<div class="example">',
              '',
              `<<< @/examples/${name}/main.go#${name}`,
              '',
              rendered,
              '',
              '</div>',
            )
            i++
            changed = true
            continue
          }
        }
        out.push(line)
      }
      return changed ? out.join('\n') : null
    },
  }
}

// SPDX-License-Identifier: GPL-3.0-or-later

import { existsSync, readdirSync, readFileSync } from 'node:fs'
import config from './config.mjs'
import { examplesPlugin } from './plugins/examples.mjs'

const read = path => readFileSync(path, 'utf8')
const catalog = read('reference/components.md')
const sidebar = config.themeConfig.sidebar
const widgets = readdirSync('../kit/widgets').filter(name => existsSync(`../kit/widgets/${name}/widget.go`))
const missing = new Set(widgets)
const errors = []

// These parts are demonstrated inside the controls that own them.
const hosts = {
  colorpicker: 'swatch', filelist: 'filebrowser', fsmenu: 'filebrowser',
  popoverpanel: 'popover', screenmodal: 'screen',
}

function checkExamples(path, pkg) {
  const source = read(path)
  const page = examplesPlugin().transform(source, path) ?? source
  const examples = []
  const live = /^<<< @\/examples\/([\w-]+)\/main.go#([\w-]+)\n\n<ExamplePlayer name="\1"[^>]*\/>$/gm
  for (const [, name, region] of page.matchAll(live)) {
    const file = `examples/${name}/main.go`
    const pattern = new RegExp(`^\\s*// #region ${region}\\s*?\\n([\\s\\S]*?)^\\s*// #endregion ${region}\\s*$`, 'm')
    const snippet = existsSync(file) && read(file).match(pattern)?.[1].trim()
    if (!snippet) errors.push(`${path}: missing or empty ${file}#${region}`)
    else examples.push(snippet)
  }
  if (pkg === 'viewport' && /^<ExamplePlayer name="viewport" \/>$/m.test(page)) {
    examples.push(read('../cmd/viewport/main.go'))
  }
  const usage = new RegExp(`\\b(?:${pkg}|${hosts[pkg] ?? pkg})\\.\\w+\\(`)
  if (!examples.some(code => usage.test(code))) errors.push(`${path}: add a live example using ${pkg}`)
  if (new Set(examples).size !== examples.length) errors.push(`${path}: duplicate examples`)
}

for (const [, link, pkg] of catalog.matchAll(/^\| \[[^\]]+\]\((\/components\/[\w-]+)\) \| `(\w+)\./gm)) {
  const path = `${link.slice(1)}.md`
  missing.delete(pkg)
  for (const section of ['/reference/', '/components/']) {
    if (!sidebar[section].some(group => group.items.some(item => item.link === link))) {
      errors.push(`${path}: missing from ${section} sidebar`)
    }
  }
  if (existsSync(path)) checkExamples(path, pkg)
  else errors.push(`${path}: page missing`)
}
for (const pkg of missing) errors.push(`reference/components.md: missing widget ${pkg}`)
if (errors.length) {
  console.error(errors.join('\n'))
  process.exitCode = 1
} else {
  console.log(`Checked component pages and examples for ${widgets.length} widgets`)
}

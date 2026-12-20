// SPDX-License-Identifier: GPL-3.0-or-later

import assert from 'node:assert/strict'
import { readFileSync, readdirSync } from 'node:fs'
import { gunzipSync } from 'node:zlib'

const dist = '.vitepress/dist'
const catalog = readFileSync(`${dist}/reference/components.html`, 'utf8')
const checked = new Set()
const pages = readdirSync('components').filter(file => file.endsWith('.md'))

assert.ok(pages.length, 'No component pages found')
assert.ok(readFileSync(`${dist}/examples/wasm_exec.js`).length, 'Empty Go runtime')
for (const file of pages) {
  const slug = file.slice(0, -3)
  assert.match(catalog, new RegExp(`href="[^"]*/components/${slug}(?:\\.html)?"`), `${slug}: missing link`)
  const page = readFileSync(`${dist}/components/${slug}.html`, 'utf8')
  const players = [...page.matchAll(/<canvas\b[^>]*aria-label="([\w-]+) (?:alternate )?example"/g)]
  assert.ok(players.length, `${slug}: missing example canvas`)
  for (const [, name] of players) {
    if (checked.has(name)) continue
    const asset = `${dist}/examples/${name}.wasm.gz`
    assert.ok(WebAssembly.validate(gunzipSync(readFileSync(asset))), `${slug}: invalid ${asset}`)
    checked.add(name)
  }
}
console.log(`Verified ${pages.length} component pages and ${checked.size} WebAssembly modules`)

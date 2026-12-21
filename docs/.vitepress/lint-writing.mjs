// SPDX-License-Identifier: GPL-3.0-or-later

import { readdirSync, readFileSync } from 'node:fs'
import { lint, sync } from '@vale-cli/vale'
import { createMarkdownRenderer } from 'vitepress'

const md = await createMarkdownRenderer(process.cwd())
const sentences = new Intl.Segmenter('en', { granularity: 'sentence' })
const errors = []

function prose(token) {
  return token.children.map(child => {
    if (child.type === 'text') return child.content
    if (child.type === 'code_inline') return 'Code'
    if (child.type.endsWith('break')) return ' '
    return ''
  }).join('').replace(/\s+/g, ' ').trim()
}

function check(path) {
  const source = readFileSync(path, 'utf8').replace(/^---\r?\n[\s\S]*?\n---\r?\n/, s => s.replace(/[^\n]/g, ''))
  const parsed = md.parse(source, { path })
  const report = (token, message) => errors.push(`${path}:${(token?.map?.[0] ?? 0) + 1}: ${message}`)
  for (const token of parsed) {
    const parts = token.children ?? [token]
    if (parts.some(t => t.type.startsWith('html_') && /<!--\s*vale\b/i.test(t.content))) {
      report(token, 'Remove the inline Vale directive. Fix the prose or request approval for an exception.')
    }
  }
  const tokens = parsed.filter(t => t.type !== 'html_block')
  const intro = tokens[3]?.tag === 'p' && prose(tokens[4])
  if (tokens[0]?.tag !== 'h1' || !prose(tokens[1]) || !intro || intro.startsWith(':::')) {
    report(tokens[0], 'Start with a title and a paragraph explaining what the reader can do.')
  }

  let level = 0
  let row
  for (const [i, token] of tokens.entries()) {
    if (token.type === 'tr_open') row = token
    if (token.type === 'heading_open') {
      const next = Number(token.tag[1])
      if (level && next === 1) report(token, 'Use only one page title.')
      if (next > level + 1) report(token, `Use h${level + 1} before h${next}.`)
      level = next
    }
    if (!['paragraph_open', 'td_open', 'th_open'].includes(token.type)) continue
    const location = token.type === 'paragraph_open' ? token : row
    const text = prose(tokens[i + 1])
    const parts = Array.from(sentences.segment(text))
    if (parts.length > 7) report(location, `Split this ${parts.length}-sentence paragraph by topic (maximum 7).`)
    for (const { segment } of parts) {
      const words = segment.split(' ').filter(word => /[\p{L}\p{N}]/u.test(word)).length
      if (words > 30) report(location, `Split this ${words}-word sentence (maximum 30): ${segment.slice(0, 60)}…`)
    }
  }
}

const pages = ['guide', 'components', 'reference'].flatMap(dir =>
  readdirSync(dir, { recursive: true }).filter(file => file.endsWith('.md')).map(file => `${dir}/${file}`))
for (const path of pages) check(path)
console.log(`Structure: ${pages.length} pages, ${errors.length} issues`)

const options = { args: ['--no-global'] }
await sync({ ...options, ifNeeded: true })
const alerts = await lint(pages, options)
const totals = { error: 0, warning: 0, suggestion: 0 }
for (const [file, findings] of Object.entries(alerts)) {
  for (const { Check, Severity, Line, Message } of findings) {
    totals[Severity]++
    errors.push(`${file}:${Line}: ${Severity} ${Check}: ${Message}`)
  }
}
console.log(`Vale: ${totals.error} errors, ${totals.warning} warnings, ${totals.suggestion} suggestions`)
if (errors.length) {
  console.error(errors.join('\n'))
  process.exitCode = 1
}

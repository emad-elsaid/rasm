// SPDX-License-Identifier: GPL-3.0-or-later

import assert from 'node:assert/strict'
import { chromium } from 'playwright'
import { serve } from 'vitepress'
import config from './config.mjs'
import { painted } from './painted.mjs'

async function checkDemo(page, name) {
  const parent = name === 'showcase' ? '.tour' : '.playground'
  const frame = await page.locator(`${parent} iframe[src$="#${name}"]`).elementHandle().then(el => el.contentFrame())
  const canvas = await frame.locator('canvas').elementHandle()
  await frame.waitForFunction(painted, canvas, { timeout: 15000, polling: 150 })
  assert.deepEqual(await frame.locator('.example-error').allTextContents(), [])
}

const browser = await chromium.launch({ args: ['--enable-unsafe-swiftshader'] })
const { server } = await serve({ port: 0 })
try {
  const page = await browser.newPage({ viewport: { width: 1280, height: 800 } })
  await page.addInitScript(() => {
    if (location.hash !== '#viewport') return
    window.orbit = []
    const gl = WebGL2RenderingContext.prototype
    const set = gl.uniform4f
    let previous
    gl.uniform4f = function (location, cy, cp, sy, sp) {
      if (sy !== previous) window.orbit.push(performance.now())
      previous = sy
      return set.call(this, location, cy, cp, sy, sp)
    }
  })
  const errors = []
  page.on('pageerror', e => errors.push(e.message))
  let showcaseStarted = false
  page.on('request', req => {
    if (req.url().endsWith('/showcase.wasm.gz')) showcaseStarted = true
  })
  await page.goto(`http://localhost:${server.address().port}${config.base}`)
  for (const [name, label] of [['todo', 'Task list'], ['chat', 'Chat'], ['viewport', 'Suzanne'], ['fireball', 'Fireball'], ['material', 'Node editor']]) {
    await page.getByRole('button', { name: label, exact: true }).click()
    await checkDemo(page, name)
  }
  const view = page.locator('.tour iframe[src$="#viewport"]')
  await view.evaluate(el => window.scrollBy(0, el.getBoundingClientRect().top - innerHeight + 100))
  const frame = await view.elementHandle().then(el => el.contentFrame())
  await frame.waitForFunction(() => window.orbit?.length >= 5, null, { timeout: 15000 })
  await frame.evaluate(() => { window.orbit = [performance.now()] })
  await page.mouse.move(50, 500)
  const start = await page.evaluate(() => window.scrollY)
  await page.mouse.wheel(0, 450)
  await page.waitForFunction(y => window.scrollY > y + 350, start)
  await page.waitForTimeout(4000)
  const draws = await frame.evaluate(() => [...window.orbit, performance.now()])
  const gaps = draws.slice(1).map((time, i) => time - draws[i])
  console.log(`Longest orbit gap: ${Math.round(Math.max(...gaps))} ms`)
  assert.ok(Math.max(...gaps) < 1000, 'Orbit stalled while scrolling')
  assert.ok(!showcaseStarted, 'Showcase started before launch')
  await page.getByRole('button', { name: /Run the full showcase/ }).click()
  await checkDemo(page, 'showcase')
  assert.ok(showcaseStarted, 'Showcase failed to start')
  assert.deepEqual(errors, [])
} finally {
  await browser.close()
  server.close()
}

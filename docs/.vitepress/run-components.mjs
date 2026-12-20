// SPDX-License-Identifier: GPL-3.0-or-later

import assert from 'node:assert/strict'
import { readdirSync } from 'node:fs'
import { chromium } from 'playwright'
import { serve } from 'vitepress'
import config from './config.mjs'

function failedRequestX({ canvas, previous }) {
  const probe = document.createElement('canvas').getContext('2d')
  probe.drawImage(canvas, 0, 0, 300, 150)
  const pixels = probe.getImageData(0, 0, 300, 150).data
  for (let i = 0; i < pixels.length; i += 4) {
    if (pixels[i] > 140 && pixels[i + 1] < 90 && pixels[i + 2] < 90) {
      const x = (i / 4) % 300
      return x !== previous && x
    }
  }
  return false
}

async function checkTimeline(page, canvas) {
  const { x, y, width } = await canvas.boundingBox()
  await page.mouse.move(x + width / 4, y + 95)
  let previous = await page.evaluate(failedRequestX, { canvas })
  assert.ok(previous, 'Missing failed request')
  async function wheel(dx, dy, direction) {
    await page.mouse.wheel(dx, dy)
    const result = await page.waitForFunction(failedRequestX, { canvas, previous }, { timeout: 5000 })
    const next = await result.jsonValue()
    assert.equal(Math.sign(next - previous), direction, `Unexpected timeline movement for wheel(${dx}, ${dy})`)
    previous = next
  }
  await wheel(40, 0, -1)
  await wheel(-40, 0, 1)
  await page.keyboard.down('Control')
  await wheel(0, -40, 1)
  await wheel(0, 40, -1)
  await page.keyboard.up('Control')
}

function painted(canvas) {
  const probe = document.createElement('canvas').getContext('2d')
  probe.drawImage(canvas, 0, 0, 300, 150)
  const pixels = new Uint32Array(probe.getImageData(0, 0, 300, 150).data.buffer)
  return pixels.some(pixel => pixel !== pixels[0])
}

async function check(page, slug) {
  const errors = []
  page.on('pageerror', error => errors.push(error.message))
  await page.goto(`${base}components/${slug}.html`)
  const players = page.locator('canvas.example-canvas')
  const count = await players.count()
  assert.ok(count, `${slug}: no players`)
  for (let i = 0; i < count; i++) {
    const player = players.nth(i)
    await player.scrollIntoViewIfNeeded()
    const canvas = await player.elementHandle()
    try {
      await page.waitForFunction(painted, canvas, { timeout: 15000, polling: 150 })
    } catch (error) {
      errors.push(`${slug}: ${await player.getAttribute('aria-label')} did not paint: ${error.message}`)
      break
    }
    if (slug === 'timeline' && i === 0) await checkTimeline(page, canvas)
  }
  errors.push(...await page.locator('.example-error').allTextContents())
  assert.deepEqual(errors, [], slug)
  return count
}

const browser = await chromium.launch({ args: ['--enable-unsafe-swiftshader'] })
const { server } = await serve({ port: 0 })
const base = `http://localhost:${server.address().port}${config.base}`
const pages = readdirSync('components').filter(file => file.endsWith('.md'))
let total = 0
try {
  for (const file of pages) {
    const page = await browser.newPage()
    try {
      total += await check(page, file.slice(0, -3))
    } finally {
      await page.close()
    }
  }
  console.log(`Rendered ${total} live examples across ${pages.length} component pages`)
} finally {
  server.close()
  await browser.close()
}

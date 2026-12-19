<!-- SPDX-License-Identifier: GPL-3.0-or-later -->
<script setup>
import { ref } from 'vue'
import { withBase } from 'vitepress'
import DemoFrame from './DemoFrame.vue'

const install = 'go get github.com/emad-elsaid/bui-go'
const feedback = ref('')
async function copy() {
  try {
    await navigator.clipboard.writeText(install)
    feedback.value = 'Copied!'
  } catch {
    feedback.value = 'Select the command to copy manually'
  }
  setTimeout(() => feedback.value = '', 2500)
}

const features = [
  {
    title: 'Pure Go, no cgo',
    icon: 'M7 7l-5 5 5 5M17 7l5 5-5 5M14 3l-4 18',
    text: 'Compose widgets with Go constructors and typed callbacks. Build with the Go toolchain, without a C compiler.',
    link: '/guide/installation',
  },
  {
    title: 'Desktop and web',
    icon: 'M2 4h20v14H2zM2 8h20M6 6h.1M12 18v3M8 21h8',
    text: 'Use the same widget tree on Linux (Wayland or X11), macOS (AppKit) and the web (WebAssembly).',
    link: '/guide/hosts',
  },
  {
    title: 'GPU and software rendering',
    icon: 'M12 3 2 8l10 5 10-5ZM2 12l10 5 10-5M2 16l10 5 10-5',
    text: 'bui-go selects Vulkan, OpenGL, Metal or WebGL for the platform and falls back to software when needed.',
    link: '/guide/renderers',
  },
  {
    title: '69 widget packages',
    icon: 'M3 3h7v7H3zM14 3h7v7h-7zM3 14h7v7H3zM14 14h7v7h-7z',
    text: 'Mix buttons and text fields with file browsers, curve editors, color pickers and interactive node graphs.',
    link: '/reference/components',
  },
  {
    title: 'Dockable workspaces',
    icon: 'M3 4h18v16H3zM10 4v16M10 12h11',
    text: 'Let users split, dock and maximize editors. Save their workspace layout and restore it next time.',
    link: '/guide/screens',
  },
  {
    title: 'Pixel tests in CI',
    icon: 'M4 3h16q2 0 2 2v11q0 2-2 2H4q-2 0-2-2V5q0-2 2-2ZM12 18v3M8 21h8M8 8l3 3-3 3M13 14h3',
    text: 'A Go test can drag a slider, check the new value and compare the rendered pixels. No display required.',
    link: '/guide/testing',
  },
]
</script>

<template>
  <main>
    <section class="hero">
      <div class="intro">
        <h1>Build creative tools<br>in <span>pure Go.</span></h1>
        <p>bui-go is a UI toolkit for Linux, macOS, Windows and the web. Build a Blender-style workspace with dockable panels, node editors and interactive 3D viewports.</p>
        <div class="actions">
          <a :href="withBase('/guide/first-app.html')">Build an app
            <svg viewBox="0 0 24 24"><path d="M4 12h16m-7-7 7 7-7 7"/></svg>
          </a>
          <a :href="withBase('/guide/showcase.html')">
            <svg viewBox="0 0 24 24"><path d="M6 4v16l13-8Z"/></svg>
            Try the widgets
          </a>
        </div>
        <div class="install">
          <code>{{ install }}</code>
          <button aria-label="Copy install command" title="Copy install command" @click="copy">
            <svg viewBox="0 0 24 24"><rect x="8" y="8" width="13" height="13" rx="2"/><path d="M15 5q0-2-2-2H5q-2 0-2 2v8q0 2 2 2"/></svg>
          </button>
        </div>
        <div class="requirements" role="status">{{ feedback || 'Go 1.27.5+ · GPL-3.0-or-later' }}</div>
      </div>
      <div class="material" id="material">
        <DemoFrame name="material" title="Interactive marble material" />
        <p>A noise texture and a color ramp feed one live marble preview.</p>
        <a href="https://github.com/emad-elsaid/bui-go/tree/main/docs/examples/material">View Go source →</a>
      </div>
    </section>
    <section aria-label="Features" class="features">
      <a v-for="feature in features" :key="feature.title" :href="withBase(feature.link + '.html')">
        <svg viewBox="0 0 24 24"><path :d="feature.icon"/></svg>
        <h2>{{ feature.title }} <svg viewBox="0 0 24 24"><path d="M5 19 19 5M6 5h13v13"/></svg></h2>
        <p>{{ feature.text }}</p>
      </a>
    </section>
    <slot />
  </main>
</template>

<style>
.landing {
  --accent: #c74b09;
  --vp-c-brand-1: var(--accent);
}
.dark .landing {
  --accent: #ff863e;
  --vp-c-bg: #101113;
  --vp-c-text-1: #f6f6f7;
  --vp-c-text-2: #aaacb3;
  --vp-c-divider: #2b2c30;
  background: var(--vp-c-bg);
}
.landing .VPNavBar { background: var(--vp-c-bg) !important; border-bottom: 1px solid var(--vp-c-divider); }
.landing .VPNavBar .container { max-width: 1200px; }
.landing .VPNavBarTitle .title { font-size: 21px; letter-spacing: -.05em; }
.landing .VPNavBarTitle .logo { height: 29px; }
.tour { padding: 80px 0; border-bottom: 1px solid var(--vp-c-divider); }
.tour h2 { font-size: clamp(30px, 3.2vw, 44px); font-weight: 600; line-height: 1.12; letter-spacing: -.045em; margin: 12px 0 20px; }
.tour p { color: var(--vp-c-text-2); line-height: 1.7; margin-bottom: 20px; text-wrap: pretty; }
.tour p code { font-size: .9em; color: var(--vp-c-text-1); }
.tour .eyebrow { color: var(--accent); text-transform: uppercase; font: 600 13px var(--vp-font-family-mono); letter-spacing: .1em; }
.tour a { color: var(--accent); font-weight: 500; }
.tour a:hover { text-decoration: underline; }
.tour.wide { text-align: center; }
.tour.wide p { max-width: 700px; margin-inline: auto; }
.tour.wide .window { margin-top: 40px; }
.tour .window { border: 1px solid var(--vp-c-divider); border-radius: 12px; background: var(--vp-c-bg-soft); overflow: clip; }
.tour.wide iframe { height: max(780px, min(71vw, 840px)); }
.tour.split iframe { height: clamp(310px, 32vw, 420px); }
.tour .window .language-go { margin: 0; border-radius: 0; }
.tour .bar { display: flex; justify-content: space-between; padding: 12px 18px; font-size: 14px; border-bottom: 1px solid var(--vp-c-divider); }
.tour.split { display: grid; grid-template-columns: 40% 54%; gap: 6%; align-items: center; }
.tour .guides ul { display: grid; grid-template-columns: repeat(auto-fit,minmax(min(100%, 275px),1fr)); gap: 32px 48px; margin-top: 42px; }
.tour .guides a { font-size: 19px; font-weight: 600; letter-spacing: -.025em; }
.tour .guides p { font-size: 15px; margin: 8px 0 0; }
.tour:last-child { border: 0; padding-bottom: 0; }
@media (max-width: 959px) {
  .tour { padding: 52px 0; }
  .tour.split { grid-template-columns: minmax(0, 1fr); gap: 30px; }
}
@media (min-width: 960px) {
  .landing .VPNavBarSearch { order: 1; padding: 0 8px; justify-content: flex-end; }
  .landing .VPNavBarMenu { margin-left: 32px; }
  .landing .VPNavBarAppearance, .landing .VPNavBarSocialLinks { order: 2; }
}
</style>

<style scoped>
main { max-width: 1264px; margin: auto; padding: 0 32px 72px; }
.hero { display: grid; grid-template-columns: 48% 52%; align-items: center; padding: clamp(64px, 7vw, 105px) 0; }
h1 { font-size: clamp(44px, 4.65vw, 62px); line-height: 1.07; font-weight: 700; letter-spacing: -.06em; }
span, .features > a > svg, a:hover h2 { color: var(--accent); }
p { color: var(--vp-c-text-2); line-height: 1.65; }
.intro p { font-size: 18px; max-width: min(92%, 485px); margin: 24px 0 32px; }
.actions, .actions a, .install, h2 { display: flex; align-items: center; gap: 12px; }
.actions a { border-radius: 8px; background: var(--vp-c-bg-soft); border: 1px solid var(--vp-c-divider); padding: 11px 20px; font-size: 15px; font-weight: 600; gap: 9px; }
.actions a:first-child { color: #19130e; background: #ff863e; border-color: transparent; }
.actions a:hover { border-color: var(--accent); filter: brightness(1.1); }
svg { width: 18px; height: 18px; fill: none; stroke: currentColor; stroke-width: 1.8; stroke-linejoin: round; stroke-linecap: round; }
.install { margin-top: 24px; font-size: 14px; color: var(--vp-c-text-2); gap: 6px; }
.install::before { content: '$'; color: var(--accent); font-family: monospace; }
.requirements { margin-top: 6px; color: var(--vp-c-text-2); font-size: 13px; }
code { user-select: all; }
button { padding: 6px; }
button:hover { color: var(--accent); }
button:focus-visible { outline: 2px solid var(--accent); }
.features { display: grid; grid-template-columns: repeat(3,1fr); border-block: 1px solid var(--vp-c-divider); }
.features a { padding: 30px 8%; }
@media (min-width: 760px) {
  .features a:nth-child(3n+1) { padding-left: 0; }
  .features a:nth-child(3n) { padding-right: 0; }
  .features a:not(:nth-child(3n+1)) { border-left: 1px solid var(--vp-c-divider); }
  .features a:nth-child(n+4) { border-top: 1px solid var(--vp-c-divider); }
}
.features > a > svg { width: 29px; height: 29px; stroke-width: 1.6; }
h2 { font-size: 20px; font-weight: 600; letter-spacing: -.035em; margin: 19px 0 10px; gap: 8px; }
h2 svg { width: 15px; color: var(--vp-c-text-3); }
.features p { font-size: 15px; max-width: 340px; }
.material { container-type: inline-size; text-align: center; font-size: 14px; }
.material a { color: var(--accent); }
.material :deep(iframe) { height: 484px; border-radius: 8px; background: #101113; }
.material p { margin: 8px 0 2px; }
@container (width < 450px) {
  .material :deep(iframe) { height: 700px; }
}
@media (max-width: 959px) {
  .material { width: min(100%, 620px); }
  .hero { grid-template-columns: 1fr; gap: 48px; justify-items: center; text-align: center; }
  h1 { font-size: min(9.6vw, 58px); }
  .intro p { margin-inline: auto; }
  .actions, .install { justify-content: center; }
  h2 { font-size: 18px; }
}
@media (max-width: 759px) {
  .features { grid-template-columns: 1fr; }
  .features a { padding: 28px 0; }
  .features a + a { border-top: 1px solid var(--vp-c-divider); }
  .features p { max-width: none; }
}
@media (max-width: 520px) {
  main { padding: 0 16px 40px; }
  .intro p { font-size: 16px; }
  .actions a { padding: 10px 3vw; font-size: 3.5vw; gap: 5px; }
  .install { font-size: min(3vw, 13px); }
}
</style>

---
layout: false
title: Interactive example
search: false
head:
  - - meta
    - name: robots
      content: noindex
---

<script setup>
import { onMounted, ref } from 'vue'

const name = ref('')
function pageScroll(event) {
  if (document.activeElement !== event.target) event.stopPropagation()
}

onMounted(() => {
  const demo = location.hash.slice(1)
  if (['material', 'todo', 'chat', 'showcase', 'fireball', 'viewport'].includes(demo)) name.value = demo
})
</script>

<div class="embedded-demo" @wheel.capture="pageScroll" @keydown.tab.stop @keyup.tab.stop>
  <ExamplePlayer v-if="name === 'viewport'" name="viewport">
    <template #fallback>
      <img src="/suzanne.png" alt="Preview of the clay Suzanne model in a Rasm viewport">
      <figcaption>Static preview. The interactive viewport needs WebAssembly and WebGL.</figcaption>
    </template>
  </ExamplePlayer>
  <ExamplePlayer v-else-if="name" :name="name" />
</div>

<style>
.embedded-demo .example-player { margin: 0; }
.embedded-demo img { width: 100%; height: calc(100dvh - 48px); object-fit: contain; }
.embedded-demo .example-player canvas { height: 100dvh; border: none; border-radius: 0; box-shadow: none; }
.embedded-demo .example-error { position: absolute; top: 0; left: 0; right: 0; }
</style>

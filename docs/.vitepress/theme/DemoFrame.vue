<!-- SPDX-License-Identifier: GPL-3.0-or-later -->
<script setup>
import { ref } from 'vue'
import { withBase } from 'vitepress'

defineProps({ name: String, title: String })
const active = ref(false)
</script>

<template>
  <div class="demo-frame" :class="{ active }">
    <button type="button" @click="active = !active">{{ active ? 'Resume page scrolling' : 'Tap to interact' }}</button>
    <iframe :src="withBase(`/demo.html#${name}`)" :title="title" :loading="name === 'material' ? 'eager' : 'lazy'" />
  </div>
</template>

<style scoped>
iframe { display: block; width: 100%; border: 0; }
button { display: none; }
@media (pointer: coarse) {
  .demo-frame:not(.active) iframe { pointer-events: none; }
  button { display: block; position: sticky; top: 65px; z-index: 1; width: 100%; padding: 8px; background: var(--vp-c-bg-soft); color: var(--accent); }
}
</style>

<script setup>
import { computed } from 'vue'
import { useData } from 'vitepress'

const props = defineProps({
  name: { type: String, required: true },
  caption: { type: String, default: '' },
})

const { site } = useData()
const src = computed(() => `${site.value.base}examples/${props.name}.png`)
</script>

<template>
  <figure class="rendered-image">
    <img :src="src" :alt="caption || name" loading="lazy" />
    <figcaption v-if="caption">{{ caption }}</figcaption>
  </figure>
</template>

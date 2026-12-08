import DefaultTheme from 'vitepress/theme'
import RenderedImage from './RenderedImage.vue'
import './custom.css'

export default {
  extends: DefaultTheme,
  enhanceApp({ app }) {
    app.component('RenderedImage', RenderedImage)
  },
}

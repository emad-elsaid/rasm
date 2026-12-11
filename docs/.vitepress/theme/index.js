import DefaultTheme from 'vitepress/theme'
import ExamplePlayer from './ExamplePlayer.vue'
import './custom.css'

export default {
  extends: DefaultTheme,
  enhanceApp({ app }) {
    app.component('ExamplePlayer', ExamplePlayer)
  },
}

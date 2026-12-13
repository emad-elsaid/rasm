import { defineConfig } from 'vitepress'
import { examplesPlugin } from './plugins/examples.mjs'

const repo = 'https://github.com/emad-elsaid/bui-go'

export default defineConfig({
  title: 'bui-go',
  description: "Blender's UI engine in pure Go",
  base: '/bui-go/',
  ignoreDeadLinks: false,

  vite: {
    plugins: [examplesPlugin()],
  },

  themeConfig: {
    nav: [
      { text: 'Guide', link: '/guide/introduction' },
      { text: 'Reference', link: '/reference/components' },
      { text: 'Examples', link: '/guide/examples' },
    ],

    sidebar: {
      '/guide/': [
        {
          text: 'Getting Started',
          items: [
            { text: 'What is bui-go?', link: '/guide/introduction' },
            { text: 'Installation', link: '/guide/installation' },
            { text: 'First App: To-do', link: '/guide/first-app' },
            { text: 'Quick Start', link: '/guide/quick-start' },
            { text: 'How the Pieces Fit', link: '/guide/how-it-fits' },
            { text: 'Visual Tour', link: '/guide/tour' },
            { text: 'Showcase', link: '/guide/showcase' },
          ],
        },
        {
          text: 'Building UI',
          items: [
            { text: 'Layout', link: '/guide/layout' },
            { text: 'Widgets', link: '/guide/widgets' },
            { text: 'Events and State', link: '/guide/events' },
          ],
        },
        {
          text: 'Components',
          items: [
            { text: 'Lists, Trees, Grids', link: '/guide/data-views' },
            { text: 'Node Editor', link: '/guide/node-editor' },
            { text: 'Editors and Templates', link: '/guide/editors' },
            { text: 'Menus and Popovers', link: '/guide/menus' },
            { text: 'Screens and Areas', link: '/guide/screens' },
            { text: 'Images and Video', link: '/guide/media' },
          ],
        },
        {
          text: 'Advanced',
          items: [
            { text: 'Theming', link: '/guide/theming' },
            { text: 'Headless Testing', link: '/guide/testing' },
            { text: 'Raw kit and gpu', link: '/guide/raw-kit' },
            { text: 'Hosts', link: '/guide/hosts' },
            { text: 'Renderers', link: '/guide/renderers' },
            { text: 'Architecture (Contributors)', link: '/guide/architecture' },
            { text: 'Widget Plugins', link: '/guide/plugins' },
            { text: 'Examples Tour', link: '/guide/examples' },
            { text: 'Porting Notes', link: '/guide/porting' },
            { text: 'Troubleshooting', link: '/guide/troubleshooting' },
          ],
        },
      ],
      '/reference/': [
        {
          text: 'Reference',
          items: [
            { text: 'Component Index', link: '/reference/components' },
          ],
        },
      ],
    },

    socialLinks: [
      { icon: 'github', link: repo },
    ],

    footer: {
      message: 'Released under GPL-3.0-or-later.',
      copyright: 'Copyright © Emad Elsaid',
    },

    search: {
      provider: 'local',
    },

    editLink: {
      pattern: `${repo}/edit/main/docs/:path`,
      text: 'Edit this page on GitHub',
    },

    outline: {
      level: [2, 3],
      label: 'On this page',
    },
  },
})

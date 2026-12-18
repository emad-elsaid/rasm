import { defineConfig } from 'vitepress'
import { readdir, readFile, unlink, writeFile } from 'node:fs/promises'
import { resolve } from 'node:path'
import { gzipSync } from 'node:zlib'
import { examplesPlugin } from './plugins/examples.mjs'

const repo = 'https://github.com/emad-elsaid/bui-go'

function gzipExamples() {
  let outDir
  return {
    name: 'gzip-docs-examples',
    apply: 'build',
    configResolved(config) {
      outDir = config.build.outDir
    },
    async closeBundle() {
      const dir = resolve(outDir, 'examples')
      for (const file of await readdir(dir)) {
        if (!file.endsWith('.wasm')) continue
        const path = resolve(dir, file)
        const compressed = gzipSync(await readFile(path))
        await writeFile(`${path}.gz`, compressed)
        await unlink(path)
      }
    },
  }
}

const componentSidebar = [
  {
    text: 'Components',
    items: [
      { text: 'Component Index', link: '/reference/components' },
      { text: 'Custom Components', link: '/guide/custom-components' },
    ],
  },
  {
    text: 'Inputs',
    items: [
      { text: 'Label', link: '/components/label' },
      { text: 'Button', link: '/components/button' },
      { text: 'Icon Button', link: '/components/icon-button' },
      { text: 'Checkbox', link: '/components/checkbox' },
      { text: 'Toggle', link: '/components/toggle' },
      { text: 'Decorator', link: '/components/decorator' },
      { text: 'Number Field', link: '/components/number-field' },
      { text: 'Number Slider', link: '/components/number-slider' },
      { text: 'Int', link: '/components/int' },
      { text: 'Num', link: '/components/num' },
      { text: 'Text Field', link: '/components/text-field' },
      { text: 'Text Area', link: '/components/text-area' },
      { text: 'Search Field', link: '/components/search-field' },
      { text: 'Hotkey Field', link: '/components/hotkey-field' },
      { text: 'Dropdown', link: '/components/dropdown' },
      { text: 'Enum Row', link: '/components/enum-row' },
      { text: 'Color Swatch', link: '/components/color-swatch' },
      { text: 'Color Picker', link: '/components/color-picker' },
      { text: 'Progress', link: '/components/progress' },
      { text: 'Meter', link: '/components/meter' },
      { text: 'Scrollbar', link: '/components/scrollbar' },
    ],
  },
  {
    text: 'Layout',
    items: [
      { text: 'Column', link: '/components/column' },
      { text: 'Row', link: '/components/row' },
      { text: 'Box', link: '/components/box' },
      { text: 'Grid', link: '/components/grid' },
      { text: 'Split', link: '/components/split' },
      { text: 'Panel', link: '/components/panel' },
      { text: 'Tabs', link: '/components/tabs' },
      { text: 'Side Tabs', link: '/components/side-tabs' },
      { text: 'Sidebar', link: '/components/sidebar' },
      { text: 'Scroll View', link: '/components/scroll-view' },
      { text: 'Separator', link: '/components/separator' },
      { text: 'Spacer', link: '/components/spacer' },
      { text: 'Canvas', link: '/components/canvas' },
    ],
  },
  {
    text: 'Data Views',
    items: [
      { text: 'List View', link: '/components/list-view' },
      { text: 'Tree View', link: '/components/tree-view' },
      { text: 'Tree Item', link: '/components/tree-item' },
      { text: 'Grid View', link: '/components/grid-view' },
      { text: 'File Browser', link: '/components/file-browser' },
    ],
  },
  {
    text: 'Node Editor',
    items: [
      { text: 'Graph Node', link: '/components/graph-node' },
      { text: 'Node Editor', link: '/components/node-editor' },
    ],
  },
  {
    text: 'Editors and Templates',
    items: [
      { text: 'Color Ramp', link: '/components/color-ramp' },
      { text: 'Curve Mapping', link: '/components/curve-mapping' },
      { text: 'Normal Ball', link: '/components/normal-ball' },
      { text: 'Histogram', link: '/components/histogram' },
      { text: 'ID Selector', link: '/components/id-selector' },
      { text: 'Path Field', link: '/components/path-field' },
    ],
  },
  {
    text: 'Menus and Popovers',
    items: [
      { text: 'Menu Bar', link: '/components/menu-bar' },
      { text: 'Menu Button', link: '/components/menu-button' },
      { text: 'Menu Show', link: '/components/menu-show' },
      { text: 'Pie Menu Show', link: '/components/pie-menu-show' },
      { text: 'Popover', link: '/components/popover' },
      { text: 'Menu Separator', link: '/components/menu-separator' },
      { text: 'Context Menu', link: '/components/context-menu' },
    ],
  },
  {
    text: 'Screens and Areas',
    items: [
      { text: 'Screen', link: '/components/screen' },
      { text: 'Area', link: '/components/area' },
      { text: 'Region', link: '/components/region' },
      { text: 'Two Area Screen', link: '/components/two-area-screen' },
    ],
  },
  {
    text: 'Media',
    items: [
      { text: 'Image', link: '/components/image' },
      { text: 'Video', link: '/components/video' },
    ],
  },
]

export default defineConfig({
  title: 'bui-go',
  appearance: 'dark',
  description: "Blender's UI engine in pure Go",
  base: '/bui-go/',
  ignoreDeadLinks: false,

  vite: {
    plugins: [examplesPlugin(), gzipExamples()],
  },

  themeConfig: {
    logo: '/bui.svg',
    nav: [
      { text: 'Guide', link: '/guide/introduction' },
      { text: 'Components', link: '/reference/components', activeMatch: '^/(components|reference)/' },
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
            { text: 'Component catalog', link: '/reference/components' },
            { text: 'Custom Components', link: '/guide/custom-components' },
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
            { text: 'Contributing', link: '/guide/contributing' },
            { text: 'Troubleshooting', link: '/guide/troubleshooting' },
          ],
        },
      ],
      '/reference/': componentSidebar,
      '/components/': componentSidebar,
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

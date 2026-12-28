import { defineConfig } from 'vitepress'
import { existsSync, readdirSync } from 'node:fs'
import { examplesPlugin } from './plugins/examples.mjs'
import { stagePublic } from './plugins/public.mjs'

const repo = 'https://github.com/emad-elsaid/rasm'
const homepage = 'https://rasm.emadelsaid.com/'
const widgets = new URL('../../widgets/', import.meta.url)
export const widgetPackages = readdirSync(widgets).filter(name => existsSync(new URL(`${name}/widget.go`, widgets)))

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
      { text: 'Text', link: '/components/text' },
      { text: 'Tooltip', link: '/components/tooltip' },
      { text: 'Badge', link: '/components/badge' },
      { text: 'Button', link: '/components/button' },
      { text: 'Icon Button', link: '/components/icon-button' },
      { text: 'Checkbox', link: '/components/checkbox' },
      { text: 'Radio', link: '/components/radio' },
      { text: 'Toggle', link: '/components/toggle' },
      { text: 'Decorator', link: '/components/decorator' },
      { text: 'Number Field', link: '/components/number-field' },
      { text: 'Vector Field', link: '/components/vector-field' },
      { text: 'Number Slider', link: '/components/number-slider' },
      { text: 'Range Slider', link: '/components/rangeslider' },
      { text: 'XY Pad', link: '/components/xypad' },
      { text: 'Dial', link: '/components/dial' },
      { text: 'Tag Input', link: '/components/taginput' },
      { text: 'Breadcrumb', link: '/components/breadcrumb' },
      { text: 'Toast', link: '/components/toast' },
      { text: 'Int', link: '/components/int' },
      { text: 'Num', link: '/components/num' },
      { text: 'Text Field', link: '/components/text-field' },
      { text: 'Text Area', link: '/components/text-area' },
      { text: 'Selection handles', link: '/components/selection-handles' },
      { text: 'Selection menu', link: '/components/selection-menu' },
      { text: 'Search Field', link: '/components/search-field' },
      { text: 'Hotkey Field', link: '/components/hotkey-field' },
      { text: 'Dropdown', link: '/components/dropdown' },
      { text: 'Enum Row', link: '/components/enum-row' },
      { text: 'Color Swatch', link: '/components/color-swatch' },
      { text: 'Color Picker', link: '/components/color-picker' },
      { text: 'Eyedropper', link: '/components/eyedropper' },
      { text: 'HSV Control', link: '/components/hsv-control' },
      { text: 'Progress', link: '/components/progress' },
      { text: 'Meter', link: '/components/meter' },
      { text: 'Scrollbar', link: '/components/scrollbar' },
    ],
  },
  {
    text: 'Layout',
    items: [
      { text: 'Column', link: '/components/column' },
      { text: 'Flex', link: '/components/flex' },
      { text: 'Row', link: '/components/row' },
      { text: 'Box', link: '/components/box' },
      { text: 'Grid', link: '/components/grid' },
      { text: 'Frame', link: '/components/frame' },
      { text: 'Split', link: '/components/split' },
      { text: 'Divider', link: '/components/divider' },
      { text: 'Panel', link: '/components/panel' },
      { text: 'Panel Body', link: '/components/panel-body' },
      { text: 'Tabs', link: '/components/tabs' },
      { text: 'Side Tabs', link: '/components/side-tabs' },
      { text: 'Sidebar', link: '/components/sidebar' },
      { text: 'Scroll View', link: '/components/scroll-view' },
      { text: 'Separator', link: '/components/separator' },
      { text: 'Spacer', link: '/components/spacer' },
      { text: 'Canvas', link: '/components/canvas' },
      { text: 'Viewport', link: '/components/viewport' },
    ],
  },
  {
    text: 'Data Views',
    items: [
      { text: 'List View', link: '/components/list-view' },
      { text: 'Table', link: '/components/table' },
      { text: 'Timeline', link: '/components/timeline' },
      { text: 'Reorderable', link: '/components/reorderable' },
      { text: 'Property Inspector', link: '/components/propertyinspector' },
      { text: 'Tree View', link: '/components/tree-view' },
      { text: 'Tree Item', link: '/components/tree-item' },
      { text: 'Grid View', link: '/components/grid-view' },
      { text: 'File List', link: '/components/file-list' },
      { text: 'File System Menu', link: '/components/file-system-menu' },
      { text: 'File Browser', link: '/components/file-browser' },
    ],
  },
  {
    text: 'Documents and Developer Tools',
    items: [
      { text: 'Rich Text', link: '/components/rich-text' },
      { text: 'Markdown', link: '/components/markdown' },
      { text: 'Virtual List', link: '/components/virtual-list' },
      { text: 'Autocomplete', link: '/components/autocomplete' },
      { text: 'Code View', link: '/components/code-view' },
      { text: 'Code Editor', link: '/components/code-editor' },
      { text: 'Diff View', link: '/components/diff-view' },
      { text: 'Disclosure', link: '/components/disclosure' },
      { text: 'Log View', link: '/components/log-view' },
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
      { text: 'Ramp', link: '/components/ramp' },
      { text: 'Curve Mapping', link: '/components/curve-mapping' },
      { text: 'Curve', link: '/components/curve' },
      { text: 'Normal Ball', link: '/components/normal-ball' },
      { text: 'Histogram', link: '/components/histogram' },
      { text: 'Graph Editor', link: '/components/grapheditor' },
      { text: 'Zoom View', link: '/components/zoomview' },
      { text: 'Gizmo', link: '/components/gizmo' },
      { text: 'Orientation Cube', link: '/components/orientationcube' },
      { text: 'Waveform', link: '/components/waveform' },
      { text: 'Vectorscope', link: '/components/vectorscope' },
      { text: 'Waveform Monitor', link: '/components/waveformmonitor' },
      { text: 'ID Selector', link: '/components/id-selector' },
      { text: 'Path Field', link: '/components/path-field' },
    ],
  },
  {
    text: 'Menus and Popovers',
    items: [
      { text: 'Menu Bar', link: '/components/menu-bar' },
      { text: 'Menu Button', link: '/components/menu-button' },
      { text: 'Popup menu', link: '/components/menu-show' },
      { text: 'Pie Menu Show', link: '/components/pie-menu-show' },
      { text: 'Popover', link: '/components/popover' },
      { text: 'Popover Panel', link: '/components/popover-panel' },
      { text: 'Menu Separator', link: '/components/menu-separator' },
      { text: 'Context Menu', link: '/components/context-menu' },
    ],
  },
  {
    text: 'Screens and Areas',
    items: [
      { text: 'Screen', link: '/components/screen' },
      { text: 'Screen Modal', link: '/components/screen-modal' },
      { text: 'Area', link: '/components/area' },
      { text: 'Area Header', link: '/components/area-header' },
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
  title: 'Rasm',
  titleTemplate: 'Rasm Go GUI toolkit',
  appearance: 'dark',
  description: 'Rasm is a cross-platform Go GUI toolkit for desktop and WebAssembly apps with built-in editors and headless UI testing.',
  base: '/',
  head: [['link', { rel: 'icon', href: '/rasm.svg' }]],
  ignoreDeadLinks: false,
  sitemap: {
    hostname: homepage,
    transformItems: items => items.filter(({ url }) => !url || /^(guide|components|reference)\//.test(url)),
  },
  transformHead({ pageData }) {
    if (pageData.relativePath !== 'index.md') return
    return [['script', { type: 'application/ld+json' }, JSON.stringify({
      '@context': 'https://schema.org',
      '@type': 'SoftwareSourceCode',
      name: 'Rasm',
      description: pageData.description,
      url: homepage,
      codeRepository: repo,
      programmingLanguage: 'Go',
      license: 'https://spdx.org/licenses/GPL-3.0-or-later.html',
    })]]
  },

  vite: {
    build: { copyPublicDir: false },
    plugins: [examplesPlugin()],
  },
  buildEnd: stagePublic,

  themeConfig: {
    widgetCount: widgetPackages.length,
    logo: '/rasm.svg',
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
            { text: 'What is Rasm?', link: '/guide/introduction' },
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
            { text: 'Streaming chat', link: '/guide/chat' },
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
            { text: 'Performance', link: '/guide/performance' },
            { text: 'Raw Rasm and gpu', link: '/guide/raw-rasm' },
            { text: 'Hosts', link: '/guide/hosts' },
            { text: 'Build for Android', link: '/guide/android' },
            { text: 'Renderers', link: '/guide/renderers' },
            { text: 'External renderers', link: '/guide/external-renderers' },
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

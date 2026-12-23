import { defineConfig } from 'fumadocs-mdx/config'

import { codeTheme } from './lib/code-theme'
import { remarkExamples } from './lib/remark-examples'
import { remarkTables } from './lib/remark-tables'

export default defineConfig({
  mdxOptions: {
    remarkPlugins: [remarkExamples, remarkTables],
    rehypeCodeOptions: {
      themes: { light: codeTheme, dark: codeTheme },
      icon: false,
    },
  },
})

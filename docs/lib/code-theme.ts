import type { ThemeRegistration } from 'shiki'

/**
 * codeTheme colors code with the text palette of the Spacewave workbench. Words
 * of the language and names separate by weight and brightness, and only text
 * the program's user will read takes the warm tint.
 */
export const codeTheme: ThemeRegistration = {
  name: 'workbench',
  type: 'dark',
  colors: {
    'editor.background': '#0c0b0b',
    'editor.foreground': '#e1dddd',
  },
  settings: [
    { settings: { background: '#0c0b0b', foreground: '#e1dddd' } },
    {
      scope: ['comment', 'punctuation.definition.comment'],
      settings: { foreground: '#bcb5b5' },
    },
    {
      scope: ['punctuation', 'keyword.operator', 'meta.brace'],
      settings: { foreground: '#bcb5b5' },
    },
    {
      scope: ['keyword', 'storage'],
      settings: { foreground: '#ffffff', fontStyle: 'bold' },
    },
    { scope: ['keyword.operator'], settings: { fontStyle: '' } },
    {
      scope: ['entity.name.function', 'support.function', 'entity.name.type'],
      settings: { foreground: '#ffffff' },
    },
    {
      scope: ['string', 'punctuation.definition.string', 'constant.character'],
      settings: { foreground: '#ffc2c7' },
    },
    {
      scope: ['constant.numeric', 'constant.language'],
      settings: { foreground: '#ffc2c7' },
    },
    {
      scope: ['punctuation.separator.prompt', 'meta.output', 'generic.output'],
      settings: { foreground: '#bcb5b5' },
    },
  ],
}

// Run after next build. The previous site served /getting-started/ and
// /examples/<name>/, so write a page at each of those paths that sends the
// reader to its replacement. GitHub Pages has no server-side redirects.
import { mkdir, stat, writeFile } from 'node:fs/promises'
import { dirname, join } from 'node:path'

const moved: Record<string, string> = {
  'getting-started': '/start/first-app',
  examples: '/start/first-app',
  'examples/greet': '/start/first-app',
  'examples/arguments': '/guides/arguments',
  'examples/bash-completions': '/guides/completion',
  'examples/combining-short-options': '/guides/flag-types#count',
  'examples/exit-codes': '/guides/errors',
  'examples/flags': '/guides/flags',
  'examples/full-api-example': '/reference/app',
  'examples/generated-help-text': '/guides/help',
  'examples/subcommands': '/guides/commands',
  'examples/subcommands-categories': '/guides/commands#categories',
  'examples/suggestions': '/guides/commands#suggestions',
  'examples/timestamp-flag': '/guides/flag-types#dates-and-times',
  'examples/version-flag': '/guides/help#version',
}

const site = 'https://cli.aperture.app'

for (const [from, to] of Object.entries(moved)) {
  // A target without a page fails the build.
  await stat(join('out', to.split('#')[0] + '.html'))

  const path = join('out', from, 'index.html')
  await mkdir(dirname(path), { recursive: true })
  await writeFile(
    path,
    `<!doctype html>
<html lang="en">
<meta charset="utf-8">
<title>Moved</title>
<link rel="canonical" href="${site}${to}">
<meta http-equiv="refresh" content="0; url=${to}">
<body style="background:#1d1b1b;color:#e1dddd"><a style="color:#ff9ea5" href="${to}">This page moved.</a></body>
</html>
`,
  )
}
console.log('Wrote', Object.keys(moved).length, 'redirects')

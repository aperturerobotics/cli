import { replaceSource } from 'fumadocs-core/mdx-plugins/stringifier'
import type { Code, Root, RootContent } from 'mdast'
import type { MdxJsxFlowElement } from 'mdast-util-mdx-jsx'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import type { VFile } from 'vfile'

import { sessionTitle } from './session'

/** examplesDir holds one directory per program shown in the pages. */
const examplesDir = join(import.meta.dirname, '..', 'examples')

/**
 * remarkExamples puts tested source in the pages. It replaces two elements with
 * code fences:
 *
 * - `<Example of="notes" part="app" />` shows main.go, or the lines between
 *   `//docs:start app` and `//docs:end app`. `file` picks another file.
 * - `<Session of="notes" part="help" />` shows the part of session.txt under
 *   `== help`, which session_test.go replays.
 *
 * An unknown file or part fails the build.
 */
export function remarkExamples() {
  return (tree: Root, file: VFile): void => replace(tree.children, file)
}

function replace(nodes: RootContent[], file: VFile): void {
  // The Markdown export reads the authored source, so give it the fence too.
  const embed = (code: Code): Code => {
    replaceSource(file, code, `\`\`\`${code.lang}\n${code.value}\n\`\`\``)
    return code
  }
  nodes.forEach((node, index) => {
    if (node.type === 'mdxJsxFlowElement') {
      if (node.name === 'Example') nodes[index] = embed(example(node, file))
      if (node.name === 'Session') nodes[index] = embed(session(node, file))
    }
    if ('children' in node) replace(node.children as RootContent[], file)
  })
}

function example(node: MdxJsxFlowElement, file: VFile): Code {
  const name = attribute(node, 'file') ?? 'main.go'
  const part = attribute(node, 'part')
  let lines = read(node, name, file)
  if (part) {
    const start = lines.findIndex((l) => l.trim() === `//docs:start ${part}`)
    const end = lines.findIndex((l) => l.trim() === `//docs:end ${part}`)
    if (start < 0 || end < start) throw missing(node, name, part)
    lines = lines.slice(start + 1, end)
  }
  const value = dedent(lines.filter((l) => !/^\s*\/\/docs:/.test(l)))
  return {
    type: 'code',
    lang: 'go',
    meta: `title="${name}"`,
    value,
    position: node.position,
  }
}

function session(node: MdxJsxFlowElement, file: VFile): Code {
  const part = attribute(node, 'part') ?? 'run'
  const lines = read(node, 'session.txt', file)
  const start = lines.indexOf(`== ${part}`)
  if (start < 0) throw missing(node, 'session.txt', part)
  const rest = lines.slice(start + 1)
  const end = rest.findIndex((l) => l.startsWith('== '))
  const value = rest.slice(0, end < 0 ? undefined : end).join('\n')
  return {
    type: 'code',
    lang: 'shellsession',
    meta: `title="${sessionTitle}"`,
    value: value.trimEnd(),
    position: node.position,
  }
}

/** read returns a file's lines and makes the page rebuild when it changes. */
function read(node: MdxJsxFlowElement, name: string, file: VFile): string[] {
  const path = join(examplesDir, attribute(node, 'of') ?? '', name)
  const compiler = file.data._compiler as
    { addDependency(path: string): void } | undefined
  compiler?.addDependency(path)
  return readFileSync(path, 'utf8').split('\n')
}

function missing(node: MdxJsxFlowElement, name: string, part: string): Error {
  return new Error(`${attribute(node, 'of')}/${name} has no part "${part}"`)
}

/** dedent removes the shared leading tabs and the blank lines at each end. */
function dedent(lines: string[]): string {
  const depths = lines
    .filter((l) => l.trim() !== '')
    .map((l) => /^\t*/.exec(l)![0].length)
  const depth = Math.min(...depths)
  return lines
    .map((l) => l.slice(depth))
    .join('\n')
    .replace(/\n{3,}/g, '\n\n')
    .replace(/^\n+|\n+$/g, '')
}

function attribute(node: MdxJsxFlowElement, name: string): string | undefined {
  for (const attr of node.attributes) {
    if (attr.type === 'mdxJsxAttribute' && attr.name === name)
      return typeof attr.value === 'string' ? attr.value : undefined
  }
}

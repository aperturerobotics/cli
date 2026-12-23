import { CodeBlock, Pre } from 'fumadocs-ui/components/codeblock'
import defaultMdxComponents from 'fumadocs-ui/mdx'
import type { MDXComponents } from 'mdx/types'

import { sessionTitle } from '@/lib/session'

import { FlagPatch, RunOrder } from './figures'
import { Foot, Hero, Pair, Topic, Topics } from './home'

/** getMDXComponents returns the components every content page can use. */
export function getMDXComponents(components?: MDXComponents) {
  return {
    ...defaultMdxComponents,
    // Browsers break a line after a hyphen, which would split `-h`.
    code: ({ children, ...props }) => (
      <code
        {...props}
        data-short={
          typeof children === 'string' && children.length < 20 ? '' : undefined
        }
      >
        {children}
      </code>
    ),
    // Copying a session would copy its prompts and output, so only code can.
    pre: (props) => (
      <CodeBlock {...props} allowCopy={props.title !== sessionTitle}>
        <Pre>{props.children}</Pre>
      </CodeBlock>
    ),
    FlagPatch,
    Foot,
    Hero,
    Pair,
    RunOrder,
    Topic,
    Topics,
    ...components,
  } satisfies MDXComponents
}

export const useMDXComponents = getMDXComponents

declare global {
  type MDXProvidedComponents = ReturnType<typeof getMDXComponents>
}

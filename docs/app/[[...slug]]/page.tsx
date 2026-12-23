import {
  DocsBody,
  DocsDescription,
  DocsPage,
  DocsTitle,
} from 'fumadocs-ui/layouts/docs/page'
import { createRelativeLink } from 'fumadocs-ui/mdx'
import type { Metadata } from 'next'
import { notFound } from 'next/navigation'

import { getMDXComponents } from '@/components/mdx'
import {
  homeTitle,
  markdownRoute,
  markdownSegments,
  sourceUrl,
} from '@/lib/site'
import { source } from '@/lib/source'

export default async function Page(props: PageProps<'/[[...slug]]'>) {
  // A path with no page is the not-found page.
  const { slug } = await props.params
  const page = source.getPage(slug)
  if (!page) {
    notFound()
  }

  // The home page opens with its own hero in place of the title and links.
  const MDX = page.data.body
  const home = page.slugs.length === 0
  const markdownUrl = [markdownRoute, ...markdownSegments(page)].join('/')
  return (
    <DocsPage
      toc={page.data.toc}
      tableOfContent={{ style: 'normal', single: true }}
      tableOfContentPopover={{ style: 'normal' }}
      full={page.data.full}
      footer={{ enabled: !home }}
      className={
        home ? 'home' : page.slugs[0] === 'reference' ? 'reference' : 'guide'
      }
    >
      {!home && (
        <header className="page-head">
          <DocsTitle>{page.data.title}</DocsTitle>
          <DocsDescription>{page.data.description}</DocsDescription>
          <p className="page-links">
            <a href={markdownUrl}>Open Markdown</a>
            <a href={sourceUrl(page)}>Open on GitHub</a>
          </p>
        </header>
      )}
      <DocsBody>
        <MDX
          components={getMDXComponents({ a: createRelativeLink(source, page) })}
        />
      </DocsBody>
    </DocsPage>
  )
}

export function generateStaticParams() {
  return source.generateParams()
}

export async function generateMetadata(
  props: PageProps<'/[[...slug]]'>,
): Promise<Metadata> {
  // Resolve the requested page and emit its title and canonical URL.
  const { slug } = await props.params
  const page = source.getPage(slug)
  if (!page) {
    notFound()
  }
  const home = page.slugs.length === 0
  return {
    title: home ? { absolute: homeTitle } : page.data.title,
    description: page.data.description,
    alternates: { canonical: page.url },
  }
}

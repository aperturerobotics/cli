/** siteName is the product's name, shown in the navigation and page titles. */
export const siteName = 'cli'

/** homeTitle is the home page title shown in search results and browser tabs. */
export const homeTitle = 'cli: command lines in Go'

/** siteUrl is the canonical origin where the documentation is served. */
export const siteUrl = 'https://cli.aperture.app'

/** siteDescription is the one-line summary search engines show. */
export const siteDescription =
  'A Go package for command line programs. Flags work wherever the user types them.'

/** repositoryUrl is the repository's page on GitHub. */
export const repositoryUrl = 'https://github.com/aperturerobotics/cli'

/** sourceUrl returns where a page's MDX lives on GitHub. */
export function sourceUrl(page: { path: string }): string {
  return `${repositoryUrl}/blob/master/docs/content/${encodeURI(page.path)}`
}

/** markdownRoute is where each page's Markdown source is served. */
export const markdownRoute = '/llms.mdx'

/** markdownSegments returns the path of a page's Markdown under markdownRoute. */
export function markdownSegments(page: { slugs: string[] }): string[] {
  return [...page.slugs, 'content.md']
}

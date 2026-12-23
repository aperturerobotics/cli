import './global.css'

import { DocsLayout } from 'fumadocs-ui/layouts/docs'
import type { Metadata, Viewport } from 'next'
import localFont from 'next/font/local'

import { Lockup } from '@/components/lockup'
import { Provider } from '@/components/provider'
import {
  homeTitle,
  repositoryUrl,
  siteDescription,
  siteName,
  siteUrl,
} from '@/lib/site'
import { source } from '@/lib/source'

const jost = localFont({
  src: './fonts/jost-latin-wght-normal.woff2',
  weight: '100 900',
  variable: '--font-jost',
})
const manrope = localFont({
  src: './fonts/manrope-latin-wght-normal.woff2',
  weight: '200 800',
  variable: '--font-manrope',
})
const pragmasevka = localFont({
  src: './fonts/pragmasevka-latin.woff2',
  variable: '--font-pragmasevka',
})

export const metadata: Metadata = {
  metadataBase: new URL(siteUrl),
  title: { default: homeTitle, template: `%s | ${siteName}` },
  description: siteDescription,
  openGraph: { title: homeTitle, description: siteDescription, url: '/' },
}

export const viewport: Viewport = {
  colorScheme: 'dark',
  themeColor: '#1d1b1b',
}

export default function Layout({ children }: LayoutProps<'/'>) {
  return (
    <html
      lang="en"
      className={`dark ${jost.variable} ${manrope.variable} ${pragmasevka.variable}`}
    >
      <head>
        <meta name="darkreader-lock" />
      </head>
      <body className="flex min-h-screen flex-col">
        <Provider>
          <DocsLayout
            tree={source.getPageTree()}
            nav={{ title: <Lockup /> }}
            githubUrl={repositoryUrl}
            themeSwitch={{ enabled: false }}
            sidebar={{ collapsible: false }}
          >
            {children}
          </DocsLayout>
        </Provider>
      </body>
    </html>
  )
}

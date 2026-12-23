import {
  FileTerminal,
  Flag,
  type LucideIcon,
  Network,
  Rows3,
  Route,
} from 'lucide-react'
import Link from 'next/link'
import type { ReactNode } from 'react'

import { repositoryUrl } from '@/lib/site'

import { FlagPatch } from './figures'

/** Hero opens the home page with what the package does and one line parsed. */
export function Hero() {
  return (
    <section className="hero not-prose" aria-labelledby="home-title">
      <div>
        <h1 id="home-title">
          <span>Go command-line apps.</span>{' '}
          <em>Flags work after arguments.</em>
        </h1>
        <p>
          Define an App and a tree of Commands. The package parses flags and
          arguments, generates help text, and calls your command handler.
        </p>
        <Link href="/start/first-app" className="primary-action">
          Write your first app
        </Link>
      </div>
      <FlagPatch />
    </section>
  )
}

/** Pair sets code blocks two to a row, in reading order. */
export function Pair({ children }: { children: ReactNode }) {
  return <div className="pair">{children}</div>
}

const icons = {
  commands: Network,
  flags: Flag,
  order: Route,
  help: FileTerminal,
  typed: Rows3,
} satisfies Record<string, LucideIcon>

/** Topics is a numbered list of Topic rows. */
export function Topics({ children }: { children: ReactNode }) {
  return <div className="topics">{children}</div>
}

/** Topic is one row that opens to a short explanation and a link. */
export function Topic({
  icon,
  title,
  subtitle,
  children,
}: {
  icon: keyof typeof icons
  title: string
  subtitle: string
  children: ReactNode
}) {
  const Icon = icons[icon]
  return (
    <details className="topic">
      <summary>
        <Icon aria-hidden="true" strokeWidth={1.4} />
        <span>
          <strong>{title}</strong>
          <small>{subtitle}</small>
        </span>
        <span className="topic-plus" aria-hidden="true" />
      </summary>
      <div className="topic-body">{children}</div>
    </details>
  )
}

/** Foot closes the home page. */
export function Foot() {
  return (
    <footer className="foot not-prose">
      <span className="foot-name">cli</span>
      <div>
        <p>
          Aperture Robotics maintains this MIT-licensed fork of urfave/cli v2
          for its own tools, including Spacewave.
        </p>
        <p className="foot-links">
          <a href={repositoryUrl}>GitHub</a>
          <a href="https://pkg.go.dev/github.com/aperturerobotics/cli">
            pkg.go.dev
          </a>
          <a href="https://spacewave.app">Spacewave</a>
        </p>
      </div>
    </footer>
  )
}

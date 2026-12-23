import Link from 'next/link'

/** NotFound is the page GitHub Pages serves for an unknown path. */
export default function NotFound() {
  return (
    <main id="nd-page" className="missing">
      <h1>Page not found</h1>
      <p>
        This page does not exist. Use the search box in the navigation bar, or
        go back to the <Link href="/">home page</Link>.
      </p>
    </main>
  )
}

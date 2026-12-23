import Link from 'next/link'

/** NotFound is the page GitHub Pages serves for an unknown path. */
export default function NotFound() {
  return (
    <main id="nd-page" className="missing">
      <h1>No page at this address</h1>
      <p>
        Search with the box in the navigation, or start from the{' '}
        <Link href="/">front page</Link>.
      </p>
    </main>
  )
}

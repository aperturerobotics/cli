import { siteName } from '@/lib/site'

/** Lockup is the icon, name and maker at the top of the navigation. */
export function Lockup() {
  return (
    <span className="lockup">
      <img src="/spacewave-icon.webp" alt="" width={32} height={32} />
      <span className="lockup-name">{siteName}</span>
      <span className="lockup-maker">By Aperture Robotics</span>
    </span>
  )
}

'use client'

import { RootProvider } from 'fumadocs-ui/provider/next'
import type { ReactNode } from 'react'

import SearchDialog from '@/components/search'

/** Provider gives the pages their search. The site has one theme, dark. */
export function Provider({ children }: { children: ReactNode }) {
  return (
    <RootProvider theme={{ enabled: false }} search={{ SearchDialog }}>
      {children}
    </RootProvider>
  )
}

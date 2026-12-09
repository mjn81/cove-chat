// Type-check fixture: the ways client-web uses lucide-react icons must compile with Cove icons.
import { createRef } from 'react'
import { IconSend, IconBell } from '../src/index.js'
import type { CoveIcon } from '../src/index.js'

export const ref = createRef<SVGSVGElement>()

export function Demo({ Leading = IconBell }: { Leading?: CoveIcon }) {
  return (
    <>
      <IconSend size={18} className="text-muted" strokeWidth={2} aria-label="Send" />
      <Leading size={20} color="red" onClick={() => {}} ref={ref} title="Bell" />
    </>
  )
}

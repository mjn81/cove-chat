import * as React from "react"
import { IconChevronDown } from "@cove/icons"

import { cn } from "@/lib/utils"

/**
 * A native `<select>` with our own chevron: the browser's one sits hard against the end edge. The chevron is inset
 * 12px from the end edge (mirrors in RTL) and the field keeps enough end padding that text never runs under it.
 */
const NativeSelect = React.forwardRef<
  HTMLSelectElement,
  React.SelectHTMLAttributes<HTMLSelectElement> & { wrapperClassName?: string }
>(({ className, wrapperClassName, children, ...props }, ref) => (
  <div className={cn("relative w-full", wrapperClassName)}>
    <select
      ref={ref}
      className={cn(
        "h-10 w-full appearance-none rounded-md border border-field hover:border-input bg-background ps-3 pe-10 text-sm text-foreground disabled:opacity-60",
        className
      )}
      {...props}
    >
      {children}
    </select>
    <IconChevronDown
      aria-hidden
      className="pointer-events-none absolute end-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground"
    />
  </div>
))
NativeSelect.displayName = "NativeSelect"

export { NativeSelect }

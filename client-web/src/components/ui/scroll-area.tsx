import * as React from "react"
import { ScrollArea as KitScrollArea } from "@cove-suite/ui"

import { useLayoutDirection } from "@/lib/use-layout-direction"

// The kit follows <html dir>; Chat has its own layout-direction setting, so pass it as the `dir` prop.
const ScrollArea = React.forwardRef<
  React.ElementRef<typeof KitScrollArea>,
  React.ComponentPropsWithoutRef<typeof KitScrollArea>
>(({ dir, ...props }, ref) => {
  const layoutDirection = useLayoutDirection()
  return <KitScrollArea ref={ref} dir={dir ?? layoutDirection} {...props} />
})
ScrollArea.displayName = "ScrollArea"

export { ScrollArea }
export { ScrollBar } from "@cove-suite/ui"

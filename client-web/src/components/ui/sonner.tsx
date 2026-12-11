import { Toaster as KitToaster } from "@cove-suite/ui"
import type { ComponentProps } from "react"

import { useAppStore } from "@/store/app.slice"

/** The kit's toast host, following the app's own light/dark setting rather than the OS preference. */
const Toaster = (props: ComponentProps<typeof KitToaster>) => {
  const theme = useAppStore((s) => s.theme)
  return <KitToaster theme={theme} {...props} />
}

export { Toaster }

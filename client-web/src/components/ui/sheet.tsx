import * as React from "react"
import { useTranslation } from "react-i18next"
import { SheetContent as KitSheetContent } from "@cove-suite/ui"

// Everything but SheetContent comes straight from the kit; SheetContent gets the translated close label.
export {
  Sheet,
  SheetPortal,
  SheetOverlay,
  SheetTrigger,
  SheetClose,
  SheetHeader,
  SheetFooter,
  SheetTitle,
  SheetDescription,
} from "@cove-suite/ui"

const SheetContent = React.forwardRef<
  React.ElementRef<typeof KitSheetContent>,
  React.ComponentPropsWithoutRef<typeof KitSheetContent>
>((props, ref) => {
  const { t } = useTranslation()
  return <KitSheetContent ref={ref} closeLabel={t('common.close')} {...props} />
})
SheetContent.displayName = "SheetContent"

export { SheetContent }

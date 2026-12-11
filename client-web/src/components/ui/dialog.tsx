import * as React from "react"
import { useTranslation } from "react-i18next"
import { DialogContent as KitDialogContent } from "@cove-suite/ui"

// Everything but DialogContent comes straight from the kit; DialogContent gets the translated close label.
export {
  Dialog,
  DialogPortal,
  DialogOverlay,
  DialogClose,
  DialogTrigger,
  DialogHeader,
  DialogFooter,
  DialogTitle,
  DialogDescription,
} from "@cove-suite/ui"

const DialogContent = React.forwardRef<
  React.ElementRef<typeof KitDialogContent>,
  React.ComponentPropsWithoutRef<typeof KitDialogContent>
>((props, ref) => {
  const { t } = useTranslation()
  return <KitDialogContent ref={ref} closeLabel={t('common.close')} {...props} />
})
DialogContent.displayName = "DialogContent"

export { DialogContent }

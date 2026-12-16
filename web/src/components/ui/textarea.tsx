import * as React from 'react'
import { cn } from 'cn'
import { lastInputWasKeyboard } from '@/lib/inputModality'

function Textarea({
  className,
  onFocus,
  ...props
}: React.ComponentProps<'textarea'>) {
  return (
    <textarea
      data-slot="textarea"
      className={cn(
        'flex field-sizing-content min-h-16 w-full rounded-md border border-input bg-transparent px-3 py-2 text-base shadow-xs transition-[color,box-shadow] outline-none placeholder:text-muted-foreground focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50 disabled:cursor-not-allowed disabled:opacity-50 aria-invalid:border-destructive aria-invalid:ring-destructive/20 md:text-sm dark:bg-input/30 dark:aria-invalid:ring-destructive/40',
        className,
      )}
      {...props}
      onFocus={(event) => {
        // T-004-F602 (NFR-F7, DD-F23): Chromium scrolls the caret into view; expose the full field above
        // the fixed navigation. Text fields match :focus-visible even after a tap, so the last input
        // decides instead, and pointer focus keeps the browser's native scroll.
        if (lastInputWasKeyboard())
          event.currentTarget.scrollIntoView({ block: 'nearest' })
        onFocus?.(event)
      }}
    />
  )
}

export { Textarea }

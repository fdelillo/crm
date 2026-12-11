import type { ReactNode, Ref } from 'react'
import { Link, type To } from 'react-router'
export interface PageHeaderProps {
  title: string
  description?: string
  back?: { to: To; label: string; state?: unknown }
  actions?: ReactNode
  titleRef?: Ref<HTMLHeadingElement>
  titleId?: string
}
export function PageHeader({
  title,
  description,
  back,
  actions,
  titleRef,
  titleId,
}: PageHeaderProps) {
  return (
    <header className="mb-6 space-y-2">
      {back && (
        <Link
          className="inline-flex min-h-11 items-center text-primary underline"
          to={back.to}
          state={back.state}
        >
          {back.label}
        </Link>
      )}
      <div className="flex flex-wrap items-start justify-between gap-4">
        <h1
          id={titleId}
          ref={titleRef}
          tabIndex={-1}
          className="min-w-0 [overflow-wrap:anywhere]"
        >
          {title}
        </h1>
        {actions}
      </div>
      {description && (
        <p className="min-w-0 text-muted-foreground [overflow-wrap:anywhere]">
          {description}
        </p>
      )}
    </header>
  )
}

import { useEffect, useMemo, useRef, useState } from 'react'
import { useNavigate } from 'react-router'
import { toast } from 'sonner'
import type { UserMessage } from '@/api/errorMessages'
import type { FieldError } from '@/api/types'
import { PageHeader } from '@/components/PageHeader'
import { useSession } from '@/features/auth/session'
import { useUnsavedChangesGuard } from '@/lib/unsavedChanges'
import { useDocumentTitle } from '@/lib/useDocumentTitle'
import { useCreateCatalogItem } from './api'
import { CatalogItemForm } from './components/CatalogItemForm'
import { LeaveWithoutSavingDialog } from './components/LeaveWithoutSavingDialog'
import { saveFailure } from './rules'
import {
  catalogItemFormValues,
  toCatalogItemCreate,
  type CatalogItemFormValues,
} from './schemas'

const title = 'Nuevo ítem'

// T-002-F402 (Historia 4.1, 002/§14.5, BR-F9, BR-F10, BR-F13, DD-F6, RF-12): S-16. Under RequirePermission.
// On success it goes back to the list with a `replace`, so "Atrás" does not return to the form.
export function CatalogItemNewPage() {
  const { data: session } = useSession()
  const navigate = useNavigate()
  const create = useCreateCatalogItem()
  useDocumentTitle(session ? `${title} · ${session.tenant.name}` : title)

  const [dirty, setDirty] = useState(false)
  const [saved, setSaved] = useState(false)
  const [general, setGeneral] = useState<UserMessage | null>(null)
  const [fieldErrors, setFieldErrors] = useState<FieldError[]>([])
  const lastValues = useRef<CatalogItemFormValues | null>(null)

  // Once the item is saved the form is no longer "unsaved": the guard goes off in a render of its own,
  // and only then does the navigation leave.
  const blocker = useUnsavedChangesGuard(dirty && !saved)
  useEffect(() => {
    if (saved) void navigate('/settings/catalog', { replace: true })
  }, [saved, navigate])

  const baseCurrency = session?.tenant.base_currency
  const defaultValues = useMemo(
    () =>
      baseCurrency ? catalogItemFormValues(null, baseCurrency) : undefined,
    [baseCurrency],
  )

  async function save(values: CatalogItemFormValues) {
    lastValues.current = values
    setGeneral(null)
    setFieldErrors([])
    try {
      const created = await create.mutateAsync(toCatalogItemCreate(values))
      toast(`Agregaste «${created.name}» al catálogo.`)
      setSaved(true)
    } catch (error) {
      const failure = saveFailure(error)
      if (failure.kind === 'show') {
        setGeneral(failure.general)
        setFieldErrors(failure.fieldErrors)
      }
    }
  }

  if (!defaultValues) return null
  return (
    <>
      <PageHeader
        title={title}
        back={{ to: '/settings/catalog', label: '← Catálogo' }}
      />
      <CatalogItemForm
        defaultValues={defaultValues}
        submitLabel="Guardar ítem"
        pending={create.isPending}
        generalError={general}
        fieldErrors={fieldErrors}
        onSubmit={(values) => void save(values)}
        onRetry={() => lastValues.current && void save(lastValues.current)}
        onDirtyChange={setDirty}
      />
      <LeaveWithoutSavingDialog blocker={blocker} />
    </>
  )
}

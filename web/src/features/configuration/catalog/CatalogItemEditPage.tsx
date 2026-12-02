import { useEffect, useMemo, useRef, useState } from 'react'
import { Link, useParams } from 'react-router'
import { toast } from 'sonner'
import { messageForError, type UserMessage } from '@/api/errorMessages'
import type { CatalogItem, FieldError } from '@/api/types'
import { ErrorState } from '@/components/ErrorState'
import { FormAlert } from '@/components/FormAlert'
import { PageHeader } from '@/components/PageHeader'
import { Button } from '@/components/ui/button'
import { Separator } from '@/components/ui/separator'
import { Skeleton } from '@/components/ui/skeleton'
import { useSession } from '@/features/auth/session'
import { useUnsavedChangesGuard } from '@/lib/unsavedChanges'
import { useDocumentTitle } from '@/lib/useDocumentTitle'
import {
  useArchiveCatalogItem,
  useCatalogItem,
  useCatalogItemWritePending,
  useRestoreCatalogItem,
  useUpdateCatalogItem,
} from './api'
import { CatalogItemForm } from './components/CatalogItemForm'
import { LeaveWithoutSavingDialog } from './components/LeaveWithoutSavingDialog'
import { saveFailure } from './rules'
import {
  catalogItemChanges,
  catalogItemFormValues,
  type CatalogItemFormValues,
} from './schemas'
import { toastCatalogError } from './toastError'

const title = 'Editar ítem'
const back = { to: '/settings/catalog', label: '← Catálogo' }

function ItemNotFound() {
  return (
    <>
      <PageHeader
        title="No encontramos ese ítem"
        description="Puede que lo hayan borrado de la lista o que el enlace esté mal."
      />
      <Button asChild className="h-11">
        <Link to="/settings/catalog">Volver al catálogo</Link>
      </Button>
    </>
  )
}

// T-002-F402 (Historia 4.3, 002/§14.5, BR-F8, BR-F12, BR-F13, INV-F6, INV-F9, INV-F13, DD-F17): S-17.
// Under RequirePermission. `key` restarts everything (the "gone" state included) for another item.
export function CatalogItemEditPage() {
  const { catalogItemId = '' } = useParams()
  return <CatalogItemScreen key={catalogItemId} id={catalogItemId} />
}

function CatalogItemScreen({ id }: { id: string }) {
  const { data: session } = useSession()
  const query = useCatalogItem(id)
  const [gone, setGone] = useState(false)
  useDocumentTitle(session ? `${title} · ${session.tenant.name}` : title)

  if (gone || (!query.data && query.error?.code === 'not_found'))
    return <ItemNotFound />
  if (query.data)
    return <CatalogItemEditor item={query.data} onGone={() => setGone(true)} />
  return (
    <>
      <PageHeader title={title} back={back} />
      {query.isError ? (
        <ErrorState
          message={{
            ...messageForError(query.error, 'catalogItem'),
            title: 'No pudimos cargar el ítem.',
          }}
          onRetry={() => void query.refetch()}
          retrying={query.isFetching}
        />
      ) : (
        <section
          aria-label="Cargando el ítem"
          aria-busy="true"
          className="space-y-4"
        >
          {[0, 1, 2, 3].map((row) => (
            <Skeleton key={row} aria-hidden="true" className="h-11 w-full" />
          ))}
        </section>
      )}
    </>
  )
}

// `item` is the live entry of the cache: it says whether the item is archived. What the form is measured
// against is not: it is `base`, the item the form started from or was reset with on saving (INV-F9).
function CatalogItemEditor({
  item,
  onGone,
}: {
  item: CatalogItem
  onGone: () => void
}) {
  const { data: session } = useSession()
  const update = useUpdateCatalogItem()
  const archive = useArchiveCatalogItem()
  const restore = useRestoreCatalogItem()
  const [base, setBase] = useState(item)
  const [dirty, setDirty] = useState(false)
  const [general, setGeneral] = useState<UserMessage | null>(null)
  const [fieldErrors, setFieldErrors] = useState<FieldError[]>([])
  const [waiting, setWaiting] = useState<'archive' | 'restore' | null>(null)
  const [focusNext, setFocusNext] = useState<'archive' | 'restore' | null>(null)
  const lastValues = useRef<CatalogItemFormValues | null>(null)
  const archiveButton = useRef<HTMLButtonElement | null>(null)
  const restoreButton = useRef<HTMLButtonElement | null>(null)

  const blocker = useUnsavedChangesGuard(dirty)

  const baseCurrency = session?.tenant.base_currency
  const defaultValues = useMemo(
    () =>
      baseCurrency ? catalogItemFormValues(base, baseCurrency) : undefined,
    [base, baseCurrency],
  )

  // After archiving the focus goes to "Restaurar" of the notice; after restoring, to "Archivar ítem".
  // The button may not exist yet in the render that follows the answer: it waits for the one that has it.
  useEffect(() => {
    if (!focusNext) return
    const target =
      focusNext === 'restore' ? restoreButton.current : archiveButton.current
    if (!target) return
    target.focus()
    setFocusNext(null)
  }, [focusNext, item.archived])

  // BR-F12: one write of the item at a time. A response written over another one could leave the cache
  // with `archived: false` for an item the server archived. The buttons stay aria-disabled, never
  // `disabled`, so whoever has the focus keeps it (INV-F13).
  const busy = useCatalogItemWritePending(item.id)

  async function save(values: CatalogItemFormValues) {
    if (busy) return
    lastValues.current = values
    setGeneral(null)
    setFieldErrors([])
    const changes = catalogItemChanges(base, values)
    if (Object.keys(changes).length === 0) {
      toast('No hay cambios para guardar.')
      return
    }
    try {
      const saved = await update.mutateAsync({ id: item.id, changes })
      setBase(saved)
      toast(`Guardamos «${saved.name}».`)
    } catch (error) {
      const failure = saveFailure(error)
      if (failure.kind === 'gone') onGone()
      if (failure.kind === 'show') {
        setGeneral(failure.general)
        setFieldErrors(failure.fieldErrors)
      }
    }
  }

  // The button that waits keeps the focus: it is `aria-disabled`, never `disabled` (INV-F13, DD-F17).
  async function changeArchived(action: 'archive' | 'restore') {
    if (busy) return
    setWaiting(action)
    try {
      if (action === 'archive') await archive.mutateAsync({ id: item.id })
      else await restore.mutateAsync({ id: item.id })
      toast(
        action === 'archive'
          ? `Archivaste «${item.name}». Lo encontrás en Archivados.`
          : `Restauraste «${item.name}».`,
      )
      setFocusNext(action === 'archive' ? 'restore' : 'archive')
    } catch (error) {
      if (saveFailure(error).kind === 'gone') onGone()
      toastCatalogError(error)
    } finally {
      setWaiting(null)
    }
  }

  if (!defaultValues) return null
  return (
    <>
      <PageHeader title={title} back={back} />
      <div className="space-y-6">
        {item.archived && (
          <FormAlert
            variant="info"
            actionRef={restoreButton}
            title="Este ítem está archivado: no se ofrece en cotizaciones nuevas."
            action={{
              label: waiting === 'restore' ? 'Restaurando…' : 'Restaurar',
              onClick: () => void changeArchived('restore'),
              ariaDisabled: busy,
            }}
          />
        )}
        <CatalogItemForm
          defaultValues={defaultValues}
          submitLabel="Guardar ítem"
          pending={update.isPending}
          blocked={busy && !update.isPending}
          generalError={general}
          fieldErrors={fieldErrors}
          onSubmit={(values) => void save(values)}
          onRetry={() => lastValues.current && void save(lastValues.current)}
          onDirtyChange={setDirty}
        />
        {!item.archived && (
          <>
            <Separator />
            <Button
              ref={archiveButton}
              type="button"
              variant="outline"
              className="h-11"
              aria-disabled={busy || undefined}
              onClick={() => void changeArchived('archive')}
            >
              {waiting === 'archive' ? 'Archivando…' : 'Archivar ítem'}
            </Button>
          </>
        )}
      </div>
      <LeaveWithoutSavingDialog blocker={blocker} />
    </>
  )
}

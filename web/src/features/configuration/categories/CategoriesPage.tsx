import { useLayoutEffect, useRef, useState } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { messageForError } from '@/api/errorMessages'
import { isApiError } from '@/api/errors'
import { useListUnconfirmed } from '@/api/listConfirmation'
import { queryKeys } from '@/api/queryKeys'
import type { Category, CategoryType } from '@/api/types'
import { ArchivedSection } from '@/components/ArchivedSection'
import { ErrorState } from '@/components/ErrorState'
import { PageHeader } from '@/components/PageHeader'
import { ReadOnlyNotice } from '@/components/ReadOnlyNotice'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { useCan, useSession } from '@/features/auth/session'
import { focusTargetAfterRemoval } from '@/lib/removalFocus'
import { useDocumentTitle } from '@/lib/useDocumentTitle'
import {
  useArchiveCategory,
  useCategories,
  useCreateCategory,
  useRenameCategory,
  useRestoreCategory,
} from './api'
import { categoryTypeLabels } from './labels'
import { categorySections, type CategoryAction } from './rules'
import { CategoryFormDialog } from './components/CategoryFormDialog'
import { CategoryListItem } from './components/CategoryListItem'

const title = 'Categorías de ingresos y egresos'
const types: readonly CategoryType[] = ['income', 'expense']
const typeWord = (type: CategoryType) =>
  categoryTypeLabels[type].one.toLowerCase()

type DialogState =
  | { kind: 'create'; type: CategoryType }
  | { kind: 'rename'; categoryId: string }

type SectionKey = CategoryType | 'archived'

// Where the focus goes once a list that a read confirmed is on screen (INV-F6, INV-F13, §14.3).
// `order` is the section of the row as it was when the action was sent: it is only an order, never
// the list that decides who is still there.
interface PendingFocus {
  id: string
  type: CategoryType
  section: SectionKey
  order: readonly string[]
  rename: boolean
  // Set when the write answered well. Until then it is only the intention of the last action, so that
  // an older destination cannot take the list that this one's read brings.
  armed: boolean
}

// 002/§13.1: a failed row action is a toast with the title and, if there is one, the description.
function toastError(error: unknown, restoring = false) {
  // 401 and 403 are handled by the session layer (INV-F8): it refreshes /me and the screen follows.
  if (
    isApiError(error) &&
    (error.code === 'unauthenticated' || error.code === 'forbidden')
  )
    return
  const message = messageForError(
    error,
    restoring ? 'categoryRestore' : 'category',
  )
  toast(
    message.description
      ? `${message.title} ${message.description}`
      : message.title,
  )
}

// T-002-F302 (Historia 3, 002/§14.3, BR-F1, BR-F6 a BR-F8, BR-F12, BR-F16, INV-F6, INV-F7, INV-F13):
// S-14, the categories of the company. Everyone reads; whoever has settings.manage also changes
// (BR-F1). The server decides; hiding the controls is only UX.
export function CategoriesPage() {
  const client = useQueryClient()
  const { data: session } = useSession()
  const canManage = useCan('settings.manage')
  const query = useCategories()
  const categories = query.data
  // DD-F16: the one reading of the condition. With it the screen decides nothing from the list.
  const unconfirmed = useListUnconfirmed(queryKeys.settings.categories)
  const create = useCreateCategory()
  const rename = useRenameCategory()
  const archive = useArchiveCategory()
  const restore = useRestoreCategory()
  useDocumentTitle(session ? `${title} · ${session.tenant.name}` : title)

  const [dialog, setDialog] = useState<DialogState | null>(null)
  const [rowPending, setRowPending] = useState<Record<string, CategoryAction>>(
    {},
  )
  // Bumped when a destination is registered: the effect below looks at it with the list on screen.
  const [registered, setRegistered] = useState(0)
  // Where the focus goes when a dialog closes (the [⋮] of the row, or "+ Agregar" of the type).
  const returnFocusRef = useRef<HTMLElement | null>(null)
  const addButtons = useRef(new Map<CategoryType, HTMLButtonElement>())
  const titleRef = useRef<HTMLHeadingElement | null>(null)
  const triggers = useRef(new Map<string, HTMLButtonElement>())
  // One only: the last action replaces the previous one (§14.3 step 2).
  const pendingFocus = useRef<PendingFocus | null>(null)

  const sections = categories ? categorySections(categories) : null

  const triggerRefFor = (id: string) => (element: HTMLButtonElement | null) => {
    if (element) triggers.current.set(id, element)
    else triggers.current.delete(id)
  }
  const addButtonRef =
    (type: CategoryType) => (element: HTMLButtonElement | null) => {
      if (element) addButtons.current.set(type, element)
      else addButtons.current.delete(type)
    }

  // §14.3 steps 3 to 5, after painting: the first list that a read confirmed since the destination was
  // registered. The list that was painted must be the one in the cache, so a render that still shows
  // the previous one (the observer notifies a moment after the cache changes) waits for the next.
  useLayoutEffect(() => {
    const pending = pendingFocus.current
    if (!pending?.armed || !categories || unconfirmed) return
    if (client.getQueryData(queryKeys.settings.categories) !== categories)
      return
    pendingFocus.current = null
    const own = triggers.current.get(pending.id)
    const active = document.activeElement
    // The person chose another control: it is not taken from them.
    if (active && active !== document.body && active !== own) return
    const now = categorySections(categories)
    const stillThere = now[pending.section].some(
      (category) => category.id === pending.id,
    )
    const targetId =
      pending.rename || stillThere
        ? pending.id
        : focusTargetAfterRemoval(
            pending.order,
            pending.id,
            now[pending.section].map((category) => category.id),
          )
    const target = targetId
      ? triggers.current.get(targetId)
      : (addButtons.current.get(pending.type) ?? titleRef.current)
    target?.focus()
  }, [categories, unconfirmed, registered, client])

  const withRowPending = async <T,>(
    id: string,
    action: CategoryAction,
    run: () => Promise<T>,
  ) => {
    setRowPending((current) => ({ ...current, [id]: action }))
    try {
      return await run()
    } finally {
      setRowPending((current) =>
        Object.fromEntries(
          Object.entries(current).filter(([key]) => key !== id),
        ),
      )
    }
  }

  // §14.3 step 2: the last action replaces the previous destination as soon as it is sent; it counts
  // when the write answers well, and a write that fails leaves none (the focus stays on the [⋮]).
  async function withFocusAfter<T>(
    pending: Omit<PendingFocus, 'armed'>,
    run: () => Promise<T>,
  ) {
    const mine: PendingFocus = { ...pending, armed: false }
    pendingFocus.current = mine
    try {
      const result = await run()
      mine.armed = true
      setRegistered((count) => count + 1)
      return result
    } catch (error) {
      if (pendingFocus.current === mine) pendingFocus.current = null
      throw error
    }
  }

  async function runArchiveOrRestore(
    category: Category,
    action: 'archive' | 'restore',
  ) {
    if (!sections) return
    // §14.3 step 1: the section of the row, in the list that is on screen now.
    const section: SectionKey = category.archived ? 'archived' : category.type
    const order = sections[section].map((item) => item.id)
    try {
      await withFocusAfter(
        { id: category.id, type: category.type, section, order, rename: false },
        () =>
          withRowPending(category.id, action, () =>
            action === 'archive'
              ? archive.mutateAsync({ categoryId: category.id })
              : restore.mutateAsync({ categoryId: category.id }),
          ),
      )
      toast(
        action === 'archive'
          ? `Archivaste «${category.name}». La encontrás en Archivadas.`
          : `Restauraste «${category.name}».`,
      )
    } catch (error) {
      toastError(error, action === 'restore')
    }
  }

  async function submitName(name: string) {
    if (!dialog) return
    if (dialog.kind === 'create') {
      const created = await create.mutateAsync({ name, type: dialog.type })
      toast(`Agregaste la categoría «${created.name}».`)
      setDialog(null)
      return
    }
    const target = categories?.find((item) => item.id === dialog.categoryId)
    if (!target) return
    const renamed = await withFocusAfter(
      {
        id: target.id,
        type: target.type,
        section: target.archived ? 'archived' : target.type,
        order: [],
        rename: true,
      },
      () =>
        withRowPending(target.id, 'rename', () =>
          rename.mutateAsync({ categoryId: target.id, name }),
        ),
    )
    toast(`Cambiaste el nombre a «${renamed.name}».`)
    setDialog(null)
  }

  function onAction(
    category: Category,
    action: CategoryAction,
    trigger: HTMLButtonElement,
  ) {
    returnFocusRef.current = trigger
    if (action === 'rename')
      return setDialog({ kind: 'rename', categoryId: category.id })
    void runArchiveOrRestore(category, action)
  }

  const target =
    dialog?.kind === 'rename'
      ? categories?.find((item) => item.id === dialog.categoryId)
      : undefined
  const open = canManage ? dialog : null

  const list = (items: Category[]) => (
    <ul className="space-y-3">
      {items.map((category) => (
        <CategoryListItem
          key={category.id}
          category={category}
          canManage={canManage}
          pending={rowPending[category.id] ?? null}
          onAction={(action, trigger) => onAction(category, action, trigger)}
          triggerRef={triggerRefFor(category.id)}
        />
      ))}
    </ul>
  )

  return (
    <>
      <PageHeader
        title={title}
        back={{ to: '/settings', label: '← Ajustes' }}
        description="Clasifican el dinero que entra y sale. Las «Del sistema» las usan los cobros y pagos que registra la app: se pueden renombrar, no archivar."
        titleRef={titleRef}
      />
      {!canManage && (
        <div className="mb-4">
          <ReadOnlyNotice text="Solo un administrador puede cambiar las categorías." />
        </div>
      )}
      {sections === null ? (
        query.isError ? (
          <ErrorState
            message={{
              ...messageForError(query.error, 'category'),
              title: 'No pudimos cargar las categorías.',
            }}
            onRetry={() => void query.refetch()}
            retrying={query.isFetching}
          />
        ) : (
          <section
            aria-label="Cargando las categorías"
            aria-busy="true"
            className="space-y-3"
          >
            {[0, 1, 2, 3].map((item) => (
              <Skeleton key={item} aria-hidden="true" className="h-20 w-full" />
            ))}
          </section>
        )
      ) : (
        <div className="space-y-6">
          {types.map((type) => (
            <section key={type} className="space-y-3">
              <div className="flex flex-wrap items-center justify-between gap-3">
                <h2 className="text-lg font-semibold">
                  {categoryTypeLabels[type].section}
                </h2>
                {canManage && (
                  <Button
                    ref={addButtonRef(type)}
                    type="button"
                    className="h-11"
                    aria-label={`Agregar categoría de ${typeWord(type)}`}
                    onClick={() => {
                      returnFocusRef.current =
                        addButtons.current.get(type) ?? null
                      setDialog({ kind: 'create', type })
                    }}
                  >
                    + Agregar
                  </Button>
                )}
              </div>
              {sections[type].length === 0 ? (
                <p className="text-muted-foreground">
                  {`Todavía no hay categorías de ${typeWord(type)}.`}
                </p>
              ) : (
                list(sections[type])
              )}
            </section>
          ))}
          <ArchivedSection
            label="Ver archivadas"
            count={sections.archived.length}
          >
            {list(sections.archived)}
          </ArchivedSection>
        </div>
      )}

      {categories && open?.kind === 'create' && (
        <CategoryFormDialog
          mode="create"
          type={open.type}
          duplicateCheckList={unconfirmed ? null : categories}
          returnFocusRef={returnFocusRef}
          onClose={() => setDialog(null)}
          onSubmit={submitName}
          onGone={() => setDialog(null)}
        />
      )}
      {categories && target && open?.kind === 'rename' && (
        <CategoryFormDialog
          mode="rename"
          category={target}
          duplicateCheckList={unconfirmed ? null : categories}
          returnFocusRef={returnFocusRef}
          onClose={() => setDialog(null)}
          onSubmit={submitName}
          onGone={(error) => {
            toastError(error)
            setDialog(null)
          }}
        />
      )}
    </>
  )
}

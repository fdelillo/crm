import { useRef, useState } from 'react'
import { zodResolver } from '@hookform/resolvers/zod'
import { useForm } from 'react-hook-form'
import { applyServerFieldErrors, messageForError } from '@/api/errorMessages'
import { isApiError } from '@/api/errors'
import type { Category, CategoryType } from '@/api/types'
import { FormAlert } from '@/components/FormAlert'
import { FormDialog } from '@/components/FormDialog'
import {
  Field,
  FieldDescription,
  FieldError,
  FieldLabel,
} from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { trimSpace } from '@/lib/trimSpace'
import { categoryTypeLabels } from '../labels'
import { categoryFormSchema, type CategoryFormValues } from '../schemas'

export type CategoryFormDialogProps = {
  // BR-F16: the list the repeated name is checked against; null with the list not confirmed.
  duplicateCheckList: readonly Category[] | null
  returnFocusRef: React.RefObject<HTMLElement | null>
  onClose: () => void
  // The page sends it (create or rename) and resolves when the write and its reload ended.
  onSubmit: (name: string) => Promise<void>
  // The server says the category is no longer there (404): the page closes this and explains.
  onGone: (error: unknown) => void
} & (
  | { mode: 'create'; type: CategoryType }
  | { mode: 'rename'; category: Category }
)

// T-002-F302 (002/§14.3 C-04, §13.1, BR-F7, BR-F12, BR-F16): "Nueva categoría de …" and "Renombrar".
export function CategoryFormDialog(props: CategoryFormDialogProps) {
  const { duplicateCheckList, returnFocusRef, onClose, onSubmit, onGone } =
    props
  const type = props.mode === 'create' ? props.type : props.category.type
  const category = props.mode === 'rename' ? props.category : undefined
  const [submitting, setSubmitting] = useState(false)
  const [submitError, setSubmitError] = useState<unknown>(null)
  const submitLock = useRef(false)
  // The check runs when the form is sent, with the list as it is at that moment (BR-F16).
  const form = useForm<CategoryFormValues>({
    resolver: zodResolver(
      categoryFormSchema({ type, exceptId: category?.id, duplicateCheckList }),
    ),
    mode: 'onSubmit',
    reValidateMode: 'onChange',
    defaultValues: { name: category?.name ?? '' },
  })
  const {
    register,
    setError,
    setFocus,
    clearErrors,
    formState: { errors },
  } = form

  async function submit(values: CategoryFormValues) {
    if (submitLock.current) return
    const name = trimSpace(values.name)
    // Nothing changed, nothing is sent.
    if (category && name === category.name) return onClose()
    submitLock.current = true
    setSubmitting(true)
    setSubmitError(null)
    try {
      await onSubmit(name)
    } catch (error) {
      handleError(error)
    } finally {
      submitLock.current = false
      setSubmitting(false)
    }
  }

  function handleError(error: unknown) {
    if (!isApiError(error)) return setSubmitError(error)
    if (error.code === 'unauthenticated' || error.code === 'forbidden') return
    if (error.code === 'not_found') return onGone(error)
    if (error.code === 'name_taken') {
      setError('name', {
        type: 'server',
        message: messageForError(error, 'category').title,
      })
      return setFocus('name')
    }
    if (error.code === 'validation_failed') {
      const unknown = applyServerFieldErrors(
        setError,
        error.fieldErrors,
        ['name'],
        'category',
      )
      if (error.fieldErrors.some((item) => item.field === 'name'))
        setFocus('name')
      if (error.fieldErrors.length > 0 && unknown.length === 0) return
    }
    setSubmitError(error)
  }

  const message = submitError ? messageForError(submitError, 'category') : null
  const nameError = errors.name ? 'category-name-error' : undefined
  const helpId = 'category-name-help'
  return (
    <FormDialog
      open
      onOpenChange={(open) => {
        if (!open) onClose()
      }}
      title={
        props.mode === 'create'
          ? `Nueva categoría de ${categoryTypeLabels[type].one.toLowerCase()}`
          : 'Renombrar categoría'
      }
      submitLabel={
        props.mode === 'create' ? 'Agregar categoría' : 'Guardar nombre'
      }
      pendingLabel={props.mode === 'create' ? 'Agregando…' : 'Guardando…'}
      pending={submitting}
      onSubmit={(event) => void form.handleSubmit(submit)(event)}
      returnFocusRef={returnFocusRef}
    >
      <Field data-invalid={Boolean(errors.name)}>
        <FieldLabel htmlFor="category-name">Nombre</FieldLabel>
        <Input
          id="category-name"
          autoComplete="off"
          className="h-11"
          aria-invalid={Boolean(errors.name)}
          aria-describedby={
            [props.mode === 'create' ? helpId : null, nameError]
              .filter(Boolean)
              .join(' ') || undefined
          }
          {...register('name', { onChange: () => clearErrors('name') })}
        />
        {props.mode === 'create' && (
          <FieldDescription id={helpId}>
            El tipo no se puede cambiar después.
          </FieldDescription>
        )}
        {errors.name && (
          <FieldError id={nameError}>{errors.name.message}</FieldError>
        )}
      </Field>
      {message && (
        <FormAlert
          variant="error"
          title={message.title}
          description={message.description}
          requestId={message.requestId}
        />
      )}
    </FormDialog>
  )
}

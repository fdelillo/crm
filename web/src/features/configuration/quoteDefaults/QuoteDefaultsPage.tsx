import { useState } from 'react'
import { zodResolver } from '@hookform/resolvers/zod'
import { useForm, useWatch } from 'react-hook-form'
import { toast } from 'sonner'
import {
  applyServerFieldErrors,
  fieldMaximum,
  messageForError,
  type UserMessage,
} from '@/api/errorMessages'
import { isApiError } from '@/api/errors'
import { useTerminology } from '@/api/labels'
import type { QuoteDefaults } from '@/api/types'
import { ErrorState } from '@/components/ErrorState'
import { FormAlert } from '@/components/FormAlert'
import { PageHeader } from '@/components/PageHeader'
import { ReadOnlyNotice } from '@/components/ReadOnlyNotice'
import { SubmitButton } from '@/components/SubmitButton'
import {
  Field,
  FieldDescription,
  FieldError,
  FieldLabel,
} from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { Skeleton } from '@/components/ui/skeleton'
import { Textarea } from '@/components/ui/textarea'
import { useCan, useSession } from '@/features/auth/session'
import { countCodePoints } from '@/lib/textLength'
import { trimSpace } from '@/lib/trimSpace'
import { useUnsavedChangesGuard } from '@/lib/unsavedChanges'
import { useDocumentTitle } from '@/lib/useDocumentTitle'
import { LeaveWithoutSavingDialog } from '../catalog/components/LeaveWithoutSavingDialog'
import { useQuoteDefaults, useReplaceQuoteDefaults } from './api'
import {
  quoteDefaultsFields,
  quoteDefaultsFormValues,
  quoteDefaultsSchema,
  toQuoteDefaultsUpdate,
  type QuoteDefaultsFormValues,
} from './schemas'
import { quoteDefaultsTexts } from './texts'

const back = { to: '/settings', label: '← Ajustes' }
const termsMaximum = fieldMaximum('quoteDefaults', 'terms') ?? 2000
const thousands = (value: number) =>
  String(value).replace(/\B(?=(\d{3})+$)/g, '.')
const days = (count: number) => `${count} ${count === 1 ? 'día' : 'días'}`

// T-002-F502 (Historia 6, FR-007, FR-008, P-10, BR-F1, BR-F13, INV-F8, INV-F10, DD-F11, ui.md §14.7): S-19.
// Everyone reads; whoever has settings.manage also changes (hiding the form is only UX).
export function QuoteDefaultsPage() {
  const { data: session } = useSession()
  const canManage = useCan('settings.manage')
  const terminology = useTerminology()
  const defaults = useQuoteDefaults()
  const { title, description } = quoteDefaultsTexts(terminology)
  useDocumentTitle(session ? `${title} · ${session.tenant.name}` : title)
  const header = (
    <PageHeader title={title} description={description} back={back} />
  )

  if (defaults.data)
    return (
      <>
        {header}
        {canManage ? (
          <QuoteDefaultsEditor defaults={defaults.data} />
        ) : (
          <QuoteDefaultsReadOnly defaults={defaults.data} />
        )}
      </>
    )
  return (
    <>
      {header}
      {defaults.isError ? (
        <ErrorState
          message={{
            ...messageForError(defaults.error, 'configuration'),
            title: 'No pudimos cargar las condiciones.',
          }}
          onRetry={() => void defaults.refetch()}
          retrying={defaults.isFetching}
        />
      ) : (
        <section
          aria-label="Cargando las condiciones"
          aria-busy="true"
          className="space-y-4"
        >
          {[0, 1, 2].map((row) => (
            <Skeleton key={row} aria-hidden="true" className="h-11 w-full" />
          ))}
        </section>
      )}
    </>
  )
}

function QuoteDefaultsReadOnly({ defaults }: { defaults: QuoteDefaults }) {
  return (
    <div className="space-y-6">
      <ReadOnlyNotice text="Solo un administrador puede cambiar las condiciones." />
      <p>{`Validez: ${days(defaults.validity_days)}`}</p>
      <section className="space-y-2">
        <h2 className="text-lg font-semibold">Condiciones comerciales</h2>
        {defaults.terms ? (
          <p className="whitespace-pre-line [overflow-wrap:anywhere]">
            {defaults.terms}
          </p>
        ) : (
          <p>Sin condiciones por defecto.</p>
        )}
      </section>
    </div>
  )
}

function QuoteDefaultsEditor({ defaults }: { defaults: QuoteDefaults }) {
  const replace = useReplaceQuoteDefaults()
  const [submitError, setSubmitError] = useState<UserMessage | null>(null)
  const form = useForm<QuoteDefaultsFormValues>({
    resolver: zodResolver(quoteDefaultsSchema()),
    mode: 'onSubmit',
    reValidateMode: 'onChange',
    defaultValues: quoteDefaultsFormValues(defaults),
  })
  const {
    register,
    control,
    handleSubmit,
    reset,
    setError,
    setFocus,
    clearErrors,
    formState: { errors, isDirty, isSubmitting },
  } = form
  const blocker = useUnsavedChangesGuard(isDirty)
  const typedTerms = useWatch({ control, name: 'terms' })

  async function onSubmit(values: QuoteDefaultsFormValues) {
    setSubmitError(null)
    try {
      const saved = await replace.mutateAsync(toQuoteDefaultsUpdate(values))
      reset(quoteDefaultsFormValues(saved))
      toast('Guardamos las condiciones.')
    } catch (error) {
      if (isApiError(error) && error.code === 'validation_failed') {
        const unknown = applyServerFieldErrors(
          setError,
          error.fieldErrors,
          quoteDefaultsFields,
          'quoteDefaults',
        )
        const first = quoteDefaultsFields.find((field) =>
          error.fieldErrors.some((item) => item.field === field),
        )
        if (first) setFocus(first)
        if (error.fieldErrors.length > 0 && unknown.length === 0) return
      }
      // A 401 goes to the login through the global handler (§12.4).
      if (!(isApiError(error) && error.code === 'unauthenticated'))
        setSubmitError(messageForError(error, 'configuration'))
    }
  }

  const daysError = errors.validity_days
    ? 'quote-defaults-days-error'
    : undefined
  const termsError = errors.terms ? 'quote-defaults-terms-error' : undefined
  const typedCount = countCodePoints(trimSpace(typedTerms))
  return (
    <>
      <form
        aria-label="Condiciones por defecto"
        className="space-y-5"
        noValidate
        onSubmit={(event) => void handleSubmit(onSubmit)(event)}
      >
        <Field data-invalid={Boolean(errors.validity_days)}>
          <FieldLabel htmlFor="quote-defaults-days">
            Validez<span className="sr-only"> en días</span>
            <span aria-hidden="true"> *</span>
          </FieldLabel>
          <div className="flex items-center gap-2">
            <Input
              id="quote-defaults-days"
              inputMode="numeric"
              autoComplete="off"
              className="h-11 w-28"
              readOnly={isSubmitting}
              aria-required="true"
              aria-invalid={Boolean(errors.validity_days)}
              aria-describedby={['quote-defaults-days-help', daysError]
                .filter(Boolean)
                .join(' ')}
              {...register('validity_days', {
                onChange: () => clearErrors('validity_days'),
              })}
            />
            <span aria-hidden="true">días</span>
          </div>
          <FieldDescription id="quote-defaults-days-help">
            Entre 1 y 365 días.
          </FieldDescription>
          {errors.validity_days && (
            <FieldError id={daysError}>
              {errors.validity_days.message}
            </FieldError>
          )}
        </Field>
        <Field data-invalid={Boolean(errors.terms)}>
          <FieldLabel htmlFor="quote-defaults-terms">
            Condiciones comerciales
          </FieldLabel>
          {/* No maxlength: it would cut a paste without saying so; the excess is an error on submit. */}
          <Textarea
            id="quote-defaults-terms"
            rows={4}
            readOnly={isSubmitting}
            aria-invalid={Boolean(errors.terms)}
            aria-describedby={['quote-defaults-terms-help', termsError]
              .filter(Boolean)
              .join(' ')}
            {...register('terms', { onChange: () => clearErrors('terms') })}
          />
          <FieldDescription id="quote-defaults-terms-help">
            {`Texto libre, hasta ${thousands(termsMaximum)} caracteres. ${thousands(typedCount)} de ${thousands(termsMaximum)}.`}
          </FieldDescription>
          {errors.terms && (
            <FieldError id={termsError}>{errors.terms.message}</FieldError>
          )}
        </Field>
        {submitError && (
          <FormAlert
            variant="error"
            title={submitError.title}
            description={submitError.description}
            requestId={submitError.requestId}
            action={
              submitError.retryable
                ? {
                    label: 'Reintentar',
                    onClick: () => void handleSubmit(onSubmit)(),
                    disabled: isSubmitting,
                  }
                : undefined
            }
          />
        )}
        <SubmitButton
          pending={isSubmitting}
          pendingLabel="Guardando…"
          className="h-11"
        >
          Guardar condiciones
        </SubmitButton>
      </form>
      <LeaveWithoutSavingDialog blocker={blocker} />
    </>
  )
}

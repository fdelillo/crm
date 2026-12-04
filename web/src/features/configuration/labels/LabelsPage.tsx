import { useState } from 'react'
import { zodResolver } from '@hookform/resolvers/zod'
import { FormProvider, useForm, useWatch } from 'react-hook-form'
import { toast } from 'sonner'
import {
  applyServerFieldErrors,
  messageForError,
  type UserMessage,
} from '@/api/errorMessages'
import { isApiError } from '@/api/errors'
import { useLabels } from '@/api/labels'
import type { GrammaticalGender, Labels } from '@/api/types'
import { ErrorState } from '@/components/ErrorState'
import { FormAlert } from '@/components/FormAlert'
import { PageHeader } from '@/components/PageHeader'
import { ReadOnlyNotice } from '@/components/ReadOnlyNotice'
import { SubmitButton } from '@/components/SubmitButton'
import { Skeleton } from '@/components/ui/skeleton'
import { useCan, useSession } from '@/features/auth/session'
import { useUnsavedChangesGuard } from '@/lib/unsavedChanges'
import { useDocumentTitle } from '@/lib/useDocumentTitle'
import { LeaveWithoutSavingDialog } from '../catalog/components/LeaveWithoutSavingDialog'
import { useReplaceLabels } from './api'
import { EntityLabelFieldset } from './components/EntityLabelFieldset'
import { labelPreview } from './preview'
import { labelFields, labelsSchema, toLabelsUpdate } from './schemas'

const title = 'Nombres personalizados'
const description =
  'Cómo llama tu empresa a lo que hace. Los usamos en toda la app. Escribilos como van al principio de una frase («Obra»); en medio de una frase los mostramos en minúscula, salvo siglas («OT»).'
const alreadyLoaded =
  'Los nombres de etapas y categorías que ya tenés (por ejemplo «Cobros de clientes») no cambian: si querés, renombralos en su pantalla.'
const back = { to: '/settings', label: '← Ajustes' }

// The concepts are named here and only here (INV-F1 excludes this file): they are what is being renamed.
const concepts = [
  {
    entity: 'project',
    legend: 'Proyecto',
    help: 'Trabajo que hacés para un cliente.',
  },
  {
    entity: 'customer',
    legend: 'Cliente',
    help: 'Persona o empresa a la que le vendés.',
  },
  {
    entity: 'quote',
    legend: 'Presupuesto',
    help: 'Propuesta de precio que le hacés a un cliente.',
  },
] as const

const genderNames: Record<GrammaticalGender, string> = {
  feminine: 'femenino',
  masculine: 'masculino',
}

// T-002-F502 (Historia 2, FR-002, FR-008, P-F4, BR-F1, BR-F11, BR-F13, INV-F8, DD-F11, ui.md §14.6, §15.3):
// S-18. Everyone reads; whoever has settings.manage also changes (hiding the form is only UX).
export function LabelsPage() {
  const { data: session } = useSession()
  const canManage = useCan('settings.manage')
  const labels = useLabels()
  useDocumentTitle(session ? `${title} · ${session.tenant.name}` : title)

  if (labels.data)
    return canManage ? (
      <LabelsEditor labels={labels.data} />
    ) : (
      <LabelsReadOnly labels={labels.data} />
    )
  return (
    <>
      <PageHeader title={title} description={description} back={back} />
      {labels.isError ? (
        <ErrorState
          message={{
            ...messageForError(labels.error, 'configuration'),
            title: 'No pudimos cargar los nombres personalizados.',
          }}
          onRetry={() => void labels.refetch()}
          retrying={labels.isFetching}
        />
      ) : (
        <section
          aria-label="Cargando los nombres"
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

function LabelsReadOnly({ labels }: { labels: Labels }) {
  return (
    <>
      <PageHeader title={title} description={description} back={back} />
      <div className="space-y-6">
        <ReadOnlyNotice text="Solo un administrador puede cambiar los nombres personalizados." />
        <dl className="space-y-3">
          {concepts.map(({ entity, legend }) => {
            const { singular, plural, gender } = labels[entity]
            return (
              <div key={entity}>
                <dt className="font-semibold after:content-[':']">{legend}</dt>
                <dd>{`${singular} / ${plural}, ${genderNames[gender]}`}</dd>
              </div>
            )
          })}
        </dl>
      </div>
    </>
  )
}

function LabelsEditor({ labels }: { labels: Labels }) {
  const replace = useReplaceLabels()
  const [submitError, setSubmitError] = useState<UserMessage | null>(null)
  const form = useForm<Labels>({
    resolver: zodResolver(labelsSchema()),
    mode: 'onSubmit',
    reValidateMode: 'onChange',
    defaultValues: labels,
  })
  const {
    control,
    handleSubmit,
    reset,
    setError,
    setFocus,
    formState: { isDirty, isSubmitting },
  } = form
  const blocker = useUnsavedChangesGuard(isDirty)
  const values = useWatch({ control })

  async function onSubmit(typed: Labels) {
    setSubmitError(null)
    try {
      const saved = await replace.mutateAsync(toLabelsUpdate(typed))
      reset(saved)
      toast('Guardamos los nombres.')
    } catch (error) {
      if (isApiError(error) && error.code === 'validation_failed') {
        const unknown = applyServerFieldErrors(
          setError,
          error.fieldErrors,
          labelFields,
          'labels',
        )
        const first = labelFields.find((field) =>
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

  return (
    <>
      <PageHeader title={title} description={description} back={back} />
      <p className="mb-6 text-muted-foreground">{alreadyLoaded}</p>
      <FormProvider {...form}>
        <form
          aria-label={title}
          className="space-y-8"
          noValidate
          onSubmit={(event) => void handleSubmit(onSubmit)(event)}
        >
          {concepts.map(({ entity, legend, help }) => (
            <EntityLabelFieldset
              key={entity}
              entity={entity}
              legend={legend}
              help={help}
              preview={labelPreview(entity, {
                singular: values[entity]?.singular ?? '',
                plural: values[entity]?.plural ?? '',
                gender: values[entity]?.gender ?? labels[entity].gender,
              })}
            />
          ))}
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
            Guardar nombres
          </SubmitButton>
        </form>
      </FormProvider>
      <LeaveWithoutSavingDialog blocker={blocker} />
    </>
  )
}

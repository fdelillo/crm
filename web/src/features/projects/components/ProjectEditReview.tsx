import { FormAlert } from '@/components/FormAlert'
import { Button } from '@/components/ui/button'
import type { FieldComparison } from '../schemas'

// T-004-F202 (004/§11.4, INV-F16): the record changed while it was being edited. Nothing is merged
// or sent by looking: the person compares, then chooses what to do with their draft.
export function ProjectEditReview({
  dirty,
  comparing,
  comparison,
  onCompare,
  onKeepEditing,
  onDiscard,
}: {
  dirty: boolean
  comparing: boolean
  comparison: readonly FieldComparison[]
  onCompare: () => void
  onKeepEditing: () => void
  onDiscard: () => void
}) {
  return (
    <section aria-label="Datos nuevos" className="space-y-3">
      <FormAlert
        variant="warning"
        title="Hay datos nuevos para revisar."
        description="Lo guardado cambió desde que abriste esta pantalla. Tus cambios no se mezclaron con lo guardado."
      />
      {comparing && (
        <div
          role="group"
          aria-label="Comparación"
          className="min-w-0 space-y-3 rounded-lg border p-4"
        >
          {comparison.length === 0 ? (
            <p>Tu borrador coincide con lo guardado.</p>
          ) : (
            <dl className="space-y-3">
              {comparison.map((row) => (
                <div
                  key={row.field}
                  className="min-w-0 [overflow-wrap:anywhere]"
                >
                  <dt className="font-medium">{row.label}</dt>
                  <dd>Guardado: {row.saved}</dd>
                  <dd>Tu cambio: {row.mine}</dd>
                </div>
              ))}
            </dl>
          )}
          <p className="text-sm text-muted-foreground">
            Si seguís editando, se guarda lo que ves en el formulario.
          </p>
        </div>
      )}
      <div className="flex flex-wrap gap-2">
        {dirty && !comparing && (
          <Button
            type="button"
            variant="outline"
            className="min-h-11"
            onClick={onCompare}
          >
            Comparar
          </Button>
        )}
        {dirty && (
          <Button
            type="button"
            variant="outline"
            className="min-h-11"
            onClick={onKeepEditing}
          >
            Volver a editar
          </Button>
        )}
        <Button
          type="button"
          className="h-auto min-h-11 min-w-0 max-w-full whitespace-normal [overflow-wrap:anywhere]"
          onClick={onDiscard}
        >
          {dirty
            ? 'Descartar mis cambios y usar lo guardado'
            : 'Usar lo guardado'}
        </Button>
      </div>
    </section>
  )
}

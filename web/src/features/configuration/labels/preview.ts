import type { Labels } from '@/api/types'
import {
  byGender,
  DEFAULT_LABELS,
  terminologyFrom,
  type TermEntity,
} from '@/lib/terminology'
import { trimSpace } from '@/lib/trimSpace'

const capitalized = (text: string) =>
  text.charAt(0).toUpperCase() + text.slice(1)

// T-002-F502 (002/ui.md §14.6, §9): the "Así se va a ver" line of a name, with the grammar of
// terminologyFrom and not one of its own. It reads the form's values, so spaces around them are ignored.
export function labelPreview(
  entity: TermEntity,
  label: Labels[TermEntity],
): string {
  const typed = {
    singular: trimSpace(label.singular),
    plural: trimSpace(label.plural),
    gender: label.gender,
  }
  const term = terminologyFrom({ ...DEFAULT_LABELS, [entity]: typed })[entity]
  const fresh = `${byGender(term.gender, { masculine: 'Nuevo', feminine: 'Nueva' })} ${term.lower.singular}`
  const plural = `${capitalized(term.article.theP)} ${term.lower.plural}`
  const phrase = {
    project: `${plural} ${byGender(term.gender, { masculine: 'cerrados', feminine: 'cerradas' })}`,
    customer: `${term.plural} con saldo`,
    quote: `${plural} ${byGender(term.gender, { masculine: 'vencidos', feminine: 'vencidas' })}`,
  }[entity]
  return `Así se va a ver: «${fresh}», «${phrase}».`
}

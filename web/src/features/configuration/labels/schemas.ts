import { z } from 'zod'
import { fieldErrorMessage, fieldMaximum } from '@/api/errorMessages'
import type { GrammaticalGender, Labels } from '@/api/types'
import { countCodePoints } from '@/lib/textLength'
import { trimSpace } from '@/lib/trimSpace'

// T-002-F501 (002/INV-F10, DD-F3, ui.md §14.6): the names form. Required is judged with trimSpace (the
// trim of the server, never .trim()) and the length counts code points, so an emoji counts 1.
// The length is measured on the trimmed name, as in the stage, category and catalog schemas: the PUT
// sends that same trimmed value (T-002-F502, toLabelsUpdate), so it matches the server, which counts
// the received value before trimming.
const genders: readonly GrammaticalGender[] = ['masculine', 'feminine']
const entities = ['project', 'customer', 'quote'] as const

export function labelsSchema(): z.ZodType<Labels, Labels> {
  const entity = z.object({
    singular: z.string(),
    plural: z.string(),
    gender: z.enum(genders),
  })
  return z
    .object({ project: entity, customer: entity, quote: entity })
    .superRefine((values, context) => {
      for (const key of entities)
        for (const field of ['singular', 'plural'] as const) {
          const name = trimSpace(values[key][field])
          const path = `${key}.${field}`
          const message =
            name === ''
              ? fieldErrorMessage(path, 'required', 'labels')
              : countCodePoints(name) >
                  (fieldMaximum('labels', field) ?? Infinity)
                ? fieldErrorMessage(path, 'too_long', 'labels')
                : null
          if (message)
            context.addIssue({ code: 'custom', path: [key, field], message })
        }
    }) as unknown as z.ZodType<Labels, Labels>
}

export function toLabelsUpdate(values: Labels): Labels {
  return values
}

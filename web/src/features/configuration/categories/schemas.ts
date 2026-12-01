import { z } from 'zod'
import { fieldErrorMessage } from '@/api/errorMessages'
import type { Category, CategoryType } from '@/api/types'
import { countCodePoints } from '@/lib/textLength'
import { trimSpace } from '@/lib/trimSpace'
import { isDuplicateActiveName } from './rules'

// T-002-F302 (002/§14.3 C-04, §17.1, INV-F10): the only field of a category is its name.
export interface CategoryFormValues {
  name: string
}

export interface CategorySchemaContext {
  type: CategoryType
  // The category being renamed: it does not collide with itself.
  exceptId?: string
  // BR-F16: the list the repeated name is checked against; null when no read confirmed it. The server
  // decides then (409 name_taken).
  duplicateCheckList: readonly Category[] | null
}

// The name is counted trimmed with trimSpace, the trim of the server (never .trim()).
export function categoryFormSchema({
  type,
  exceptId,
  duplicateCheckList,
}: CategorySchemaContext) {
  return z.object({
    name: z.string().superRefine((value, context) => {
      const name = trimSpace(value)
      const message =
        name === ''
          ? fieldErrorMessage('name', 'required', 'category')
          : countCodePoints(name) > 60
            ? fieldErrorMessage('name', 'too_long', 'category')
            : duplicateCheckList &&
                isDuplicateActiveName(duplicateCheckList, name, type, exceptId)
              ? 'Ya hay otra categoría activa del mismo tipo con ese nombre.'
              : null
      if (message) context.addIssue({ code: 'custom', message })
    }),
  }) satisfies z.ZodType<CategoryFormValues>
}

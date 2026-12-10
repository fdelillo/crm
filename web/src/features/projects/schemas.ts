import { z } from 'zod'
import { fieldErrorMessage, fieldMaximum } from '@/api/errorMessages'
import type { Currency, ProjectCreate } from '@/api/types'
import { countCodePoints } from '@/lib/textLength'
import { trimSpace } from '@/lib/trimSpace'

// T-004-F103 (004/§17, INV-F5): form values follow the contract field names, so a server error for a
// field lands on its input. Text stays text; the payload builder is the only place that converts.
export interface ProjectFormValues {
  name: string
  customer_id: string
  currency: Currency
  address: string
  estimated_delivery_date: string
  description: string
  currency_change_reason: string
}

const currencies = ['ARS', 'USD'] as const

export function projectFormValues(baseCurrency: Currency): ProjectFormValues {
  return {
    name: '',
    customer_id: '',
    currency: baseCurrency,
    address: '',
    estimated_delivery_date: '',
    description: '',
    currency_change_reason: '',
  }
}

const tooLong = (field: string) =>
  fieldErrorMessage(field, 'too_long', 'project')
const datePattern = /^(\d{4})-(\d{2})-(\d{2})$/u

// A calendar day is valid when building it does not roll over into another month.
function isCalendarDay(value: string): boolean {
  const match = datePattern.exec(value)
  if (!match) return false
  const [year, month, day] = [
    Number(match[1]),
    Number(match[2]),
    Number(match[3]),
  ]
  const date = new Date(Date.UTC(year, month - 1, day))
  return (
    date.getUTCFullYear() === year &&
    date.getUTCMonth() === month - 1 &&
    date.getUTCDate() === day
  )
}

export function projectFormSchema(
  messages: { customerRequired?: string } = {},
): z.ZodType<ProjectFormValues, ProjectFormValues> {
  return z
    .object({
      name: z.string(),
      customer_id: z.string(),
      currency: z.enum(currencies),
      address: z.string(),
      estimated_delivery_date: z.string(),
      description: z.string(),
      currency_change_reason: z.string(),
    })
    .superRefine((values, context) => {
      const add = (path: string, message: string) =>
        context.addIssue({ code: 'custom', path: [path], message })
      const name = trimSpace(values.name)
      if (!name) add('name', fieldErrorMessage('name', 'required', 'project'))
      else if (
        countCodePoints(name) > (fieldMaximum('project', 'name') ?? Infinity)
      )
        add('name', tooLong('name'))
      if (!values.customer_id)
        add(
          'customer_id',
          messages.customerRequired ??
            fieldErrorMessage('customer_id', 'required', 'project'),
        )
      for (const field of ['address', 'description'] as const) {
        const max = fieldMaximum('project', field) ?? Infinity
        if (countCodePoints(trimSpace(values[field])) > max)
          add(field, tooLong(field))
      }
      const date = values.estimated_delivery_date
      if (date !== '' && !isCalendarDay(date))
        add(
          'estimated_delivery_date',
          fieldErrorMessage(
            'estimated_delivery_date',
            'invalid_format',
            'project',
          ),
        )
      // The server rejects a NUL byte in any text; saying so here saves the round trip.
      for (const field of ['name', 'address', 'description'] as const)
        if (values[field].includes('\0'))
          add(field, fieldErrorMessage(field, 'invalid_value', 'project'))
    }) satisfies z.ZodType<ProjectFormValues, ProjectFormValues>
}

const optionalText = (value: string) => trimSpace(value) || null

export function toProjectCreate(
  values: ProjectFormValues,
  requestId: string,
): ProjectCreate {
  return {
    request_id: requestId,
    name: trimSpace(values.name),
    customer_id: values.customer_id,
    currency: values.currency,
    address: optionalText(values.address),
    estimated_delivery_date: values.estimated_delivery_date || null,
    description: optionalText(values.description),
  }
}

import { z } from 'zod'
import { fieldErrorMessage, fieldMaximum } from '@/api/errorMessages'
import type {
  Currency,
  Project,
  ProjectCreate,
  ProjectUpdate,
} from '@/api/types'
import { formatCalendarDate } from '@/lib/format'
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

/** The saved values of a project, as the edit form shows them. */
export function projectFormValuesFrom(project: Project): ProjectFormValues {
  return {
    name: project.name,
    customer_id: project.customer.id,
    currency: project.currency,
    address: project.address ?? '',
    estimated_delivery_date: project.estimated_delivery_date ?? '',
    description: project.description ?? '',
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
  messages: {
    customerRequired?: string
    // The company's own word for the project in "Escribí el nombre {del proyecto}." (004/ui.md §3.1).
    nameRequired?: string
    // Editing: the currency the project has today. Another one needs a reason (004/BR-F12).
    savedCurrency?: Currency
  } = {},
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
      if (!name)
        add(
          'name',
          messages.nameRequired ??
            fieldErrorMessage('name', 'required', 'project'),
        )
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
      if (
        messages.savedCurrency &&
        values.currency !== messages.savedCurrency
      ) {
        const reason = trimSpace(values.currency_change_reason)
        if (!reason)
          add(
            'currency_change_reason',
            fieldErrorMessage('currency_change_reason', 'required', 'project'),
          )
        else if (
          countCodePoints(reason) >
          (fieldMaximum('project', 'currency_change_reason') ?? Infinity)
        )
          add('currency_change_reason', tooLong('currency_change_reason'))
      }
      // The server rejects a NUL byte in any text; saying so here saves the round trip.
      for (const field of [
        'name',
        'address',
        'description',
        'currency_change_reason',
      ] as const)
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

/**
 * T-004-F202 (004/§17, BR-F12): the PATCH carries only what differs from the saved project. Absent
 * keeps, `null` clears an optional field, and the reason travels only with an effective currency change.
 */
export function projectChanges(
  base: Project,
  values: ProjectFormValues,
): Omit<ProjectUpdate, 'expected_revision'> {
  const name = trimSpace(values.name)
  const address = optionalText(values.address)
  const description = optionalText(values.description)
  const delivery = values.estimated_delivery_date || null
  const currencyChanged = values.currency !== base.currency
  return {
    ...(name !== base.name ? { name } : {}),
    ...(values.customer_id !== base.customer.id
      ? { customer_id: values.customer_id }
      : {}),
    ...(currencyChanged
      ? {
          currency: values.currency,
          currency_change_reason: trimSpace(values.currency_change_reason),
        }
      : {}),
    ...(address !== base.address ? { address } : {}),
    ...(delivery !== base.estimated_delivery_date
      ? { estimated_delivery_date: delivery }
      : {}),
    ...(description !== base.description ? { description } : {}),
  }
}

export interface FieldComparison {
  field:
    'name' | 'customer' | 'currency' | 'address' | 'delivery' | 'description'
  label: string
  saved: string
  mine: string
}

/** The fields where the draft differs from the record as it is saved now, in words, for review. */
export function compareWithSaved(
  saved: Project,
  values: ProjectFormValues,
  customerName: string,
  labels: { customer: string; nameLabel: string },
): FieldComparison[] {
  const rows: FieldComparison[] = [
    {
      field: 'name',
      label: labels.nameLabel,
      saved: saved.name,
      mine: trimSpace(values.name),
    },
    {
      field: 'customer',
      label: labels.customer,
      saved: saved.customer.name,
      mine:
        values.customer_id === saved.customer.id
          ? saved.customer.name
          : customerName,
    },
    {
      field: 'currency',
      label: 'Moneda',
      saved: saved.currency,
      mine: values.currency,
    },
    {
      field: 'delivery',
      label: 'Entrega estimada',
      saved: saved.estimated_delivery_date
        ? formatCalendarDate(saved.estimated_delivery_date)
        : 'Sin fecha de entrega',
      mine: values.estimated_delivery_date
        ? formatCalendarDate(values.estimated_delivery_date)
        : 'Sin fecha de entrega',
    },
    {
      field: 'address',
      label: 'Dirección',
      saved: saved.address ?? 'Sin dirección',
      mine: optionalText(values.address) ?? 'Sin dirección',
    },
    {
      field: 'description',
      label: 'Descripción',
      saved: saved.description ?? 'Sin descripción',
      mine: optionalText(values.description) ?? 'Sin descripción',
    },
  ]
  return rows.filter((row) => row.saved !== row.mine)
}

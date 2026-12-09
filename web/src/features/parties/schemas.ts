import { z } from 'zod'

import { fieldErrorMessage, fieldMaximum } from '@/api/errorMessages'
import type {
  Currency,
  Party,
  PartyCreate,
  PartyKind,
  PartyRole,
  PartyUpdate,
  PayPeriod,
  PossibleDuplicatesQuery,
  ReferencePay,
} from '@/api/types'
import { formatMoneyInput, parseMoneyInput } from '@/lib/money'
import { amountFormatMessage } from '@/lib/amountFormatMessage'
import { countCodePoints } from '@/lib/textLength'
import { trimSpace } from '@/lib/trimSpace'

import { MAX_PHONES, phoneExactForm, phoneNumberProblem } from './phones'
import { taxIdDigits, taxIdProblem } from './taxId'

// T-003-F201 (003/BR-F3, BR-F18–F20, INV-F5, INV-F6, NFR-F7, DD-F15): form values
// follow contract field paths so server validation errors map directly to inputs.
export interface ReferencePayFormValues {
  amount: { amount_cents: string; currency: Currency }
  period: PayPeriod | ''
}

export interface PartyFormValues {
  name: string
  kind: PartyKind
  tax_id: string
  email: string
  address: string
  notes: string
  phones: Array<{ number: string; label: string }>
  roles: PartyRole[]
  employee_reference_pay: ReferencePayFormValues
}

export interface PartyPayload<T> {
  body: T
  phoneRows: readonly number[]
}

const partyRoles: readonly PartyRole[] = [
  'customer',
  'supplier',
  'employee',
  'partner',
]
const partyKinds: readonly PartyKind[] = ['person', 'company']
const currencies: readonly Currency[] = ['ARS', 'USD']
const payPeriods: readonly PayPeriod[] = [
  'hour',
  'day',
  'week',
  'fortnight',
  'month',
]

const requiredMessage = (field: string) =>
  fieldErrorMessage(field, 'required', 'party')
const tooLongMessage = (field: string) =>
  fieldErrorMessage(field, 'too_long', 'party')

type PhoneRows = {
  phones: Array<{ number: string; label: string | null }>
  phoneRows: number[]
}

// The schema, payload builders and duplicate check share this row preparation so filtering a
// blank row never loses the request-to-form index mapping (003/INV-F6, DD-F15).
function preparePhoneRows(values: PartyFormValues['phones']): PhoneRows {
  const phones: PhoneRows['phones'] = []
  const formRowIndexes: number[] = []
  values.forEach((row, index) => {
    const number = trimSpace(row.number)
    const label = trimSpace(row.label)
    if (!number && !label) return
    phones.push({ number, label: label || null })
    formRowIndexes.push(index)
  })
  return { phones, phoneRows: formRowIndexes }
}

function optionalText(value: string): string | null {
  return trimSpace(value) || null
}

function referencePayOf(values: ReferencePayFormValues): ReferencePay | null {
  const parsed = parseMoneyInput(values.amount.amount_cents)
  if (!parsed.ok) return null
  if (!payPeriods.includes(values.period as PayPeriod)) return null
  return {
    amount: {
      amount_cents: parsed.amountCents,
      currency: values.amount.currency,
    },
    period: values.period as PayPeriod,
  }
}

export function referencePaySchema(): z.ZodType<
  ReferencePayFormValues,
  ReferencePayFormValues
> {
  return z
    .object({
      amount: z.object({
        amount_cents: z.string(),
        currency: z.enum(currencies),
      }),
      period: z.union([z.enum(payPeriods), z.literal('')]),
    })
    .superRefine((values, context) => {
      const amount = parseMoneyInput(values.amount.amount_cents)
      if (!amount.ok && amount.reason !== 'empty') {
        context.addIssue({
          code: 'custom',
          path: ['amount', 'amount_cents'],
          message:
            amount.reason === 'too_large'
              ? fieldErrorMessage(
                  'employee_reference_pay.amount.amount_cents',
                  'invalid_value',
                  'referencePay',
                )
              : amountFormatMessage,
        })
      }
      if (amount.ok && values.period === '') {
        context.addIssue({
          code: 'custom',
          path: ['period'],
          message: fieldErrorMessage(
            'employee_reference_pay.period',
            'required',
            'referencePay',
          ),
        })
      }
    }) satisfies z.ZodType<ReferencePayFormValues, ReferencePayFormValues>
}

export function toReferencePay(
  values: ReferencePayFormValues,
): ReferencePay | null {
  return referencePayOf(values)
}

export function partyFormSchema(ctx: {
  mode: 'create' | 'edit'
  manageableRoles: readonly PartyRole[]
}): z.ZodType<PartyFormValues, PartyFormValues> {
  return z
    .object({
      name: z.string(),
      kind: z.enum(partyKinds),
      tax_id: z.string(),
      email: z.string(),
      address: z.string(),
      notes: z.string(),
      phones: z.array(z.object({ number: z.string(), label: z.string() })),
      roles: z.array(z.enum(partyRoles)),
      employee_reference_pay: z.object({
        amount: z.object({
          amount_cents: z.string(),
          currency: z.enum(currencies),
        }),
        period: z.union([z.enum(payPeriods), z.literal('')]),
      }),
    })
    .superRefine((values, context) => {
      const add = (path: (string | number)[], message: string) =>
        context.addIssue({ code: 'custom', path, message })

      const name = trimSpace(values.name)
      if (!name) add(['name'], requiredMessage('name'))
      else if (
        countCodePoints(name) > (fieldMaximum('party', 'name') ?? Infinity)
      )
        add(['name'], tooLongMessage('name'))
      else if (values.name.includes('\0'))
        add(['name'], fieldErrorMessage('name', 'invalid_value', 'party'))

      const email = trimSpace(values.email)
      if (countCodePoints(email) > (fieldMaximum('party', 'email') ?? Infinity))
        add(['email'], tooLongMessage('email'))
      else if (
        values.email.includes('\0') ||
        (email !== '' && !z.email().safeParse(email).success)
      )
        add(['email'], fieldErrorMessage('email', 'invalid_format', 'party'))

      const taxError = trimSpace(values.tax_id)
        ? taxIdProblem(values.tax_id)
        : null
      if (taxError)
        add(['tax_id'], fieldErrorMessage('tax_id', taxError, 'party'))

      for (const [field, value] of [
        ['address', values.address],
        ['notes', values.notes],
      ] as const) {
        const max = fieldMaximum('party', field) ?? Infinity
        if (countCodePoints(trimSpace(value)) > max)
          add([field], tooLongMessage(field))
        else if (value.includes('\0'))
          add([field], fieldErrorMessage(field, 'invalid_value', 'party'))
      }

      const preparedPhones = preparePhoneRows(values.phones)
      if (values.phones.length > MAX_PHONES)
        add(['phones'], fieldErrorMessage('phones', 'too_long', 'party'))
      const seen = new Set<string>()
      preparedPhones.phones.forEach(({ number, label }, phoneIndex) => {
        const rowIndex = preparedPhones.phoneRows[phoneIndex]
        if (rowIndex === undefined) return
        if (!number) {
          if (email || preparedPhones.phones.some((phone) => phone.number))
            add(
              ['phones', rowIndex, 'number'],
              fieldErrorMessage('phones.0.number', 'required', 'party'),
            )
        } else {
          const problem = phoneNumberProblem(number)
          if (problem)
            add(
              ['phones', rowIndex, 'number'],
              fieldErrorMessage('phones.0.number', problem, 'party'),
            )
          else {
            const exact = phoneExactForm(number)
            if (exact && seen.has(exact))
              add(
                ['phones', rowIndex, 'number'],
                fieldErrorMessage('phones.0.number', 'invalid_value', 'party'),
              )
            if (exact) seen.add(exact)
          }
        }
        if (
          countCodePoints(label ?? '') >
          (fieldMaximum('party', 'phones.label') ?? Infinity)
        )
          add(
            ['phones', rowIndex, 'label'],
            fieldErrorMessage('phones.0.label', 'too_long', 'party'),
          )
        else if ((label ?? '').includes('\0'))
          add(
            ['phones', rowIndex, 'label'],
            fieldErrorMessage('phones.0.label', 'invalid_value', 'party'),
          )
      })

      if (!preparedPhones.phones.some((phone) => phone.number) && !email)
        add(
          ['phones', 0, 'number'],
          fieldErrorMessage('phones', 'required', 'party'),
        )

      if (ctx.mode === 'create') {
        if (values.roles.length === 0)
          add(['roles'], fieldErrorMessage('roles', 'required', 'party'))
        const selected = new Set<PartyRole>()
        values.roles.forEach((role, index) => {
          if (!ctx.manageableRoles.includes(role) || selected.has(role))
            add(
              ['roles', index],
              fieldErrorMessage('roles', 'invalid_value', 'party'),
            )
          selected.add(role)
        })
        if (values.roles.includes('employee')) {
          const reference = referencePaySchema().safeParse(
            values.employee_reference_pay,
          )
          if (!reference.success)
            reference.error.issues.forEach((entry) =>
              context.addIssue({
                code: 'custom',
                path: ['employee_reference_pay', ...entry.path],
                message: entry.message,
              }),
            )
        }
      }
    }) satisfies z.ZodType<PartyFormValues, PartyFormValues>
}

export function toPartyCreate(
  values: PartyFormValues,
): PartyPayload<PartyCreate> {
  const prepared = preparePhoneRows(values.phones)
  const roles = partyRoles.filter((role) => values.roles.includes(role))
  const employeeReferencePay = roles.includes('employee')
    ? referencePayOf(values.employee_reference_pay)
    : undefined
  const body: PartyCreate = {
    name: trimSpace(values.name),
    kind: values.kind,
    tax_id: optionalText(values.tax_id) ? taxIdDigits(values.tax_id) : null,
    phones: prepared.phones,
    email: optionalText(values.email),
    address: optionalText(values.address),
    notes: optionalText(values.notes),
    roles,
    ...(roles.includes('employee')
      ? { employee_reference_pay: employeeReferencePay ?? null }
      : {}),
  }
  return { body, phoneRows: prepared.phoneRows }
}

function samePhones(base: Party['phones'], next: PhoneRows['phones']): boolean {
  return (
    base.length === next.length &&
    base.every(
      (phone, index) =>
        phone.number === next[index]?.number &&
        phone.label === next[index]?.label,
    )
  )
}

export function partyChanges(
  base: Party,
  values: PartyFormValues,
): PartyPayload<PartyUpdate | Record<string, never>> {
  const prepared = preparePhoneRows(values.phones)
  const body: PartyUpdate = {}
  const name = trimSpace(values.name)
  if (name !== base.name) body.name = name
  if (values.kind !== base.kind) body.kind = values.kind

  const taxId = optionalText(values.tax_id) ? taxIdDigits(values.tax_id) : null
  if (taxId !== base.tax_id) body.tax_id = taxId
  const email = optionalText(values.email)?.toLowerCase() ?? null
  if (email !== base.email) body.email = email
  const address = optionalText(values.address)
  if (address !== base.address) body.address = address
  const notes = optionalText(values.notes)
  if (notes !== base.notes) body.notes = notes
  if (!samePhones(base.phones, prepared.phones)) body.phones = prepared.phones
  return { body, phoneRows: body.phones ? prepared.phoneRows : [] }
}

function comparableEmail(raw: string): string | null {
  const email = trimSpace(raw).toLowerCase()
  return email && z.email().safeParse(email).success ? email : null
}

function comparableTaxId(raw: string): string | null {
  return raw && taxIdProblem(raw) === null ? taxIdDigits(raw) : null
}

export function duplicateProbe(
  values: Pick<PartyFormValues, 'phones' | 'email' | 'tax_id'>,
  base: Party | null,
): PossibleDuplicatesQuery | null {
  const prepared = preparePhoneRows(values.phones)
  const basePhones = new Set(
    base?.phones.map((phone) => phoneExactForm(phone.number)) ?? [],
  )
  const phones = [
    ...new Set(
      prepared.phones
        .map(({ number }) => phoneExactForm(number))
        .filter(
          (phone): phone is string =>
            phone !== null && (!base || !basePhones.has(phone)),
        ),
    ),
  ]
  const email = comparableEmail(values.email)
  const baseEmail = base?.email?.toLowerCase() ?? null
  const taxId = comparableTaxId(values.tax_id)
  const baseTaxId = base?.tax_id ?? null
  const query: PossibleDuplicatesQuery = {}
  if (phones.length) query.phones = phones
  if (email && (!base || email !== baseEmail)) query.email = email
  if (taxId && (!base || taxId !== baseTaxId)) query.tax_id = taxId
  if (!Object.keys(query).length) return null
  if (base) query.exclude_party_id = base.id
  return query
}

export function partyFormValues(
  party: Party | null,
  preset: {
    role: PartyRole | null
    baseCurrency: Currency
    prefill?: { name?: string; phone?: string }
  },
): PartyFormValues {
  const employeePay = party?.roles.find(
    (role) => role.role === 'employee',
  )?.reference_pay
  return {
    name: party?.name ?? preset.prefill?.name ?? '',
    kind: party?.kind ?? 'person',
    tax_id: party?.tax_id ?? '',
    email: party?.email ?? '',
    address: party?.address ?? '',
    notes: party?.notes ?? '',
    phones: party?.phones.length
      ? party.phones.map((phone) => ({
          number: phone.number,
          label: phone.label ?? '',
        }))
      : [{ number: preset.prefill?.phone ?? '', label: '' }],
    roles: party ? [] : preset.role ? [preset.role] : [],
    employee_reference_pay: {
      amount: {
        amount_cents: employeePay
          ? formatMoneyInput(employeePay.amount.amount_cents)
          : '',
        currency: employeePay?.amount.currency ?? preset.baseCurrency,
      },
      period: employeePay?.period ?? '',
    },
  }
}

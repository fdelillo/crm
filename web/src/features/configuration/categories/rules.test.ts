import { describe, expect, it } from 'vitest'

import type { Category, CategoryType } from '@/api/types'

import { categoryTypeLabels } from './labels'
import {
  categoryActions,
  categorySections,
  isDuplicateActiveName,
} from './rules'

// T-002-F301 (002/BR-F6, BR-F7, INV-F7, DD-F7): pure rules of the categories screen.
let nextId = 0
function category(overrides: Partial<Category> = {}): Category {
  nextId += 1
  return {
    id: `00000000-0000-4000-8000-${String(nextId).padStart(12, '0')}`,
    name: `Categoría ${nextId}`,
    type: 'expense',
    system: false,
    system_key: null,
    archived: false,
    ...overrides,
  }
}

// The generic company: five system categories, one own expense and one archived.
function genericCategories(): Category[] {
  return [
    category({
      name: 'Cobros de clientes',
      type: 'income',
      system: true,
      system_key: 'customer_receipts',
    }),
    category({
      name: 'Aportes de socios',
      type: 'income',
      system: true,
      system_key: 'partner_contributions',
    }),
    category({
      name: 'Pagos a proveedores',
      type: 'expense',
      system: true,
      system_key: 'supplier_payments',
    }),
    category({
      name: 'Pagos a empleados',
      type: 'expense',
      system: true,
      system_key: 'employee_payments',
    }),
    category({
      name: 'Retiros de socios',
      type: 'expense',
      system: true,
      system_key: 'partner_withdrawals',
    }),
    category({ name: 'Flete', type: 'expense' }),
    category({ name: 'Alquiler', type: 'expense', archived: true }),
  ]
}
const names = (list: Category[]) => list.map((c) => c.name)

describe('categorySections', () => {
  it('splits a server list into income, expense and archived, each in the received order', () => {
    const sections = categorySections(genericCategories())
    expect(names(sections.income)).toEqual([
      'Cobros de clientes',
      'Aportes de socios',
    ])
    expect(names(sections.expense)).toEqual([
      'Pagos a proveedores',
      'Pagos a empleados',
      'Retiros de socios',
      'Flete',
    ])
    expect(names(sections.archived)).toEqual(['Alquiler'])
  })

  it('keeps an archived income category out of the income section', () => {
    const list = [
      category({ name: 'Vieja', type: 'income', archived: true }),
      category({ name: 'Nueva', type: 'income' }),
    ]
    const sections = categorySections(list)
    expect(names(sections.income)).toEqual(['Nueva'])
    expect(names(sections.archived)).toEqual(['Vieja'])
  })

  it('returns three empty lists for an empty list', () => {
    expect(categorySections([])).toEqual({
      income: [],
      expense: [],
      archived: [],
    })
  })
})

describe('isDuplicateActiveName', () => {
  const list = [
    ...genericCategories(),
    category({ name: 'Ventas', type: 'income' }),
    category({ name: 'Instalación', type: 'expense' }),
  ]
  const flete = list.find((c) => c.name === 'Flete') as Category

  it('is true for the same name in another case among the active ones of the same type', () => {
    expect(isDuplicateActiveName(list, 'flete', 'expense')).toBe(true)
  })

  it('is false when the active category with that name is of the other type', () => {
    expect(isDuplicateActiveName(list, 'flete', 'income')).toBe(false)
  })

  it('is false when the one with that name is archived', () => {
    expect(isDuplicateActiveName(list, 'alquiler', 'expense')).toBe(false)
  })

  it('is false when renaming a category to its own name, even in another case', () => {
    expect(isDuplicateActiveName(list, 'Flete', 'expense', flete.id)).toBe(
      false,
    )
    expect(isDuplicateActiveName(list, 'FLETE', 'expense', flete.id)).toBe(
      false,
    )
  })

  it('is still true for another category when exceptId is a different one', () => {
    const ventas = list.find((c) => c.name === 'Ventas') as Category
    expect(isDuplicateActiveName(list, 'flete', 'expense', ventas.id)).toBe(
      true,
    )
  })

  it('is false for a new name', () => {
    expect(isDuplicateActiveName(list, 'Combustible', 'expense')).toBe(false)
  })

  // The server trims with Go's strings.TrimSpace (lib/trimSpace), not String.trim.
  it('trims the name like the server: U+0085 is a space, U+FEFF is not', () => {
    expect(isDuplicateActiveName(list, '\u0085flete ', 'expense')).toBe(true)
    expect(isDuplicateActiveName(list, '﻿flete', 'expense')).toBe(false)
  })

  // The server compares lower(name) of PostgreSQL (per-character lowercase, no context, and no
  // accent folding: S-5 of the plan), not locale-aware String.toLowerCase.
  it('does not fold accents: "Instalacion" is not "Instalación"', () => {
    expect(isDuplicateActiveName(list, 'instalacion', 'expense')).toBe(false)
    expect(isDuplicateActiveName(list, 'INSTALACIÓN', 'expense')).toBe(true)
  })

  it('lowercases each character alone: a final capital sigma is σ, not ς', () => {
    const greek = [category({ name: 'ΟΔΟΣ', type: 'expense' })]
    expect(isDuplicateActiveName(greek, 'οδοσ', 'expense')).toBe(true)
    expect(isDuplicateActiveName(greek, 'οδος', 'expense')).toBe(false)
  })

  it('lowercases İ (U+0130) to a plain i, like the simple case mapping', () => {
    const turkish = [category({ name: 'İzmir', type: 'expense' })]
    expect(isDuplicateActiveName(turkish, 'izmir', 'expense')).toBe(true)
  })
})

describe('categoryActions', () => {
  it('own active: rename and archive', () => {
    expect(categoryActions(category())).toEqual(['rename', 'archive'])
  })

  it('system: only rename (BR-F6)', () => {
    expect(
      categoryActions(
        category({ system: true, system_key: 'supplier_payments' }),
      ),
    ).toEqual(['rename'])
  })

  it('archived: restore and rename', () => {
    expect(categoryActions(category({ archived: true }))).toEqual([
      'restore',
      'rename',
    ])
  })

  it('decides by system, never by system_key (INV-F7): an unknown key is only rename', () => {
    const unknownKey = category({
      system: true,
      system_key: 'tax_payments' as unknown as Category['system_key'],
    })
    expect(categoryActions(unknownKey)).toEqual(['rename'])
  })

  it('a system key on a category that is not of the system does not hide archive', () => {
    const odd = category({ system: false, system_key: 'supplier_payments' })
    expect(categoryActions(odd)).toEqual(['rename', 'archive'])
  })
})

describe('categoryTypeLabels', () => {
  it('has the text for one category and for the section of every type', () => {
    const labels: Record<CategoryType, { one: string; section: string }> =
      categoryTypeLabels
    expect(labels.income).toEqual({ one: 'Ingreso', section: 'Ingresos' })
    expect(labels.expense).toEqual({ one: 'Egreso', section: 'Egresos' })
  })
})

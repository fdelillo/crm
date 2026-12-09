import { Field, FieldLabel, FieldSet, FieldLegend } from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import type { Currency, PayPeriod } from '@/api/types'
import { payPeriodLabels } from '../labels'

export interface ReferencePayFieldsProps {
  amount: string
  currency: Currency
  period: PayPeriod | ''
  baseCurrency: Currency
  disabled: boolean
  idPrefix: string
  amountRef?: React.Ref<HTMLInputElement>
  onAmountChange: (value: string) => void
  onCurrencyChange: (value: Currency) => void
  onPeriodChange: (value: PayPeriod) => void
}

// T-003-F402 (003/BR-F9): shared, accessible fields for the create form and C-11.
export function ReferencePayFields({
  amount,
  currency,
  period,
  baseCurrency,
  disabled,
  idPrefix,
  amountRef,
  onAmountChange,
  onCurrencyChange,
  onPeriodChange,
}: ReferencePayFieldsProps) {
  return (
    <FieldSet>
      <FieldLegend>Dato de referencia (opcional)</FieldLegend>
      <Field>
        <FieldLabel htmlFor={`${idPrefix}-amount`}>Importe</FieldLabel>
        <Input
          ref={amountRef}
          id={`${idPrefix}-amount`}
          inputMode="decimal"
          autoComplete="off"
          className="h-11"
          readOnly={disabled}
          value={amount}
          onChange={(event) => onAmountChange(event.currentTarget.value)}
        />
      </Field>
      <fieldset className="space-y-2">
        <legend className="text-sm font-medium">
          Moneda (base: {baseCurrency})
        </legend>
        <RadioGroup
          aria-label={`Moneda (base: ${baseCurrency})`}
          className="grid-cols-2"
          disabled={disabled}
          value={currency}
          onValueChange={(value) => onCurrencyChange(value as Currency)}
        >
          {(['ARS', 'USD'] as const).map((option) => (
            <label
              key={option}
              className="flex min-h-11 items-center gap-2 rounded-md border px-3"
            >
              <RadioGroupItem value={option} />
              {option}
              {option === baseCurrency ? ' (base)' : ''}
            </label>
          ))}
        </RadioGroup>
      </fieldset>
      <RadioGroup
        aria-label="Período del dato de referencia"
        className="grid gap-2 sm:grid-cols-2"
        disabled={disabled}
        value={period}
        onValueChange={(value) => onPeriodChange(value as PayPeriod)}
      >
        {Object.entries(payPeriodLabels).map(([option, labels]) => (
          <label
            key={option}
            className="flex min-h-11 items-center gap-2 rounded-md border px-3"
          >
            <RadioGroupItem value={option} />
            {labels.option}
          </label>
        ))}
      </RadioGroup>
    </FieldSet>
  )
}

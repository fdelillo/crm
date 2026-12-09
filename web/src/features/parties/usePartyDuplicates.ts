import { useEffect, useMemo, useRef, useState } from 'react'
import type { Party } from '@/api/types'
import { messageForError } from '@/api/errorMessages'
import { useDebouncedValue } from '@/lib/useDebouncedValue'
import { usePossibleDuplicates } from './api'
import { duplicateProbe, type PartyFormValues } from './schemas'

// T-003-F301 (003/BR-F11, DD-F9): share the debounced probe and one-time announcement between S-21 and S-23.
export function usePartyDuplicates(
  values: PartyFormValues,
  base: Party | null,
) {
  const { phones, email, tax_id } = values
  const probe = useMemo(
    () => duplicateProbe({ phones, email, tax_id }, base),
    [base, phones, email, tax_id],
  )
  const debounced = useDebouncedValue(probe, 600)
  const query = usePossibleDuplicates(debounced.value)
  const [announcement, setAnnouncement] = useState('')
  const announcedKey = useRef('')
  const currentKey = debounced.value ? JSON.stringify(debounced.value) : ''

  useEffect(() => {
    if (
      !query.data ||
      query.isPlaceholderData ||
      !currentKey ||
      announcedKey.current === currentKey
    )
      return
    announcedKey.current = currentKey
    const count = query.data.matches.length
    setAnnouncement(
      query.data.hidden_match_count > 0
        ? `Además, hay ${query.data.hidden_match_count} ${query.data.hidden_match_count === 1 ? 'coincidencia' : 'coincidencias'} con alguien que no ves en tu agenda. Si creés que es la misma persona o empresa, consultá con un administrador.`
        : `Encontramos ${count} ${count === 1 ? 'posible duplicado' : 'posibles duplicados'} antes del botón Guardar.`,
    )
  }, [currentKey, query.data, query.isPlaceholderData])

  const state =
    !debounced.value || query.isPending || (!query.data && !query.isError)
      ? { status: 'hidden' as const }
      : query.isError
        ? {
            status: 'error' as const,
            message: messageForError(query.error, 'partyDuplicates'),
            retrying: query.isFetching,
            onRetry: () => void query.refetch(),
          }
        : query.data
          ? {
              status: 'matches' as const,
              matches: query.data.matches,
              hiddenCount: query.data.hidden_match_count,
              refreshing: query.isFetching || query.isPlaceholderData,
              announcement,
            }
          : { status: 'hidden' as const }

  return { state, flush: debounced.flush, refresh: query.refetch }
}

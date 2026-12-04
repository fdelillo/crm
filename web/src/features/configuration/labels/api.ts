import { useMutation } from '@tanstack/react-query'
import type { ApiError } from '@/api/errors'
import type { Labels } from '@/api/types'

export function useReplaceLabels() {
  return useMutation<Labels, ApiError, Labels>({
    mutationFn: () => Promise.reject(new Error('stub')),
  })
}

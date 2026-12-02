import type { QueryClient } from '@tanstack/react-query'
import { act } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { queryKeys } from '@/api/queryKeys'
import { serveCatalog, type CatalogServerOptions } from '@/test/configuration'
import { renderApp } from '@/test/renderApp'

// T-002-F402: what the catalog screen tests need, written once (the routes are lazy chunks).
export async function preloadCatalogModules() {
  await Promise.all([
    import('@/features/auth/pages'),
    import('@/features/configuration/catalog/CatalogPage'),
    import('@/features/configuration/catalog/CatalogItemNewPage'),
    import('@/features/configuration/catalog/CatalogItemEditPage'),
    import('@/app/SettingsPage'),
    import('@/app/AppShell'),
  ])
}

/**
 * The app on `path` with the /catalog-items routes answered at the HTTP edge. The test client drops
 * unobserved queries at once (gcTime 0); here the catalog keeps them for five minutes, like production,
 * because S-17 and S-16 are meant to leave the list in the cache with no observers.
 */
export function renderCatalogApp(
  path: string,
  options: CatalogServerOptions = {},
) {
  const catalog = serveCatalog(options)
  const view = renderApp([path], {
    configureQueryClient: (client) =>
      client.setQueryDefaults(queryKeys.settings.catalogItems, {
        gcTime: 300_000,
      }),
  })
  return { ...view, catalog, user: userEvent.setup() }
}

/** A read with no write behind it: the test invalidates the `QueryClient` it created (nothing is replaced). */
export async function invalidateCatalogList(client: QueryClient) {
  await act(async () => {
    await client.invalidateQueries({
      queryKey: queryKeys.settings.catalogItems,
      exact: true,
    })
  })
}

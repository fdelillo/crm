export async function preloadQuoteDefaultsModules() {
  await Promise.all([
    import('@/features/auth/pages'),
    import('@/features/configuration/quoteDefaults/QuoteDefaultsPage'),
    import('@/app/SettingsPage'),
    import('@/app/AppShell'),
  ])
}

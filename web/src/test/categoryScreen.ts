export async function preloadCategoriesModules() {
  await Promise.all([
    import('@/features/auth/pages'),
    import('@/features/configuration/categories/CategoriesPage'),
    import('@/app/SettingsPage'),
    import('@/app/AppShell'),
  ])
}

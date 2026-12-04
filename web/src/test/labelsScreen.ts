export async function preloadLabelsModules() {
  await Promise.all([
    import('@/features/auth/pages'),
    import('@/features/configuration/labels/LabelsPage'),
    import('@/features/configuration/stages/StagesPage'),
    import('@/app/SettingsPage'),
    import('@/app/AppShell'),
  ])
}

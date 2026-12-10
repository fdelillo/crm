import { createBrowserRouter, type RouteObject } from 'react-router'
import { ErrorBoundary } from './ErrorBoundary'
import { RootLayout } from './RootLayout'
import {
  PublicOnly,
  RequirePermission,
  RequireSession,
} from './guards/routeGuards'
import { partyNewPageLazy } from '@/features/parties/routeLazy'
import { projectNewPageLazy } from '@/features/projects/routeLazy'

type AuthPage = keyof typeof import('@/features/auth/pages')

const authPage = (page: AuthPage) => async () => {
  switch (page) {
    case 'LoginPage':
      return {
        Component: (await import('@/features/auth/LoginPage')).LoginPage,
      }
    case 'SignupPage':
      return {
        Component: (await import('@/features/auth/SignupPage')).SignupPage,
      }
    case 'ForgotPasswordPage':
      return {
        Component: (await import('@/features/auth/ForgotPasswordPage'))
          .ForgotPasswordPage,
      }
    case 'ResetPasswordPage':
      return {
        Component: (await import('@/features/auth/ResetPasswordPage'))
          .ResetPasswordPage,
      }
    case 'VerifyEmailPage':
      return {
        Component: (await import('@/features/auth/VerifyEmailPage'))
          .VerifyEmailPage,
      }
    case 'AcceptInvitationPage':
      return {
        Component: (await import('@/features/auth/AcceptInvitationPage'))
          .AcceptInvitationPage,
      }
  }
}
const usersPage =
  (page: keyof typeof import('@/features/users/pages')) => async () => ({
    Component: (await import('@/features/users/pages'))[page],
  })

export const appRoutes: RouteObject[] = [
  {
    Component: RootLayout,
    ErrorBoundary,
    HydrateFallback: () => null,
    children: [
      {
        Component: PublicOnly,
        children: [
          { path: 'login', lazy: authPage('LoginPage') },
          { path: 'signup', lazy: authPage('SignupPage') },
          { path: 'forgot-password', lazy: authPage('ForgotPasswordPage') },
        ],
      },
      { path: 'reset-password', lazy: authPage('ResetPasswordPage') },
      { path: 'verify-email', lazy: authPage('VerifyEmailPage') },
      { path: 'accept-invitation', lazy: authPage('AcceptInvitationPage') },
      {
        Component: RequireSession,
        children: [
          {
            // P-F18: the shell (and Radix DropdownMenu) stays out of the entry chunk.
            lazy: async () => ({
              Component: (await import('./AppShell')).AppShell,
            }),
            children: [
              {
                index: true,
                lazy: async () => ({
                  Component: (
                    await import('@/features/dashboard/DashboardPage')
                  ).DashboardPage,
                }),
              },
              {
                path: 'parties',
                lazy: async () => ({
                  Component: (await import('@/features/parties/PartiesPage'))
                    .PartiesPage,
                }),
              },
              { path: 'parties/new', lazy: partyNewPageLazy },
              {
                path: 'parties/:partyId/edit',
                lazy: async () => ({
                  Component: (await import('@/features/parties/PartyEditPage'))
                    .PartyEditPage,
                }),
              },
              {
                path: 'parties/:partyId',
                lazy: async () => ({
                  Component: (await import('@/features/parties/PartyPage'))
                    .PartyPage,
                }),
              },
              {
                path: 'projects',
                // T-004-F201 (004/DD-F12): the board is the only screen that asks the shell for more width.
                handle: { wide: true },
                lazy: async () => ({
                  Component: (await import('@/features/projects/ProjectsPage'))
                    .ProjectsPage,
                }),
              },
              { path: 'projects/new', lazy: projectNewPageLazy },
              {
                path: 'projects/:projectId',
                lazy: async () => ({
                  Component: (await import('@/features/projects/ProjectPage'))
                    .ProjectPage,
                }),
              },
              {
                path: 'projects/:projectId/edit',
                lazy: async () => ({
                  Component: (
                    await import('@/features/projects/ProjectEditPage')
                  ).ProjectEditPage,
                }),
              },
              {
                path: 'settings',
                lazy: async () => ({
                  Component: (await import('./SettingsPage')).SettingsPage,
                }),
              },
              {
                // Read-only for everyone, editable with settings.manage (002/DD-F1): outside the guard.
                path: 'settings/stages',
                lazy: async () => ({
                  Component: (
                    await import('@/features/configuration/stages/StagesPage')
                  ).StagesPage,
                }),
              },
              {
                path: 'settings/categories',
                lazy: async () => ({
                  Component: (
                    await import('@/features/configuration/categories/CategoriesPage')
                  ).CategoriesPage,
                }),
              },
              {
                path: 'settings/catalog',
                lazy: async () => ({
                  Component: (
                    await import('@/features/configuration/catalog/CatalogPage')
                  ).CatalogPage,
                }),
              },
              {
                path: 'settings/labels',
                lazy: async () => ({
                  Component: (
                    await import('@/features/configuration/labels/LabelsPage')
                  ).LabelsPage,
                }),
              },
              {
                path: 'settings/quote-defaults',
                lazy: async () => ({
                  Component: (
                    await import('@/features/configuration/quoteDefaults/QuoteDefaultsPage')
                  ).QuoteDefaultsPage,
                }),
              },
              {
                Component: RequirePermission,
                children: [
                  {
                    path: 'settings/catalog/new',
                    lazy: async () => ({
                      Component: (
                        await import('@/features/configuration/catalog/CatalogItemNewPage')
                      ).CatalogItemNewPage,
                    }),
                  },
                  {
                    path: 'settings/catalog/:catalogItemId',
                    lazy: async () => ({
                      Component: (
                        await import('@/features/configuration/catalog/CatalogItemEditPage')
                      ).CatalogItemEditPage,
                    }),
                  },
                  {
                    path: 'settings/company',
                    lazy: async () => ({
                      Component: (await import('@/features/tenant/CompanyPage'))
                        .CompanyPage,
                    }),
                  },
                  { path: 'settings/users', lazy: usersPage('UsersPage') },
                  {
                    path: 'settings/users/invite',
                    lazy: usersPage('InviteUserPage'),
                  },
                ],
              },
            ],
          },
        ],
      },
      {
        path: '*',
        lazy: async () => ({
          Component: (await import('./NotFoundPage')).NotFoundPage,
        }),
      },
    ],
  },
]

export function createAppRouter() {
  return createBrowserRouter(appRoutes)
}

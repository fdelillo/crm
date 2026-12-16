import type { SessionInfo } from '@/api/types'
import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import { useLabels } from '@/api/labels'
import { DEFAULT_LABELS } from '@/lib/terminology'
import { useTenant, logoUrl } from '@/api/tenant'
import {
  Home,
  Settings,
  ChevronDown,
  LoaderCircle,
  BookUser,
  FolderKanban,
} from 'lucide-react'
import { NavLink, Outlet, useMatches } from 'react-router'
import {
  useCan,
  useResendEmailVerification,
  useSession,
} from '@/features/auth/session'
import { AppBrand } from '@/components/AppBrand'
import { Button } from '@/components/ui/button'
import { useLogoutRequest } from '@/features/auth/api'
import { ConfirmDialog } from '@/components/ConfirmDialog'
import { hasUnsavedChanges } from '@/lib/unsavedChanges'
import { messageForError } from '@/api/errorMessages'
import {
  EmailVerificationBanner,
  type EmailVerificationNoticeStatus,
} from '@/components/EmailVerificationBanner'
import { useVerifyBannerDismissed } from '@/lib/verifyBannerDismissal'
// Loaded with the shell: it records the last input before any screen with a field does.
import '@/lib/inputModality'
import {
  DropdownMenu,
  DropdownMenuTrigger,
  DropdownMenuContent,
  DropdownMenuLabel,
  DropdownMenuItem,
} from '@/components/ui/dropdown-menu'
export function AppShell() {
  const { data: session } = useSession()
  return session ? <AuthenticatedShell session={session} /> : null
}
function AuthenticatedShell({ session }: { session: SessionInfo }) {
  const { logout, confirming, request, confirm, cancel } = useLogoutRequest()
  const canManageCustomers = useCan('customers.manage')
  const canManageProjects = useCan('projects.manage')
  const [logoutStarted, setLogoutStarted] = useState(false)
  // INV-F10: when the prompt closes, focus goes back to the user menu button that led to it.
  const menuButton = useRef<HTMLButtonElement>(null)
  const wasConfirming = useRef(false)
  useEffect(() => {
    if (wasConfirming.current && !confirming) menuButton.current?.focus()
    wasConfirming.current = confirming
  }, [confirming])
  // T-004-F101 (004/§18, S-F7): four labelled destinations may wrap into more lines; the content
  // reserves the real height of the bar, not a fixed guess. T-004-F602: it is published on the document, so
  // the scroll margin of the page (which keeps a focused control out from under the bar) reads it too.
  const bottomNav = useRef<HTMLElement>(null)
  useLayoutEffect(() => {
    const nav = bottomNav.current
    const root = document.documentElement
    if (!nav) return
    const reserve = () => {
      if (nav.offsetHeight > 0)
        root.style.setProperty('--bottom-nav-height', `${nav.offsetHeight}px`)
    }
    reserve()
    const observer = new ResizeObserver(reserve)
    observer.observe(nav)
    return () => {
      observer.disconnect()
      root.style.removeProperty('--bottom-nav-height')
    }
  }, [])
  const loggingOut = logout.isPending || (logoutStarted && !logout.isError)
  const { data: tenant } = useTenant({ enabled: !loggingOut })
  // T-002-F501 (002/DD-F2, INV-F2): only <main> waits for the names; a failed read paints with the defaults.
  const labels = useLabels({ enabled: !loggingOut })
  // Latched: a screen that mounts on a failed read retries it, and a retry puts the query back to
  // `pending`. Without the latch that would unmount the screen, and the loop would never end.
  const [namesSettled, setNamesSettled] = useState(false)
  if (!labels.isPending && !namesSettled) setNamesSettled(true)
  // T-004-F101 (004/ADR-030): the destination carries the company's own plural for projects.
  const projectsLabel =
    labels.data?.project.plural ?? DEFAULT_LABELS.project.plural
  const wide = useMatches().some(
    (match) => (match.handle as { wide?: boolean } | undefined)?.wide === true,
  )
  const role = session.user.role === 'admin' ? 'Administrador' : 'Operador'
  return (
    <div className="min-h-dvh lg:pl-60">
      <a
        href="#main"
        className="fixed left-4 top-4 z-[200] -translate-y-24 rounded-lg bg-primary px-4 py-3 text-primary-foreground focus:translate-y-0"
        onClick={() => document.getElementById('main')?.focus()}
      >
        Saltar al contenido
      </a>
      <div className="contents lg:fixed lg:inset-y-0 lg:left-0 lg:flex lg:w-60 lg:flex-col lg:overflow-y-auto lg:border-r lg:bg-card">
        <header className="border-b bg-card px-4 py-3 lg:border-b-0 lg:p-6">
          <AppBrand
            name={tenant?.name ?? session.tenant.name}
            logoSrc={tenant ? logoUrl(tenant) : null}
          />
        </header>
        <nav
          ref={bottomNav}
          aria-label="Navegación principal"
          className="fixed inset-x-0 bottom-0 z-40 flex justify-around gap-2 border-t bg-card px-2 pb-[env(safe-area-inset-bottom)] lg:static lg:flex-col lg:justify-start lg:border-0 lg:px-4 lg:pb-4 lg:pt-0"
        >
          {[
            { to: '/', label: 'Inicio', Icon: Home },
            ...(canManageCustomers
              ? [{ to: '/parties', label: 'Agenda', Icon: BookUser }]
              : []),
            ...(canManageProjects
              ? [{ to: '/projects', label: projectsLabel, Icon: FolderKanban }]
              : []),
            { to: '/settings', label: 'Ajustes', Icon: Settings },
          ].map(({ to, label, Icon }) => (
            <NavLink
              key={to}
              to={to}
              end={to === '/'}
              className={({ isActive }) =>
                `flex min-h-14 min-w-11 flex-1 flex-col items-center justify-center gap-1 rounded-lg px-1 py-2 text-center text-sm [overflow-wrap:anywhere] lg:flex-row lg:justify-start lg:gap-2 lg:px-4 lg:text-start lg:text-base ${isActive ? 'bg-accent text-accent-foreground' : 'text-muted-foreground'}`
              }
            >
              <Icon size={20} aria-hidden="true" />
              {label}
            </NavLink>
          ))}
        </nav>
        <div className="hidden lg:mt-auto lg:block lg:p-4">
          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <Button
                ref={menuButton}
                variant="ghost"
                className="h-auto w-full justify-between whitespace-normal text-left"
              >
                {session.user.name} · {role}
                <ChevronDown aria-hidden="true" size={16} />
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent>
              <DropdownMenuLabel>
                {session.user.name} · {role}
              </DropdownMenuLabel>
              <DropdownMenuItem
                disabled={loggingOut}
                onSelect={(event) => {
                  // With unsaved changes the menu closes and the prompt opens (§13.8).
                  if (!hasUnsavedChanges()) {
                    event.preventDefault()
                    setLogoutStarted(true)
                  }
                  request()
                }}
              >
                {loggingOut ? 'Cerrando sesión…' : 'Cerrar sesión'}
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      </div>
      <ConfirmDialog
        open={confirming}
        onOpenChange={(open) => {
          if (!open && !logout.isPending) cancel()
        }}
        title="Tenés cambios sin guardar. ¿Salir igual?"
        description="Si salís ahora, se pierden los cambios que todavía no se guardaron."
        confirmLabel="Cerrar sesión"
        pendingLabel="Cerrando sesión…"
        cancelLabel="Quedarme"
        destructive
        pending={logout.isPending}
        onConfirm={() => {
          setLogoutStarted(true)
          confirm()
        }}
      />
      {!session.user.email_verified && (
        <SessionVerificationBanner
          key={session.user.email}
          email={session.user.email}
        />
      )}
      <main
        id="main"
        tabIndex={-1}
        className={`mx-auto ${wide ? 'max-w-6xl' : 'max-w-3xl'} px-4 pt-6 pb-[calc(var(--bottom-nav-height,5.5rem)+1rem)] md:px-6 lg:py-8`}
      >
        {namesSettled ? <Outlet /> : <NamesLoading />}
      </main>
    </div>
  )
}

function NamesLoading() {
  return (
    <div
      role="status"
      aria-label="Cargando"
      aria-busy="true"
      className="flex items-center gap-2 py-8"
    >
      <LoaderCircle
        aria-hidden="true"
        className="size-6 animate-spin motion-reduce:animate-none"
      />
      <span>Cargando…</span>
    </div>
  )
}

function SessionVerificationBanner({ email }: { email: string }) {
  const resend = useResendEmailVerification()
  const [dismissed, dismiss] = useVerifyBannerDismissed()
  const [outcome, setOutcome] = useState<'sent' | 'unknown' | null>(null)
  const [error, setError] = useState<unknown>(null)
  const status: EmailVerificationNoticeStatus = resend.isPending
    ? 'pending'
    : (outcome ?? (error ? 'error' : 'idle'))
  const errorMessage = error
    ? messageForError(error, 'resendVerification')
    : undefined

  async function sendAgain() {
    setOutcome(null)
    setError(null)
    try {
      const result = await resend.mutateAsync()
      if (result === 'sent' || result === 'unknown') setOutcome(result)
      if (result === 'already_verified') {
        document.querySelector<HTMLElement>('#main h1')?.focus()
      }
    } catch (reason) {
      setError(reason)
    }
  }

  if (dismissed) return null
  return (
    <EmailVerificationBanner
      email={email}
      resendStatus={status}
      errorMessage={errorMessage}
      onResend={() => void sendAgain()}
      onDismiss={dismiss}
    />
  )
}

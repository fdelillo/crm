import { useSession, useCan } from '@/features/auth/session'
import { useDocumentTitle } from '@/lib/useDocumentTitle'
import { PageHeader } from '@/components/PageHeader'
import { SettingsLinkList } from '@/components/SettingsLinkList'
import { useTerminology } from '@/api/labels'
import { quoteDefaultsTexts } from '@/features/configuration/quoteDefaults/texts'
import { stageTexts } from '@/features/configuration/stages/texts'
import { LogoutButton } from '@/features/auth/components/LogoutButton'
export function SettingsPage() {
  const { data: session } = useSession()
  const manage = useCan('settings.manage')
  const terms = useTerminology()
  useDocumentTitle(session ? `Ajustes · ${session.tenant.name}` : 'Ajustes')
  if (!session) return null
  const { user } = session
  return (
    <>
      <PageHeader title="Ajustes" />
      <section
        aria-label="Tu usuario"
        className="mb-6 space-y-1 rounded-lg border bg-card p-4"
      >
        <p className="font-semibold">{user.name}</p>
        <p className="break-all text-muted-foreground">{user.email}</p>
        <p className="text-muted-foreground">
          {user.role === 'admin' ? 'Administrador' : 'Operador'}
        </p>
      </section>
      {manage && (
        <section>
          <h2 className="mb-3 text-lg font-semibold">Tu empresa</h2>
          <SettingsLinkList
            items={[
              { to: '/settings/company', label: 'Datos de la empresa' },
              { to: '/settings/users', label: 'Usuarios' },
            ]}
          />
        </section>
      )}
      <section className="mt-6">
        <h2 className="mb-3 text-lg font-semibold">Configuración</h2>
        {!manage && (
          <p className="mb-3 text-muted-foreground">
            Podés consultarla; solo un administrador la cambia.
          </p>
        )}
        <SettingsLinkList
          items={[
            { to: '/settings/stages', label: stageTexts(terms).title },
            {
              to: '/settings/categories',
              label: 'Categorías de ingresos y egresos',
            },
            { to: '/settings/catalog', label: 'Catálogo' },
            { to: '/settings/labels', label: 'Nombres personalizados' },
            {
              to: '/settings/quote-defaults',
              label: quoteDefaultsTexts(terms).title,
            },
          ]}
        />
      </section>
      <div className="mt-6 border-t pt-6">
        <LogoutButton />
      </div>
    </>
  )
}

import { useState } from 'react'
import type { PartyRole, RoleAssignment } from '@/api/types'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'

export interface PartyRoleListProps {
  roles: readonly RoleAssignment[]
  labels: Record<PartyRole, string>
  employeeReferencePay: string | null
  canEditReferencePay: boolean
  removable: readonly PartyRole[]
  soleRoleGuidance: string | null
  addable: readonly PartyRole[]
  pending: { action: 'add' | 'remove' | 'referencePay'; role: PartyRole } | null
  blocked: boolean
  headingRef: React.RefObject<HTMLHeadingElement | null>
  onRemove: (role: PartyRole, trigger: HTMLButtonElement) => void
  onAdd: (role: PartyRole, trigger: HTMLButtonElement) => void
  onEditReferencePay: (trigger: HTMLButtonElement) => void
  removeRefs: (role: PartyRole) => React.RefCallback<HTMLButtonElement>
  addRef: React.RefObject<HTMLButtonElement | null>
}

// T-003-F401 (003/BR-F5, BR-F6): list only roles the current permissions can change.
export function PartyRoleList({
  roles,
  labels,
  employeeReferencePay,
  canEditReferencePay,
  removable,
  soleRoleGuidance,
  addable,
  pending,
  blocked,
  headingRef,
  onRemove,
  onAdd,
  onEditReferencePay,
  removeRefs,
  addRef,
}: PartyRoleListProps) {
  const pendingRole = pending?.role
  const pendingAction = pending?.action
  const actionBlocked = blocked || Boolean(pending)
  const [menuOpen, setMenuOpen] = useState(false)
  return (
    <section aria-labelledby="party-roles-heading" className="space-y-3">
      <h2
        id="party-roles-heading"
        ref={headingRef}
        tabIndex={-1}
        className="text-lg font-semibold focus:outline-none"
      >
        Roles
      </h2>
      <ul className="space-y-2">
        {roles.map(({ role }) => (
          <li
            key={role}
            aria-labelledby={`party-role-${role}`}
            className="flex min-h-11 items-center justify-between gap-3 rounded-md border p-3"
          >
            <div className="min-w-0">
              <span id={`party-role-${role}`}>{labels[role]}</span>
              {roles.length === 1 && soleRoleGuidance && (
                <p className="mt-1 text-sm text-muted-foreground">
                  {soleRoleGuidance}
                </p>
              )}
              {role === 'employee' && employeeReferencePay && (
                <p className="mt-2 text-sm">
                  Dato de referencia: {employeeReferencePay}
                </p>
              )}
              {role === 'employee' &&
                canEditReferencePay &&
                !employeeReferencePay && (
                  <p className="mt-2 text-sm">Sin dato de referencia</p>
                )}
              {role === 'employee' && canEditReferencePay && (
                <Button
                  type="button"
                  variant="outline"
                  className="mt-2 min-h-11"
                  aria-disabled={actionBlocked}
                  onClick={(event) => {
                    if (!actionBlocked) onEditReferencePay(event.currentTarget)
                  }}
                >
                  {employeeReferencePay
                    ? 'Cambiar dato de referencia'
                    : 'Cargar dato de referencia'}
                </Button>
              )}
            </div>
            {removable.includes(role) && (
              <Button
                ref={removeRefs(role)}
                type="button"
                variant="outline"
                className="min-h-11"
                aria-disabled={actionBlocked}
                onClick={(event) => {
                  if (!actionBlocked) onRemove(role, event.currentTarget)
                }}
              >
                {pendingAction === 'remove' && pendingRole === role
                  ? 'Quitando…'
                  : `Quitar rol de ${labels[role]}`}
              </Button>
            )}
          </li>
        ))}
      </ul>
      {addable.length > 0 && (
        <DropdownMenu
          open={menuOpen}
          onOpenChange={(open) => {
            if (!actionBlocked) setMenuOpen(open)
          }}
        >
          <DropdownMenuTrigger asChild>
            <Button
              ref={addRef}
              type="button"
              variant="outline"
              className="min-h-11"
              aria-disabled={actionBlocked}
            >
              {pendingAction === 'add' ? 'Agregando…' : 'Agregar rol'}
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="start">
            {addable.map((role) => (
              <DropdownMenuItem
                key={role}
                className="min-h-11"
                onSelect={(event) => {
                  const trigger = addRef.current
                  if (trigger && !actionBlocked) onAdd(role, trigger)
                  else event.preventDefault()
                }}
              >
                {labels[role]}
              </DropdownMenuItem>
            ))}
          </DropdownMenuContent>
        </DropdownMenu>
      )}
    </section>
  )
}

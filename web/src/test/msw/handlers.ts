import type { RequestHandler } from 'msw'
import { http, HttpResponse } from 'msw'
import { buildIndustryTemplates, buildLabels } from '@/test/fixtures'

export const handlers: RequestHandler[] = [
  http.get('*/api/v1/industry-templates', () =>
    HttpResponse.json(buildIndustryTemplates()),
  ),
  // T-002-F501 (002/RF-5): every screen inside the shell waits for the names, so the default is the
  // template names. Without this handler a test that mounts the shell fails on the unhandled request.
  http.get('*/api/v1/settings/labels', () => HttpResponse.json(buildLabels())),
  http.get('*/api/v1/users', () => HttpResponse.json({ items: [] })),
  http.post('*/api/v1/auth/invitations/preview', () =>
    HttpResponse.json({
      tenant_name: 'Empresa de prueba',
      email: 'persona@example.test',
      role: 'operator',
      expires_at: '2026-10-27T12:00:00Z',
    }),
  ),
]

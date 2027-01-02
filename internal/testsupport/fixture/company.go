package fixture

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"slices"
	"sort"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Inserter inserts one valid row of a company table, as the role of tenantID, and returns its id.
// userID is an existing user of that company, for tables that reference one.
type Inserter func(ctx context.Context, tx pgx.Tx, tenantID, userID uuid.UUID) (uuid.UUID, error)

// CompanyInserters has one entry per company table (every table of schema app with a tenant_id, plus
// tenants). The isolation test walks the catalog and fails if a table has no entry here: a spec that
// adds a table adds its inserter, and the generic tests then cover it (data-model.md §6, checklist).
var CompanyInserters = map[string]Inserter{
	"tenants": func(ctx context.Context, tx pgx.Tx, tenantID, _ uuid.UUID) (uuid.UUID, error) {
		_, err := tx.Exec(ctx, `INSERT INTO app.tenants (id, name, base_currency, industry_template_code, industry_template_version)
			VALUES ($1, 'Fixture SA', 'ARS', 'generic', 1)`, tenantID)
		return tenantID, err
	},
	"users": func(ctx context.Context, tx pgx.Tx, tenantID, _ uuid.UUID) (uuid.UUID, error) {
		var id uuid.UUID
		err := tx.QueryRow(ctx, `INSERT INTO app.users (tenant_id, email, name, password_hash, role, status)
			VALUES ($1, $2, 'Fixture User', '$argon2id$fixture', 'admin', 'active') RETURNING id`,
			tenantID, "u-"+uuid.NewString()+"@fixture.example").Scan(&id)
		return id, err
	},
	"sessions": func(ctx context.Context, tx pgx.Tx, tenantID, userID uuid.UUID) (uuid.UUID, error) {
		var id uuid.UUID
		err := tx.QueryRow(ctx, `INSERT INTO app.sessions (tenant_id, user_id, token_hash, expires_at)
			VALUES ($1, $2, $3, now() + interval '7 days') RETURNING id`, tenantID, userID, randomHash()).Scan(&id)
		return id, err
	},
	"user_tokens": func(ctx context.Context, tx pgx.Tx, tenantID, userID uuid.UUID) (uuid.UUID, error) {
		var id uuid.UUID
		err := tx.QueryRow(ctx, `INSERT INTO app.user_tokens (tenant_id, user_id, purpose, token_hash, expires_at)
			VALUES ($1, $2, 'password_reset', $3, now() + interval '1 hour') RETURNING id`, tenantID, userID, randomHash()).Scan(&id)
		return id, err
	},
	"outbox_messages": func(ctx context.Context, tx pgx.Tx, tenantID, _ uuid.UUID) (uuid.UUID, error) {
		var id uuid.UUID
		err := tx.QueryRow(ctx, `INSERT INTO app.outbox_messages (tenant_id, kind, template, recipient, payload)
			VALUES ($1, 'email', 'password_reset', 'someone@fixture.example', '{"link":"x"}') RETURNING id`, tenantID).Scan(&id)
		return id, err
	},
	"audit_log": func(ctx context.Context, tx pgx.Tx, tenantID, userID uuid.UUID) (uuid.UUID, error) {
		var id uuid.UUID
		err := tx.QueryRow(ctx, `INSERT INTO app.audit_log (tenant_id, actor_user_id, action, target_type, target_id)
			VALUES ($1, $2, 'tenant.registered', 'tenant', $1) RETURNING id`, tenantID, userID).Scan(&id)
		return id, err
	},
	"cash_books": func(ctx context.Context, tx pgx.Tx, tenantID, _ uuid.UUID) (uuid.UUID, error) {
		_, err := tx.Exec(ctx, `INSERT INTO app.cash_books (tenant_id) VALUES ($1)`, tenantID)
		return tenantID, err
	},
	"money_accounts": func(ctx context.Context, tx pgx.Tx, tenantID, userID uuid.UUID) (uuid.UUID, error) {
		var id uuid.UUID
		err := tx.QueryRow(ctx, `INSERT INTO app.money_accounts (tenant_id, name, type, currency, opening_date, created_by)
			VALUES ($1, 'Fixture bank', 'bank', 'ARS', current_date, $2) RETURNING id`, tenantID, userID).Scan(&id)
		return id, err
	},
	"operations": func(ctx context.Context, tx pgx.Tx, tenantID, userID uuid.UUID) (uuid.UUID, error) {
		var id uuid.UUID
		err := tx.QueryRow(ctx, `INSERT INTO app.operations (tenant_id, owner, kind, effective_on, actor_user_id)
			VALUES ($1, 'cash', 'opening', current_date, $2) RETURNING id`, tenantID, userID).Scan(&id)
		return id, err
	},
	"operation_commands": func(ctx context.Context, tx pgx.Tx, tenantID, userID uuid.UUID) (uuid.UUID, error) {
		var id uuid.UUID
		err := tx.QueryRow(ctx, `INSERT INTO app.operation_commands
			(tenant_id, request_id, actor_user_id, command_kind, target_type, target_id, fingerprint_version, fingerprint, receipt)
			VALUES ($1, $2, $3, 'money_account.create', 'money_account', $4, 1, decode(repeat('a', 64), 'hex'), '{}') RETURNING id`,
			tenantID, uuid.New(), userID, uuid.New()).Scan(&id)
		return id, err
	},
	"operation_voids": func(ctx context.Context, tx pgx.Tx, tenantID, userID uuid.UUID) (uuid.UUID, error) {
		var operationID uuid.UUID
		if err := tx.QueryRow(ctx, `INSERT INTO app.operations (tenant_id, owner, kind, effective_on, actor_user_id)
			VALUES ($1, 'cash', 'opening', current_date, $2) RETURNING id`, tenantID, userID).Scan(&operationID); err != nil {
			return uuid.Nil, err
		}
		var id uuid.UUID
		err := tx.QueryRow(ctx, `INSERT INTO app.operation_voids (tenant_id, operation_id, actor_user_id, reason)
			VALUES ($1, $2, $3, 'Fixture void') RETURNING id`, tenantID, operationID, userID).Scan(&id)
		return id, err
	},
	"cash_openings": func(ctx context.Context, tx pgx.Tx, tenantID, userID uuid.UUID) (uuid.UUID, error) {
		var accountID, operationID uuid.UUID
		if err := tx.QueryRow(ctx, `INSERT INTO app.money_accounts (tenant_id, name, type, currency, opening_date, created_by)
			VALUES ($1, 'Fixture opening account', 'bank', 'ARS', current_date, $2) RETURNING id`, tenantID, userID).Scan(&accountID); err != nil {
			return uuid.Nil, err
		}
		if err := tx.QueryRow(ctx, `INSERT INTO app.operations (tenant_id, owner, kind, effective_on, actor_user_id)
			VALUES ($1, 'cash', 'opening', current_date, $2) RETURNING id`, tenantID, userID).Scan(&operationID); err != nil {
			return uuid.Nil, err
		}
		var id uuid.UUID
		err := tx.QueryRow(ctx, `INSERT INTO app.cash_openings (tenant_id, operation_id, account_id, signed_balance_cents, currency, effective_on)
			VALUES ($1, $2, $3, 100, 'ARS', current_date) RETURNING id`, tenantID, operationID, accountID).Scan(&id)
		return id, err
	},
	"cash_movements": func(ctx context.Context, tx pgx.Tx, tenantID, userID uuid.UUID) (uuid.UUID, error) {
		var accountID, operationID uuid.UUID
		if err := tx.QueryRow(ctx, `INSERT INTO app.money_accounts (tenant_id, name, type, currency, opening_date, created_by)
			VALUES ($1, 'Fixture movement account', 'bank', 'ARS', current_date, $2) RETURNING id`, tenantID, userID).Scan(&accountID); err != nil {
			return uuid.Nil, err
		}
		if err := tx.QueryRow(ctx, `INSERT INTO app.operations (tenant_id, owner, kind, effective_on, actor_user_id)
			VALUES ($1, 'cash', 'opening', current_date, $2) RETURNING id`, tenantID, userID).Scan(&operationID); err != nil {
			return uuid.Nil, err
		}
		var id uuid.UUID
		err := tx.QueryRow(ctx, `INSERT INTO app.cash_movements
			(tenant_id, operation_id, account_id, line_number, direction, amount_cents, amount_currency, effective_on, classification, description)
			VALUES ($1, $2, $3, 1, 'in', 100, 'ARS', current_date, 'opening', 'Fixture opening') RETURNING id`, tenantID, operationID, accountID).Scan(&id)
		return id, err
	},
	"cash_cost_allocations": func(ctx context.Context, tx pgx.Tx, tenantID, userID uuid.UUID) (uuid.UUID, error) {
		projectID, _, err := insertProjectRow(ctx, tx, tenantID, userID)
		if err != nil {
			return uuid.Nil, err
		}
		var accountID, operationID, movementID uuid.UUID
		if err := tx.QueryRow(ctx, `INSERT INTO app.money_accounts (tenant_id, name, type, currency, opening_date, created_by)
			VALUES ($1, 'Fixture allocation account', 'bank', 'ARS', current_date, $2) RETURNING id`, tenantID, userID).Scan(&accountID); err != nil {
			return uuid.Nil, err
		}
		if err := tx.QueryRow(ctx, `INSERT INTO app.operations (tenant_id, owner, kind, effective_on, actor_user_id)
			VALUES ($1, 'cash', 'direct_expense', current_date, $2) RETURNING id`, tenantID, userID).Scan(&operationID); err != nil {
			return uuid.Nil, err
		}
		if err := tx.QueryRow(ctx, `INSERT INTO app.cash_movements (tenant_id, operation_id, account_id, line_number, direction, amount_cents,
			amount_currency, effective_on, classification, description) VALUES ($1, $2, $3, 1, 'out', 100, 'ARS', current_date, 'direct_expense', 'Fixture allocation') RETURNING id`,
			tenantID, operationID, accountID).Scan(&movementID); err != nil {
			return uuid.Nil, err
		}
		var id uuid.UUID
		err = tx.QueryRow(ctx, `INSERT INTO app.cash_cost_allocations (tenant_id, movement_id, operation_id, project_id, amount_cents,
			amount_currency, mode, effective_on) VALUES ($1, $2, $3, $4, 100, 'ARS', 'amount', current_date) RETURNING id`,
			tenantID, movementID, operationID, projectID).Scan(&id)
		return id, err
	},
	"tenant_settings": func(ctx context.Context, tx pgx.Tx, tenantID, _ uuid.UUID) (uuid.UUID, error) {
		var id uuid.UUID
		err := tx.QueryRow(ctx, `INSERT INTO app.tenant_settings (tenant_id,
				project_label_singular, project_label_plural, project_label_gender,
				customer_label_singular, customer_label_plural, customer_label_gender,
				quote_label_singular, quote_label_plural, quote_label_gender, quote_validity_days)
			VALUES ($1, 'Proyecto', 'Proyectos', 'masculine', 'Cliente', 'Clientes', 'masculine',
				'Presupuesto', 'Presupuestos', 'masculine', 15) RETURNING id`, tenantID).Scan(&id)
		return id, err
	},
	"stages": func(ctx context.Context, tx pgx.Tx, tenantID, _ uuid.UUID) (uuid.UUID, error) {
		var id uuid.UUID
		err := tx.QueryRow(ctx, `INSERT INTO app.stages (tenant_id, name, type, color, position)
			VALUES ($1, 'Fixture stage', 'open', 'blue', 1) RETURNING id`, tenantID).Scan(&id)
		return id, err
	},
	"categories": func(ctx context.Context, tx pgx.Tx, tenantID, _ uuid.UUID) (uuid.UUID, error) {
		var id uuid.UUID
		err := tx.QueryRow(ctx, `INSERT INTO app.categories (tenant_id, name, type)
			VALUES ($1, 'Fixture category', 'expense') RETURNING id`, tenantID).Scan(&id)
		return id, err
	},
	"catalog_items": func(ctx context.Context, tx pgx.Tx, tenantID, _ uuid.UUID) (uuid.UUID, error) {
		var id uuid.UUID
		err := tx.QueryRow(ctx, `INSERT INTO app.catalog_items (tenant_id, name, unit)
			VALUES ($1, 'Fixture item', 'unit') RETURNING id`, tenantID).Scan(&id)
		return id, err
	},
	"parties": func(ctx context.Context, tx pgx.Tx, tenantID, _ uuid.UUID) (uuid.UUID, error) {
		var id uuid.UUID
		err := tx.QueryRow(ctx, `INSERT INTO app.parties (tenant_id, name, search_name, kind)
			VALUES ($1, 'Fixture party', 'fixture party', 'person') RETURNING id`, tenantID).Scan(&id)
		return id, err
	},
	"party_roles": func(ctx context.Context, tx pgx.Tx, tenantID, _ uuid.UUID) (uuid.UUID, error) {
		var partyID uuid.UUID
		if err := tx.QueryRow(ctx, `INSERT INTO app.parties (tenant_id, name, search_name, kind)
			VALUES ($1, 'Fixture role party', 'fixture role party', 'person') RETURNING id`, tenantID).Scan(&partyID); err != nil {
			return uuid.Nil, err
		}
		var id uuid.UUID
		err := tx.QueryRow(ctx, `INSERT INTO app.party_roles (tenant_id, party_id, role)
			VALUES ($1, $2, 'customer') RETURNING id`, tenantID, partyID).Scan(&id)
		return id, err
	},
	"party_ledgers": func(ctx context.Context, tx pgx.Tx, tenantID, _ uuid.UUID) (uuid.UUID, error) {
		id, _, err := insertPartyLedger(ctx, tx, tenantID, "customer", "ARS")
		return id, err
	},
	"ledger_entries": func(ctx context.Context, tx pgx.Tx, tenantID, userID uuid.UUID) (uuid.UUID, error) {
		ledgerID, _, err := insertPartyLedger(ctx, tx, tenantID, "customer", "ARS")
		if err != nil {
			return uuid.Nil, err
		}
		var operationID uuid.UUID
		if err := tx.QueryRow(ctx, `INSERT INTO app.operations (tenant_id, owner, kind, effective_on, actor_user_id)
			VALUES ($1, 'ledger', 'party_opening', current_date, $2) RETURNING id`, tenantID, userID).Scan(&operationID); err != nil {
			return uuid.Nil, err
		}
		var id uuid.UUID
		err = tx.QueryRow(ctx, `INSERT INTO app.ledger_entries
			(tenant_id, ledger_id, operation_id, line_number, kind, source_id, signed_amount_cents, currency, effective_on, description)
			VALUES ($1, $2, $3, 1, 'party_opening', $4, 100, 'ARS', current_date, 'Fixture opening') RETURNING id`,
			tenantID, ledgerID, operationID, uuid.New()).Scan(&id)
		return id, err
	},
	"party_openings": func(ctx context.Context, tx pgx.Tx, tenantID, userID uuid.UUID) (uuid.UUID, error) {
		ledgerID, _, err := insertPartyLedger(ctx, tx, tenantID, "supplier", "ARS")
		if err != nil {
			return uuid.Nil, err
		}
		var operationID uuid.UUID
		if err := tx.QueryRow(ctx, `INSERT INTO app.operations (tenant_id, owner, kind, effective_on, actor_user_id)
			VALUES ($1, 'ledger', 'party_opening', current_date, $2) RETURNING id`, tenantID, userID).Scan(&operationID); err != nil {
			return uuid.Nil, err
		}
		var id uuid.UUID
		err = tx.QueryRow(ctx, `INSERT INTO app.party_openings
			(tenant_id, operation_id, ledger_id, signed_balance_cents, currency, effective_on, description, residual_confirmed)
			VALUES ($1, $2, $3, -100, 'ARS', current_date, 'Fixture opening', true) RETURNING id`, tenantID, operationID, ledgerID).Scan(&id)
		return id, err
	},
	"customer_receipts": func(ctx context.Context, tx pgx.Tx, tenantID, userID uuid.UUID) (uuid.UUID, error) {
		var partyID, ledgerID, operationID, accountID, receiptID uuid.UUID
		if err := tx.QueryRow(ctx, `INSERT INTO app.parties (tenant_id,name,search_name,kind) VALUES ($1,'Fixture receipt customer','fixture receipt customer','person') RETURNING id`, tenantID).Scan(&partyID); err != nil {
			return uuid.Nil, err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO app.party_roles (tenant_id,party_id,role) VALUES ($1,$2,'customer')`, tenantID, partyID); err != nil {
			return uuid.Nil, err
		}
		if err := tx.QueryRow(ctx, `INSERT INTO app.party_ledgers (tenant_id,party_id,role,currency) VALUES ($1,$2,'customer','ARS') RETURNING id`, tenantID, partyID).Scan(&ledgerID); err != nil {
			return uuid.Nil, err
		}
		if err := tx.QueryRow(ctx, `INSERT INTO app.operations (tenant_id,owner,kind,effective_on,actor_user_id) VALUES ($1,'ledger','customer_receipt',current_date,$2) RETURNING id`, tenantID, userID).Scan(&operationID); err != nil {
			return uuid.Nil, err
		}
		if err := tx.QueryRow(ctx, `INSERT INTO app.customer_receipts (tenant_id,operation_id,ledger_id,total_cents,currency,description,credit_confirmed) VALUES ($1,$2,$3,100,'ARS','Fixture receipt',false) RETURNING id`, tenantID, operationID, ledgerID).Scan(&receiptID); err != nil {
			return uuid.Nil, err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO app.ledger_entries (tenant_id,ledger_id,operation_id,line_number,kind,source_id,signed_amount_cents,currency,effective_on,description) VALUES ($1,$2,$3,1,'customer_receipt',$4,-100,'ARS',current_date,'Fixture receipt')`, tenantID, ledgerID, operationID, receiptID); err != nil {
			return uuid.Nil, err
		}
		if err := tx.QueryRow(ctx, `INSERT INTO app.money_accounts (tenant_id,name,type,currency,opening_date,created_by) VALUES ($1,'Fixture receipt cash','cash','ARS',current_date,$2) RETURNING id`, tenantID, userID).Scan(&accountID); err != nil {
			return uuid.Nil, err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO app.cash_movements (tenant_id,operation_id,account_id,line_number,direction,amount_cents,amount_currency,effective_on,classification,party_id,description) VALUES ($1,$2,$3,1,'in',100,'ARS',current_date,'customer_receipt',$4,'Fixture receipt')`, tenantID, operationID, accountID, partyID); err != nil {
			return uuid.Nil, err
		}
		return receiptID, nil
	},
	"settlement_parts": func(ctx context.Context, tx pgx.Tx, tenantID, _ uuid.UUID) (uuid.UUID, error) {
		var operationID, accountID, movementID uuid.UUID
		if err := tx.QueryRow(ctx, `SELECT cr.operation_id,cm.account_id,cm.id FROM app.customer_receipts cr JOIN app.cash_movements cm ON cm.tenant_id=cr.tenant_id AND cm.operation_id=cr.operation_id WHERE cr.tenant_id=$1 ORDER BY cr.created_at DESC LIMIT 1`, tenantID).Scan(&operationID, &accountID, &movementID); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return uuid.Nil, err
		}
		// Acting for another company, row security hides its receipt: the insert is still attempted so that it is rejected.
		var id uuid.UUID
		err := tx.QueryRow(ctx, `INSERT INTO app.settlement_parts (tenant_id,operation_id,position,medium,account_id,cash_movement_id,cash_amount_cents,cash_currency,settlement_amount_cents,settlement_currency) VALUES ($1,$2,1,'money_account',$3,$4,100,'ARS',100,'ARS') RETURNING id`, tenantID, operationID, accountID, movementID).Scan(&id)
		return id, err
	},
	"party_phones": func(ctx context.Context, tx pgx.Tx, tenantID, _ uuid.UUID) (uuid.UUID, error) {
		var partyID uuid.UUID
		if err := tx.QueryRow(ctx, `INSERT INTO app.parties (tenant_id, name, search_name, kind)
			VALUES ($1, 'Fixture phone party', 'fixture phone party', 'person') RETURNING id`, tenantID).Scan(&partyID); err != nil {
			return uuid.Nil, err
		}
		var id uuid.UUID
		err := tx.QueryRow(ctx, `INSERT INTO app.party_phones (tenant_id, party_id, position, number, normalized_number)
			VALUES ($1, $2, 1, '011 4567-8901', '01145678901') RETURNING id`, tenantID, partyID).Scan(&id)
		return id, err
	},
	"project_counters": func(ctx context.Context, tx pgx.Tx, tenantID, _ uuid.UUID) (uuid.UUID, error) {
		var id uuid.UUID
		err := tx.QueryRow(ctx, `INSERT INTO app.project_counters (tenant_id, last_number)
			VALUES ($1, 1) RETURNING id`, tenantID).Scan(&id)
		return id, err
	},
	"projects": func(ctx context.Context, tx pgx.Tx, tenantID, userID uuid.UUID) (uuid.UUID, error) {
		project, _, err := insertProjectRow(ctx, tx, tenantID, userID)
		return project, err
	},
	"project_currency_changes": func(ctx context.Context, tx pgx.Tx, tenantID, userID uuid.UUID) (uuid.UUID, error) {
		project, _, err := insertProjectRow(ctx, tx, tenantID, userID)
		if err != nil {
			return uuid.Nil, err
		}
		var id uuid.UUID
		err = tx.QueryRow(ctx, `INSERT INTO app.project_currency_changes (tenant_id, project_id, from_currency, to_currency, project_revision, actor_user_id, reason)
			VALUES ($1, $2, 'ARS', 'USD', 2, $3, 'Fixture currency change') RETURNING id`, tenantID, project, userID).Scan(&id)
		return id, err
	},
	"project_attachments": func(ctx context.Context, tx pgx.Tx, tenantID, userID uuid.UUID) (uuid.UUID, error) {
		project, _, err := insertProjectRow(ctx, tx, tenantID, userID)
		if err != nil {
			return uuid.Nil, err
		}
		var id uuid.UUID
		err = tx.QueryRow(ctx, `INSERT INTO app.project_attachments (tenant_id, project_id, author_user_id, object_key, content_type, size_bytes, sha256, request_id, request_hash)
			VALUES ($1::uuid, $2::uuid, $3::uuid, 'tenants/' || ($1::uuid)::text || '/projects/' || ($2::uuid)::text || '/attachments/' || ($4::uuid)::text || '.pdf', 'application/pdf', 10, repeat('a', 64), $5, repeat('b', 64))
			RETURNING id`, tenantID, project, userID, uuid.New(), uuid.New()).Scan(&id)
		return id, err
	},
	"project_notes": func(ctx context.Context, tx pgx.Tx, tenantID, userID uuid.UUID) (uuid.UUID, error) {
		project, _, err := insertProjectRow(ctx, tx, tenantID, userID)
		if err != nil {
			return uuid.Nil, err
		}
		var id uuid.UUID
		err = tx.QueryRow(ctx, `INSERT INTO app.project_notes (tenant_id, project_id, author_user_id, body, request_id, request_hash)
			VALUES ($1, $2, $3, 'Fixture note', $4, repeat('a', 64)) RETURNING id`, tenantID, project, userID, uuid.New()).Scan(&id)
		return id, err
	},
	"project_stage_changes": func(ctx context.Context, tx pgx.Tx, tenantID, userID uuid.UUID) (uuid.UUID, error) {
		project, stage, err := insertProjectRow(ctx, tx, tenantID, userID)
		if err != nil {
			return uuid.Nil, err
		}
		var id uuid.UUID
		err = tx.QueryRow(ctx, `INSERT INTO app.project_stage_changes (tenant_id, project_id, to_stage_id, to_name, to_type, actor_user_id)
			VALUES ($1, $2, $3, 'Fixture project stage', 'open', $4) RETURNING id`, tenantID, project, stage, userID).Scan(&id)
		return id, err
	},
	"quote_counters": func(ctx context.Context, tx pgx.Tx, tenantID, _ uuid.UUID) (uuid.UUID, error) {
		var id uuid.UUID
		err := tx.QueryRow(ctx, `INSERT INTO app.quote_counters (tenant_id, last_number)
			VALUES ($1, 1) RETURNING id`, tenantID).Scan(&id)
		return id, err
	},
	"quotes": func(ctx context.Context, tx pgx.Tx, tenantID, userID uuid.UUID) (uuid.UUID, error) {
		_, id, err := insertQuoteRow(ctx, tx, tenantID, userID)
		return id, err
	},
	// T-005-B202 (005/data-model §3.3): an item of an empty draft, priced in the currency of the quote.
	"quote_items": func(ctx context.Context, tx pgx.Tx, tenantID, userID uuid.UUID) (uuid.UUID, error) {
		_, quote, err := insertQuoteRow(ctx, tx, tenantID, userID)
		if err != nil {
			return uuid.Nil, err
		}
		var id uuid.UUID
		err = tx.QueryRow(ctx, `INSERT INTO app.quote_items (tenant_id, quote_id, position, description, unit, quantity_scaled, unit_price_cents,
				unit_price_currency, subtotal_cents, subtotal_currency)
			VALUES ($1, $2, 1, 'Fixture item', 'unit', 100, 1000, 'ARS', 1000, 'ARS') RETURNING id`, tenantID, quote).Scan(&id)
		return id, err
	},
	// T-005-B206 (005/data-model §3.4): the only payment term of a draft, the whole amount at the approval.
	"quote_payment_terms": func(ctx context.Context, tx pgx.Tx, tenantID, userID uuid.UUID) (uuid.UUID, error) {
		_, quote, err := insertQuoteRow(ctx, tx, tenantID, userID)
		if err != nil {
			return uuid.Nil, err
		}
		var id uuid.UUID
		err = tx.QueryRow(ctx, `INSERT INTO app.quote_payment_terms (tenant_id, quote_id, position, basis_points, due_kind, offset_days)
			VALUES ($1, $2, 1, 10000, 'approval_offset', 0) RETURNING id`, tenantID, quote).Scan(&id)
		return id, err
	},
	// T-005-B302 (005/data-model §3.8): the discard of a quote, with no reason because it was a draft.
	"quote_events": func(ctx context.Context, tx pgx.Tx, tenantID, userID uuid.UUID) (uuid.UUID, error) {
		_, quote, err := insertQuoteRow(ctx, tx, tenantID, userID)
		if err != nil {
			return uuid.Nil, err
		}
		var id uuid.UUID
		err = tx.QueryRow(ctx, `WITH retired AS (UPDATE app.quotes SET stored_status = 'discarded', revision = revision + 1 WHERE tenant_id = $1 AND id = $2)
			INSERT INTO app.quote_events (tenant_id, quote_id, kind, from_status, to_status, actor_user_id)
			VALUES ($1, $2, 'discarded', 'draft', 'discarded', $3) RETURNING id`, tenantID, quote, userID).Scan(&id)
		return id, err
	},
	// T-005-B502 (005/data-model §3.5, §3.6): the document of a sent quote, and the active link to one.
	"quote_documents": insertQuoteDocumentRow,
	"quote_links": func(ctx context.Context, tx pgx.Tx, tenantID, userID uuid.UUID) (uuid.UUID, error) {
		document, err := insertQuoteDocumentRow(ctx, tx, tenantID, userID)
		if err != nil {
			return uuid.Nil, err
		}
		var id uuid.UUID
		err = tx.QueryRow(ctx, `INSERT INTO app.quote_links (tenant_id, document_id, key_version, created_by) VALUES ($1, $2, 'v1', $3) RETURNING id`,
			tenantID, document, userID).Scan(&id)
		return id, err
	},
	"quote_commands": func(ctx context.Context, tx pgx.Tx, tenantID, userID uuid.UUID) (uuid.UUID, error) {
		project, quote, err := insertQuoteRow(ctx, tx, tenantID, userID)
		if err != nil {
			return uuid.Nil, err
		}
		var id uuid.UUID
		err = tx.QueryRow(ctx, `INSERT INTO app.quote_commands (tenant_id, request_id, actor_user_id, command_kind, quote_id, project_id,
				fingerprint_version, fingerprint, result_quote_revision, result_project_revision, result_status)
			VALUES ($1, gen_random_uuid(), $2, 'create', $3, $4, 1, $5, 1, 1, 'draft') RETURNING id`, tenantID, userID, quote, project, randomHash()).Scan(&id)
		return id, err
	},
}

// insertQuoteDocumentRow adds the document of a quote of its own, which it leaves as an emission does: sent, with the customer of its
// project.
func insertQuoteDocumentRow(ctx context.Context, tx pgx.Tx, tenantID, userID uuid.UUID) (uuid.UUID, error) {
	project, quote, err := insertQuoteRow(ctx, tx, tenantID, userID)
	if err != nil {
		return uuid.Nil, err
	}
	var id uuid.UUID
	err = tx.QueryRow(ctx, `WITH sent AS (UPDATE app.quotes SET stored_status = 'sent', revision = revision + 1 WHERE tenant_id = $1 AND id = $2)
		INSERT INTO app.quote_documents (tenant_id, quote_id, quote_revision, customer_id, currency, snapshot_version, snapshot, total_cents, total_currency,
			object_key, content_type, byte_size, page_count, content_digest, issued_on, valid_until, document_timezone, sent_at, sent_by)
		SELECT $1, $2, 1, p.customer_id, 'ARS', 1,
			'{"company":{},"customer":{},"project":{},"quote":{},"items":[],"totals":{},"payment_terms":[]}'::jsonb, 1000, 'ARS',
			'tenants/' || ($1::uuid)::text || '/quotes/' || ($2::uuid)::text || '/' || gen_random_uuid()::text || '.pdf', 'application/pdf', 10, 1, $5,
			DATE '2027-01-02', DATE '2027-01-17', 'America/Argentina/Buenos_Aires', now(), $4
		FROM app.projects p WHERE p.tenant_id = $1 AND p.id = $3 RETURNING id`, tenantID, quote, project, userID, randomHash()).Scan(&id)
	return id, err
}

// insertQuoteRow adds a project and an empty draft of it with the next number of the company.
func insertQuoteRow(ctx context.Context, tx pgx.Tx, tenantID, userID uuid.UUID) (project, quote uuid.UUID, err error) {
	if project, _, err = insertProjectRow(ctx, tx, tenantID, userID); err != nil {
		return uuid.Nil, uuid.Nil, err
	}
	err = tx.QueryRow(ctx, `INSERT INTO app.quotes (tenant_id, project_id, number, title, currency, validity_days, created_by, updated_by)
		VALUES ($1, $2, (SELECT coalesce(max(number), 0) + 1 FROM app.quotes WHERE tenant_id = $1), 'Fixture quote', 'ARS', 15, $3, $3)
		RETURNING id`, tenantID, project, userID).Scan(&quote)
	return project, quote, err
}

func randomHash() []byte {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return b
}

// Company is a company with its role and one row in every company table.
type Company struct {
	ID     uuid.UUID
	Role   string
	UserID uuid.UUID
	// Rows maps each table to the id of the row inserted for this company.
	Rows map[string]uuid.UUID
}

// NewCompany provisions a company role and inserts one row in every company table, each insert made as
// the company's own role (so the data is what RLS would let the application write). It commits.
func NewCompany(t testing.TB, pool *pgxpool.Pool) Company {
	return newCompany(t, pool, true)
}

// NewCompanyWithoutLedgerData provisions a company with one row in each table that is neither of the ledger nor of an emitted quote.
// Migration tests use it when they need to roll schema 007 and the emissions of 005 back without inventing cleanup
// behavior for append-only facts.
func NewCompanyWithoutLedgerData(t testing.TB, pool *pgxpool.Pool) Company {
	return newCompany(t, pool, false)
}

func newCompany(t testing.TB, pool *pgxpool.Pool, includeLedgerData bool) Company {
	t.Helper()
	ctx := context.Background()
	c := Company{ID: uuid.New(), Rows: map[string]uuid.UUID{}}
	c.Role = ProvisionRole(t, pool, c.ID)

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }() // no-op after Commit
	if err := SetRole(ctx, tx, c.Role); err != nil {
		t.Fatal(err)
	}

	// tenants and users anchor every row; cash facts follow their in-tenant parents.
	var rest []string
	for name := range CompanyInserters {
		if !includeLedgerData && (name == "party_ledgers" || name == "ledger_entries" || name == "party_openings" || name == "customer_receipts" || name == "settlement_parts" || name == "purchases" || name == "employee_charges" || name == "ledger_cost_allocations" || name == "supplier_payments" || name == "supplier_credit_applications" || name == "payment_applications" || name == "quote_documents" || name == "quote_links") {
			continue
		}
		if name != "tenants" && name != "users" {
			rest = append(rest, name)
		}
	}
	sort.Strings(rest)
	order := append([]string{"tenants", "users"}, rest...)
	// The cash schema has a small dependency chain that alphabetic order cannot express.
	order = moveBefore(order, "cash_books", "money_accounts")
	order = moveBefore(order, "money_accounts", "cash_movements")
	order = moveBefore(order, "money_accounts", "cash_openings")
	order = moveBefore(order, "operations", "cash_movements")
	order = moveBefore(order, "cash_movements", "cash_cost_allocations")
	order = moveBefore(order, "operations", "cash_cost_allocations")
	order = moveBefore(order, "projects", "cash_cost_allocations")
	order = moveBefore(order, "operations", "cash_openings")
	order = moveBefore(order, "operation_commands", "operation_voids")
	order = moveBefore(order, "operations", "operation_commands")
	order = moveBefore(order, "operations", "operation_voids")
	order = moveBefore(order, "party_roles", "party_ledgers")
	order = moveBefore(order, "party_ledgers", "ledger_entries")
	order = moveBefore(order, "operations", "ledger_entries")
	order = moveBefore(order, "operations", "party_openings")
	order = moveBefore(order, "party_ledgers", "customer_receipts")
	order = moveBefore(order, "operations", "customer_receipts")
	order = moveBefore(order, "money_accounts", "customer_receipts")
	order = moveBefore(order, "customer_receipts", "settlement_parts")
	order = moveBefore(order, "operations", "settlement_parts")
	for _, name := range order {
		id, err := CompanyInserters[name](ctx, tx, c.ID, c.UserID)
		if err != nil {
			t.Fatalf("fixture: inserting into %s as %s: %v", name, c.Role, err)
		}
		c.Rows[name] = id
		if name == "users" {
			c.UserID = id
		}
	}
	// quote_commands and quotes are inserted independently by the generic fixture. Keep the counter past every seeded number so
	// the first quote created through quote.Service cannot reuse an existing number.
	if _, err := tx.Exec(ctx, `UPDATE app.project_counters SET last_number = COALESCE((SELECT max(number) FROM app.projects WHERE tenant_id = $1), 0)
		WHERE tenant_id = $1`, c.ID); err != nil {
		t.Fatalf("fixture: aligning project counter: %v", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE app.quote_counters SET last_number = COALESCE((SELECT max(number) FROM app.quotes WHERE tenant_id = $1), 0)
		WHERE tenant_id = $1`, c.ID); err != nil {
		t.Fatalf("fixture: aligning quote counter: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	return c
}

func insertPartyLedger(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID, role, currency string) (ledgerID, partyID uuid.UUID, err error) {
	if err = tx.QueryRow(ctx, `INSERT INTO app.parties (tenant_id, name, search_name, kind)
		VALUES ($1, 'Fixture ledger party ' || gen_random_uuid()::text, 'fixture ledger party', 'person') RETURNING id`, tenantID).Scan(&partyID); err != nil {
		return uuid.Nil, uuid.Nil, err
	}
	if _, err = tx.Exec(ctx, `INSERT INTO app.party_roles (tenant_id, party_id, role) VALUES ($1, $2, $3)`, tenantID, partyID, role); err != nil {
		return uuid.Nil, uuid.Nil, err
	}
	err = tx.QueryRow(ctx, `INSERT INTO app.party_ledgers (tenant_id, party_id, role, currency)
		VALUES ($1, $2, $3, $4) RETURNING id`, tenantID, partyID, role, currency).Scan(&ledgerID)
	return ledgerID, partyID, err
}

func moveBefore(order []string, first, next string) []string {
	firstIndex, nextIndex := slices.Index(order, first), slices.Index(order, next)
	if firstIndex < 0 || nextIndex < 0 || firstIndex < nextIndex {
		return order
	}
	order = append(order[:firstIndex], order[firstIndex+1:]...)
	nextIndex = slices.Index(order, next)
	order = append(order, "")
	copy(order[nextIndex+1:], order[nextIndex:])
	order[nextIndex] = first
	return order
}

// Insert runs the inserter of table in tx (already switched to some role) for tenantID.
func Insert(ctx context.Context, tx pgx.Tx, table string, tenantID, userID uuid.UUID) (uuid.UUID, error) {
	in, ok := CompanyInserters[table]
	if !ok {
		return uuid.Nil, fmt.Errorf("fixture: no inserter for table %s", table)
	}
	return in(ctx, tx, tenantID, userID)
}

// insertProjectRow inserts a project with the customer, the customer role and the stage it points at, and returns the
// ids of the project and of the stage.
func insertProjectRow(ctx context.Context, tx pgx.Tx, tenantID, userID uuid.UUID) (project, stage uuid.UUID, err error) {
	var party uuid.UUID
	if err = tx.QueryRow(ctx, `INSERT INTO app.parties (tenant_id, name, search_name, kind)
		VALUES ($1, 'Fixture project customer', 'fixture project customer', 'person') RETURNING id`, tenantID).Scan(&party); err != nil {
		return uuid.Nil, uuid.Nil, err
	}
	if _, err = tx.Exec(ctx, `INSERT INTO app.party_roles (tenant_id, party_id, role) VALUES ($1, $2, 'customer')`, tenantID, party); err != nil {
		return uuid.Nil, uuid.Nil, err
	}
	if err = tx.QueryRow(ctx, `INSERT INTO app.stages (tenant_id, name, type, color, position)
		VALUES ($1, 'Fixture project stage ' || gen_random_uuid()::text, 'open', 'blue', 1) RETURNING id`, tenantID).Scan(&stage); err != nil {
		return uuid.Nil, uuid.Nil, err
	}
	err = tx.QueryRow(ctx, `INSERT INTO app.projects (tenant_id, number, name, search_name, customer_id, stage_id, currency, origin, revision,
			request_id, request_actor_id, request_hash)
		VALUES ($1, (SELECT coalesce(max(number), 0) + 1 FROM app.projects WHERE tenant_id = $1), 'Fixture project', 'fixture project',
			$2, $3, 'ARS', 'normal', 1, gen_random_uuid(), $4, repeat('0', 64)) RETURNING id`, tenantID, party, stage, userID).Scan(&project)
	return project, stage, err
}

func init() {
	CompanyInserters["purchases"] = insertPurchaseFixture
	CompanyInserters["ledger_cost_allocations"] = insertLedgerCostAllocationFixture
	CompanyInserters["supplier_payments"] = insertSupplierPaymentFixture
	CompanyInserters["supplier_credit_applications"] = insertSupplierCreditFixture
	CompanyInserters["payment_applications"] = insertPaymentApplicationFixture
	CompanyInserters["employee_charges"] = insertEmployeeChargeFixture
}

func insertEmployeeChargeFixture(ctx context.Context, tx pgx.Tx, tenantID, userID uuid.UUID) (uuid.UUID, error) {
	var partyID, ledgerID, categoryID, operationID, id uuid.UUID
	name := "Fixture employee " + uuid.NewString()
	if err := tx.QueryRow(ctx, `INSERT INTO app.parties (tenant_id,name,search_name,kind) VALUES ($1,$2,$2,'person') RETURNING id`, tenantID, name).Scan(&partyID); err != nil {
		return uuid.Nil, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO app.party_roles (tenant_id,party_id,role) VALUES ($1,$2,'employee')`, tenantID, partyID); err != nil {
		return uuid.Nil, err
	}
	if err := tx.QueryRow(ctx, `INSERT INTO app.party_ledgers (tenant_id,party_id,role,currency) VALUES ($1,$2,'employee','ARS') RETURNING id`, tenantID, partyID).Scan(&ledgerID); err != nil {
		return uuid.Nil, err
	}
	if err := tx.QueryRow(ctx, `INSERT INTO app.categories (tenant_id,name,type) VALUES ($1,$2,'expense') RETURNING id`, tenantID, "Fx employee "+uuid.NewString()).Scan(&categoryID); err != nil {
		return uuid.Nil, err
	}
	if err := tx.QueryRow(ctx, `INSERT INTO app.operations (tenant_id,owner,kind,effective_on,actor_user_id) VALUES ($1,'ledger','employee_charge',current_date,$2) RETURNING id`, tenantID, userID).Scan(&operationID); err != nil {
		return uuid.Nil, err
	}
	err := tx.QueryRow(ctx, `INSERT INTO app.employee_charges (tenant_id,operation_id,ledger_id,total_cents,currency,category_id,description,effective_on) VALUES ($1,$2,$3,100,'ARS',$4,'Fixture employee charge',current_date) RETURNING id`, tenantID, operationID, ledgerID, categoryID).Scan(&id)
	return id, err
}

func insertSupplierLedgerFixture(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID) (uuid.UUID, uuid.UUID, error) {
	var partyID, ledgerID uuid.UUID
	name := "Fixture supplier " + uuid.NewString()
	if err := tx.QueryRow(ctx, `INSERT INTO app.parties (tenant_id,name,search_name,kind) VALUES ($1,$2,$2,'person') RETURNING id`, tenantID, name).Scan(&partyID); err != nil {
		return uuid.Nil, uuid.Nil, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO app.party_roles (tenant_id,party_id,role) VALUES ($1,$2,'supplier')`, tenantID, partyID); err != nil {
		return uuid.Nil, uuid.Nil, err
	}
	if err := tx.QueryRow(ctx, `INSERT INTO app.party_ledgers (tenant_id,party_id,role,currency) VALUES ($1,$2,'supplier','ARS') RETURNING id`, tenantID, partyID).Scan(&ledgerID); err != nil {
		return uuid.Nil, uuid.Nil, err
	}
	return partyID, ledgerID, nil
}

func insertPurchaseFixture(ctx context.Context, tx pgx.Tx, tenantID, userID uuid.UUID) (uuid.UUID, error) {
	_, ledgerID, err := insertSupplierLedgerFixture(ctx, tx, tenantID)
	if err != nil {
		return uuid.Nil, err
	}
	var categoryID, operationID, purchaseID uuid.UUID
	if err = tx.QueryRow(ctx, `INSERT INTO app.categories (tenant_id,name,type) VALUES ($1,$2,'expense') RETURNING id`, tenantID, "Fx purchase "+uuid.NewString()).Scan(&categoryID); err != nil {
		return uuid.Nil, err
	}
	if err = tx.QueryRow(ctx, `INSERT INTO app.operations (tenant_id,owner,kind,effective_on,actor_user_id) VALUES ($1,'ledger','supplier_purchase',current_date,$2) RETURNING id`, tenantID, userID).Scan(&operationID); err != nil {
		return uuid.Nil, err
	}
	err = tx.QueryRow(ctx, `INSERT INTO app.purchases (tenant_id,operation_id,ledger_id,total_cents,currency,category_id,description,effective_on) VALUES ($1,$2,$3,100,'ARS',$4,'Fixture purchase',current_date) RETURNING id`, tenantID, operationID, ledgerID, categoryID).Scan(&purchaseID)
	return purchaseID, err
}

func insertLedgerCostAllocationFixture(ctx context.Context, tx pgx.Tx, tenantID, userID uuid.UUID) (uuid.UUID, error) {
	purchaseID, err := insertPurchaseFixture(ctx, tx, tenantID, userID)
	if err != nil {
		return uuid.Nil, err
	}
	projectID, _, err := insertProjectRow(ctx, tx, tenantID, userID)
	if err != nil {
		return uuid.Nil, err
	}
	var operationID uuid.UUID
	if err = tx.QueryRow(ctx, `SELECT operation_id FROM app.purchases WHERE tenant_id=$1 AND id=$2`, tenantID, purchaseID).Scan(&operationID); err != nil {
		return uuid.Nil, err
	}
	var id uuid.UUID
	err = tx.QueryRow(ctx, `INSERT INTO app.ledger_cost_allocations (tenant_id,operation_id,project_id,origin_kind,purchase_id,amount_cents,currency,mode,effective_on) VALUES ($1,$2,$3,'purchase',$4,50,'ARS','amount',current_date) RETURNING id`, tenantID, operationID, projectID, purchaseID).Scan(&id)
	return id, err
}

func insertSupplierPaymentFixture(ctx context.Context, tx pgx.Tx, tenantID, userID uuid.UUID) (uuid.UUID, error) {
	_, ledgerID, err := insertSupplierLedgerFixture(ctx, tx, tenantID)
	if err != nil {
		return uuid.Nil, err
	}
	var categoryID, operationID, id uuid.UUID
	if err = tx.QueryRow(ctx, `INSERT INTO app.categories (tenant_id,name,type) VALUES ($1,$2,'expense') RETURNING id`, tenantID, "Fx payment "+uuid.NewString()).Scan(&categoryID); err != nil {
		return uuid.Nil, err
	}
	if err = tx.QueryRow(ctx, `INSERT INTO app.operations (tenant_id,owner,kind,effective_on,actor_user_id) VALUES ($1,'ledger','supplier_payment',current_date,$2) RETURNING id`, tenantID, userID).Scan(&operationID); err != nil {
		return uuid.Nil, err
	}
	err = tx.QueryRow(ctx, `INSERT INTO app.supplier_payments (tenant_id,operation_id,ledger_id,total_cents,currency,category_id,category_mode,application_mode,description,effective_on) VALUES ($1,$2,$3,100,'ARS',$4,'explicit','automatic','Fixture payment',current_date) RETURNING id`, tenantID, operationID, ledgerID, categoryID).Scan(&id)
	return id, err
}

func insertSupplierCreditFixture(ctx context.Context, tx pgx.Tx, tenantID, userID uuid.UUID) (uuid.UUID, error) {
	_, ledgerID, err := insertSupplierLedgerFixture(ctx, tx, tenantID)
	if err != nil {
		return uuid.Nil, err
	}
	var operationID, id uuid.UUID
	if err = tx.QueryRow(ctx, `INSERT INTO app.operations (tenant_id,owner,kind,effective_on,actor_user_id) VALUES ($1,'ledger','supplier_credit_application',current_date,$2) RETURNING id`, tenantID, userID).Scan(&operationID); err != nil {
		return uuid.Nil, err
	}
	err = tx.QueryRow(ctx, `INSERT INTO app.supplier_credit_applications (tenant_id,operation_id,ledger_id,amount_cents,currency,application_mode,description,effective_on) VALUES ($1,$2,$3,50,'ARS','automatic','Fixture credit',current_date) RETURNING id`, tenantID, operationID, ledgerID).Scan(&id)
	return id, err
}

func insertPaymentApplicationFixture(ctx context.Context, tx pgx.Tx, tenantID, userID uuid.UUID) (uuid.UUID, error) {
	_, ledgerID, err := insertSupplierLedgerFixture(ctx, tx, tenantID)
	if err != nil {
		return uuid.Nil, err
	}
	var categoryID, purchaseOperationID, purchaseID, paymentOperationID, paymentID, id uuid.UUID
	if err = tx.QueryRow(ctx, `INSERT INTO app.categories (tenant_id,name,type) VALUES ($1,$2,'expense') RETURNING id`, tenantID, "Fx apply "+uuid.NewString()).Scan(&categoryID); err != nil {
		return uuid.Nil, err
	}
	if err = tx.QueryRow(ctx, `INSERT INTO app.operations (tenant_id,owner,kind,effective_on,actor_user_id) VALUES ($1,'ledger','supplier_purchase',current_date,$2) RETURNING id`, tenantID, userID).Scan(&purchaseOperationID); err != nil {
		return uuid.Nil, err
	}
	if err = tx.QueryRow(ctx, `INSERT INTO app.purchases (tenant_id,operation_id,ledger_id,total_cents,currency,category_id,description,effective_on) VALUES ($1,$2,$3,100,'ARS',$4,'Fixture target purchase',current_date) RETURNING id`, tenantID, purchaseOperationID, ledgerID, categoryID).Scan(&purchaseID); err != nil {
		return uuid.Nil, err
	}
	if err = tx.QueryRow(ctx, `INSERT INTO app.operations (tenant_id,owner,kind,effective_on,actor_user_id) VALUES ($1,'ledger','supplier_payment',current_date,$2) RETURNING id`, tenantID, userID).Scan(&paymentOperationID); err != nil {
		return uuid.Nil, err
	}
	if err = tx.QueryRow(ctx, `INSERT INTO app.supplier_payments (tenant_id,operation_id,ledger_id,total_cents,currency,category_id,category_mode,application_mode,description,effective_on) VALUES ($1,$2,$3,50,'ARS',$4,'explicit','automatic','Fixture source payment',current_date) RETURNING id`, tenantID, paymentOperationID, ledgerID, categoryID).Scan(&paymentID); err != nil {
		return uuid.Nil, err
	}
	err = tx.QueryRow(ctx, `INSERT INTO app.payment_applications (tenant_id,ledger_id,operation_id,source_payment_id,target_purchase_id,amount_cents,currency) VALUES ($1,$2,$3,$4,$5,50,'ARS') RETURNING id`, tenantID, ledgerID, paymentOperationID, paymentID, purchaseID).Scan(&id)
	return id, err
}

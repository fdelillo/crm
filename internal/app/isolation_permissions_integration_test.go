//go:build integration

package app_test

import (
	"context"
	"net/http"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/app"
	"github.com/fdelillo/crm/internal/cash"
	"github.com/fdelillo/crm/internal/ledger"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/clock"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/fdelillo/crm/internal/testsupport/filefixture"
	"github.com/fdelillo/crm/internal/testsupport/fixture/e2e"
	"github.com/google/uuid"
)

// T-B802: anonymous/operator/admin outcomes are literal, never inferred from chi/authz.
// This table must cover the same complete set as T-B801 and the OpenAPI document.
var isolationPermissions = map[string][3]int{
	"GET /api/v1/industry-templates":                                      {200, 200, 200},
	"POST /api/v1/auth/signup":                                            {201, 201, 201},
	"POST /api/v1/auth/login":                                             {200, 200, 200},
	"POST /api/v1/auth/logout":                                            {204, 204, 204},
	"POST /api/v1/auth/password-reset":                                    {202, 202, 202},
	"POST /api/v1/auth/password-reset/confirm":                            {204, 204, 204},
	"POST /api/v1/auth/email-verification/confirm":                        {204, 204, 204},
	"POST /api/v1/auth/email-verification/resend":                         {401, 202, 202},
	"POST /api/v1/auth/invitations/preview":                               {200, 200, 200},
	"POST /api/v1/auth/invitations/accept":                                {201, 201, 201},
	"GET /api/v1/me":                                                      {401, 200, 200},
	"GET /api/v1/tenant":                                                  {401, 200, 200},
	"PATCH /api/v1/tenant":                                                {401, 403, 200},
	"GET /api/v1/tenant/logo":                                             {401, 200, 200},
	"PUT /api/v1/tenant/logo":                                             {401, 403, 200},
	"DELETE /api/v1/tenant/logo":                                          {401, 403, 204},
	"GET /api/v1/users":                                                   {401, 403, 200},
	"POST /api/v1/users/invitations":                                      {401, 403, 201},
	"PUT /api/v1/users/{userId}/role":                                     {401, 403, 200},
	"POST /api/v1/users/{userId}/deactivate":                              {401, 403, 200},
	"POST /api/v1/users/{userId}/reactivate":                              {401, 403, 200},
	"GET /api/v1/stages":                                                  {401, 200, 200},
	"POST /api/v1/stages":                                                 {401, 403, 201},
	"PATCH /api/v1/stages/{stageId}":                                      {401, 403, 200},
	"DELETE /api/v1/stages/{stageId}":                                     {401, 403, 204},
	"POST /api/v1/stages/{stageId}/move":                                  {401, 403, 200},
	"GET /api/v1/categories":                                              {401, 200, 200},
	"POST /api/v1/categories":                                             {401, 403, 201},
	"PATCH /api/v1/categories/{categoryId}":                               {401, 403, 200},
	"POST /api/v1/categories/{categoryId}/archive":                        {401, 403, 200},
	"POST /api/v1/categories/{categoryId}/restore":                        {401, 403, 200},
	"GET /api/v1/catalog-items":                                           {401, 200, 200},
	"POST /api/v1/catalog-items":                                          {401, 403, 201},
	"GET /api/v1/catalog-items/{catalogItemId}":                           {401, 200, 200},
	"PATCH /api/v1/catalog-items/{catalogItemId}":                         {401, 403, 200},
	"POST /api/v1/catalog-items/{catalogItemId}/archive":                  {401, 403, 200},
	"POST /api/v1/catalog-items/{catalogItemId}/restore":                  {401, 403, 200},
	"GET /api/v1/settings/labels":                                         {401, 200, 200},
	"PUT /api/v1/settings/labels":                                         {401, 403, 200},
	"GET /api/v1/settings/quote-defaults":                                 {401, 200, 200},
	"PUT /api/v1/settings/quote-defaults":                                 {401, 403, 200},
	"GET /api/v1/projects":                                                {401, 200, 200},
	"POST /api/v1/projects":                                               {401, 201, 201},
	"POST /api/v1/projects/ongoing":                                       {401, 403, 409},
	"GET /api/v1/projects/{projectId}":                                    {401, 200, 200},
	"PATCH /api/v1/projects/{projectId}":                                  {401, 200, 200},
	"PUT /api/v1/projects/{projectId}/stage":                              {401, 200, 200},
	"PUT /api/v1/projects/{projectId}/archive":                            {401, 200, 200},
	"DELETE /api/v1/projects/{projectId}/archive":                         {401, 200, 200},
	"GET /api/v1/projects/{projectId}/stage-history":                      {401, 200, 200},
	"GET /api/v1/projects/{projectId}/currency-history":                   {401, 200, 200},
	"GET /api/v1/projects/{projectId}/notes":                              {401, 200, 200},
	"POST /api/v1/projects/{projectId}/notes":                             {401, 201, 201},
	"GET /api/v1/projects/{projectId}/attachments":                        {401, 200, 200},
	"POST /api/v1/projects/{projectId}/attachments":                       {401, 201, 201},
	"DELETE /api/v1/projects/{projectId}/attachments/{attachmentId}":      {401, 204, 204},
	"GET /api/v1/projects/{projectId}/attachments/{attachmentId}/content": {401, 200, 200},
	"GET /api/v1/projects/{projectId}/finance":                            {401, 409, 409},
	"GET /api/v1/projects/{projectId}/receipts":                           {401, 409, 409},
	"GET /api/v1/projects/{projectId}/adjustments":                        {401, 409, 409},
	"POST /api/v1/projects/{projectId}/adjustments":                       {401, 403, 409},
	"POST /api/v1/projects/{projectId}/adjustments/{adjustmentId}/void":   {401, 403, 409},
	"GET /api/v1/projects/{projectId}/payment-schedule/history":           {401, 409, 409},
	"GET /api/v1/projects/{projectId}/payment-schedule":                   {401, 409, 409},
	"PUT /api/v1/projects/{projectId}/payment-schedule":                   {401, 409, 409},
	"DELETE /api/v1/projects/{projectId}/payment-schedule":                {401, 409, 409},
	"POST /api/v1/projects/{projectId}/opening/void":                      {401, 403, 409},
	"GET /api/v1/projects/{projectId}/costs":                              {401, 403, 409},
	"POST /api/v1/projects/{projectId}/margin-query":                      {401, 403, 409},
	"GET /api/v1/projects/{projectId}/quotes":                             {401, 200, 200},
	"POST /api/v1/projects/{projectId}/quotes":                            {401, 201, 201},
	"GET /api/v1/quotes/{quoteId}":                                        {401, 200, 200},
	"PUT /api/v1/quotes/{quoteId}":                                        {401, 200, 200},
	"POST /api/v1/quotes/{quoteId}/duplicate":                             {401, 201, 201},
	"POST /api/v1/quotes/{quoteId}/discard":                               {401, 200, 200},
	"POST /api/v1/quotes/{quoteId}/cancel":                                {401, 403, 200},
	"POST /api/v1/quotes/{quoteId}/preview":                               {401, 200, 200},
	"POST /api/v1/quotes/{quoteId}/approve":                               {401, 403, 409},
	"POST /api/v1/quotes/{quoteId}/void-approval":                         {401, 403, 409},
	"POST /api/v1/quotes/{quoteId}/send":                                  {401, 200, 200},
	"GET /api/v1/quotes/{quoteId}/pdf":                                    {401, 200, 200},
	"GET /api/v1/quotes/{quoteId}/share":                                  {401, 200, 200},
	"POST /api/v1/quotes/{quoteId}/revoke-link":                           {401, 403, 200},
	// The signed address is the authorization: a session adds nothing and takes nothing (005/ADR-039).
	"GET /api/v1/public/quotes/{tenantId}/{linkId}/{signature}/pdf": {200, 200, 200},
	"GET /api/v1/parties":                                                     {401, 200, 200},
	"POST /api/v1/parties":                                                    {401, 201, 201},
	"POST /api/v1/parties/possible-duplicates":                                {401, 200, 200},
	"GET /api/v1/parties/{partyId}":                                           {401, 200, 200},
	"PATCH /api/v1/parties/{partyId}":                                         {401, 200, 200},
	"POST /api/v1/parties/{partyId}/archive":                                  {401, 403, 200},
	"POST /api/v1/parties/{partyId}/restore":                                  {401, 403, 200},
	"GET /api/v1/parties/{partyId}/ledgers/{role}":                            {401, 503, 503},
	"GET /api/v1/parties/{partyId}/ledgers/{role}/entries":                    {401, 503, 503},
	"POST /api/v1/parties/{partyId}/ledgers/{role}/openings":                  {401, 403, 503},
	"GET /api/v1/ledger-operations/{operationId}":                             {401, 403, 404},
	"GET /api/v1/customer-receipts/{receiptId}":                               {401, 503, 503},
	"POST /api/v1/customer-receipts":                                          {401, 503, 503},
	"POST /api/v1/purchases":                                                  {401, 403, 503},
	"GET /api/v1/purchases":                                                   {401, 403, 503},
	"GET /api/v1/purchases/{purchaseId}":                                      {401, 403, 503},
	"PUT /api/v1/parties/{partyId}/roles/{role}":                              {401, 200, 200},
	"DELETE /api/v1/parties/{partyId}/roles/{role}":                           {401, 204, 204},
	"GET /api/v1/money-account-options":                                       {401, 200, 200},
	"GET /api/v1/operations/{operationId}":                                    {401, 403, 200},
	"GET /api/v1/money-accounts/{accountId}/movements":                        {401, 403, 200},
	"POST /api/v1/money-accounts":                                             {401, 403, 201},
	"GET /api/v1/money-accounts":                                              {401, 403, 200},
	"GET /api/v1/money-accounts/{accountId}":                                  {401, 403, 200},
	"POST /api/v1/operations/{operationId}/void":                              {401, 403, 200},
	"PATCH /api/v1/money-accounts/{accountId}":                                {401, 403, 200},
	"POST /api/v1/money-accounts/{accountId}/opening":                         {401, 403, 409},
	"POST /api/v1/money-accounts/{accountId}/archive":                         {401, 403, 409},
	"POST /api/v1/money-accounts/{accountId}/restore":                         {401, 403, 200},
	"POST /api/v1/money-accounts/{accountId}/cash-count-preview":              {401, 403, 409},
	"GET /api/v1/money-accounts/{accountId}/cash-counts":                      {401, 403, 409},
	"POST /api/v1/money-accounts/{accountId}/cash-counts":                     {401, 403, 409},
	"GET /api/v1/operations/{operationId}/attachments":                        {401, 403, 409},
	"POST /api/v1/operations/{operationId}/attachments":                       {401, 403, 409},
	"DELETE /api/v1/operations/{operationId}/attachments/{attachmentId}":      {401, 403, 409},
	"GET /api/v1/operations/{operationId}/attachments/{attachmentId}/content": {401, 403, 409},
	"POST /api/v1/cash-expenses":                                              {401, 403, 404},
	"POST /api/v1/cash-incomes":                                               {401, 403, 404},
	"POST /api/v1/cash-transfers":                                             {401, 403, 201},
}

func permissionRequest(t *testing.T, f *e2e.Scenario, key string) (path, ct string, body []byte) {
	t.Helper()
	path = strings.SplitN(key, " ", 2)[1]
	ct = "application/json"
	switch isolationCases[key] {
	case "duplicate_signup":
		body = signupBody("signup-" + uuid.NewString() + "@example.test")
	case "login":
		body = jsonBody(map[string]string{"email": f.B.Users["operator"].Email, "password": e2e.Password})
	case "reset_request":
		body = jsonBody(map[string]string{"email": f.B.Users["operator"].Email})
	case "reset_confirm":
		body = jsonBody(map[string]string{"token": f.B.Reset, "password": e2e.NewPassword})
	case "verification_confirm":
		body = jsonBody(map[string]string{"token": f.B.Verification})
	case "invitation_preview":
		body = jsonBody(map[string]string{"token": f.B.Invitation})
	case "invitation_accept":
		body = jsonBody(map[string]string{"token": f.B.Invitation, "name": "Accepted B", "password": e2e.Password})
	case "patch":
		body = []byte(`{"name":"Updated A"}`)
	case "logo_put":
		body, ct = logoMultipart(t, f.A.Logo, "file")
	case "invite":
		body = jsonBody(map[string]string{"email": "new-" + uuid.NewString() + "@example.test", "role": "operator"})
	case "stage_create":
		body = []byte(`{"name":"Instalación","type":"open","color":"teal"}`)
	case "foreign_stage_id":
		stages, err := f.Settings.ListStages(context.Background(), f.A.Users["admin"].Principal)
		if err != nil {
			t.Fatal(err)
		}
		// Aprobado (2nd) can be deleted, renamed or moved without breaking the pipeline.
		path = strings.ReplaceAll(path, "{stageId}", stages[1].ID.String())
		switch {
		case strings.HasSuffix(path, "/move"):
			body = []byte(`{"position":3}`)
		case strings.HasPrefix(key, "PATCH "):
			body = []byte(`{"name":"Renombrada"}`)
		}
	case "category_create":
		body = []byte(`{"name":"Combustible","type":"expense"}`)
	case "foreign_category_id":
		// A category of the company, so the administrator gets a 200 from rename, archive and restore alike.
		own, err := f.Settings.CreateCategory(context.Background(), f.A.Users["admin"].Principal, "Combustible", "expense", settings.RequestMeta{})
		if err != nil {
			t.Fatal(err)
		}
		path = strings.ReplaceAll(path, "{categoryId}", own.ID.String())
		if strings.HasPrefix(key, "PATCH ") {
			body = []byte(`{"name":"Renombrada"}`)
		}
	case "catalog_item_create":
		body = []byte(`{"name":"Portón corredizo","unit":"unit"}`)
	case "catalog_item_list", "labels_read", "quote_defaults_read":
	case "labels_replace":
		body = []byte(`{"project":{"singular":"Obra","plural":"Obras","gender":"feminine"},"customer":{"singular":"Comitente","plural":"Comitentes","gender":"masculine"},"quote":{"singular":"Cotización","plural":"Cotizaciones","gender":"feminine"}}`)
	case "quote_defaults_replace":
		body = []byte(`{"validity_days":30,"terms":"Pago a 30 días"}`)
	case "foreign_catalog_item_id":
		// An item of the company, so the administrator gets a 200 from every operation.
		own, err := f.Settings.CreateCatalogItem(context.Background(), f.A.Users["admin"].Principal, settings.NewCatalogItem{Name: "Portón corredizo", Unit: "unit"}, settings.RequestMeta{})
		if err != nil {
			t.Fatal(err)
		}
		path = strings.ReplaceAll(path, "{catalogItemId}", own.ID.String())
		if strings.HasPrefix(key, "PATCH ") {
			body = []byte(`{"name":"Renombrado"}`)
		}
	case "party_list":
	case "party_create":
		body = []byte(`{"name":"Juan Pérez","phones":[{"number":"11 4567-8901"}],"roles":["customer"]}`)
	case "party_duplicates":
		body = []byte(`{"phones":["11 4567-8901"]}`)
	case "foreign_party_id":
		// A party of the company, so the administrator and the operator get a 200 from the read and from the edit.
		// T-003-B603: for the role routes it is a customer and supplier, so the customer role is there to be assigned again
		// (a 200 with nothing to change) or removed (a 204) by the operator and by the administrator alike. Having the supplier
		// role, the operator gets a 403 from archive and restore (T-003-B703).
		own := createPartyAs(t, f, f.A, "Juan Pérez", "11 4567-8901", party.RoleCustomer, party.RoleSupplier)
		path = strings.ReplaceAll(path, "{partyId}", own.ID.String())
		path = strings.ReplaceAll(path, "{role}", "customer")
		switch {
		case strings.HasPrefix(key, "PATCH "):
			body = []byte(`{"name":"Renombrado"}`)
		case strings.HasPrefix(key, "PUT "):
			body = []byte(`{}`)
		}
	case "ledger_read", "ledger_entries", "ledger_opening":
		path = strings.ReplaceAll(path, "{partyId}", uuid.NewString())
		path = strings.ReplaceAll(path, "{role}", "customer")
		if isolationCases[key] == "ledger_opening" {
			body = jsonBody(map[string]any{"request_id": uuid.NewString(), "balance": map[string]any{"amount_cents": 100, "currency": "ARS"},
				"effective_on": time.Now().UTC().Format("2006-01-02"), "description": "Test", "confirm_residual": true})
		}
	case "project_list", "project_unavailable":
	case "project_create":
		// A customer of the company, so both users get their 201.
		customer := createPartyAs(t, f, f.A, "Cliente propio", "11 4567-8901")
		body = []byte(`{"request_id":"` + uuid.NewString() + `","name":"Casa","customer_id":"` + customer.ID.String() + `","currency":"ARS"}`)
	case "foreign_project_id":
		// A project of the company, so the permission is the only thing that decides between 200 or 409 and 403.
		customer := createPartyAs(t, f, f.A, "Cliente propio", "11 4567-8901")
		own := createProjectAs(t, f, f.A, customer.ID, "Casa propia")
		path = strings.ReplaceAll(strings.ReplaceAll(path, "{projectId}", own.ID.String()), "{adjustmentId}", uuid.NewString())
		if strings.Contains(path, "{attachmentId}") {
			// A file the operator uploaded: its author and the administrator may both retire it (whoever else may not is in the HTTP test of the files).
			path = strings.ReplaceAll(path, "{attachmentId}", uploadPDFAs(t, f, f.A, own.ID).String())
		}
		switch strings.SplitN(key, " ", 2)[0] {
		case "PATCH":
			body = []byte(`{"expected_revision":1,"name":"Casa corregida"}`)
		case "DELETE":
			if strings.HasSuffix(path, "/archive") {
				body = []byte(`{"expected_revision":1}`) // the project is not archived: restoring it is the same 200 for both roles
			}
		case "PUT":
			if strings.HasSuffix(path, "/archive") {
				body = []byte(`{"expected_revision":1}`)
			} else if strings.HasSuffix(path, "/stage") {
				// A stage of the company other than the one the project starts in, so the move is a real 200.
				stages, err := f.Settings.ListStages(context.Background(), f.A.Users["admin"].Principal)
				if err != nil || len(stages) < 2 {
					t.Fatalf("stages: %v %v", stages, err)
				}
				body = []byte(`{"expected_revision":1,"stage_id":"` + stages[1].ID.String() + `"}`)
			} else {
				body = []byte(`{}`)
			}
		case "POST":
			if strings.HasSuffix(path, "/notes") {
				body = []byte(`{"request_id":"` + uuid.NewString() + `","body":"Una nota"}`)
			} else if strings.HasSuffix(path, "/quotes") {
				body = []byte(`{"request_id":"` + uuid.NewString() + `","title":"Propuesta"}`)
			} else if strings.HasSuffix(path, "/attachments") {
				body, ct = attachmentMultipart(t, uuid.NewString(), filefixture.PDF())
			} else {
				body = []byte(`{}`)
			}
		}
	case "foreign_quote_id":
		// A quote of the company, so the permission and the missing providers are the only things that decide between 200, 409
		// and 403 (005/INV-9, INV-10).
		own := createQuoteAs(t, f, f.A, "Propuesta propia")
		path = strings.ReplaceAll(path, "{quoteId}", own.ID.String())
		switch {
		case strings.HasSuffix(key, "/duplicate"):
			// T-005-B301 (005/P-2, DD-8): both roles copy and discard; only an administrator cancels.
			body = []byte(`{"request_id":"` + uuid.NewString() + `","expected_revision":1,"expected_project_revision":1}`)
		case strings.HasSuffix(key, "/discard"):
			body = []byte(`{"request_id":"` + uuid.NewString() + `","expected_revision":1}`)
		case strings.HasSuffix(key, "/cancel"):
			body = []byte(`{"request_id":"` + uuid.NewString() + `","expected_revision":1,"reason":"Matriz de permisos"}`)
		case strings.HasSuffix(key, "/preview"):
			// T-005-B403 (005/DD-8): both roles preview a draft, which needs an item and a total to be a document.
			writeContent(t, f, f.A, own)
			body = []byte(`{"expected_revision":2}`)
		case strings.HasSuffix(key, "/send"):
			// T-005-B501 (005/P-2): both roles send, download and share; only an administrator closes the link.
			writeContent(t, f, f.A, own)
			body = []byte(sendBody(uuid.NewString(), 2, 1))
		case strings.HasSuffix(key, "/pdf"), strings.HasSuffix(key, "/share"):
			sendQuoteAs(t, f, f.A, own)
		case strings.HasSuffix(key, "/revoke-link"):
			sendQuoteAs(t, f, f.A, own)
			body = []byte(retireBody(uuid.NewString(), 3, "Matriz de permisos"))
		case strings.HasPrefix(key, "POST "):
			body = []byte(`{}`)
		case strings.HasPrefix(key, "PUT "):
			// T-005-B204 (005/DD-8): both roles replace a draft of the company (quotes.manage and projects.manage).
			body = []byte(`{"request_id":"` + uuid.NewString() + `","expected_revision":1,"title":"Propuesta propia","validity_days":15,"terms":null,` +
				`"observations":null,"discount":null,"vat":{"kind":"none"},"payment_terms":[],` +
				`"items":[{"description":"Portón","unit":"unit","quantity":"1","unit_price":{"amount_cents":100,"currency":"ARS"}}]}`)
		}
	case "public_quote_link":
		own := createQuoteAs(t, f, f.A, "Propuesta propia")
		sendQuoteAs(t, f, f.A, own)
		path = publicPathAs(t, f, f.A, own.ID)
	case "foreign_id":
		target := f.A.Users["operator"].ID
		if strings.HasSuffix(path, "/reactivate") {
			target = f.A.Users["disabled_password"].ID
		}
		path = strings.ReplaceAll(path, "{userId}", target.String())
		if strings.HasSuffix(path, "/role") {
			body = []byte(`{"role":"admin"}`)
		}
	case "cash_account_create":
		body = jsonBody(cash.CreateAccountCommand{RequestID: uuid.New(), Name: "Permission matrix account", Type: "bank", Currency: "ARS",
			OpeningBalance: cash.Money{AmountCents: 0, Currency: "ARS"}, OpeningDate: time.Now().UTC().Format("2006-01-02")})
	case "cash_void":
		body = jsonBody(cash.VoidCommand{RequestID: uuid.New(), Reason: "Permission matrix void"})
	case "purchase_create":
		body = []byte(`{"request_id":"` + uuid.NewString() + `","supplier_id":"` + uuid.NewString() + `","effective_on":"2027-01-01","purchase":{"amount":{"amount_cents":100,"currency":"ARS"},"category_id":"` + uuid.NewString() + `","description":"Permission matrix","allocations":[]}}`)
	case "purchase_list":
		path += "?supplier_id=" + uuid.NewString()
	case "purchase_read":
		path = strings.ReplaceAll(path, "{purchaseId}", uuid.NewString())
	case "cash_account_guard":
		switch {
		case strings.HasPrefix(key, "PATCH "):
			body = jsonBody(cash.AccountUpdateCommand{RequestID: uuid.New(), ExpectedRevision: 1, Name: stringPointer("Renamed permission account")})
		case strings.HasSuffix(path, "/restore"):
			body = jsonBody(cash.RevisionCommand{RequestID: uuid.New(), ExpectedRevision: 1})
		case strings.HasSuffix(path, "/opening"):
			body = jsonBody(cash.OpeningCommand{RequestID: uuid.New(), ExpectedRevision: 1, Balance: cash.Money{AmountCents: 10, Currency: "ARS"}, EffectiveOn: time.Now().UTC().Format("2006-01-02")})
		case strings.HasSuffix(path, "/archive"):
			body = jsonBody(cash.RevisionCommand{RequestID: uuid.New(), ExpectedRevision: 1})
		default:
			body = []byte(`{}`)
		}
	case "cash_financial_guard":
		if strings.HasSuffix(path, "/cash-transfers") {
			body = []byte(`{"request_id":"` + uuid.NewString() + `","effective_on":"` + time.Now().UTC().Format("2006-01-02") + `","source_account_id":"00000000-0000-0000-0000-000000000001","destination_account_id":"00000000-0000-0000-0000-000000000002","source_amount":{"amount_cents":1,"currency":"ARS"},"destination_amount":{"amount_cents":1,"currency":"ARS"}}`)
		} else {
			body = []byte(`{"request_id":"` + uuid.NewString() + `","effective_on":"2026-12-30","account_id":"` + uuid.NewString() + `","amount":{"amount_cents":1,"currency":"ARS"},"category_id":"` + uuid.NewString() + `","description":"Permission matrix validation"}`)
		}
	}
	if len(body) == 0 {
		ct = ""
	}
	return
}

func stringPointer(value string) *string { return &value }

// T-B802 (FR-007): anonymous, operator and administrator outcomes for every endpoint are the literal declared ones.
func TestIsolationPermissionMatrix(t *testing.T) {
	api := app.BuildAPIRouter(nil, nil, nil, nil, nil, nil, clock.Real{}, discardLogger(), (*cash.Service)(nil), nil)
	routeCoverage(t, api)
	for key := range isolationCases {
		if _, ok := isolationPermissions[key]; !ok {
			t.Errorf("missing permission case: %s", key)
		}
	}
	for key := range isolationPermissions {
		if _, ok := isolationCases[key]; !ok {
			t.Errorf("permission case without isolation route: %s", key)
		}
	}
	if t.Failed() {
		return
	}
	keys := make([]string, 0, len(isolationPermissions))
	for key := range isolationPermissions {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		wants := isolationPermissions[key]
		for i, actor := range []string{"anonymous", "operator", "admin"} {
			t.Run(key+"/"+actor, func(t *testing.T) {
				f := newCashScenario(t)
				var cashService *cash.Service
				if strings.Contains(key, "/money-account") || strings.Contains(key, "/operations/") || strings.Contains(key, "/cash-") {
					cashService = cash.NewService(f.Runner, audit.NewRecorder(), f.Companies, f.Users, f.Settings, f.Clock, cash.LabelProviders{Parties: f.Parties, Projects: f.Projects})
				}
				var ledgerService *ledger.Service
				if strings.Contains(key, "/ledger-operations/") {
					ledgerService = ledger.NewService(f.Runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
				}
				api := app.BuildAPIRouter(f.Users, f.Companies, f.Settings, f.Parties, f.Projects, f.Quotes, f.Clock, f.Logger, cashService, ledgerService)
				h := isolationRoot(t, f, api)
				if key == "POST /api/v1/users/invitations" {
					f.VerifyAdmin(t, f.A) // DD-46: only a verified administrator invites
				}
				path, ct, body := permissionRequest(t, f, key)
				if key == "POST /api/v1/cash-transfers" {
					source := createIsolationCashAccount(t, f, cashService, f.A, "Transfer source")
					destination := createIsolationCashAccount(t, f, cashService, f.A, "Transfer destination")
					currency := f.A.Details.BaseCurrency
					body = jsonBody(cash.TransferCommand{RequestID: uuid.New(), EffectiveOn: time.Now().UTC().Format("2006-01-02"),
						SourceAccountID: *source.AccountID, DestinationAccountID: *destination.AccountID,
						SourceAmount: cash.Money{AmountCents: 1, Currency: currency}, DestinationAmount: cash.Money{AmountCents: 1, Currency: currency}})
				}
				if cashService != nil && (strings.Contains(path, "{accountId}") || strings.Contains(path, "{operationId}")) {
					own := createIsolationCashAccount(t, f, cashService, f.A, "Permission matrix account")
					path = strings.ReplaceAll(path, "{accountId}", own.AccountID.String())
					path = strings.ReplaceAll(path, "{operationId}", own.OperationID.String())
					path = strings.ReplaceAll(path, "{attachmentId}", uuid.NewString())
				}
				// A well-formed request reaches the service, which this matrix leaves out.
				path = strings.ReplaceAll(path, "{receiptId}", uuid.NewString())
				if strings.Contains(path, "/ledger-operations/") {
					path = strings.ReplaceAll(path, "{operationId}", uuid.NewString())
				}
				if key == "POST /api/v1/customer-receipts" {
					part := map[string]any{"medium": "money_account", "account_id": uuid.NewString(), "cash_amount": map[string]any{"amount_cents": 1, "currency": "ARS"}}
					ct, body = "application/json", jsonBody(map[string]any{"request_id": uuid.NewString(), "customer_id": uuid.NewString(),
						"effective_on": time.Now().UTC().Format("2006-01-02"), "amount": map[string]any{"amount_cents": 1, "currency": "ARS"},
						"description": "Permission", "confirm_credit": true, "settlements": []any{part}})
				}
				method := strings.SplitN(key, " ", 2)[0]
				var cookie *http.Cookie
				if actor != "anonymous" {
					cookie = f.A.Users[actor].Cookie
				}
				before := f.Snapshot(t, f.A.ID)
				// Each protected route rejects invited/disabled users even with actual session cookies.
				if wants[0] == 401 {
					for _, company := range []e2e.Company{f.A, f.B} {
						for _, state := range []string{"invited", "disabled_password", "disabled_no_password"} {
							t.Run(company.ID.String()+"/"+state, func(t *testing.T) {
								isolationRequest(t, h, context.Background(), company.Users[state].Cookie, method, path, ct, body, "", 401)
							})
						}
					}
				}
				isolationRequest(t, h, context.Background(), cookie, method, path, ct, body, "", wants[i])
				if wants[i] == 403 || wants[i] == 401 {
					assertUnchanged(t, f, f.A.ID, before)
				}
				if wants[1] == 403 && actor == "operator" {
					// Permission precedes decoding, even when a service also checks it later.
					isolationRequest(t, h, context.Background(), cookie, method, path, "application/json", []byte(`{"broken":`), "", 403)
					if strings.Contains(key, "{userId}") {
						for _, id := range []uuid.UUID{f.B.Users["operator"].ID, uuid.New()} {
							foreign := strings.ReplaceAll(strings.SplitN(key, " ", 2)[1], "{userId}", id.String())
							isolationRequest(t, h, context.Background(), cookie, method, foreign, ct, body, "", 403)
						}
					}
					if strings.Contains(key, "{stageId}") {
						// The permission is also decided before the id is parsed or looked up.
						for _, id := range []string{uuid.NewString(), "no-uuid"} {
							foreign := strings.ReplaceAll(strings.SplitN(key, " ", 2)[1], "{stageId}", id)
							isolationRequest(t, h, context.Background(), cookie, method, foreign, ct, body, "", 403)
						}
					}
					if strings.Contains(key, "{categoryId}") {
						// The permission is also decided before the id is parsed or looked up.
						for _, id := range []string{uuid.NewString(), "no-uuid"} {
							foreign := strings.ReplaceAll(strings.SplitN(key, " ", 2)[1], "{categoryId}", id)
							isolationRequest(t, h, context.Background(), cookie, method, foreign, ct, body, "", 403)
						}
					}
					if strings.Contains(key, "{projectId}") {
						// The permission is also decided before the id is parsed or looked up.
						for _, id := range []string{uuid.NewString(), "no-uuid"} {
							foreign := strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(strings.SplitN(key, " ", 2)[1], "{projectId}", id), "{adjustmentId}", uuid.NewString()), "{attachmentId}", uuid.NewString())
							isolationRequest(t, h, context.Background(), cookie, method, foreign, ct, body, "", 403)
						}
					}
					if strings.Contains(key, "/ledger-operations/") {
						for _, id := range []string{uuid.NewString(), "no-uuid"} {
							isolationRequest(t, h, context.Background(), cookie, method, strings.ReplaceAll(strings.SplitN(key, " ", 2)[1], "{operationId}", id), ct, body, "", 403)
						}
					} else if strings.Contains(key, "{operationId}") {
						// An operator is denied before parsing or resolving the operation owner.
						foreign := createIsolationCashAccount(t, f, cashService, f.B, "Foreign permission account")
						for _, id := range []string{uuid.NewString(), "no-uuid", foreign.OperationID.String()} {
							requestPath := strings.ReplaceAll(strings.SplitN(key, " ", 2)[1], "{operationId}", id)
							requestPath = strings.ReplaceAll(requestPath, "{attachmentId}", uuid.NewString())
							isolationRequest(t, h, context.Background(), cookie, method, requestPath, ct, body, "", 403)
						}
					}
					if strings.Contains(key, "{quoteId}") {
						// T-005-B105 (005/INV-9): the permission is decided before the id is parsed or looked up, even with an id that
						// does not exist.
						for _, id := range []string{uuid.NewString(), "no-uuid"} {
							foreign := strings.ReplaceAll(strings.SplitN(key, " ", 2)[1], "{quoteId}", id)
							isolationRequest(t, h, context.Background(), cookie, method, foreign, ct, body, "", 403)
						}
					}
					if strings.Contains(key, "{catalogItemId}") {
						// The permission is also decided before the id is parsed or looked up.
						for _, id := range []string{uuid.NewString(), "no-uuid"} {
							foreign := strings.ReplaceAll(strings.SplitN(key, " ", 2)[1], "{catalogItemId}", id)
							isolationRequest(t, h, context.Background(), cookie, method, foreign, ct, body, "", 403)
						}
					}
					assertUnchanged(t, f, f.A.ID, before)
				}
			})
		}
	}
}

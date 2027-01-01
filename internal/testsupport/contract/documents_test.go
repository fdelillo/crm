package contract

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

// Independent of the contracts: the exact operationId set the validator must expose.
var operationsOf001 = []string{
	"listIndustryTemplates", "signup", "login", "logout", "requestPasswordReset", "confirmPasswordReset",
	"confirmEmailVerification", "resendEmailVerification", "previewInvitation", "acceptInvitation",
	"getMe", "getTenant", "updateTenant", "getTenantLogo", "putTenantLogo", "deleteTenantLogo",
	"listUsers", "inviteUser", "changeUserRole", "deactivateUser", "reactivateUser", "liveness", "readiness",
}

var operationsOf002 = []string{
	"listStages", "createStage", "updateStage", "deleteStage", "moveStage",
	"listCategories", "createCategory", "renameCategory", "archiveCategory", "restoreCategory",
	"listCatalogItems", "createCatalogItem", "getCatalogItem", "updateCatalogItem", "archiveCatalogItem",
	"restoreCatalogItem", "getLabels", "replaceLabels", "getQuoteDefaults", "replaceQuoteDefaults",
}

var operationsOf003 = []string{
	"listParties", "createParty", "getParty", "updateParty", "findPossibleDuplicates",
	"assignPartyRole", "removePartyRole", "archiveParty", "restoreParty",
}

var operationsOf004 = []string{
	"listProjects", "createProject", "createOngoingProject", "getProject", "updateProject", "moveProjectStage",
	"listProjectStageHistory", "listProjectCurrencyHistory", "archiveProject", "restoreProject",
	"listProjectNotes", "createProjectNote", "listProjectAttachments", "uploadProjectAttachment",
	"removeProjectAttachment", "getProjectAttachmentContent", "getProjectFinance", "listProjectReceipts",
	"listProjectAdjustments", "createProjectAdjustment", "voidProjectAdjustment", "listProjectPaymentScheduleHistory",
	"getProjectPaymentSchedule", "replaceProjectPaymentSchedule", "removeProjectPaymentSchedule", "voidProjectOpening",
	"getProjectCosts", "queryProjectMargin",
}

var operationsOf006 = []string{
	"listMoneyAccounts", "createMoneyAccount", "getMoneyAccount", "updateMoneyAccount", "createCashOpening",
	"archiveMoneyAccount", "restoreMoneyAccount", "listCashMovements", "listMoneyAccountOptions", "createCashExpense",
	"createCashIncome", "createCashTransfer", "getCashOperation", "voidFinancialOperation", "listCashAttachments",
	"uploadCashAttachment", "removeCashAttachment", "getCashAttachmentContent", "previewCashCount", "listCashCounts", "createCashCount",
}

var operationsOf005 = []string{
	"listQuotes", "createQuote", "getQuote", "replaceQuote", "duplicateQuote", "discardQuote", "cancelQuote", "previewQuotePDF",
	"sendQuote", "downloadQuotePDF", "getQuoteShare", "revokeQuoteLink", "approveQuote", "voidQuoteApproval", "downloadPublicQuotePDF",
}

var operationsOf007 = []string{
	"getPartyLedger", "listLedgerEntries", "createPartyOpening", "queryPartyStatement", "createCustomerReceipt",
	"getCustomerReceipt", "getCustomerReceiptDocument", "createPurchase", "listPurchases", "getPurchase",
	"listPurchaseApplications", "createCashPurchase", "createSupplierPayment", "suggestSupplierPayment",
	"createSupplierCreditApplication", "suggestSupplierCreditApplication", "createEmployeeCharge", "createEmployeePayment",
	"createEmployeeDirectPayment", "createPartnerContribution", "createPartnerWithdrawal", "getLedgerOperation",
	"listLedgerOperationApplications",
}

// T-003-B201 (003/DD-13): Load reads every document of Documents; each one passes ValidateDocument.
func TestLoadReadsEveryDocument(t *testing.T) {
	if len(Documents) != 7 {
		t.Fatalf("Documents=%v, want the contracts of 001, 002, 003, 004, 005, 006 and 007", Documents)
	}
	v, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, op := range v.Operations() {
		seen[op.Document] = true
	}
	for _, doc := range Documents {
		if !seen[doc] {
			t.Errorf("no operation comes from %s; documents seen: %v", doc, seen)
		}
	}
}

// T-006-B101: the 006 contract exposes its full 21-operation phase manifest.
func TestSixthContractDeclaresItsOperations(t *testing.T) {
	var got []string
	paths := map[string]string{}
	for _, op := range Default(t).Operations() {
		if op.Document == Documents[4] {
			got = append(got, op.ID)
			paths[op.ID] = op.Method + " " + op.Path
		}
	}
	slices.Sort(got)
	want := slices.Clone(operationsOf006)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("006 operations differ\n got: %v\nwant: %v", got, want)
	}
	wantPaths := map[string]string{
		"listMoneyAccounts": "GET /money-accounts", "createMoneyAccount": "POST /money-accounts",
		"getMoneyAccount": "GET /money-accounts/{accountId}", "updateMoneyAccount": "PATCH /money-accounts/{accountId}",
		"createCashOpening": "POST /money-accounts/{accountId}/opening", "archiveMoneyAccount": "POST /money-accounts/{accountId}/archive",
		"restoreMoneyAccount": "POST /money-accounts/{accountId}/restore", "listCashMovements": "GET /money-accounts/{accountId}/movements",
		"listMoneyAccountOptions": "GET /money-account-options", "createCashExpense": "POST /cash-expenses",
		"createCashIncome": "POST /cash-incomes", "createCashTransfer": "POST /cash-transfers",
		"getCashOperation": "GET /operations/{operationId}", "voidFinancialOperation": "POST /operations/{operationId}/void",
		"listCashAttachments": "GET /operations/{operationId}/attachments", "uploadCashAttachment": "POST /operations/{operationId}/attachments",
		"removeCashAttachment":     "DELETE /operations/{operationId}/attachments/{attachmentId}",
		"getCashAttachmentContent": "GET /operations/{operationId}/attachments/{attachmentId}/content",
		"previewCashCount":         "POST /money-accounts/{accountId}/cash-count-preview", "listCashCounts": "GET /money-accounts/{accountId}/cash-counts",
		"createCashCount": "POST /money-accounts/{accountId}/cash-counts",
	}
	if len(paths) != len(wantPaths) {
		t.Fatalf("006 route manifest has %d paths, want %d", len(paths), len(wantPaths))
	}
	for id, path := range wantPaths {
		if paths[id] != path {
			t.Errorf("%s = %q, want %q", id, paths[id], path)
		}
	}
}

// T-003-B201 (003/DD-13): the 003 contract exposes its declared operations to the validator.
func TestThirdContractDeclaresItsOperations(t *testing.T) {
	var got []string
	ops := Default(t).Operations()
	for _, op := range ops {
		if op.Document == Documents[2] {
			got = append(got, op.ID)
		}
	}
	slices.Sort(got)
	want := slices.Clone(operationsOf003)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("003 operations differ\n got: %v\nwant: %v", got, want)
	}
	for _, op := range ops {
		if op.ID == "findPossibleDuplicates" && op.Document == Documents[2] {
			if op.Method != http.MethodPost || op.Path != "/parties/possible-duplicates" {
				t.Fatalf("findPossibleDuplicates=%s %s, want POST /parties/possible-duplicates", op.Method, op.Path)
			}
			return
		}
	}
	t.Fatal("findPossibleDuplicates operation not found in 003")
}

// T-004-B103 (004/DD-13): the 004 contract exposes its 28 declared operations, and the ones with a body and a path id are
// where the router expects them.
func TestFourthContractDeclaresItsOperations(t *testing.T) {
	var got []string
	paths := map[string]string{}
	for _, op := range Default(t).Operations() {
		if op.Document == Documents[3] {
			got = append(got, op.ID)
			paths[op.ID] = op.Method + " " + op.Path
		}
	}
	slices.Sort(got)
	want := slices.Clone(operationsOf004)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("004 operations differ\n got: %v\nwant: %v", got, want)
	}
	for id, path := range map[string]string{"createProject": "POST /projects", "getProject": "GET /projects/{projectId}",
		"createOngoingProject": "POST /projects/ongoing", "queryProjectMargin": "POST /projects/{projectId}/margin-query"} {
		if paths[id] != path {
			t.Errorf("%s = %q, want %q", id, paths[id], path)
		}
	}
}

// T-004-B607 (004/plan §9, §19; ADR-014): libopenapi-validator accepts a status the contract does not declare, so the declaration of
// the 500 and the 503 is checked on the document itself: every one of the 28 operations of 004 declares both (001 to 003 do not,
// by the global rule of 001, and are out of this check).
func TestEveryOperationOfTheFourthContractDeclaresServerErrorAndUnavailable(t *testing.T) {
	v := Default(t)
	checked := 0
	for _, op := range v.Operations() {
		if op.Document != Documents[3] {
			continue
		}
		checked++
		statuses, found := v.DeclaredStatuses(op.Method, op.Path)
		if !found {
			t.Errorf("%s %s (%s): DeclaredStatuses does not find an operation that Operations lists", op.Method, op.Path, op.ID)
			continue
		}
		for _, want := range []string{"500", "503"} {
			if !slices.Contains(statuses, want) {
				t.Errorf("%s %s (%s) does not declare %s; it declares %v", op.Method, op.Path, op.ID, want, statuses)
			}
		}
	}
	if checked != 28 {
		t.Errorf("checked %d operations of 004, want 28", checked)
	}
}

// T-004-B607: DeclaredStatuses answers the codes of a known operation, sorted, and says so for one that does not exist.
func TestDeclaredStatusesOfKnownAndUnknownOperations(t *testing.T) {
	v := Default(t)
	statuses, found := v.DeclaredStatuses("get", "/projects")
	if !found || !slices.Contains(statuses, "200") || !slices.IsSorted(statuses) {
		t.Errorf("GET /projects: statuses=%v found=%v, want a sorted list with 200", statuses, found)
	}
	if statuses, found := v.DeclaredStatuses("DELETE", "/projects"); found || statuses != nil {
		t.Errorf("DELETE /projects: statuses=%v found=%v, want none", statuses, found)
	}
}

// T-004-B103 (004/DD-13): the references of the fourth contract resolve, including the ones into 001.
func TestEveryReferenceOfTheFourthContractResolves(t *testing.T) {
	v := Default(t)
	var own []Reference
	for _, ref := range v.References() {
		if ref.Document == Documents[3] {
			own = append(own, ref)
		}
	}
	if len(own) == 0 {
		t.Fatal("no references listed for the 004 contract")
	}
	for _, suffix := range []string{"#/components/responses/Conflict", "#/components/schemas/Currency", "#/components/schemas/Problem"} {
		if !slices.ContainsFunc(own, func(ref Reference) bool { return strings.HasSuffix(ref.Ref, suffix) }) {
			t.Errorf("reference %s not walked from the 004 contract", suffix)
		}
	}
	if unresolved := v.UnresolvedReferences(); len(unresolved) != 0 {
		t.Errorf("unresolved references: %+v", unresolved)
	}
}

// T-003-B201 (003/DD-13): every reference in the third contract resolves across all documents.
func TestEveryReferenceOfTheThirdContractResolves(t *testing.T) {
	v := Default(t)
	var own []Reference
	for _, ref := range v.References() {
		if ref.Document == Documents[2] {
			own = append(own, ref)
		}
	}
	if len(own) == 0 {
		t.Fatal("no references listed for the 003 contract")
	}
	for _, suffix := range []string{
		"#/components/responses/Forbidden",
		"#/components/responses/ValidationFailed",
		"#/components/schemas/Problem",
		"#/components/schemas/Money",
		"#/components/securitySchemes/sessionCookie",
	} {
		if !slices.ContainsFunc(own, func(ref Reference) bool { return strings.HasSuffix(ref.Ref, suffix) }) {
			t.Errorf("reference %s not walked from the 003 contract", suffix)
		}
	}
	if !slices.ContainsFunc(own, func(ref Reference) bool {
		return strings.Contains(ref.Ref, "001-empresas-usuarios/contracts/openapi.yaml#")
	}) {
		t.Error("no reference into the 001 contract was walked from 003")
	}
	if unresolved := v.UnresolvedReferences(); len(unresolved) != 0 {
		t.Errorf("unresolved references: %+v", unresolved)
	}
}

// T-003-B201 (003/DD-13): shared Money, Phone and ErrorCode schemas apply through 003 references.
func TestExternalReferencesApplyToThirdContractResponses(t *testing.T) {
	v := Default(t)
	getParty := httptest.NewRequest(http.MethodGet, "https://crm.example/api/v1/parties/6f1c2f2e-0c1e-4c58-9a3a-2f6a7a1f9b11", nil)
	party := func(amount, whatsapp string) string {
		return `{"id":"6f1c2f2e-0c1e-4c58-9a3a-2f6a7a1f9b11","name":"Ana","kind":"person","tax_id":null,"phones":[{"number":"11 4567-8901","label":null,"whatsapp_number":` + whatsapp + `}],"email":null,"address":null,"notes":null,"roles":[{"role":"employee","reference_pay":{"amount":` + amount + `,"period":"day"}}],"archived":false,"created_at":"2026-10-23T12:00:00Z","updated_at":"2026-10-23T12:00:00Z"}`
	}
	if err := v.CheckResponse(getParty, response(200, "application/json", party(`{"amount_cents":1,"currency":"ARS"}`, `"5491145678901"`))); err != nil {
		t.Fatalf("valid Money and WhatsApp number: %v", err)
	}
	if err := v.CheckResponse(getParty, response(200, "application/json", party(`{"amount_cents":1,"currency":"ARS"}`, `null`))); err != nil {
		t.Fatalf("null WhatsApp number: %v", err)
	}
	for name, body := range map[string]string{
		"fractional money":   party(`{"amount_cents":1.5,"currency":"ARS"}`, `null`),
		"non-digit WhatsApp": party(`{"amount_cents":1,"currency":"ARS"}`, `"+5491145678901"`),
		"short WhatsApp":     party(`{"amount_cents":1,"currency":"ARS"}`, `"1234567"`),
	} {
		t.Run(name, func(t *testing.T) {
			if err := v.CheckResponse(getParty, response(200, "application/json", body)); err == nil {
				t.Fatal("invalid response accepted")
			}
		})
	}
	removeRole := httptest.NewRequest(http.MethodDelete, "https://crm.example/api/v1/parties/6f1c2f2e-0c1e-4c58-9a3a-2f6a7a1f9b11/roles/customer", nil)
	if err := v.CheckResponse(removeRole, response(409, "application/problem+json", problem(409, "invalid_state"))); err != nil {
		t.Fatalf("valid last-role response: %v", err)
	}
	if err := v.CheckResponse(removeRole, response(409, "application/problem+json", problem(409, "foo"))); err == nil {
		t.Fatal("unknown ErrorCode accepted through the 003 LastRole response")
	}
}

// T-002-B203 (DD-13, S-4, R-3): every $ref of the 002 contract, internal and into 001, resolves.
func TestEveryReferenceOfTheSecondContractResolves(t *testing.T) {
	v := Default(t)
	var own []Reference
	for _, ref := range v.References() {
		if ref.Document == Documents[1] {
			own = append(own, ref)
		}
	}
	if len(own) == 0 {
		t.Fatal("no references listed for the 002 contract: the walk would pass on nothing")
	}
	for _, want := range []string{
		"#/components/schemas/Money", "#/components/schemas/Problem", "#/components/securitySchemes/sessionCookie",
		"#/components/responses/Forbidden", "#/components/responses/ValidationFailed", "#/components/schemas/StageType",
	} {
		if !slices.ContainsFunc(own, func(r Reference) bool { return strings.HasSuffix(r.Ref, want) }) {
			t.Errorf("reference %s not walked", want)
		}
	}
	if !slices.ContainsFunc(own, func(r Reference) bool {
		return strings.Contains(r.Ref, "001-empresas-usuarios/contracts/openapi.yaml#")
	}) {
		t.Error("no reference into the 001 contract was walked")
	}
	if unresolved := v.UnresolvedReferences(); len(unresolved) != 0 {
		t.Errorf("unresolved references: %+v", unresolved)
	}
}

// T-002-B203 (R-3): a 001 contract without Money (as v0.5.0) makes Load fail naming the reference.
func TestLoadFailsNamingTheUnresolvedReference(t *testing.T) {
	_, err := load(".", []string{"testdata/unresolved_ref/base.yaml", "testdata/unresolved_ref/dependent.yaml"})
	if err == nil {
		t.Fatal("Load accepted a reference to a component that does not exist")
	}
	if !strings.Contains(err.Error(), "#/components/schemas/Money") {
		t.Fatalf("error does not name the unresolved reference: %v", err)
	}
}

// T-002-B203: a $ref to a file that does not exist makes Load fail naming the file.
func TestLoadFailsOnReferenceToMissingFile(t *testing.T) {
	_, err := load(".", []string{"testdata/missing_file/dependent.yaml"})
	if err == nil {
		t.Fatal("Load accepted a reference to a file that does not exist")
	}
	if !strings.Contains(err.Error(), "does-not-exist.yaml") {
		t.Fatalf("error does not name the missing file: %v", err)
	}
}

// T-002-B203 (DD-13): two contracts declaring the same method and path make Load fail naming both.
func TestLoadFailsOnDuplicateRoute(t *testing.T) {
	_, err := load(".", []string{"testdata/duplicate_route/first.yaml", "testdata/duplicate_route/second.yaml"})
	if err == nil {
		t.Fatal("Load accepted the same route in two contracts")
	}
	for _, want := range []string{"GET /things", "first.yaml", "second.yaml"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error does not mention %q: %v", want, err)
		}
	}
}

// T-003-B201 (003/DD-13), T-005-B103: Operations is the union of operationIds from the contracts of 001 to 005.
func TestOperationsAreTheUnionOfAllContracts(t *testing.T) {
	var got []string
	for _, op := range Default(t).Operations() {
		got = append(got, op.ID)
	}
	want := append(slices.Clone(operationsOf001), operationsOf002...)
	want = append(want, operationsOf003...)
	want = append(want, operationsOf004...)
	want = append(want, operationsOf006...)
	want = append(want, operationsOf005...)
	want = append(want, operationsOf007...)
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("operations differ\n got: %v\nwant: %v", got, want)
	}
}

// T-002-B203 (S-4): the enum and Money of 001 apply through the $ref of the 002 contract.
func TestExternalReferencesApplyTo002Responses(t *testing.T) {
	v := Default(t)
	stages := httptest.NewRequest(http.MethodPost, "https://crm.example/api/v1/stages", nil)
	conflict := func(code string) string {
		return `{"type":"/problems/` + code + `","title":"Conflicto","status":409,"code":"` + code + `"}`
	}
	if err := v.CheckResponse(stages, response(409, "application/problem+json", conflict("name_taken"))); err != nil {
		t.Fatalf("409 name_taken: %v", err)
	}
	err := v.CheckResponse(stages, response(409, "application/problem+json", conflict("foo")))
	if err == nil {
		t.Fatal("409 with code foo accepted: the ErrorCode enum of 001 is not applied through the $ref")
	}
	if !strings.Contains(err.Error(), "$.code") {
		t.Fatalf("error is not about the code field: %v", err)
	}

	items := httptest.NewRequest(http.MethodGet, "https://crm.example/api/v1/catalog-items", nil)
	list := func(price string) string {
		return `{"items":[{"id":"6f1c2f2e-0c1e-4c58-9a3a-2f6a7a1f9b11","name":"Pintura","description":null,"unit":"other","unit_label":"balde","reference_price":` + price + `,"archived":false,"created_at":"2026-10-23T12:00:00Z","updated_at":"2026-10-23T12:00:00Z"}]}`
	}
	if err := v.CheckResponse(items, response(200, "application/json", list(`{"amount_cents":1500,"currency":"ARS"}`))); err != nil {
		t.Fatalf("valid catalog item: %v", err)
	}
	if err := v.CheckResponse(items, response(200, "application/json", list(`null`))); err != nil {
		t.Fatalf("catalog item without price: %v", err)
	}
	err = v.CheckResponse(items, response(200, "application/json", list(`{"amount_cents":1.5,"currency":"ARS"}`)))
	if err == nil {
		t.Fatal("amount_cents 1.5 accepted: Money of 001 is not applied through the $ref")
	}
	if !strings.Contains(err.Error(), "amount_cents") {
		t.Fatalf("error is not about amount_cents: %v", err)
	}
}

// T-002-B203: requests of 002 routes are validated against the contract that declares them.
func TestRequestsAreValidatedAgainstTheDeclaringContract(t *testing.T) {
	v := Default(t)
	post := func(body string) *http.Request {
		req := httptest.NewRequest(http.MethodPost, "https://crm.example/api/v1/stages", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: "__Host-crm_session", Value: "opaque-session-value"})
		return req
	}
	if err := v.CheckRequest(post(`{"name":"Contactado","type":"open","color":"blue"}`)); err != nil {
		t.Fatalf("valid createStage request: %v", err)
	}
	err := v.CheckRequest(post(`{"name":"Contactado","type":"open","color":"blue","extra":1}`))
	if err == nil {
		t.Fatal("createStage request with an unknown property accepted")
	}
	if !strings.Contains(err.Error(), "extra") && !strings.Contains(err.Error(), "additional") {
		t.Fatalf("error is not about the unknown property: %v", err)
	}
}

// T-002-B203: a route in no contract behaves as before: global 404 and 405 against Problem.
func TestRoutesOutsideEveryContractKeepTheGlobalResponses(t *testing.T) {
	v := Default(t)
	missing := httptest.NewRequest(http.MethodGet, "https://crm.example/api/v1/no-existe", nil)
	if err := v.CheckResponse(missing, response(404, "application/problem+json", problem(404, "not_found"))); err != nil {
		t.Fatalf("global 404: %v", err)
	}
	if err := v.CheckResponse(missing, response(200, "application/json", `{}`)); err == nil {
		t.Fatal("200 on a route outside every contract accepted")
	}
	wrongMethod := httptest.NewRequest(http.MethodDelete, "https://crm.example/api/v1/stages", nil)
	resp := response(405, "application/problem+json", problem(405, "method_not_allowed"))
	resp.Header.Set("Allow", "GET, POST")
	if err := v.CheckResponse(wrongMethod, resp); err != nil {
		t.Fatalf("global 405 on a 002 path: %v", err)
	}
	if err := v.CheckResponse(wrongMethod, response(405, "application/problem+json", problem(405, "method_not_allowed"))); err == nil {
		t.Fatal("405 without Allow accepted")
	}
}

// T-005-B103 (005/DD-12): the 005 contract exposes its 15 operations to the validator, with the paths the router expects, and
// none of them collides with a route of 001 to 004 (Load would fail on a method and path declared twice).
func TestFifthContractDeclaresItsOperations(t *testing.T) {
	var got []string
	paths := map[string]string{}
	for _, op := range Default(t).Operations() {
		if op.Document == Documents[5] {
			got = append(got, op.ID)
			paths[op.ID] = op.Method + " " + op.Path
		}
	}
	slices.Sort(got)
	want := slices.Clone(operationsOf005)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("005 operations differ\n got: %v\nwant: %v", got, want)
	}
	for id, path := range map[string]string{"listQuotes": "GET /projects/{projectId}/quotes", "createQuote": "POST /projects/{projectId}/quotes",
		"getQuote": "GET /quotes/{quoteId}", "approveQuote": "POST /quotes/{quoteId}/approve", "voidQuoteApproval": "POST /quotes/{quoteId}/void-approval",
		"downloadPublicQuotePDF": "GET /public/quotes/{tenantId}/{linkId}/{signature}/pdf"} {
		if paths[id] != path {
			t.Errorf("%s = %q, want %q", id, paths[id], path)
		}
	}
}

// T-005-B103 (005/DD-12, plan §8.1): every operation of 005 declares the 500 and the 503, which libopenapi-validator would accept
// anyway.
func TestEveryOperationOfTheFifthContractDeclaresServerErrorAndUnavailable(t *testing.T) {
	v := Default(t)
	checked := 0
	for _, op := range v.Operations() {
		if op.Document != Documents[5] {
			continue
		}
		checked++
		statuses, found := v.DeclaredStatuses(op.Method, op.Path)
		if !found {
			t.Errorf("%s %s (%s): DeclaredStatuses does not find an operation that Operations lists", op.Method, op.Path, op.ID)
			continue
		}
		for _, want := range []string{"500", "503"} {
			if !slices.Contains(statuses, want) {
				t.Errorf("%s %s (%s) does not declare %s; it declares %v", op.Method, op.Path, op.ID, want, statuses)
			}
		}
	}
	if checked != 15 {
		t.Errorf("checked %d operations of 005, want 15", checked)
	}
}

// T-005-B103 (005/DD-12): the references of the fifth contract resolve: Money, Problem and the responses of 001 and the inputs of a
// payment schedule of 004. The index does not list the references inside the items of an array, so the ones into 004 are proved by
// validating a body of the approval: a schedule of 004 is accepted, and one with a member 004 does not declare is refused.
func TestEveryReferenceOfTheFifthContractResolves(t *testing.T) {
	v := Default(t)
	var own []Reference
	for _, ref := range v.References() {
		if ref.Document == Documents[5] {
			own = append(own, ref)
		}
	}
	if len(own) == 0 {
		t.Fatal("no references listed for the 005 contract")
	}
	for _, suffix := range []string{
		"001-empresas-usuarios/contracts/openapi.yaml#/components/schemas/Money",
		"001-empresas-usuarios/contracts/openapi.yaml#/components/schemas/Problem",
		"001-empresas-usuarios/contracts/openapi.yaml#/components/responses/ValidationFailed",
		"001-empresas-usuarios/contracts/openapi.yaml#/components/securitySchemes/sessionCookie",
	} {
		if !slices.ContainsFunc(own, func(ref Reference) bool { return strings.HasSuffix(ref.Ref, suffix) }) {
			t.Errorf("reference %s not walked from the 005 contract", suffix)
		}
	}
	if unresolved := v.UnresolvedReferences(); len(unresolved) != 0 {
		t.Errorf("unresolved references: %+v", unresolved)
	}
	approve := func(body string) *http.Request {
		req := httptest.NewRequest(http.MethodPost, "https://crm.example/api/v1/quotes/6f1c2f2e-0c1e-4c58-9a3a-2f6a7a1f9b11/approve", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: "__Host-crm_session", Value: "session"})
		return req
	}
	head := `{"request_id":"6f1c2f2e-0c1e-4c58-9a3a-2f6a7a1f9b12","expected_revision":1,"expected_project_revision":1,"schedule":{"items":[`
	if err := v.CheckRequest(approve(head + `{"due_date":"2027-01-10","amount":{"amount_cents":100,"currency":"ARS"}},{"due_date":"2027-02-10","basis_points":5000}]}}`)); err != nil {
		t.Errorf("an approval with a schedule of 004: %v", err)
	}
	if err := v.CheckRequest(approve(head + `{"due_date":"2027-01-10","amount":{"amount_cents":100,"currency":"ARS"},"other":1}]}}`)); err == nil {
		t.Error("a schedule item with a member 004 does not declare was accepted: the schema of 004 is not applied")
	}
}

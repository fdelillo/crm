//go:build integration

package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"testing"

	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/testsupport/filefixture"
	"github.com/fdelillo/crm/internal/testsupport/fixture/e2e"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/google/uuid"
)

// attachmentMultipart builds the body of an upload with the request_id part first and then the file; fileName is what the client
// calls the file, which the server must ignore.
func attachmentMultipart(t *testing.T, requestID string, data []byte, fileName ...string) ([]byte, string) {
	t.Helper()
	name := "plano.pdf"
	if len(fileName) > 0 {
		name = fileName[0]
	}
	var b bytes.Buffer
	m := multipart.NewWriter(&b)
	if requestID != "" {
		if err := m.WriteField("request_id", requestID); err != nil {
			t.Fatal(err)
		}
	}
	h := textproto.MIMEHeader{}
	h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename=%q`, name))
	h.Set("Content-Type", "application/x-anything")
	p, err := m.CreatePart(h)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := m.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes(), m.FormDataContentType()
}

// multipartOf builds a body with exactly the given parts, in order, to test the shapes the server must refuse.
func multipartOf(t *testing.T, parts ...[2]string) ([]byte, string) {
	t.Helper()
	var b bytes.Buffer
	m := multipart.NewWriter(&b)
	for _, part := range parts {
		w, err := m.CreateFormField(part[0])
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(part[1]))
	}
	if err := m.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes(), m.FormDataContentType()
}

func uploadPDFAs(t *testing.T, f *e2e.Scenario, c e2e.Company, projectID uuid.UUID) uuid.UUID {
	t.Helper()
	res, err := f.Projects.UploadAttachment(context.Background(), c.Users["operator"].Principal, projectID, project.NewAttachment{RequestID: uuid.New(), Data: filefixture.PDF()}, project.RequestMeta{})
	if err != nil {
		t.Fatalf("upload attachment: %v", err)
	}
	return res.Attachment.ID
}

type attachmentBody struct {
	ID             string  `json:"id"`
	ContentType    string  `json:"content_type"`
	SizeBytes      int64   `json:"size_bytes"`
	Width          *int    `json:"width"`
	Height         *int    `json:"height"`
	DownloadName   string  `json:"download_name"`
	CanRemove      bool    `json:"can_remove"`
	RemovedAt      *string `json:"removed_at"`
	CleanupPending bool    `json:"cleanup_pending"`
	Author         struct {
		ID string `json:"id"`
	} `json:"author"`
}

type attachmentResultBody struct {
	Attachment      attachmentBody `json:"attachment"`
	ProjectRevision int64          `json:"project_revision"`
}

type attachmentListBody struct {
	Items   []attachmentBody `json:"items"`
	HasMore bool             `json:"has_more"`
}

// raw sends a request as who with no check of the Cache-Control, for the bytes of a file (private, no-cache) and for uploads.
func (a *projectsAPI) raw(who, method, path, ct string, body []byte, etag string, want int) *httptest.ResponseRecorder {
	a.t.Helper()
	var cookie *http.Cookie
	if who != "" {
		cookie = a.f.A.Users[who].Cookie
	}
	return isolationRequest(a.t, a.h, context.Background(), cookie, method, path, ct, body, etag, want)
}

func (a *projectsAPI) upload(who, projectID string, data []byte, want int) *httptest.ResponseRecorder {
	a.t.Helper()
	body, ct := attachmentMultipart(a.t, uuid.NewString(), data)
	return a.raw(who, "POST", "/api/v1/projects/"+projectID+"/attachments", ct, body, "", want)
}

// T-004-B402 (004/US-6.2, US-6.3, US-6.4, FR-006, FR-013, DD-10, ADR-011): the file goes up as multipart, shows in the list with the
// author and who may retire it, comes back with its type, a private cache and the ETag of the file, answers 304 to a repeat, and a
// retirement is a 204 that leaves the list without it and the content gone.
func TestProjectsHTTPAttachmentsUploadReadAndRemove(t *testing.T) {
	a := newProjectsAPI(t)
	made, _ := newProjectOverHTTP(t, a, "Casa Pérez")
	base := "/api/v1/projects/" + made.Project.ID + "/attachments"

	if list := decodeInto[attachmentListBody](t, a.do("operator", "GET", base, "", "", 200).Body.Bytes()); list.Items == nil || len(list.Items) != 0 || list.HasMore {
		t.Fatalf("an empty list = %+v", list)
	}
	image := filefixture.PNG(t, 40, 30)
	rec := a.upload("operator", made.Project.ID, image, 201)
	added := decodeInto[attachmentResultBody](t, rec.Body.Bytes())
	if added.ProjectRevision != 2 || added.Attachment.ContentType != "image/png" || added.Attachment.SizeBytes != int64(len(image)) ||
		added.Attachment.Width == nil || *added.Attachment.Width != 40 || *added.Attachment.Height != 30 || !added.Attachment.CanRemove ||
		added.Attachment.Author.ID != a.f.A.Users["operator"].ID.String() || strings.Contains(added.Attachment.DownloadName, "plano") {
		t.Fatalf("added = %+v", added)
	}
	pdf := decodeInto[attachmentResultBody](t, a.upload("admin", made.Project.ID, filefixture.PDF(), 201).Body.Bytes())
	if pdf.Attachment.Width != nil || pdf.Attachment.Height != nil || pdf.ProjectRevision != 3 {
		t.Fatalf("pdf = %+v", pdf)
	}

	list := decodeInto[attachmentListBody](t, a.do("operator", "GET", base, "", "", 200).Body.Bytes())
	if len(list.Items) != 2 || list.Items[0].ID != pdf.Attachment.ID || list.Items[1].ID != added.Attachment.ID || list.Items[0].CanRemove || !list.Items[1].CanRemove {
		t.Fatalf("list = %+v (the operator may retire only its own file)", list)
	}

	content := a.raw("operator", "GET", base+"/"+added.Attachment.ID+"/content", "", nil, "", 200)
	if !bytes.Equal(content.Body.Bytes(), image) || content.Header().Get("Content-Type") != "image/png" || content.Header().Get("Cache-Control") != "private, no-cache" ||
		content.Header().Get("ETag") != `"`+added.Attachment.ID+`"` || content.Header().Get("X-Content-Type-Options") != "nosniff" ||
		!strings.HasPrefix(content.Header().Get("Content-Disposition"), "inline") {
		t.Fatalf("content headers = %v", content.Header())
	}
	pdfContent := a.raw("operator", "GET", base+"/"+pdf.Attachment.ID+"/content", "", nil, "", 200)
	if !strings.HasPrefix(pdfContent.Header().Get("Content-Disposition"), "attachment") || pdfContent.Header().Get("Content-Type") != "application/pdf" {
		t.Fatalf("pdf headers = %v", pdfContent.Header())
	}
	if not := a.raw("operator", "GET", base+"/"+added.Attachment.ID+"/content", "", nil, content.Header().Get("ETag"), 304); not.Body.Len() != 0 {
		t.Fatalf("a 304 carries a body: %q", not.Body.String())
	}

	// Only the author or whoever administers may retire a file.
	a.raw("operator", "DELETE", base+"/"+pdf.Attachment.ID, "", nil, "", 403)
	a.raw("operator", "DELETE", base+"/"+added.Attachment.ID, "", nil, "", 204)
	a.raw("admin", "DELETE", base+"/"+added.Attachment.ID, "", nil, "", 204)
	a.raw("operator", "GET", base+"/"+added.Attachment.ID+"/content", "", nil, "", 404)
	a.raw("operator", "DELETE", base+"/"+uuid.NewString(), "", nil, "", 404)
	after := decodeInto[attachmentListBody](t, a.do("operator", "GET", base, "", "", 200).Body.Bytes())
	if len(after.Items) != 1 || after.Items[0].ID != pdf.Attachment.ID {
		t.Fatalf("list after the retirement = %+v", after)
	}
	a.do("operator", "GET", base+"?include_removed=true", "", "", 403)
	withRemoved := decodeInto[attachmentListBody](t, a.do("admin", "GET", base+"?include_removed=true", "", "", 200).Body.Bytes())
	if len(withRemoved.Items) != 2 || withRemoved.Items[1].RemovedAt == nil {
		t.Fatalf("list with the retired = %+v", withRemoved)
	}
	for _, query := range []string{"?include_removed=yes", "?include_removed=true&include_removed=false", "?include_removed="} {
		a.do("admin", "GET", base+query, "", "", 400)
	}
}

// T-004-B402 (004/FR-006, P-5, DD-10): the limits of the upload are the ones of the contract, to the byte, and the shape of the body
// is exact: one file part and one request_id, nothing else.
func TestProjectsHTTPAttachmentsRefuseWhatIsOutOfLimits(t *testing.T) {
	a := newProjectsAPI(t)
	made, _ := newProjectOverHTTP(t, a, "Casa Pérez")
	id := made.Project.ID
	base := "/api/v1/projects/" + id + "/attachments"

	a.upload("admin", id, filefixture.Pad(filefixture.PDF(), 15*1024*1024), 201)
	a.upload("admin", id, filefixture.Pad(filefixture.PDF(), 15*1024*1024+1), 413)
	// The whole body is limited too: a file of exactly 15 MiB under a name of 70 KiB is more than the 64 KiB allowed over the file.
	body, ct := attachmentMultipart(t, uuid.NewString(), filefixture.Pad(filefixture.PDF(), 15*1024*1024), strings.Repeat("n", 70*1024)+".pdf")
	a.raw("admin", "POST", base, ct, body, "", 413)

	a.upload("admin", id, []byte("<svg xmlns='http://www.w3.org/2000/svg'/>"), 415)
	a.upload("admin", id, filefixture.PNGHeader(12001, 10), 422)
	a.upload("admin", id, filefixture.PNGHeader(8000, 5001), 422)
	a.raw("admin", "POST", base, "application/json", []byte(`{}`), "", 415)
	a.raw("admin", "POST", base, "", nil, "", 415)

	pdf := string(filefixture.PDF())
	for name, parts := range map[string][][2]string{
		"no file":             {{"request_id", uuid.NewString()}},
		"no request_id":       {{"file", pdf}},
		"duplicate file":      {{"request_id", uuid.NewString()}, {"file", pdf}, {"file", pdf}},
		"duplicate request":   {{"request_id", uuid.NewString()}, {"request_id", uuid.NewString()}, {"file", pdf}},
		"extra part":          {{"request_id", uuid.NewString()}, {"file", pdf}, {"note", "x"}},
		"nothing":             {},
		"oversize request_id": {{"request_id", strings.Repeat("a", 200)}, {"file", pdf}},
	} {
		body, ct := multipartOf(t, parts...)
		if rec := a.raw("admin", "POST", base, ct, body, "", 400); rec.Code != 400 {
			t.Errorf("%s: %d", name, rec.Code)
		}
	}
	for _, bad := range []string{"nope", uuid.Nil.String()} {
		body, ct := multipartOf(t, [2]string{"request_id", bad}, [2]string{"file", pdf})
		if rec := a.raw("admin", "POST", base, ct, body, "", 422); !strings.Contains(rec.Body.String(), "request_id") {
			t.Errorf("request_id %q: %s", bad, rec.Body.String())
		}
	}
}

// T-004-B402 (004/FR-012, DD-13): the routes decide the permission before the id, an unknown or foreign project is the same 404 and
// a method that is not declared is a 405, with no session a 401.
func TestProjectsHTTPAttachmentsGuardTheRoutes(t *testing.T) {
	a := newProjectsAPI(t)
	made, _ := newProjectOverHTTP(t, a, "Casa Pérez")
	base := "/api/v1/projects/" + made.Project.ID + "/attachments"
	fileID := uploadPDFAs(t, a.f, a.f.A, uuid.MustParse(made.Project.ID)).String()
	for _, route := range [][2]string{{"GET", base}, {"POST", base}, {"DELETE", base + "/" + fileID}, {"GET", base + "/" + fileID + "/content"}} {
		a.raw("", route[0], route[1], "", nil, "", 401)
	}
	for _, route := range [][2]string{{"PUT", base}, {"PATCH", base}, {"DELETE", base}, {"POST", base + "/" + fileID}, {"PATCH", base + "/" + fileID}} {
		if code := statusOf(t, a, route[0], route[1]); code != 404 && code != 405 {
			t.Errorf("%s %s = %d", route[0], route[1], code)
		}
	}
	a.raw("admin", "GET", "/api/v1/projects/"+uuid.NewString()+"/attachments", "", nil, "", 404)
	a.raw("admin", "GET", base+"/not-a-uuid/content", "", nil, "", 404)
	a.raw("admin", "GET", "/api/v1/projects/"+made.Project.ID+"/attachments/"+uuid.NewString()+"/content", "", nil, "", 404)
	// The access is decided before the validator: a 304 is never the answer to someone who may not read the file.
	a.raw("", "GET", base+"/"+fileID+"/content", "", nil, `"`+fileID+`"`, 401)
	a.raw("admin", "GET", "/api/v1/projects/"+uuid.NewString()+"/attachments/"+fileID+"/content", "", nil, `"`+fileID+`"`, 404)
	a.raw("admin", "GET", base+"/"+uuid.NewString()+"/content", "", nil, `"`+fileID+`"`, 404)
}

// T-004-B402 (004/INV-15, FR-012, D-2, ADR-036): the bytes, the name of the file, the key of the object and its digest are in no line
// the server logs and in no row of the audit log, in the uploads that work, the ones refused and the retirements. The check is not
// vacuous: the log has a line per request and the audit has the entries of the uploads and retirements.
func TestProjectAttachmentsLeaveNoCanaryInTheServerLogNorTheAudit(t *testing.T) {
	var logs bytes.Buffer
	newClient := newNotesLogAPI(t, slog.New(slog.NewJSONHandler(&logs, nil)))
	admin := newClient()
	signup := decodeInto[map[string]any](t, admin.do("POST", "/api/v1/auth/signup",
		`{"name":"Ana","email":"`+uuid.NewString()+`@example.com","password":"valid-password","company_name":"Empresa de Prueba SA","base_currency":"ARS","industry_template_code":"generic"}`, 201))
	tenantID := uuid.MustParse(signup["tenant"].(map[string]any)["id"].(string))
	customer := decodeInto[partyBody](t, admin.do("POST", "/api/v1/parties", `{"name":"Cliente Canario","phones":[{"number":"11 4567-8901"}],"roles":["customer"]}`, 201))
	made := decodeInto[projectResultBody](t, admin.do("POST", "/api/v1/projects",
		`{"request_id":"`+uuid.NewString()+`","name":"Casa","customer_id":"`+customer.ID+`","currency":"ARS"}`, 201))
	base := "/api/v1/projects/" + made.Project.ID + "/attachments"

	const canary = "canario-b402-9931"
	content := append(filefixture.PDF(), []byte("\n%"+canary)...)
	body, ct := attachmentMultipart(t, uuid.NewString(), content, "nombre-"+canary+".pdf")
	var added attachmentResultBody
	{
		req, _ := http.NewRequest("POST", admin.s.URL+base, bytes.NewReader(body))
		req.Header.Set("Content-Type", ct)
		resp, err := admin.s.Client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.NewDecoder(resp.Body).Decode(&added); err != nil || resp.StatusCode != 201 {
			t.Fatalf("upload: %d, %v", resp.StatusCode, err)
		}
		_ = resp.Body.Close()
		bad, badCT := attachmentMultipart(t, uuid.NewString(), []byte("not a file "+canary), "nombre-"+canary+".pdf")
		req, _ = http.NewRequest("POST", admin.s.URL+base, bytes.NewReader(bad))
		req.Header.Set("Content-Type", badCT)
		resp, err = admin.s.Client.Do(req)
		if err != nil || resp.StatusCode != 415 {
			t.Fatalf("refused upload: %v, %v", resp, err)
		}
		_ = resp.Body.Close()
		req, _ = http.NewRequest("DELETE", admin.s.URL+base+"/"+added.Attachment.ID, nil)
		resp, err = admin.s.Client.Do(req)
		if err != nil || resp.StatusCode != 204 {
			t.Fatalf("retirement: %v, %v", resp, err)
		}
		_ = resp.Body.Close()
	}
	if !strings.Contains(logs.String(), "/attachments") {
		t.Fatal("the log has no line for the routes of the files: the check would be vacuous")
	}
	var digest, key string
	err := db.NewTxRunner(pgtest.AppPool(t)).InTenantTx(context.Background(), tenantID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT sha256, object_key FROM app.project_attachments WHERE id = $1`, added.Attachment.ID).Scan(&digest, &key)
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{canary, digest, key, "nombre-"} {
		if strings.Contains(strings.ToLower(logs.String()), strings.ToLower(secret)) {
			t.Errorf("the server log carries %q", secret)
		}
	}
	var audited, entries int
	err = db.NewTxRunner(pgtest.AppPool(t)).InTenantTx(context.Background(), tenantID, func(ctx context.Context, tx db.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM app.audit_log a WHERE a::text ILIKE '%'||$1||'%' OR a::text ILIKE '%'||$2||'%' OR a::text ILIKE '%'||$3||'%'`, canary, digest, key).Scan(&audited); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT count(*) FROM app.audit_log WHERE action LIKE 'project.attachment_%'`).Scan(&entries)
	})
	if err != nil || audited != 0 || entries != 2 {
		t.Fatalf("audit rows with a secret: %d (want 0), attachment entries: %d (want 2), %v", audited, entries, err)
	}
}

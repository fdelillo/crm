//go:build integration

package app_test

import (
	"bytes"
	"encoding/json"
	"expvar"
	"log/slog"
	"strconv"
	"strings"
	"testing"

	"github.com/fdelillo/crm/internal/testsupport/filefixture"
	"github.com/google/uuid"
)

// expvarCount reads one key of a counter map published with expvar; an absent key is zero.
func expvarCount(t *testing.T, name, key string) int64 {
	t.Helper()
	m, ok := expvar.Get(name).(*expvar.Map)
	if !ok {
		t.Fatalf("%s is not published as a map of counters", name)
	}
	v := m.Get(key)
	if v == nil {
		return 0
	}
	n, err := strconv.ParseInt(v.String(), 10, 64)
	if err != nil {
		t.Fatalf("%s[%s] = %s: %v", name, key, v, err)
	}
	return n
}

// expvarSum adds every key of a counter map that starts with prefix.
func expvarSum(t *testing.T, name, prefix string) int64 {
	t.Helper()
	m, ok := expvar.Get(name).(*expvar.Map)
	if !ok {
		t.Fatalf("%s is not published as a map of counters", name)
	}
	var total int64
	m.Do(func(kv expvar.KeyValue) {
		if strings.HasPrefix(kv.Key, prefix) {
			n, err := strconv.ParseInt(kv.Value.String(), 10, 64)
			if err != nil {
				t.Fatalf("%s[%s] = %s: %v", name, kv.Key, kv.Value, err)
			}
			total += n
		}
	})
	return total
}

// T-004-B602 (004/plan §12.1, §12.2): every operation of projects counts how it ended and how long it took, the files count each
// transfer with the store and its bytes, and a financial route without its provider counts the capability it lacked. The labels are
// the contract operation, the outcome class, the direction and the capability: never a company, a project or what was sent.
func TestProjectOperationsAndTransfersAreCounted(t *testing.T) {
	a := newProjectsAPI(t)
	customer := createPartyAs(t, a.f, a.f.A, "Ana Gómez", "11 4567-8901")
	type counter struct{ name, key string }
	watched := []counter{
		{"project_operations_total", "createProject/ok"}, {"project_operations_total", "createProject/rejected"},
		{"project_operations_total", "createProjectNote/conflict"}, {"project_operations_total", "getProjectFinance/conflict"},
		{"project_operations_total", "getProjectCosts/rejected"}, {"project_operations_total", "uploadProjectAttachment/ok"},
		{"project_operations_total", "getProjectAttachmentContent/ok"}, {"project_operations_total", "removeProjectAttachment/ok"},
		{"project_capability_rejections_total", "finance"}, {"project_capability_rejections_total", "costs"},
		{"attachment_transfer_total", "upload/ok"}, {"attachment_transfer_total", "download/ok"}, {"attachment_transfer_total", "delete/ok"},
		{"attachment_transfer_bytes_total", "upload"}, {"attachment_transfer_bytes_total", "download"},
	}
	before := map[counter]int64{}
	for _, c := range watched {
		before[c] = expvarCount(t, c.name, c.key)
	}
	durations := expvarSum(t, "project_operation_duration_ms", "createProject/")

	made := decodeInto[projectResultBody](t, a.json("operator", "POST", "/api/v1/projects", projectBody(customer.ID.String(), "Casa"), 201).Body.Bytes()).Project
	a.json("operator", "POST", "/api/v1/projects", `{}`, 422)
	notes := "/api/v1/projects/" + made.ID + "/notes"
	request := uuid.NewString()
	a.json("operator", "POST", notes, `{"request_id":"`+request+`","body":"Medir"}`, 201)
	a.json("operator", "POST", notes, `{"request_id":"`+request+`","body":"Otra"}`, 409)
	a.do("admin", "GET", "/api/v1/projects/"+made.ID+"/finance", "", "", 409)
	a.do("operator", "GET", "/api/v1/projects/"+made.ID+"/costs", "", "", 403) // the permission comes first: no capability is asked
	file := filefixture.PDF()
	body, ct := attachmentMultipart(t, uuid.NewString(), file)
	added := decodeInto[attachmentResultBody](t, a.do("operator", "POST", "/api/v1/projects/"+made.ID+"/attachments", ct, string(body), 201).Body.Bytes())
	content := a.raw("operator", "GET", "/api/v1/projects/"+made.ID+"/attachments/"+added.Attachment.ID+"/content", "", nil, "", 200)
	if !bytes.Equal(content.Body.Bytes(), file) {
		t.Fatal("the bytes read back are not the ones uploaded")
	}
	a.do("operator", "DELETE", "/api/v1/projects/"+made.ID+"/attachments/"+added.Attachment.ID, "", "", 204)

	size := int64(len(file))
	for c, want := range map[counter]int64{
		{"project_operations_total", "createProject/ok"}: 1, {"project_operations_total", "createProject/rejected"}: 1,
		{"project_operations_total", "createProjectNote/conflict"}: 1, {"project_operations_total", "getProjectFinance/conflict"}: 1,
		{"project_operations_total", "getProjectCosts/rejected"}: 1, {"project_operations_total", "uploadProjectAttachment/ok"}: 1,
		{"project_operations_total", "getProjectAttachmentContent/ok"}: 1, {"project_operations_total", "removeProjectAttachment/ok"}: 1,
		{"project_capability_rejections_total", "finance"}: 1, {"project_capability_rejections_total", "costs"}: 0,
		{"attachment_transfer_total", "upload/ok"}: 1, {"attachment_transfer_total", "download/ok"}: 1, {"attachment_transfer_total", "delete/ok"}: 1,
		{"attachment_transfer_bytes_total", "upload"}: size, {"attachment_transfer_bytes_total", "download"}: size,
	} {
		if got := expvarCount(t, c.name, c.key) - before[c]; got != want {
			t.Errorf("%s[%s] grew by %d, want %d", c.name, c.key, got, want)
		}
	}
	if got := expvarSum(t, "project_operation_duration_ms", "createProject/") - durations; got != 2 {
		t.Errorf("the duration buckets of createProject grew by %d, want 2 (one per request)", got)
	}
}

// T-004-B602 (004/plan §12.1, INV-15): what the server publishes as metrics carries no company, user, project or file id and no
// content of the requests, after a run of every kind of operation of projects.
func TestProjectMetricsCarryNoIdentifierNorContent(t *testing.T) {
	var logs bytes.Buffer
	newClient := newProjectsLogAPI(t, slog.New(slog.NewJSONHandler(&logs, nil)))
	admin := newClient()
	signup := decodeInto[map[string]any](t, admin.do("POST", "/api/v1/auth/signup",
		`{"name":"Ana","email":"`+uuid.NewString()+`@example.com","password":"valid-password","company_name":"Empresa de Prueba SA","base_currency":"ARS","industry_template_code":"generic"}`, 201))
	tenantID := signup["tenant"].(map[string]any)["id"].(string)
	customer := decodeInto[partyBody](t, admin.do("POST", "/api/v1/parties", `{"name":"Cliente Métrica","phones":[{"number":"11 4567-8901"}],"roles":["customer"]}`, 201))
	const canary = "metrica-canario-b602"
	made := decodeInto[projectResultBody](t, admin.do("POST", "/api/v1/projects",
		`{"request_id":"`+uuid.NewString()+`","name":"`+canary+`","customer_id":"`+customer.ID+`","currency":"ARS","address":"`+canary+`"}`, 201))
	admin.do("GET", "/api/v1/projects?q="+canary, "", 200)
	admin.do("POST", "/api/v1/projects/"+made.Project.ID+"/notes", `{"request_id":"`+uuid.NewString()+`","body":"`+canary+`"}`, 201)
	admin.do("POST", "/api/v1/projects/"+made.Project.ID+"/margin-query", `{"`+canary+`":1}`, 409)

	var published bytes.Buffer
	expvar.Do(func(kv expvar.KeyValue) {
		if strings.HasPrefix(kv.Key, "project_") || strings.HasPrefix(kv.Key, "attachment_") {
			published.WriteString(kv.Key + "=" + kv.Value.String() + "\n")
		}
	})
	if !strings.Contains(published.String(), "createProject/ok") {
		t.Fatalf("the metrics of projects are not published: %s", published.String())
	}
	// The counters are JSON objects; the gauges of the cleanup sweep are plain numbers (T-004-B610, ADR-037 §8).
	gauges := map[string]bool{"attachment_cleanup_pending": true, "attachment_cleanup_oldest_pending_seconds": true}
	byName := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(published.String()), "\n") {
		key, value, _ := strings.Cut(line, "=")
		byName[key] = value
		var parsed any
		if err := json.Unmarshal([]byte(value), &parsed); err != nil {
			t.Fatalf("%q is not JSON: %v", line, err)
		}
		if _, isNumber := parsed.(float64); isNumber != gauges[key] {
			t.Errorf("%s = %s: gauge or counter? want a number only for the gauges", key, value)
		}
	}
	for _, name := range []string{"attachment_cleanup_pending", "attachment_cleanup_oldest_pending_seconds", "attachment_cleanup_sweep_total"} {
		if _, ok := byName[name]; !ok {
			t.Errorf("%s is not published", name)
		}
	}
	var sweepCounters map[string]float64
	if err := json.Unmarshal([]byte(byName["attachment_cleanup_sweep_total"]), &sweepCounters); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"cleaned", "delete_failed", "record_failed", "company_failed"} {
		if _, ok := sweepCounters[key]; !ok {
			t.Errorf("attachment_cleanup_sweep_total has no %q key", key)
		}
	}
	if len(sweepCounters) != 4 {
		t.Errorf("attachment_cleanup_sweep_total = %v, want exactly its four keys", sweepCounters)
	}
	for _, secret := range []string{tenantID, customer.ID, made.Project.ID, canary, "P-0001", "Cliente"} {
		if strings.Contains(published.String(), secret) {
			t.Errorf("the metrics carry %q", secret)
		}
	}
}

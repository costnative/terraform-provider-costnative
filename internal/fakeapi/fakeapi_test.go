package fakeapi

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
)

func call(t *testing.T, s *Server, method, path, body string) (int, map[string]any) {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req, err := http.NewRequest(method, s.URL+path, reader)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	var out map[string]any
	if raw, _ := io.ReadAll(resp.Body); len(raw) > 0 {
		if err := json.Unmarshal(raw, &out); err != nil {
			t.Fatalf("%s %s answered %s", method, path, raw)
		}
	}
	return resp.StatusCode, out
}

func TestCollectionKeepsWhatWasWritten(t *testing.T) {
	s := New(t)
	s.Collection("/v1/folders", Collection{IDPrefix: "fld_"})

	status, created := call(t, s, http.MethodPost, "/v1/folders", `{"name":"Finance","workspaceId":"wsp_1"}`)
	id, _ := created["id"].(string)
	if status != http.StatusCreated || len(id) != len("fld_")+22 || created["name"] != "Finance" {
		t.Fatalf("create = %d %v", status, created)
	}

	if _, got := call(t, s, http.MethodGet, "/v1/folders/"+id, ""); got["name"] != "Finance" {
		t.Fatalf("read = %v", got)
	}
	if _, got := call(t, s, http.MethodPatch, "/v1/folders/"+id, `{"name":"Finance EU","parentFolderId":null}`); got["name"] != "Finance EU" {
		t.Fatalf("update = %v", got)
	}
	if _, list := call(t, s, http.MethodGet, "/v1/folders", ""); len(list["data"].([]any)) != 1 {
		t.Fatalf("list = %v", list)
	}
	if status, _ := call(t, s, http.MethodDelete, "/v1/folders/"+id, ""); status != http.StatusNoContent {
		t.Fatalf("delete = %d", status)
	}
	for _, method := range []string{http.MethodGet, http.MethodPatch, http.MethodDelete} {
		if status, body := call(t, s, method, "/v1/folders/"+id, `{}`); status != http.StatusNotFound || body["code"] != "not_found" {
			t.Fatalf("%s after delete = %d %v", method, status, body)
		}
	}

	update := s.Requests(http.MethodPatch, "/v1/folders/"+id)[0]
	if update.Body["name"] != "Finance EU" || update.Method != http.MethodPatch {
		t.Fatalf("recorded update = %+v", update)
	}
	if got := len(s.Requests(http.MethodGet, "")); got != 3 {
		t.Fatalf("GET requests = %d, want 3", got)
	}
	if last := s.LastRequest(http.MethodPatch, "/v1/folders/"+id); string(last.Raw) != "{}" {
		t.Fatalf("last update = %s", last.Raw)
	}
}

// The API answers a create with 201.
func TestCreateStatusIsTheAPIs(t *testing.T) {
	s := New(t)
	s.Collection("/v1/folders", Collection{IDPrefix: "fld_"})

	if status, _ := call(t, s, http.MethodPost, "/v1/folders", `{"name":"Finance"}`); status != http.StatusCreated {
		t.Errorf("folder create = %d, want 201", status)
	}
}

// A create sent again under its key is the first one's answer, and leaves one object.
func TestACreateSentAgainUnderItsKeyAnswersTheFirst(t *testing.T) {
	s := New(t)
	s.Collection("/v1/folders", Collection{IDPrefix: "fld_"})
	create := func(key string) map[string]any {
		req, err := http.NewRequest(http.MethodPost, s.URL+"/v1/folders", strings.NewReader(`{"name":"Finance"}`))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Idempotency-Key", key)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		var created map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&created); err != nil || resp.StatusCode != http.StatusCreated {
			t.Fatalf("create = %d, %v", resp.StatusCode, err)
		}
		return created
	}

	first, again, other := create("one"), create("one"), create("two")
	if again["id"] != first["id"] || other["id"] == first["id"] {
		t.Errorf("ids = %v, %v under the same key, %v under another", first["id"], again["id"], other["id"])
	}
	if _, list := call(t, s, http.MethodGet, "/v1/folders", ""); len(list["data"].([]any)) != 2 {
		t.Errorf("list = %v, want two folders", list)
	}
}

// A workspace-scoped object is created and listed in a workspace, which the API requires there, and
// reached by its ID alone, answering the workspace it is in.
func TestWorkspaceScopedCollectionListsItsWorkspaceAndReadsByID(t *testing.T) {
	s := New(t)
	s.Collection("/v1/dashboards", Collection{IDPrefix: "dsh_", Scope: WorkspaceScoped})

	if status, _ := call(t, s, http.MethodPost, "/v1/dashboards", `{"name":"Ops"}`); status != http.StatusBadRequest {
		t.Fatalf("create without a workspace = %d, want 400", status)
	}
	_, created := call(t, s, http.MethodPost, "/v1/dashboards", `{"name":"Ops","workspaceId":"wsp_a"}`)
	item := "/v1/dashboards/" + created["id"].(string)

	if status, _ := call(t, s, http.MethodGet, "/v1/dashboards", ""); status != http.StatusBadRequest {
		t.Errorf("list without a workspace = %d, want 400", status)
	}
	if _, list := call(t, s, http.MethodGet, "/v1/dashboards?workspaceId=wsp_b", ""); len(list["data"].([]any)) != 0 {
		t.Errorf("list of another workspace = %v", list["data"])
	}
	if _, list := call(t, s, http.MethodGet, "/v1/dashboards?workspaceId=wsp_a", ""); len(list["data"].([]any)) != 1 {
		t.Errorf("list of its workspace = %v", list["data"])
	}
	if status, got := call(t, s, http.MethodGet, item, ""); status != http.StatusOK || got["workspaceId"] != "wsp_a" {
		t.Errorf("read by ID = %d %v, want 200 naming wsp_a", status, got)
	}
	if status, got := call(t, s, http.MethodPatch, item, `{"name":"Ops EU"}`); status != http.StatusOK || got["name"] != "Ops EU" || got["workspaceId"] != "wsp_a" {
		t.Errorf("update by ID = %d %v", status, got)
	}
	if status, _ := call(t, s, http.MethodDelete, item, ""); status != http.StatusNoContent {
		t.Errorf("delete by ID = %d", status)
	}
}

// A budget is created in a workspace, and its list spans the organization unless it names one.
func TestCreatedInWorkspaceListsTheOrganization(t *testing.T) {
	s := New(t)
	s.Collection("/v1/budgets", Collection{IDPrefix: "bud_", Scope: CreatedInWorkspace})
	call(t, s, http.MethodPost, "/v1/budgets", `{"name":"B","workspaceId":"wsp_a"}`)

	if _, list := call(t, s, http.MethodGet, "/v1/budgets?workspaceId=wsp_b", ""); len(list["data"].([]any)) != 0 {
		t.Errorf("list of another workspace = %v", list["data"])
	}
	if _, list := call(t, s, http.MethodGet, "/v1/budgets", ""); len(list["data"].([]any)) != 1 {
		t.Errorf("list of the organization = %v", list["data"])
	}
}

// An update changes what its body names: a field left out keeps its value, null empties it, and an
// object is merged by the same rule.
func TestUpdateMergesTheBody(t *testing.T) {
	s := New(t)
	s.Collection("/v1/x", Collection{IDPrefix: "x_"})
	s.Put("/v1/x", "x_1", map[string]any{"name": "a", "note": "kept", "owner": "usr_1", "chart": map[string]any{"type": "bar", "axis": "left"}})

	call(t, s, http.MethodPatch, "/v1/x/x_1", `{"name":"b","owner":null,"chart":{"type":"line"}}`)
	obj, _ := s.Get("/v1/x", "x_1")
	chart, _ := obj["chart"].(map[string]any)
	if obj["name"] != "b" || obj["note"] != "kept" || obj["owner"] != nil || chart["type"] != "line" || chart["axis"] != "left" {
		t.Fatalf("stored = %v", obj)
	}
}

func TestPutInSeedsAnObjectOfAWorkspace(t *testing.T) {
	s := New(t)
	s.Collection("/v1/saved-filters", Collection{IDPrefix: "flt_", Scope: WorkspaceScoped})
	s.PutIn("/v1/saved-filters", "wsp_a", "flt_1", map[string]any{"name": "EC2"})
	s.Put("/v1/saved-filters", "flt_2", map[string]any{"name": "Nowhere"})

	if status, got := call(t, s, http.MethodGet, "/v1/saved-filters/flt_1", ""); status != http.StatusOK || got["name"] != "EC2" || got["workspaceId"] != "wsp_a" {
		t.Errorf("seeded read = %d %v", status, got)
	}
	_, list := call(t, s, http.MethodGet, "/v1/saved-filters?workspaceId=wsp_a", "")
	if data := list["data"].([]any); len(data) != 1 {
		t.Errorf("list = %v, want the object of no workspace left out", data)
	}
}

// Lists page as the API does: limit defaults to 20 and is held to 1 to 100, and next is absent on
// the last page.
func TestListsArePaged(t *testing.T) {
	s := New(t)
	s.Collection("/v1/connections", Collection{IDPrefix: "prv_"})
	for range 45 {
		call(t, s, http.MethodPost, "/v1/connections", `{"name":"p"}`)
	}

	for _, tc := range []struct {
		query   string
		size    int
		hasNext bool
		hasPrev bool
	}{
		{"", 20, true, false},
		{"?page=2", 20, true, true},
		{"?page=3", 5, false, true},
		{"?page=4", 0, false, true},
		{"?limit=100", 45, false, false},
		{"?limit=500", 45, false, false},
		{"?limit=0", 1, true, false},
		{"?page=2&limit=40", 5, false, true},
	} {
		_, list := call(t, s, http.MethodGet, "/v1/connections"+tc.query, "")
		links, _ := list["links"].(map[string]any)
		next, prev := links["next"], links["prev"]
		if got := len(list["data"].([]any)); got != tc.size || (next != nil) != tc.hasNext || (prev != nil) != tc.hasPrev {
			t.Errorf("%q: %d items, next %v, prev %v; want %d, next %v, prev %v", tc.query, got, next, prev, tc.size, tc.hasNext, tc.hasPrev)
		}
	}
	_, first := call(t, s, http.MethodGet, "/v1/connections?limit=40", "")
	next, _ := first["links"].(map[string]any)["next"].(string)
	if !strings.Contains(next, "page=2") || !strings.Contains(next, "limit=40") {
		t.Errorf("next = %q, want page 2 at the same limit", next)
	}
}

func TestCustomHooksShapeTheStoredObjectAndResponses(t *testing.T) {
	s := New(t)
	s.Collection("/v1/tags", Collection{
		IDPrefix: "vtg_",
		Create:   func(body map[string]any) map[string]any { return map[string]any{"key": body["name"]} },
		Apply:    func(obj, body map[string]any) { obj["key"] = body["name"] },
		Updated:  func(map[string]any) Response { return NoContent() },
		View:     func(obj map[string]any) any { return map[string]any{"id": obj["id"], "key": obj["key"]} },
	})

	_, created := call(t, s, http.MethodPost, "/v1/tags", `{"name":"team"}`)
	id := created["id"].(string)
	if created["key"] != "team" {
		t.Fatalf("create = %v", created)
	}
	if status, _ := call(t, s, http.MethodPatch, "/v1/tags/"+id, `{"name":"owner"}`); status != http.StatusNoContent {
		t.Fatalf("patch = %d", status)
	}
	if obj, _ := s.Get("/v1/tags", id); obj["key"] != "owner" {
		t.Fatalf("stored = %v", obj)
	}
}

// A refused update answers the refusal and changes neither the object nor its version; one the
// hook lets through applies.
func TestRefuseAnswersARefusedUpdateAndChangesNothing(t *testing.T) {
	s := New(t)
	s.Collection("/v1/reports", Collection{
		IDPrefix:  "crp_",
		Versioned: true,
		Refuse: func(obj, body map[string]any) *Response {
			if obj["interval"] == "custom" && body["clear"] == true {
				refusal := Problem(http.StatusBadRequest, "Validation", "A custom interval needs its dates")
				return &refusal
			}
			return nil
		},
	})

	_, created := call(t, s, http.MethodPost, "/v1/reports", `{"interval":"custom"}`)
	id := created["id"].(string)
	version := s.ETag("/v1/reports", id)
	if status, body := call(t, s, http.MethodPatch, "/v1/reports/"+id, `{"clear":true}`); status != http.StatusBadRequest ||
		body["code"] != "Validation" {
		t.Fatalf("refused update = %d %v", status, body)
	}
	if obj, _ := s.Get("/v1/reports", id); obj["clear"] != nil || s.ETag("/v1/reports", id) != version {
		t.Fatalf("stored = %v at %s, want it unchanged at %s", obj, s.ETag("/v1/reports", id), version)
	}
	if status, _ := call(t, s, http.MethodPatch, "/v1/reports/"+id, `{"interval":"lastMonth"}`); status != http.StatusOK {
		t.Fatalf("allowed update = %d", status)
	}
	if obj, _ := s.Get("/v1/reports", id); obj["interval"] != "lastMonth" {
		t.Fatalf("stored = %v", obj)
	}
}

func TestFailNextAnswersOnceThenTheHandler(t *testing.T) {
	s := New(t)
	s.Handle("GET /v1/ping/{name}", func(r Request) Response {
		return JSON(map[string]any{"name": r.PathValue("name")})
	})
	s.FailNext(http.MethodGet, "/v1/ping/a", Problem(http.StatusForbidden, "Forbidden", "nope"))

	if status, body := call(t, s, http.MethodGet, "/v1/ping/a", ""); status != http.StatusForbidden || body["detail"] != "nope" {
		t.Fatalf("first = %d %v", status, body)
	}
	if status, body := call(t, s, http.MethodGet, "/v1/ping/a", ""); status != http.StatusOK || body["name"] != "a" {
		t.Fatalf("second = %d %v", status, body)
	}
}

// A change queued with BeforeNext lands just before the next matching request, once.
func TestBeforeNextLandsAChangeAheadOfOneRequest(t *testing.T) {
	s := New(t)
	s.Put("/v1/x", "x_1", map[string]any{"n": 0})
	s.Handle("GET /v1/x/{id}", func(r Request) Response {
		obj, _ := s.Get("/v1/x", r.PathValue("id"))
		return JSON(obj)
	})
	s.BeforeNext(http.MethodGet, "/v1/x/x_1", func() {
		s.Update("/v1/x", "x_1", func(obj map[string]any) { obj["n"] = obj["n"].(int) + 1 })
	})

	for range 2 {
		if status, body := call(t, s, http.MethodGet, "/v1/x/x_1", ""); status != http.StatusOK || body["n"] != float64(1) {
			t.Fatalf("read = %d %v, want the change landed once", status, body)
		}
	}
}

func TestStoreHelpers(t *testing.T) {
	s := New(t)
	s.Put("/v1/x", "x_1", nil)
	s.Update("/v1/x", "x_1", func(obj map[string]any) { obj["n"] = 1 })
	s.Update("/v1/x", "x_missing", func(map[string]any) { t.Fatal("updated a missing object") })
	if obj, ok := s.Get("/v1/x", "x_1"); !ok || obj["n"] != 1 || obj["id"] != "x_1" {
		t.Fatalf("stored = %v", obj)
	}
	s.Remove("/v1/x", "x_1")
	if ids := s.IDs("/v1/x"); len(ids) != 0 {
		t.Fatalf("ids = %v", ids)
	}
	if got := s.ProviderBlock(`workspace_id = "wsp_1"`); !strings.Contains(got, s.URL) || !strings.Contains(got, "  workspace_id = \"wsp_1\"\n") {
		t.Fatalf("provider block = %s", got)
	}
}

// A Versioned collection answers each write's version as an ETag, as the API does for every
// row-versioned resource, and refuses an update or a deletion whose If-Match names an older one;
// an edit outside Terraform is a write too.
func TestVersionedCollectionTagsEveryWriteAndRefusesAStaleIfMatch(t *testing.T) {
	s := New(t)
	s.Collection("/v1/budgets", Collection{IDPrefix: "bud_", Scope: CreatedInWorkspace, Versioned: true})
	send := func(method, path, body, ifMatch string) (int, string, map[string]any) {
		t.Helper()
		req, err := http.NewRequest(method, s.URL+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		if ifMatch != "" {
			req.Header.Set("If-Match", ifMatch)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		var out map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&out)
		return resp.StatusCode, resp.Header.Get("ETag"), out
	}

	_, created, obj := send(http.MethodPost, "/v1/budgets", `{"workspaceId":"wsp_1","name":"a"}`, "")
	id, _ := obj["id"].(string)
	if _, read, _ := send(http.MethodGet, "/v1/budgets/"+id, "", ""); created == "" || read != created {
		t.Fatalf("create tagged %q and the read %q, want the same version", created, read)
	}

	status, updated, _ := send(http.MethodPatch, "/v1/budgets/"+id, `{"name":"b"}`, created)
	if status != http.StatusOK || updated == created {
		t.Fatalf("update with the current ETag = %d %q, want 200 and a new version", status, updated)
	}
	if status, _, body := send(http.MethodPatch, "/v1/budgets/"+id, `{"name":"c"}`, created); status != http.StatusPreconditionFailed || body["code"] != "precondition_failed" {
		t.Fatalf("update with a stale ETag = %d %v, want 412", status, body)
	}
	if status, _, _ := send(http.MethodPatch, "/v1/budgets/"+id, `{"name":"d"}`, "*"); status != http.StatusOK {
		t.Fatalf("update with If-Match * = %d, want 200", status)
	}

	before := s.ETag("/v1/budgets", id)
	s.Update("/v1/budgets", id, func(obj map[string]any) { obj["name"] = "outside" })
	if s.ETag("/v1/budgets", id) == before {
		t.Error("an edit outside Terraform must change the version")
	}

	if status, _, body := send(http.MethodDelete, "/v1/budgets/"+id, "", before); status != http.StatusPreconditionFailed || body["code"] != "precondition_failed" {
		t.Fatalf("delete with a stale ETag = %d %v, want 412", status, body)
	}
	if status, _, _ := send(http.MethodDelete, "/v1/budgets/"+id, "", s.ETag("/v1/budgets", id)); status != http.StatusNoContent {
		t.Fatalf("delete with the current ETag = %d, want 204", status)
	}
}

func TestNewServesAnOrganizationTokenByDefault(t *testing.T) {
	s := New(t)

	status, me := call(t, s, http.MethodGet, "/v1/me", "")
	if status != http.StatusOK || me["tokenType"] != string(costnative.APITokenTypeOrganization) || me["organizationId"] == "" {
		t.Fatalf("me = %d %v", status, me)
	}
	held, _ := me["capabilities"].([]any)
	if len(held) != len(Capabilities()) {
		t.Fatalf("capabilities = %v, want every constant", held)
	}

	s.Me(costnative.Me{TokenType: costnative.APITokenTypeWorkspace, TokenName: "narrow", Capabilities: []costnative.APITokenCapability{costnative.APITokenCapabilityViewCosts}})
	if _, me := call(t, s, http.MethodGet, "/v1/me", ""); me["tokenType"] != string(costnative.APITokenTypeWorkspace) ||
		me["organizationId"] == "" || len(me["capabilities"].([]any)) != 1 {
		t.Fatalf("overridden me = %v", me)
	}
}

func TestCarriesAnswersForTheTokenMeDescribes(t *testing.T) {
	s := New(t)
	if !s.Carries(costnative.APITokenCapabilityViewWorkspace) || !s.Carries(costnative.APITokenCapabilityViewCosts) {
		t.Fatal("the default token carries every capability, Carries says otherwise")
	}

	s.Me(costnative.Me{TokenType: costnative.APITokenTypeOrganization, TokenName: "narrow", Capabilities: []costnative.APITokenCapability{costnative.APITokenCapabilityViewCosts}})
	if !s.Carries(costnative.APITokenCapabilityViewCosts) {
		t.Error("Carries(viewCosts) = false for a token granted it")
	}
	if s.Carries(costnative.APITokenCapabilityViewWorkspace) {
		t.Error("Carries(viewWorkspace) = true for a token without it")
	}
}

func TestMissingCapabilityNamesTheCapabilityAs403(t *testing.T) {
	s := New(t)
	s.FailNext(http.MethodGet, "/v1/me", MissingCapability(costnative.APITokenCapabilityCreateTeam))

	status, body := call(t, s, http.MethodGet, "/v1/me", "")
	errs, _ := body["errors"].([]any)
	if status != http.StatusForbidden || len(errs) != 1 || body["detail"] != "API token lacks capability: createTeam" {
		t.Fatalf("refusal = %d %v", status, body)
	}
	if first := errs[0].(map[string]any); first["field"] != nil || first["reason"] != "createTeam" || first["code"] != costnative.CodeMissingCapability {
		t.Fatalf("errors[0] = %v", first)
	} else if params, _ := first["params"].(map[string]any); params["capability"] != "createTeam" {
		t.Fatalf("errors[0].params = %v", first["params"])
	}
}

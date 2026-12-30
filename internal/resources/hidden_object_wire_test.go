package resources_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/costnative/terraform-provider-costnative/internal/provider"
	"github.com/costnative/terraform-provider-costnative/internal/session"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// tokenView is what the API lets a token see, in front of a fake that holds everything: a path under one of
// its answers gets that answer, and every other request reaches the fake.
type tokenView struct {
	mu      sync.Mutex
	answers map[string]fakeapi.Response
}

// viewOf puts a view in front of api, for every configuration rendered from here on.
func viewOf(t *testing.T, api *fakeapi.Server) *tokenView {
	t.Helper()
	target, err := url.Parse(api.URL)
	if err != nil {
		t.Fatal(err)
	}
	view := &tokenView{}
	fake := httputil.NewSingleHostReverseProxy(target)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !view.answer(w, r) {
			fake.ServeHTTP(w, r)
		}
	}))
	t.Cleanup(server.Close)
	api.URL = server.URL
	return view
}

func (v *tokenView) set(answers map[string]fakeapi.Response) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.answers = answers
}

func (v *tokenView) answer(w http.ResponseWriter, r *http.Request) bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	for path, answer := range v.answers {
		if strings.HasPrefix(r.URL.Path+"/", path+"/") {
			respond(w, answer)
			return true
		}
	}
	return false
}

func respond(w http.ResponseWriter, answer fakeapi.Response) {
	media := "application/json"
	if answer.Status >= http.StatusBadRequest {
		media = "application/problem+json"
	}
	w.Header().Set("Content-Type", media)
	w.WriteHeader(answer.Status)
	_ = json.NewEncoder(w).Encode(answer.Body)
}

// blindTokens are the tokens that do not see testWorkspace: a member's, one of another workspace, and one of
// testWorkspace whose creator lost it, for which the API lists no capability.
func blindTokens() map[string]costnative.Me {
	tokens := boundedTokens()
	for name, me := range tokens {
		tokens[name] = elsewhere(me)
	}
	tokens["workspace its creator lost"] = lostWorkspaceToken()
	return tokens
}

func lostWorkspaceToken() costnative.Me {
	me := workspaceToken()
	me.Capabilities = nil
	return me
}

// elsewhere is a bounded token that does not see testWorkspace: a workspace token is one of another workspace.
func elsewhere(me costnative.Me) costnative.Me {
	if me.WorkspaceID != nil {
		other := otherWorkspace
		me.WorkspaceID = &other
	}
	return me
}

// hideableObject is one resource in testWorkspace of each way the API nests it.
type hideableObject struct {
	name, address, path string
	fake                func(api *fakeapi.Server)
	config              func(api *fakeapi.Server) string
	importID            func(id string) string
}

func hideableObjects() []hideableObject {
	itself := func(id string) string { return id }
	const report = "costnative_cost_report.r"
	return []hideableObject{
		{"cost report", report, "/v1/cost-reports", costReportFake, func(api *fakeapi.Server) string {
			return inWorkspace(api, report, "  name = \"Spend\"\n")
		}, itself},
		{"savings decline rule", "costnative_savings_decline_rule.r", "/v1/savings-decline-rules", func(api *fakeapi.Server) { savingsDeclineRuleFake(api) },
			func(api *fakeapi.Server) string {
				return inWorkspace(api, "costnative_savings_decline_rule.r",
					"  source = \"awsCostOptimizationHub\"\n  recommendation_type = \"Rightsize/Ec2Instance\"\n  reason = \"No\"\n")
			}, itself},
		{"budget", "costnative_budget.b", "/v1/budgets", fakeBudgets, func(api *fakeapi.Server) string {
			return budgetConfig(api, "Platform", "500", "")
		}, itself},
		{"dashboard widget", widgetAddress, widgetsOf(testDashboard), widgetFake, func(api *fakeapi.Server) string {
			return widgetConfig(api, reportWidget(testReport, "Spend", ""))
		}, func(id string) string { return testDashboard + ":" + id }},
		{"workspace connection", aLink, workspaceConnections, func(api *fakeapi.Server) { workspaceConnectionFake(api) },
			func(api *fakeapi.Server) string { return workspaceConnectionConfig(api, "") },
			func(id string) string { return testWorkspace + ":" + id }},
		{"workspace", "costnative_workspace.w", workspaces, workspaceFake, func(api *fakeapi.Server) string {
			return protectedWorkspace(api, "  deletion_protection = false\n")
		}, itself},
	}
}

// eachHideableObject runs test for every object under every token of blindTokens. hide makes the token one that sees
// neither the object nor its workspace, and show goes back to one that sees everything.
func eachHideableObject(t *testing.T, test func(t *testing.T, api *fakeapi.Server, o hideableObject, me costnative.Me, hide, show func())) {
	t.Helper()
	for _, o := range hideableObjects() {
		for token, me := range blindTokens() {
			t.Run(o.name+"/"+token, func(t *testing.T) {
				t.Parallel()
				api := fakeapi.New(t)
				o.fake(api)
				view := viewOf(t, api)
				hide := func() {
					api.Me(me)
					view.set(map[string]fakeapi.Response{o.path: fakeapi.NotFound(), workspaces: fakeapi.NotFound()})
				}
				show := func() { api.Me(without()); view.set(nil) }
				test(t, api, o, me, hide, show)
			})
		}
	}
}

// The API answers not found both for an object that is gone and for one in a workspace the token cannot view.
// A refresh under such a token keeps the object, so back under a token that sees it nothing is planned and the
// destroy still sends the DELETE.
func TestAnObjectInAWorkspaceTheTokenCannotViewIsKept(t *testing.T) {
	t.Parallel()
	eachHideableObject(t, func(t *testing.T, api *fakeapi.Server, o hideableObject, _ costnative.Me, hide, show func()) {
		config := o.config(api)
		var held map[string]string
		attributes := func(s *terraform.State) (map[string]string, error) {
			stored, ok := s.RootModule().Resources[o.address]
			if !ok {
				return nil, fmt.Errorf("%s left state while the API holds %v", o.address, api.IDs(o.path))
			}
			return stored.Primary.Attributes, nil
		}
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: factories,
			Steps: []resource.TestStep{
				{Config: config, Check: func(s *terraform.State) (err error) {
					held, err = attributes(s)
					return err
				}},
				{PreConfig: hide, RefreshState: true, Check: func(s *terraform.State) error {
					kept, err := attributes(s)
					if err == nil && fmt.Sprint(kept) != fmt.Sprint(held) {
						return fmt.Errorf("kept %v, want %v", kept, held)
					}
					return err
				}},
				{PreConfig: show, Config: config, PlanOnly: true},
			},
			CheckDestroy: func(*terraform.State) error {
				if left := api.IDs(o.path); len(left) != 0 {
					return fmt.Errorf("the destroy left %v", left)
				}
				return deletes(api, o.path, 1)
			},
		})
	})
}

// A destroy under a token that cannot view the workspace does not report as destroyed what still exists. A
// workspace token is refused at plan, before anything is sent.
func TestDestroyingAnObjectInAWorkspaceTheTokenCannotViewFails(t *testing.T) {
	t.Parallel()
	eachHideableObject(t, func(t *testing.T, api *fakeapi.Server, o hideableObject, me costnative.Me, hide, show func()) {
		config := o.config(api)
		refused := regexp.MustCompile("Failed to delete " + o.name)
		if me.WorkspaceID != nil {
			refused = regexp.MustCompile(`(?i)workspace\s+token|` + prose("The API token cannot apply "+strings.SplitN(o.address, ".", 2)[0]))
		}
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: factories,
			Steps: []resource.TestStep{
				{Config: config},
				{PreConfig: hide, Config: api.ProviderBlock(), ExpectError: refused},
				{PreConfig: show, Config: config, PlanOnly: true},
			},
			CheckDestroy: func(*terraform.State) error { return deletes(api, o.path, 1) },
		})
	})
}

// An import has nothing to keep, so one of an object the token cannot see fails as not found, even where the
// import ID names the workspace.
func TestImportingAnObjectTheTokenCannotViewIsNotFound(t *testing.T) {
	t.Parallel()
	eachHideableObject(t, func(t *testing.T, api *fakeapi.Server, o hideableObject, _ costnative.Me, hide, show func()) {
		config := o.config(api)
		var id string
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: factories,
			Steps: []resource.TestStep{
				{Config: config, Check: func(*terraform.State) error { id = onlyID(t, api, o.path); return nil }},
				{
					PreConfig: hide, ResourceName: o.address, ImportState: true,
					ImportStateIdFunc: func(*terraform.State) (string, error) { return o.importID(id), nil },
					ExpectError:       regexp.MustCompile(prose("Cannot import non-existent remote object")),
				},
				{PreConfig: show, Config: config, PlanOnly: true},
			},
		})
	})
}

// notFoundAPI answers not found for every object. Its workspaces answer workspace, and its teams are there.
func notFoundAPI(t *testing.T, workspace fakeapi.Response) (*costnative.Client, func() int) {
	t.Helper()
	var mu sync.Mutex
	workspaceReads := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch kind, id, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/v1/"), "/"); {
		case r.Method == http.MethodGet && kind == "workspaces" && !strings.Contains(id, "/"):
			mu.Lock()
			workspaceReads++
			mu.Unlock()
			respond(w, workspace)
		case r.Method == http.MethodGet && kind == "teams" && !strings.Contains(id, "/"):
			respond(w, fakeapi.JSON(map[string]any{"id": id, "name": "Platform"}))
		default:
			respond(w, fakeapi.NotFound())
		}
	}))
	t.Cleanup(server.Close)
	client, err := costnative.New("cf_org_test", costnative.WithBaseURL(server.URL), costnative.WithMaxRetries(0))
	if err != nil {
		t.Fatal(err)
	}
	return client, func() int { mu.Lock(); defer mu.Unlock(); return workspaceReads }
}

func seenWorkspace() fakeapi.Response {
	return fakeapi.JSON(map[string]any{"id": testWorkspace, "name": "Prod", "currency": "EUR"})
}

// storedResource is a registered resource with every attribute held in state.
type storedResource struct {
	name  string
	new   func() fwresource.Resource
	state tfsdk.State
}

// workspaceScopedResources is every registered resource with a workspace_id, and the workspace itself.
func workspaceScopedResources(t *testing.T) []storedResource {
	t.Helper()
	ctx := context.Background()
	var scoped []storedResource
	for _, newResource := range provider.New("test")().Resources(ctx) {
		var named fwresource.MetadataResponse
		var described fwresource.SchemaResponse
		newResource().Metadata(ctx, fwresource.MetadataRequest{ProviderTypeName: "costnative"}, &named)
		newResource().Schema(ctx, fwresource.SchemaRequest{}, &described)
		if _, ok := described.Schema.Attributes["workspace_id"]; ok || named.TypeName == "costnative_workspace" {
			scoped = append(scoped, storedResource{named.TypeName, newResource, stateOf(ctx, described.Schema)})
		}
	}
	return scoped
}

func stateOf(ctx context.Context, s schema.Schema) tfsdk.State {
	object := s.Type().TerraformType(ctx).(tftypes.Object)
	values := map[string]tftypes.Value{}
	for name, kind := range object.AttributeTypes {
		values[name] = heldValue(kind)
	}
	for _, name := range []string{"id", "workspace_id"} {
		if _, ok := values[name]; ok {
			values[name] = tftypes.NewValue(tftypes.String, testWorkspace)
		}
	}
	return tfsdk.State{Schema: s, Raw: tftypes.NewValue(object, values)}
}

func heldValue(kind tftypes.Type) tftypes.Value {
	switch typed := kind.(type) {
	case tftypes.List, tftypes.Set:
		return tftypes.NewValue(kind, []tftypes.Value{})
	case tftypes.Map:
		return tftypes.NewValue(kind, map[string]tftypes.Value{})
	case tftypes.Object:
		fields := map[string]tftypes.Value{}
		for name, field := range typed.AttributeTypes {
			fields[name] = tftypes.NewValue(field, nil)
		}
		return tftypes.NewValue(kind, fields)
	}
	switch {
	case kind.Is(tftypes.Number):
		return tftypes.NewValue(kind, 1)
	case kind.Is(tftypes.Bool):
		return tftypes.NewValue(kind, false)
	default:
		return tftypes.NewValue(kind, "held")
	}
}

func (r storedResource) configured(t *testing.T, client *costnative.Client, me costnative.Me) fwresource.Resource {
	t.Helper()
	made := r.new()
	var resp fwresource.ConfigureResponse
	made.(fwresource.ResourceWithConfigure).Configure(context.Background(),
		fwresource.ConfigureRequest{ProviderData: &session.Session{Client: client, Me: &me}}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	return made
}

// read refreshes the resource and reports whether it is still in state, as it was.
func (r storedResource) read(t *testing.T, client *costnative.Client, me costnative.Me) (bool, diag.Diagnostics) {
	t.Helper()
	resp := fwresource.ReadResponse{State: r.state}
	r.configured(t, client, me).Read(context.Background(), fwresource.ReadRequest{State: r.state}, &resp)
	return resp.State.Raw.Equal(r.state.Raw), resp.Diagnostics
}

func (r storedResource) delete(t *testing.T, client *costnative.Client, me costnative.Me) diag.Diagnostics {
	t.Helper()
	resp := fwresource.DeleteResponse{State: r.state}
	r.configured(t, client, me).Delete(context.Background(), fwresource.DeleteRequest{State: r.state}, &resp)
	return resp.Diagnostics
}

// says reports whether one of the diagnostics of the severity mentions text.
func says(diags diag.Diagnostics, severity diag.Severity, text string) bool {
	return slices.ContainsFunc(diags, func(d diag.Diagnostic) bool {
		return d.Severity() == severity && strings.Contains(d.Summary()+" "+d.Detail(), text)
	})
}

const (
	cannotView  = "cannot view"
	restriction = "restricted"
)

// Every resource of a workspace, one added later included, asks whether the token sees the workspace before it
// takes not found for deleted.
func TestEveryWorkspaceScopedResourceKeepsWhatTheTokenCannotView(t *testing.T) {
	t.Parallel()
	for _, r := range workspaceScopedResources(t) {
		for token, me := range blindTokens() {
			t.Run(r.name+"/"+token, func(t *testing.T) {
				t.Parallel()
				client, _ := notFoundAPI(t, fakeapi.NotFound())
				if kept, diags := r.read(t, client, me); !kept || diags.HasError() || !says(diags, diag.SeverityWarning, cannotView) {
					t.Errorf("the refresh kept the state: %t, and said %v; want it kept with a warning", kept, diags)
				}
				// The DELETE of a team's access is of the organization, not of the workspace: not found is gone.
				if r.name == "costnative_team_workspace_access" {
					return
				}
				if diags := r.delete(t, client, me); !says(diags, diag.SeverityError, cannotView) {
					t.Errorf("the destroy said %v, want an error naming the token", diags)
				}
			})
		}
	}
}

// restrictable is the resources whose object, or the one it belongs to, someone may restrict to some members.
var restrictable = []string{
	"costnative_cost_alert", "costnative_cost_alert_access", "costnative_cost_report", "costnative_cost_report_access",
	"costnative_dashboard", "costnative_dashboard_access", "costnative_dashboard_widget", "costnative_folder",
	"costnative_folder_access", "costnative_report_schedule",
}

// In a workspace the token sees, not found removes the object. Where a restriction can be the cause, a bounded
// token is told so, on a destroy too. A token that sees everything is told nothing.
func TestNotFoundInAWorkspaceTheTokenSeesRemovesTheObject(t *testing.T) {
	t.Parallel()
	tokens := boundedTokens()
	tokens["full"] = without()
	for _, r := range workspaceScopedResources(t) {
		// These two read the workspace itself, so not found is never of an object in a workspace the token sees.
		if r.name == "costnative_workspace" || r.name == "costnative_workspace_defaults" {
			continue
		}
		for token, me := range tokens {
			t.Run(r.name+"/"+token, func(t *testing.T) {
				t.Parallel()
				client, _ := notFoundAPI(t, seenWorkspace())
				warned := token != "full" && slices.Contains(restrictable, r.name)
				kept, diags := r.read(t, client, me)
				if kept || diags.HasError() || says(diags, diag.SeverityWarning, restriction) != warned || (len(diags) > 0) != warned {
					t.Errorf("the refresh kept the state: %t, and said %v; want it removed, warned of a restriction: %t", kept, diags, warned)
				}
				diags = r.delete(t, client, me)
				if diags.HasError() || says(diags, diag.SeverityWarning, restriction) != warned || (len(diags) > 0) != warned {
					t.Errorf("the destroy said %v, want it to pass, warned of a restriction: %t", diags, warned)
				}
			})
		}
	}
}

// What the workspace answers decides only where the token does not: a workspace token knows its own workspace, and
// has lost it once it no longer lists what reading the resource takes, a token without viewWorkspace cannot ask, and an answer that is neither found nor not found decides nothing.
func TestWhatNotFoundMeansIsAskedOfTheWorkspaceOnlyWhereTheTokenDoesNotSay(t *testing.T) {
	t.Parallel()
	all := workspaceScopedResources(t)
	report := all[slices.IndexFunc(all, func(r storedResource) bool { return r.name == "costnative_cost_report" })]
	member := without(costnative.APITokenCapabilityManageWorkspaceAccess)
	narrow := workspaceToken()
	narrow.Capabilities = without(costnative.APITokenCapabilityViewWorkspace).Capabilities
	for name, c := range map[string]struct {
		me            costnative.Me
		workspace     fakeapi.Response
		kept, refused bool
		reads         int
	}{
		"an Owner's token":                          {me: without(), workspace: fakeapi.NotFound()},
		"a token of the workspace":                  {me: workspaceToken(), workspace: fakeapi.NotFound()},
		"a token whose creator lost it":             {me: lostWorkspaceToken(), workspace: fakeapi.NotFound(), kept: true},
		"a token of it that cannot view workspaces": {me: narrow, workspace: fakeapi.NotFound()},
		"a token of another workspace":              {me: elsewhere(workspaceToken()), workspace: seenWorkspace(), kept: true},
		"a member's token that sees it":             {me: member, workspace: seenWorkspace(), reads: 1},
		"a member's token that does not":            {me: member, workspace: fakeapi.NotFound(), kept: true, reads: 1},
		"a token without viewWorkspace":             {me: without(costnative.APITokenCapabilityManageWorkspaceAccess, costnative.APITokenCapabilityViewWorkspace), workspace: seenWorkspace(), kept: true},
		"a workspace that cannot be read":           {me: member, workspace: fakeapi.Problem(http.StatusBadRequest, "bad_request", "Malformed"), kept: true, refused: true, reads: 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			client, reads := notFoundAPI(t, c.workspace)
			kept, diags := report.read(t, client, c.me)
			if kept != c.kept || diags.HasError() != c.refused {
				t.Errorf("the refresh kept the state: %t, and said %v; want kept %t, refused %t", kept, diags, c.kept, c.refused)
			}
			if got := reads(); got != c.reads {
				t.Errorf("the refresh read the workspace %d times, want %d", got, c.reads)
			}
			if diags := report.delete(t, client, c.me); diags.HasError() != c.kept {
				t.Errorf("the destroy said %v, want refused %t", diags, c.kept)
			}
		})
	}
}

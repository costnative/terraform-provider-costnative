package resources

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const ec2Query = "costs.service = 'Amazon EC2'"

// translateStub answers the API's translate operation for the one CQL filter these tests write,
// and counts the calls.
func translateStub(t *testing.T) (*costnative.Client, *int) {
	t.Helper()
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/cost-filters/translate" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
			return
		}
		calls++
		var asked costnative.TranslateCostFilterRequest
		if err := json.NewDecoder(r.Body).Decode(&asked); err != nil || r.Method != http.MethodPost || r.URL.RawQuery != "" {
			t.Errorf("asked %s %s with a body that reads as %v", r.Method, r.URL, err)
		}
		if asked.Filter == nil || strings.TrimSpace(*asked.Filter) != ec2Query {
			t.Errorf("translated %v, want %q", asked.Filter, ec2Query)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"filter": storedFilter, "query": ec2Query})
	}))
	t.Cleanup(srv.Close)
	return testClient(t, srv.URL), &calls
}

func testClient(t *testing.T, baseURL string) *costnative.Client {
	t.Helper()
	client, err := costnative.New("cf_org_test", costnative.WithBaseURL(baseURL))
	if err != nil {
		t.Fatal(err)
	}
	return client
}

// keepFilter is what memory makes of the configured text while the API holds stored, and the record it
// leaves.
func keepFilter(t *testing.T, client *costnative.Client, memory filterMemory, configured types.String, stored string) (string, filterRecord) {
	t.Helper()
	kept := filterRecord{}
	got, err := memory.keepConfiguredFilter(context.Background(), client, configured, &stored, kept)
	if err != nil {
		t.Fatal(err)
	}
	return got.ValueString(), kept
}

// A filter longer than an address may be is asked about like any other, so one adopted without a record
// stays as configured rather than planning a change nobody made.
func TestKeepConfiguredFilterTranslatesAFilterLongerThanAnAddress(t *testing.T) {
	t.Parallel()
	client, calls := translateStub(t)
	long := ec2Query + strings.Repeat(" ", 9_000)
	got, record := keepFilter(t, client, filterMemory{}, types.StringValue(long), storedFilter)
	if got != long || *calls != 1 || len(record) != 1 {
		t.Errorf("kept %d characters after %d translations with %d recorded, want all %d after one, recorded", len(got), *calls, len(record), len(long))
	}
}

// A CQL filter that means the stored JSON stays as configured, so a refresh plans nothing. A write
// records what the API stored for it without asking, and a text without a record is asked about once.
func TestKeepConfiguredFilterTranslatesAFilterWithoutARecordOnce(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		written bool
		want    int
	}{"written": {true, 0}, "read": {false, 1}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			client, calls := translateStub(t)
			memory := filterMemory{written: tc.written}
			for range 2 {
				got, record := keepFilter(t, client, memory, types.StringValue(ec2Query), storedFilter)
				if got != ec2Query {
					t.Fatalf("filter %s, want the configured %s", got, ec2Query)
				}
				memory = filterMemory{record: record}
			}
			if *calls != tc.want {
				t.Fatalf("translate called %d times, want %d", *calls, tc.want)
			}
		})
	}
}

// A filter changed outside Terraform is drift and shows as the stored JSON.
func TestKeepConfiguredFilterShowsAFilterChangedOutsideTerraform(t *testing.T) {
	t.Parallel()
	client, _ := translateStub(t)
	changed := `[{"field":"Region","operator":"In","values":["eu-west-1"]}]`

	got, _ := keepFilter(t, client, filterMemory{record: filterRecord{filterKey(ec2Query): storedFilter}}, types.StringValue(ec2Query), changed)
	if got != changed {
		t.Fatalf("filter %s, want the stored %s", got, changed)
	}
}

// The API answers a text that holds no filter with none, which is not the stored one.
func TestKeepConfiguredFilterShowsTheStoredFilterForATextThatHoldsNone(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"filter":null,"query":null}`))
	}))
	t.Cleanup(srv.Close)

	if got, _ := keepFilter(t, testClient(t, srv.URL), filterMemory{}, types.StringValue(ec2Query), storedFilter); got != storedFilter {
		t.Fatalf("filter %s, want the stored %s", got, storedFilter)
	}
}

// The API writes a clause's members as field, operator, values, tagKey and escapes every character
// outside ASCII and some inside it, while jsonencode sorts members by name and escapes only <, >, &,
// U+2028 and U+2029. An import takes the stored filter in jsonencode's spelling, so importing into a
// configuration that builds the filter with jsonencode plans nothing.
func TestKeepConfiguredFilterOnImportTakesTheStoredFilterAsJSONEncodeWritesIt(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		stored string
		want   string
	}{
		{
			"tag key after values",
			`[{"field":"VirtualTag","operator":"In","values":["production"],"tagKey":"vtag_1"}]`,
			`[{"field":"VirtualTag","operator":"In","tagKey":"vtag_1","values":["production"]}]`,
		},
		{
			"tag key in two groups",
			`{"anyOf":[[{"field":"Tag","operator":"In","values":["platform"],"tagKey":"team"}],[{"field":"Region","operator":"In","values":["eu-west-1"]}]]}`,
			`{"anyOf":[[{"field":"Tag","operator":"In","tagKey":"team","values":["platform"]}],[{"field":"Region","operator":"In","values":["eu-west-1"]}]]}`,
		},
		{
			"escapes as the API writes them",
			`[{"field":"ServiceName","operator":"In","values":["Caf\u00E9 \u0027A\u0027 \u002B \u003CB\u003E \u0026 C"]}]`,
			`[{"field":"ServiceName","operator":"In","values":["Café 'A' + \u003cB\u003e \u0026 C"]}]`,
		},
		{"already as jsonencode writes it", storedFilter, storedFilter},
		{"not JSON", "costs.service = 'Amazon EC2'", "costs.service = 'Amazon EC2'"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			stored := tt.stored

			got, err := filterMemory{}.keepConfiguredFilter(context.Background(), refusingClient(t), types.StringNull(), &stored, filterRecord{})
			if err != nil {
				t.Fatal(err)
			}

			if got.ValueString() != tt.want {
				t.Fatalf("filter %s, want %s", got.ValueString(), tt.want)
			}
		})
	}
}

func TestMapVirtualTagKeepsACqlRuleFilterThatMeansTheStoredOne(t *testing.T) {
	t.Parallel()
	client, _ := translateStub(t)
	model := VirtualTagResourceModel{
		ProviderTagKeys: types.ListNull(types.StringType),
		Rules:           []VirtualTagRuleModel{{Value: types.StringValue("platform"), Filter: types.StringValue(ec2Query)}},
	}

	if _, diags := mapVirtualTagToModel(context.Background(), client, filterMemory{}, storedTag(), &model); diags.HasError() {
		t.Fatal(diags)
	}

	if got := model.Rules[0].Filter.ValueString(); got != ec2Query {
		t.Fatalf("filter %s, want the configured %s", got, ec2Query)
	}
}

// refusingClient is a client whose API fails every request and reports it, for comparisons that must
// not reach the network.
func refusingClient(t *testing.T) *costnative.Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		http.Error(w, `{"message":"no request was expected"}`, http.StatusBadRequest)
	}))
	t.Cleanup(srv.Close)
	return testClient(t, srv.URL)
}

// The API reads a JSON filter's field and operator values in any case and its member names only as
// written, skipping any it does not know, then answers one canonical document: one group as a bare array, values always, no null tag
// key. A configuration that means that document is kept as written without asking the API, so the
// value planned for a create survives apply; one that means another document is drift.
func TestKeepConfiguredFilterKeepsJSONThatMeansTheStoredDocument(t *testing.T) {
	t.Parallel()
	const (
		ec2       = `{"field":"ServiceName","operator":"In","values":["Amazon EC2"]}`
		euWest    = `{"field":"Region","operator":"In","values":["eu-west-1"]}`
		regionNil = `[{"field":"Region","operator":"IsNull","values":[]}]`
		teamTag   = `[{"field":"Tag","operator":"In","values":["platform"],"tagKey":"team"}]`
	)
	tests := []struct {
		name       string
		configured string
		stored     string
		kept       bool
	}{
		{"already canonical", storedFilter, storedFilter, true},
		{"empty", `[]`, `[]`, true},
		{"operator in lower case", `[{"field":"ServiceName","operator":"in","values":["Amazon EC2"]}]`, storedFilter, true},
		{"field in camel case", `[{"field":"serviceName","operator":"In","values":["Amazon EC2"]}]`, storedFilter, true},
		{"one group wrapped in anyOf", `{"anyOf":[[` + ec2 + `]]}`, storedFilter, true},
		{
			"two groups with a lower-case operator",
			`{"anyOf":[[{"field":"ServiceName","operator":"in","values":["Amazon EC2"]}],[` + euWest + `]]}`,
			`{"anyOf":[[` + ec2 + `],[` + euWest + `]]}`,
			true,
		},
		{"null test without values", `[{"field":"Region","operator":"IsNull"}]`, regionNil, true},
		{"null test with null values", `[{"field":"region","operator":"isNull","values":null}]`, regionNil, true},
		{"null tag key", `[{"field":"ServiceName","operator":"In","values":["Amazon EC2"],"tagKey":null}]`, storedFilter, true},
		{"tag key as stored", teamTag, teamTag, true},
		{"member the API does not read", `[{"field":"ServiceName","operator":"In","values":["Amazon EC2"],"note":"x"}]`, storedFilter, true},
		{"tag key member in another case", `[{"field":"ServiceName","operator":"In","values":["Amazon EC2"],"TagKey":"team"}]`, storedFilter, true},
		{"values member in another case", `[{"field":"Region","operator":"IsNull","Values":["x"]}]`, regionNil, true},
		{"values member also in another case", `[{"field":"ServiceName","operator":"In","values":["Amazon EC2"],"Values":["x"]}]`, storedFilter, true},
		{"value in another case", `[{"field":"ServiceName","operator":"In","values":["amazon ec2"]}]`, storedFilter, false},
		{"another field", `[{"field":"Region","operator":"In","values":["Amazon EC2"]}]`, storedFilter, false},
		{"another operator", `[{"field":"ServiceName","operator":"notIn","values":["Amazon EC2"]}]`, storedFilter, false},
		{"clauses in another order", `[` + euWest + `,` + ec2 + `]`, `[` + ec2 + `,` + euWest + `]`, false},
		{"groups in another order", `{"anyOf":[[` + euWest + `],[` + ec2 + `]]}`, `{"anyOf":[[` + ec2 + `],[` + euWest + `]]}`, false},
		{"values in another order", `[{"field":"Region","operator":"In","values":["b","a"]}]`, `[{"field":"Region","operator":"In","values":["a","b"]}]`, false},
		{"two groups against one", `{"anyOf":[[` + ec2 + `],[` + euWest + `]]}`, `[` + ec2 + `]`, false},
		{"tag key in another case", `[{"field":"Tag","operator":"In","values":["platform"],"tagKey":"Team"}]`, teamTag, false},
		{"tag key against none", `[{"field":"Tag","operator":"In","values":["platform"],"tagKey":"team"}]`, `[{"field":"Tag","operator":"In","values":["platform"]}]`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			stored := tt.stored

			got, err := filterMemory{}.keepConfiguredFilter(context.Background(), refusingClient(t), types.StringValue(tt.configured), &stored, filterRecord{})
			if err != nil {
				t.Fatal(err)
			}

			want := tt.stored
			if tt.kept {
				want = tt.configured
			}
			if got.ValueString() != want {
				t.Fatalf("filter %s, want %s", got.ValueString(), want)
			}
		})
	}
}

// A translate failure is an error, never a silent switch to the stored value that would plan a
// change the configuration did not make.
func TestKeepConfiguredFilterFailsWhenTheFilterCannotBeTranslated(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"title":"Unknown field (at position 1)"}`, http.StatusBadRequest)
	}))
	t.Cleanup(srv.Close)
	stored := storedFilter

	if _, err := (filterMemory{}).keepConfiguredFilter(
		context.Background(), testClient(t, srv.URL), types.StringValue(ec2Query), &stored, filterRecord{}); err == nil {
		t.Fatal("want an error")
	}
}

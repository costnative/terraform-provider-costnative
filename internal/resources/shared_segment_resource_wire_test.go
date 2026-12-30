package resources_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	sharedSegmentAddress = "costnative_shared_segment.s"
	splitMetric          = "bmt_0000000000000000000001"
	splitTargetA         = "seg_00000000000000000000aa"
	splitTargetB         = "seg_00000000000000000000bb"
)

// sharedSegmentConfig is a shared segment with attributes beside its name, one per line.
func sharedSegmentConfig(api *fakeapi.Server, name, extra string) string {
	return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_shared_segment" "s" {
  workspace_id = %q
  name         = %q
%s}
`, testWorkspace, name, extra)
}

// The splits a shared segment can have, one per method that names targets.
const (
	evenSplit = `  split = {
    method  = "even"
    targets = [{ segment_id = "` + splitTargetA + `" }, { segment_id = "` + splitTargetB + `" }]
  }
`
	percentSplit = `  split = {
    method  = "percent"
    targets = [{ segment_id = "` + splitTargetA + `", percent = 33.33 }, { segment_id = "` + splitTargetB + `", percent = 66.67 }]
  }
`
	metricSplit = `  split = {
    method                 = "businessMetric"
    business_metric_id     = "` + splitMetric + `"
    label_column           = "team"
    label_pattern          = "^([a-z]+)-"
    is_measured_usage_only = true
    join_keys              = [{ field = "cluster", label_column = "cluster" }, { field = "tag", tag_key = "app", label_column = "app" }]
    targets = [
      { segment_id = "` + splitTargetB + `", match_values = ["payments", "billing"] },
      { segment_id = "` + splitTargetA + `", match_pattern = "^checkout-" },
    ]
  }
`
)

func TestSharedSegmentLifecycle(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	segmentFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: sharedSegmentConfig(api, "Clusters", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(sharedSegmentAddress, "workspace_id", testWorkspace),
					resource.TestCheckNoResourceAttr(sharedSegmentAddress, "split.method"),
					storedField(t, api, segmentPath, "isShared", true),
					storedField(t, api, segmentPath, "split.method", "proportional"),
				),
			},
			{
				Config: sharedSegmentConfig(api, "Kubernetes clusters", metricSplit),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(sharedSegmentAddress, plancheck.ResourceActionUpdate),
				}},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(sharedSegmentAddress, "split.is_measured_usage_only", "true"),
					resource.TestCheckResourceAttr(sharedSegmentAddress, "split.targets.0.match_values.#", "2"),
					resource.TestCheckNoResourceAttr(sharedSegmentAddress, "split.targets.1.match_values.#"),
					func(*terraform.State) error {
						update := api.LastRequest(http.MethodPatch, segmentPath+"/"+segmentOnlyID(t, api))
						split, _ := update.Body["split"].(map[string]any)
						targets, _ := split["targets"].([]any)
						if len(update.Body) != 2 || update.Body["name"] != "Kubernetes clusters" || len(targets) != 2 ||
							split["businessMetricId"] != splitMetric || split["labelColumn"] != "team" || split["isMeasuredUsageOnly"] != true {
							return fmt.Errorf("update body = %s, want the name and the whole split", update.Raw)
						}
						want := map[string]any{"segmentId": splitTargetA, "matchPattern": "^checkout-"}
						if fmt.Sprint(targets[1]) != fmt.Sprint(want) {
							return fmt.Errorf("second target = %v, want %v", targets[1], want)
						}
						return nil
					},
				),
			},
			{Config: sharedSegmentConfig(api, "Kubernetes clusters", metricSplit), PlanOnly: true},
			{
				Config: sharedSegmentConfig(api, "Kubernetes clusters", percentSplit),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(sharedSegmentAddress, "split.targets.0.percent", "33.33"),
					storedField(t, api, segmentPath, "split.businessMetricId", nil),
				),
			},
			{Config: sharedSegmentConfig(api, "Kubernetes clusters", percentSplit), PlanOnly: true},
			{
				Config: sharedSegmentConfig(api, "Kubernetes clusters", "  split = { method = \"proportional\" }\n"),
				Check:  storedField(t, api, segmentPath, "split.targets", []any{}),
			},
		},
	})
}

func TestSharedSegmentWithoutItsSplitIsProportional(t *testing.T) {
	t.Parallel()
	for name, split := range map[string]string{"even": evenSplit, "percent": percentSplit, "businessMetric": metricSplit} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			segmentFake(api)
			testRemoval(t, removal{
				with:    sharedSegmentConfig(api, "Clusters", split),
				without: sharedSegmentConfig(api, "Clusters", ""),
				reset:   storedField(t, api, segmentPath, "split.method", "proportional"),
			})
		})
	}
}

// The API trims a split's texts, and a split that says nothing of the measured usage divides the whole pool.
func TestSharedSegmentSplitKeepsItsConfiguredSpelling(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	segmentFake(api)
	config := sharedSegmentConfig(api, "Clusters", `  split = {
    method             = "businessMetric"
    business_metric_id = "`+splitMetric+`"
    label_column       = " team"
    join_keys          = [{ field = "tag", tag_key = "app ", label_column = " app" }]
    targets            = [{ segment_id = "`+splitTargetA+`", match_values = [" web", "api "] }]
  }
`)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(sharedSegmentAddress, "split.label_column", " team"),
					resource.TestCheckResourceAttr(sharedSegmentAddress, "split.is_measured_usage_only", "false"),
					resource.TestCheckTypeSetElemAttr(sharedSegmentAddress, "split.targets.0.match_values.*", " web"),
				),
			},
			{Config: config, PlanOnly: true},
		},
	})
}

// A split changed in Costnative is planned back, also where the configuration names none.
func TestSharedSegmentSplitChangedOutsideTerraformIsPlannedBack(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	segmentFake(api)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: sharedSegmentConfig(api, "Clusters", "")},
			{
				PreConfig: func() {
					api.Update(segmentPath, segmentOnlyID(t, api), func(obj map[string]any) {
						obj["split"] = storedSplit(map[string]any{
							"method": "even", "targets": []any{map[string]any{"segmentId": splitTargetA}, map[string]any{"segmentId": splitTargetB}},
						})
					})
				},
				Config: sharedSegmentConfig(api, "Clusters", ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(sharedSegmentAddress, plancheck.ResourceActionUpdate),
				}},
				Check: storedField(t, api, segmentPath, "split.method", "proportional"),
			},
		},
	})
}

func TestSharedSegmentIsImportedByItsIDAlone(t *testing.T) {
	t.Parallel()
	const id = "seg_0000000000000000000099"
	for name, c := range map[string]struct {
		split  map[string]any
		config string
	}{
		"proportional": {map[string]any{"method": "proportional"}, ""},
		"percent": {map[string]any{"method": "percent", "targets": []any{
			map[string]any{"segmentId": splitTargetA, "percent": 33.33}, map[string]any{"segmentId": splitTargetB, "percent": 66.67},
		}}, percentSplit},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			segmentFake(api)
			api.PutIn(segmentPath, testWorkspace, id, map[string]any{
				"name": "Clusters", "product": "", "costCenter": "", "isShared": true, "split": storedSplit(c.split),
				"anomalyChannelIds": []any{}, "createdAt": "2026-10-03T10:00:00Z",
			})
			testImport(t, imported{address: sharedSegmentAddress, config: sharedSegmentConfig(api, "Clusters", c.config), id: id})
		})
	}
}

func TestSharedSegmentRefusesAtPlanWhatTheAPIRefuses(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	segmentFake(api)
	split := func(body string) string {
		return sharedSegmentConfig(api, "Clusters", "  split = { "+body+" }\n")
	}
	const a, b = `segment_id = "` + splitTargetA + `"`, `segment_id = "` + splitTargetB + `"`
	const metric = `method = "businessMetric", business_metric_id = "` + splitMetric + `", label_column = "team", targets = [{ ` + a + ` }]`
	refusedAtPlan(t, api, map[string]refusedConfig{
		"an empty name":                    {sharedSegmentConfig(api, "", ""), "must be 1 to 200 characters"},
		"an unknown method":                {split(`method = "Even"`), "value must be one of"},
		"proportional with targets":        {split(`method = "proportional", targets = [{ ` + a + ` }]`), "Proportional split names no targets"},
		"even with one target":             {split(`method = "even", targets = [{ ` + a + ` }]`), "Even split needs two targets"},
		"even with a percent":              {split(`method = "even", targets = [{ ` + a + `, percent = 50 }, { ` + b + ` }]`), "Only a percent split takes percents"},
		"the same target twice":            {split(`method = "even", targets = [{ ` + a + ` }, { ` + a + ` }]`), "Split names a target twice"},
		"percent without targets":          {split(`method = "percent"`), "Percent split needs targets"},
		"percent without a percent":        {split(`method = "percent", targets = [{ ` + a + ` }]`), "Percent split target needs a percent"},
		"a percent with three decimals":    {split(`method = "percent", targets = [{ ` + a + `, percent = 99.999 }]`), "Invalid split percent"},
		"percents of 99.99":                {split(`method = "percent", targets = [{ ` + a + `, percent = 99.99 }]`), "Split percents do not sum to 100"},
		"metric without its metric":        {split(`method = "businessMetric", label_column = "team", targets = [{ ` + a + ` }]`), "Business metric split needs a metric"},
		"metric without its label column":  {split(`method = "businessMetric", business_metric_id = "` + splitMetric + `", targets = [{ ` + a + ` }]`), "Business metric split needs a label column"},
		"metric without targets":           {split(`method = "businessMetric", business_metric_id = "` + splitMetric + `", label_column = "team"`), "Business metric split needs targets"},
		"even with a metric":               {split(`method = "even", business_metric_id = "` + splitMetric + `", targets = [{ ` + a + ` }, { ` + b + ` }]`), "Only a business metric split goes by a metric"},
		"even with the measured usage":     {split(`method = "even", is_measured_usage_only = true, targets = [{ ` + a + ` }, { ` + b + ` }]`), "Only a business metric split goes by a metric"},
		"a label listed twice":             {split(`method = "businessMetric", business_metric_id = "` + splitMetric + `", label_column = "team", targets = [{ ` + a + `, match_values = [" checkout", "Checkout"] }]`), "Name each value once"},
		"even with a pattern":              {split(`method = "even", targets = [{ ` + a + `, match_pattern = "x" }, { ` + b + ` }]`), "Only a business metric split matches labels"},
		"a tag join without its key":       {split(metric + `, join_keys = [{ field = "tag", label_column = "app" }]`), "Tag join needs a tag key"},
		"a tag key on a cluster":           {split(metric + `, join_keys = [{ field = "cluster", tag_key = "app", label_column = "app" }]`), "Only a tag join names a tag key"},
		"a join on the split's own column": {split(metric + `, join_keys = [{ field = "cluster", label_column = "team" }]`), "Join key uses the split's label column"},
		"a column joined twice":            {split(metric + `, join_keys = [{ field = "cluster", label_column = "c" }, { field = "region", label_column = "c" }]`), "Label column joined twice"},
	})
}

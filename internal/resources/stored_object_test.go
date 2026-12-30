package resources_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// storedField checks what the one object the fake holds under path has at field, whose members are
// joined by dots, as in chart.type. Nil is a field that is null or missing.
func storedField(t *testing.T, api *fakeapi.Server, path, field string, want any) resource.TestCheckFunc {
	return func(*terraform.State) error {
		object, _ := api.Get(path, onlyID(t, api, path))
		var got any = object
		for _, member := range strings.Split(field, ".") {
			members, _ := got.(map[string]any)
			got = members[member]
		}
		if fmt.Sprint(got) != fmt.Sprint(want) {
			return fmt.Errorf("the API holds %s = %v, want %v", field, got, want)
		}
		return nil
	}
}

// refusedConfig is a configuration the provider refuses at plan, and what the error says.
type refusedConfig struct {
	config, want string
}

// refusedAtPlan expects each configuration refused before the provider writes anything.
func refusedAtPlan(t *testing.T, api *fakeapi.Server, refusals map[string]refusedConfig) {
	t.Helper()
	for name, refused := range refusals {
		t.Run(name, func(t *testing.T) {
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					Config: refused.config, PlanOnly: true, ExpectError: regexp.MustCompile(prose(refused.want)),
				}},
			})
		})
	}
	if got := writes(api); len(got) != 0 {
		t.Errorf("writes = %v, want none", got)
	}
}

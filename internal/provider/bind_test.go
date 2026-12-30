package provider

import (
	"reflect"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// apidiag.Resource stands between the framework and a resource, and the framework asks for a method by type, so
// one the binding does not pass on would stop working without a word.
func TestBindingKeepsWhatAResourceCanDo(t *testing.T) {
	// Passed on for every resource, since one that has nothing to check answers nothing.
	always := map[reflect.Type]bool{
		reflect.TypeFor[resource.ResourceWithValidateConfig]():   true,
		reflect.TypeFor[resource.ResourceWithConfigValidators](): true,
	}
	for _, newResource := range resourceTypes() {
		inner := newResource()
		bound := reflect.TypeOf(apidiag.Resource(inner))
		if bound == reflect.TypeOf(inner) {
			t.Errorf("%T is not bound", inner)
		}
		for _, optional := range []reflect.Type{
			reflect.TypeFor[resource.ResourceWithConfigure](), reflect.TypeFor[resource.ResourceWithModifyPlan](),
			reflect.TypeFor[resource.ResourceWithImportState](), reflect.TypeFor[resource.ResourceWithMoveState](),
			reflect.TypeFor[resource.ResourceWithUpgradeState](), reflect.TypeFor[resource.ResourceWithIdentity](),
			reflect.TypeFor[resource.ResourceWithUpgradeIdentity](),
			reflect.TypeFor[resource.ResourceWithValidateConfig](), reflect.TypeFor[resource.ResourceWithConfigValidators](),
		} {
			if has := reflect.TypeOf(inner).Implements(optional); bound.Implements(optional) != has && (has || !always[optional]) {
				t.Errorf("%T: %s is %t, and %t once bound", inner, optional.Name(), has, !has)
			}
		}
	}
	for _, newDataSource := range dataSourceTypes() {
		inner := newDataSource()
		bound := reflect.TypeOf(apidiag.DataSource(inner))
		if bound == reflect.TypeOf(inner) {
			t.Errorf("%T is not bound", inner)
		}
		for _, optional := range []reflect.Type{
			reflect.TypeFor[datasource.DataSourceWithConfigure](), reflect.TypeFor[datasource.DataSourceWithValidateConfig](),
			reflect.TypeFor[datasource.DataSourceWithConfigValidators](),
		} {
			if reflect.TypeOf(inner).Implements(optional) && !bound.Implements(optional) {
				t.Errorf("%T loses %s once bound", inner, optional.Name())
			}
		}
	}
}

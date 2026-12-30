package apidiag

// anywhere are the fields every resource and data source writes under another name, because Terraform keeps
// `provider` for itself in every block.
var anywhere = map[string]string{
	"provider":  "provider_key",
	"providers": "provider_keys",
}

// grants is an access rule's team or user, which the API nests and Terraform writes flat.
var grants = map[string][]string{
	"grants.principal":      {"grants"},
	"grants.principal.id":   {"grants.principal_id"},
	"grants.principal.type": {"grants.principal_type"},
}

// renames are, by resource, the fields the provider shapes in its own way: the API's path without indexes, and
// the arguments that may hold it. Where there are several, the one the configuration writes is meant. A path
// below a renamed one moves with it, and the empty argument is the resource itself. A name that differs only
// in case or underscores needs no entry.
var renames = map[string]map[string][]string{
	"costnative_business_metric_source": {
		// The provider sends the type by whether a connection is named.
		"type": {"connection_id"},
	},
	"costnative_connection": {
		"credentials": {"credentials", "secret_credentials"},
	},
	"costnative_cost_alert_access":  grants,
	"costnative_cost_report_access": grants,
	"costnative_dashboard_access":   grants,
	"costnative_folder_access":      grants,
	"costnative_cost_report": {
		"chartAxis":                           {"chart.axis"},
		"chartType":                           {"chart.type"},
		"chartValues":                         {"chart.values"},
		"settings":                            {""},
		"settings.changePointsIgnoreWeekends": {"change_points.ignore_weekends"},
		"settings.forecastByGroup":            {"forecast.by_group"},
		"settings.showChangePoints":           {"change_points"},
		"settings.showForecast":               {"forecast"},
	},
	"costnative_dashboard_widget": {
		"costReport.options": {"cost_report"},
	},
}

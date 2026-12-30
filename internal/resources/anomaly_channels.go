package resources

import (
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// channelIDPrefix is what the ID of a notification channel starts with.
const channelIDPrefix = "app_"

// maxAnomalyChannels is how many channels the API lets one owner name.
const maxAnomalyChannels = 20

// anomalyChannelIDsAttribute is the anomaly_channel_ids attribute of a segment or a team, whose
// description says whose anomalies the channels receive.
func anomalyChannelIDsAttribute(description string) schema.SetAttribute {
	return schema.SetAttribute{
		Optional:    true,
		ElementType: types.StringType,
		Description: description + " At most 20 channel IDs (app_...). Removing it clears them.",
		Validators: []validator.Set{
			// An empty set reads back as no channels, an unset attribute, which Terraform would take as
			// an inconsistent result: clearing them is removing the attribute.
			setvalidator.SizeBetween(1, maxAnomalyChannels),
			setvalidator.ValueStringsAre(validators.TokenPrefix(channelIDPrefix)),
		},
	}
}

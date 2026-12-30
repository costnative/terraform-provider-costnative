package resources

import (
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// storedPolicyWithoutAccounts is a policy whose rules apply to every account, which the API answers as null.
func storedPolicyWithoutAccounts() *costnative.TagPolicy {
	aws := costnative.ProviderKeyAWS
	return &costnative.TagPolicy{Rules: []costnative.TagPolicyRule{
		{Provider: &aws, RequiredTagKeys: []string{"team"}},
		{RequiredTagKeys: []string{"env"}},
	}}
}

func mapped(t *testing.T, policy *costnative.TagPolicy, model TagPolicyResourceModel) TagPolicyResourceModel {
	t.Helper()
	mapTagPolicyToModel("wsp_1", policy, &model)
	return model
}

// A policy without rules reads as the configuration says it, left out or empty, so neither plans a change
// that is not one.
func TestMapTagPolicyKeepsHowNoRulesWereConfigured(t *testing.T) {
	t.Parallel()
	if got := mapped(t, &costnative.TagPolicy{}, TagPolicyResourceModel{}); got.Rules != nil {
		t.Errorf("rules %v, want them left unset", got.Rules)
	}
	if got := mapped(t, &costnative.TagPolicy{}, TagPolicyResourceModel{Rules: []TagPolicyRuleModel{}}); got.Rules == nil {
		t.Error("rules unset, want the configured empty list")
	}
}

// An import has no configuration to keep, so a rule without accounts reads with account_ids unset,
// the way a configuration that leaves it out writes it.
func TestMapTagPolicyReadsNoAccountsAsUnsetOnImport(t *testing.T) {
	t.Parallel()
	model := mapped(t, storedPolicyWithoutAccounts(), TagPolicyResourceModel{ID: types.StringValue("wsp_1")})

	for i, rule := range model.Rules {
		if !rule.AccountIDs.IsNull() {
			t.Errorf("rule %d account_ids %v, want it unset", i, rule.AccountIDs)
		}
	}
	if model.WorkspaceID.ValueString() != "wsp_1" {
		t.Errorf("workspace_id %v, want the workspace imported", model.WorkspaceID)
	}
	if model.Rules[0].ProviderKey.ValueString() != "aws" || !model.Rules[1].ProviderKey.IsNull() {
		t.Errorf("providers %v and %v, want aws and unset", model.Rules[0].ProviderKey, model.Rules[1].ProviderKey)
	}
}

// Accounts added outside Terraform to a rule configured without any are drift, and show.
func TestMapTagPolicyShowsAccountsAddedOutsideTerraform(t *testing.T) {
	t.Parallel()
	policy := storedPolicyWithoutAccounts()
	policy.Rules[0].AccountIDs = []string{"123456789012"}
	model := mapped(t, policy, TagPolicyResourceModel{
		Rules: []TagPolicyRuleModel{{AccountIDs: types.SetNull(types.StringType)}},
	})

	if got := model.Rules[0].AccountIDs.Elements(); len(got) != 1 || !got[0].Equal(types.StringValue("123456789012")) {
		t.Errorf("rule 0 account_ids %v, want the stored account", got)
	}
}

// A rule without allowed values reads with the attribute unset, and a restricted key whose values the
// token may not read keeps its key with a null set, so the plan still shows the policy names it.
func TestMapTagPolicyReadsAllowedValuesByKey(t *testing.T) {
	t.Parallel()
	policy := storedPolicyWithoutAccounts()
	policy.Rules[1].AllowedTagValues = []costnative.TagPolicyAllowedValues{
		{TagKey: "env", Values: []string{"prod", "staging"}},
		{TagKey: "customer"},
	}
	model := mapped(t, policy, TagPolicyResourceModel{})

	if !model.Rules[0].AllowedTagValues.IsNull() {
		t.Errorf("rule 0 allowed_tag_values %v, want it unset", model.Rules[0].AllowedTagValues)
	}
	got := model.Rules[1].AllowedTagValues.Elements()
	if len(got) != 2 || !got["env"].Equal(setOfStrings([]string{"staging", "prod"})) || !got["customer"].IsNull() {
		t.Errorf("rule 1 allowed_tag_values %v, want env's two values and customer null", got)
	}
}

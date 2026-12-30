# The values an account in Azure trusts, so its connection signs in without a secret and none
# reaches Terraform state. Add the trust in Entra ID with these values first, because the
# connection is checked when it is created.
resource "costnative_provider_trust_identity" "azure" {
  provider_key = "azure"
}

resource "costnative_connection" "azure" {
  provider_key          = costnative_provider_trust_identity.azure.provider_key
  name                  = "Azure"
  authentication_method = "federated"
  credentials = {
    tenant_id = "00000000-0000-0000-0000-000000000000"
    client_id = "11111111-1111-1111-1111-111111111111"
  }
}

output "trusted_subject" {
  value = costnative_provider_trust_identity.azure.subject
}

# The service account Costnative operates for your organization in Google Cloud. Grant it BigQuery Data
# Viewer on your billing export's dataset, then connect the billing account with a costnative_connection.
# The full chain, with the grant, is in the README of the costnative/cost-access/google module.
resource "costnative_provider_trust_identity" "gcp" {
  provider_key = "gcp"
}

output "costnative_service_account_email" {
  value = costnative_provider_trust_identity.gcp.service_account_email
}

# Allow this one in a domain-restricted sharing policy, when your organization has one.
output "costnative_google_organization_id" {
  value = costnative_provider_trust_identity.gcp.google_organization_id
}

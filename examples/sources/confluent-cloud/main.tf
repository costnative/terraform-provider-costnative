# Confluent Cloud: a service account holding the BillingAdmin role on the organization, a Cloud API
# key it owns, and the connection.
# BillingAdmin is the only role that reads costs, and it can also change the organization's payment
# details and promotion codes: the service account holds no other role, and the key serves Costnative alone.
# Written against the confluentinc/confluent provider 2.96, its documentation read on 2026-11-27.
# The vendor credential and the connection's credentials land in Terraform state: keep state in an
# encrypted backend with restricted access.
# Creating the connection needs the Owner or Integration owner organization role in Costnative.
terraform {
  required_providers {
    costnative = {
      source  = "costnative/costnative"
      version = "~> 0.1.0"
    }
    confluent = {
      source  = "confluentinc/confluent"
      version = "~> 2.96"
    }
  }
}

variable "workspace_id" {
  type        = string
  description = "The Costnative workspace that shows the cost, such as wsp_0000000000000000000001."
}

data "confluent_organization" "this" {}

resource "confluent_service_account" "costnative" {
  display_name = "costnative"
  description  = "Reads the organization's costs for Costnative"
}

resource "confluent_role_binding" "costnative" {
  principal   = "User:${confluent_service_account.costnative.id}"
  role_name   = "BillingAdmin"
  crn_pattern = data.confluent_organization.this.resource_name
}

# A Cloud API key, for Cloud resource management: it has no managed_resource, as a cluster key would.
resource "confluent_api_key" "costnative" {
  display_name = "costnative"
  description  = "Read by Costnative for the organization's costs"
  owner {
    id          = confluent_service_account.costnative.id
    api_version = confluent_service_account.costnative.api_version
    kind        = confluent_service_account.costnative.kind
  }

  depends_on = [confluent_role_binding.costnative]
}

resource "costnative_connection" "confluent" {
  provider_key = "confluent"
  name         = "Confluent Cloud"
  credentials = {
    key_id = confluent_api_key.costnative.id
  }
  secret_credentials = {
    key_secret = confluent_api_key.costnative.secret
  }
}

resource "costnative_workspace_connection" "confluent" {
  workspace_id  = var.workspace_id
  connection_id = costnative_connection.confluent.id
}

# Cloudflare: an account API token holding only Billing Read on the one account, and the connection.
# Written against the cloudflare/cloudflare provider 5.29, its documentation read on 2026-11-27.
# The vendor credential and the connection's credentials land in Terraform state: keep state in an
# encrypted backend with restricted access.
# Creating the connection needs the Owner or Integration owner organization role in Costnative.
terraform {
  required_providers {
    costnative = {
      source  = "costnative/costnative"
      version = "~> 0.1.0"
    }
    cloudflare = {
      source  = "cloudflare/cloudflare"
      version = "~> 5.29"
    }
  }
}

variable "workspace_id" {
  type        = string
  description = "The Costnative workspace that shows the cost, such as wsp_0000000000000000000001."
}

variable "account_id" {
  type        = string
  description = "The account ID: 32 characters of digits and the letters a to f."
}

data "cloudflare_account_api_token_permission_groups_list" "billing_read" {
  account_id = var.account_id
  name       = "Billing%20Read"
  scope      = "com.cloudflare.api.account"
}

resource "cloudflare_account_token" "costnative" {
  account_id = var.account_id
  name       = "Costnative"
  policies = [{
    effect            = "allow"
    permission_groups = [{ id = one(data.cloudflare_account_api_token_permission_groups_list.billing_read.result).id }]
    resources = jsonencode({
      "com.cloudflare.api.account.${var.account_id}" = "*"
    })
  }]
}

resource "costnative_connection" "cloudflare" {
  provider_key = "cloudflare"
  name         = "Cloudflare"
  credentials = {
    organization_id = var.account_id
  }
  secret_credentials = {
    access_token = cloudflare_account_token.costnative.value
  }
}

resource "costnative_workspace_connection" "cloudflare" {
  workspace_id  = var.workspace_id
  connection_id = costnative_connection.cloudflare.id
}

# Datadog: a role holding only usage_read and billing_read, a service account with that role, an
# application key of it scoped to the same two permissions, an API key, and the connection.
# Written against the DataDog/datadog provider 4.32, its documentation read on 2026-11-27.
# The vendor credential and the connection's credentials land in Terraform state: keep state in an
# encrypted backend with restricted access.
# Creating the connection needs the Owner or Integration owner organization role in Costnative.
terraform {
  required_providers {
    costnative = {
      source  = "costnative/costnative"
      version = "~> 0.1.0"
    }
    datadog = {
      source  = "DataDog/datadog"
      version = "~> 4.32"
    }
  }
}

variable "workspace_id" {
  type        = string
  description = "The Costnative workspace that shows the cost, such as wsp_0000000000000000000001."
}

variable "site" {
  type        = string
  description = "The site you sign in at, without app., such as datadoghq.eu."
}

variable "service_account_email" {
  type        = string
  description = "The email address of the service account Costnative's keys belong to."
}

provider "datadog" {
  api_url = "https://api.${var.site}/"
}

data "datadog_permissions" "all" {}

resource "datadog_role" "costnative" {
  name = "Costnative cost read"
  permission {
    id = data.datadog_permissions.all.permissions.usage_read
  }
  permission {
    id = data.datadog_permissions.all.permissions.billing_read
  }
}

resource "datadog_service_account" "costnative" {
  email = var.service_account_email
  name  = "Costnative"
  roles = [datadog_role.costnative.id]
}

# Without scopes an application key may do whatever its owner may.
resource "datadog_service_account_application_key" "costnative" {
  service_account_id = datadog_service_account.costnative.id
  name               = "Costnative"
  scopes             = ["usage_read", "billing_read"]
}

resource "datadog_api_key" "costnative" {
  name = "Costnative"
}

resource "costnative_connection" "datadog" {
  provider_key = "datadog"
  name         = "Datadog"
  credentials = {
    site = var.site
  }
  secret_credentials = {
    api_key = datadog_api_key.costnative.key
    app_key = datadog_service_account_application_key.costnative.key
  }
}

resource "costnative_workspace_connection" "datadog" {
  workspace_id  = var.workspace_id
  connection_id = costnative_connection.datadog.id
}

# Databricks: a service principal with the Databricks SQL access entitlement alone, an OAuth secret
# of it for 365 days, a serverless 2X-Small SQL warehouse it can use, read on the system billing
# tables, and the connection. Apply it as a user holding the account admin and metastore admin roles.
# The provider cannot give the secret the sql scope; the principal's entitlement and grants still
# hold it to the warehouse and the billing tables.
# Written against the databricks/databricks provider 1.145, its documentation read on 2026-11-27.
# The vendor credential and the connection's credentials land in Terraform state: keep state in an
# encrypted backend with restricted access.
# Creating the connection needs the Owner or Integration owner organization role in Costnative.
terraform {
  required_providers {
    costnative = {
      source  = "costnative/costnative"
      version = "~> 0.1.0"
    }
    databricks = {
      source  = "databricks/databricks"
      version = "~> 1.145"
    }
  }
}

variable "workspace_id" {
  type        = string
  description = "The Costnative workspace that shows the cost, such as wsp_0000000000000000000001."
}

variable "workspace_url" {
  type        = string
  description = "The workspace's address, such as https://<workspace>.cloud.databricks.com."
}

provider "databricks" {
  host = var.workspace_url
}

resource "databricks_service_principal" "costnative" {
  display_name          = "Costnative"
  databricks_sql_access = true
}

# The secret stops working after a year: replace it before then.
resource "databricks_service_principal_secret" "costnative" {
  service_principal_id = databricks_service_principal.costnative.id
  lifetime             = "31536000s"
}

resource "databricks_sql_endpoint" "costnative" {
  name                      = "Costnative"
  cluster_size              = "2X-Small"
  max_num_clusters          = 1
  auto_stop_mins            = 1
  enable_serverless_compute = true
}

resource "databricks_permissions" "warehouse" {
  sql_endpoint_id = databricks_sql_endpoint.costnative.id
  access_control {
    service_principal_name = databricks_service_principal.costnative.application_id
    permission_level       = "CAN_USE"
  }
}

# databricks_grant changes only this principal's grants, where databricks_grants would replace
# everyone's on the system catalog.
resource "databricks_grant" "system" {
  catalog    = "system"
  principal  = databricks_service_principal.costnative.application_id
  privileges = ["USE_CATALOG"]
}

resource "databricks_grant" "billing" {
  schema     = "system.billing"
  principal  = databricks_service_principal.costnative.application_id
  privileges = ["USE_SCHEMA", "SELECT"]
}

resource "costnative_connection" "databricks" {
  provider_key = "databricks"
  name         = "Databricks"
  credentials = {
    workspace_url = var.workspace_url
    warehouse_id  = databricks_sql_endpoint.costnative.id
    client_id     = databricks_service_principal.costnative.application_id
  }
  secret_credentials = {
    client_secret = databricks_service_principal_secret.costnative.secret
  }

  depends_on = [databricks_permissions.warehouse, databricks_grant.system, databricks_grant.billing]
}

resource "costnative_workspace_connection" "databricks" {
  workspace_id  = var.workspace_id
  connection_id = costnative_connection.databricks.id
}

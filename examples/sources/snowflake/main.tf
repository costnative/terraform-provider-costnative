# Snowflake: a role, an X-Small warehouse under a monthly resource monitor of 20 credits, the key-pair
# service user COSTNATIVE, the organization's billing and usage viewer application roles, and the
# connection. Apply it in the organization account, as a user holding the ACCOUNTADMIN and
# GLOBALORGADMIN roles.
# Written against the snowflakedb/snowflake provider 2.24, its documentation read on 2026-11-27.
# The vendor credential and the connection's credentials land in Terraform state: keep state in an
# encrypted backend with restricted access.
# Creating the connection needs the Owner or Integration owner organization role in Costnative.
terraform {
  required_providers {
    costnative = {
      source  = "costnative/costnative"
      version = "~> 0.1.0"
    }
    snowflake = {
      source  = "snowflakedb/snowflake"
      version = "~> 2.24"
    }
    tls = {
      source  = "hashicorp/tls"
      version = "~> 4.4"
    }
  }
}

variable "workspace_id" {
  type        = string
  description = "The Costnative workspace that shows the cost, such as wsp_0000000000000000000001."
}

variable "organization_name" {
  type        = string
  description = "Your Snowflake organization's name."
}

variable "account_name" {
  type        = string
  description = "The organization account's name."
}

provider "snowflake" {
  organization_name = var.organization_name
  account_name      = var.account_name
  role              = "ACCOUNTADMIN"
}

provider "snowflake" {
  alias             = "globalorgadmin"
  organization_name = var.organization_name
  account_name      = var.account_name
  role              = "GLOBALORGADMIN"
}

# Costnative needs the private key unencrypted, because it signs a token with it on every sync.
resource "tls_private_key" "costnative" {
  algorithm = "RSA"
  rsa_bits  = 2048
}

locals {
  public_key_lines = split("\n", trimspace(tls_private_key.costnative.public_key_pem))
  # Snowflake takes the public key on one line, without its first and last lines.
  public_key = join("", slice(local.public_key_lines, 1, length(local.public_key_lines) - 1))
}

resource "snowflake_account_role" "costnative" {
  name = "COSTNATIVE_BILLING"
}

# Snowflake resets a monitor's quota monthly unless told otherwise.
resource "snowflake_resource_monitor" "costnative" {
  name            = "COSTNATIVE_MONITOR"
  credit_quota    = 20
  suspend_trigger = 100
}

resource "snowflake_warehouse" "costnative" {
  name                = "COSTNATIVE_WH"
  warehouse_size      = "XSMALL"
  auto_suspend        = 60
  auto_resume         = "true"
  initially_suspended = true
  resource_monitor    = snowflake_resource_monitor.costnative.fully_qualified_name
}

resource "snowflake_grant_privileges_to_account_role" "warehouse" {
  account_role_name = snowflake_account_role.costnative.name
  privileges        = ["USAGE"]
  on_account_object {
    object_type = "WAREHOUSE"
    object_name = snowflake_warehouse.costnative.name
  }
}

resource "snowflake_service_user" "costnative" {
  name              = "COSTNATIVE"
  default_role      = snowflake_account_role.costnative.name
  default_warehouse = snowflake_warehouse.costnative.name
  rsa_public_key    = local.public_key
}

resource "snowflake_grant_account_role" "user" {
  role_name = snowflake_account_role.costnative.name
  user_name = snowflake_service_user.costnative.name
}

# These application roles exist only where Snowflake's premium views are enabled, by default not in a
# trial or an organization without a capacity contract. There, grant the database roles
# "SNOWFLAKE"."ORGANIZATION_BILLING_VIEWER" and "SNOWFLAKE"."ORGANIZATION_USAGE_VIEWER" with
# snowflake_grant_database_role instead, still as GLOBALORGADMIN. In an account with ORGADMIN enabled
# instead of an organization account, grant the same database roles as ACCOUNTADMIN.
resource "snowflake_grant_application_role" "billing" {
  provider                 = snowflake.globalorgadmin
  application_role_name    = "\"SNOWFLAKE\".\"ORGANIZATION_BILLING_VIEWER\""
  parent_account_role_name = snowflake_account_role.costnative.name
}

# Reads WAREHOUSE_METERING_HISTORY, so Costnative shows warehouse cost per warehouse. Without it the
# connection still works, and each day's warehouse cost stays one line per account.
resource "snowflake_grant_application_role" "usage" {
  provider                 = snowflake.globalorgadmin
  application_role_name    = "\"SNOWFLAKE\".\"ORGANIZATION_USAGE_VIEWER\""
  parent_account_role_name = snowflake_account_role.costnative.name
}

resource "costnative_connection" "snowflake" {
  provider_key = "snowflake"
  name         = "Snowflake"
  credentials = {
    account  = "${var.organization_name}-${var.account_name}"
    username = snowflake_service_user.costnative.name
  }
  secret_credentials = {
    private_key = tls_private_key.costnative.private_key_pem_pkcs8
  }

  depends_on = [
    snowflake_grant_account_role.user,
    snowflake_grant_application_role.billing,
    snowflake_grant_application_role.usage,
    snowflake_grant_privileges_to_account_role.warehouse,
  ]
}

resource "costnative_workspace_connection" "snowflake" {
  workspace_id  = var.workspace_id
  connection_id = costnative_connection.snowflake.id
}

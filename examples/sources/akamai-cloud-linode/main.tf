# Akamai Cloud (Linode): a personal access token with Account Read Only and no other scope, and the
# connection. The token belongs to the user Terraform signs in as, who must be able to read the
# account's billing.
# Written against the linode/linode provider 4.10, its documentation read on 2026-11-27.
# The vendor credential and the connection's credentials land in Terraform state: keep state in an
# encrypted backend with restricted access.
# Creating the connection needs the Owner or Integration owner organization role in Costnative.
terraform {
  required_providers {
    costnative = {
      source  = "costnative/costnative"
      version = "~> 0.1.0"
    }
    linode = {
      source  = "linode/linode"
      version = "~> 4.10"
    }
  }
}

variable "workspace_id" {
  type        = string
  description = "The Costnative workspace that shows the cost, such as wsp_0000000000000000000001."
}

variable "token_expiry" {
  type        = string
  description = "When the token stops working, in RFC 3339, such as 2027-12-31T00:00:00Z: replace it before then."
}

resource "linode_token" "costnative" {
  label  = "Costnative"
  scopes = "account:read_only"
  expiry = var.token_expiry
}

resource "costnative_connection" "linode" {
  provider_key = "linode"
  name         = "Akamai Cloud (Linode)"
  secret_credentials = {
    access_token = linode_token.costnative.token
  }
}

resource "costnative_workspace_connection" "linode" {
  workspace_id  = var.workspace_id
  connection_id = costnative_connection.linode.id
}

# Scaleway: an IAM application, a policy giving it only the BillingReadOnly permission set on the
# organization, an API key it bears, and the connection.
# Written against the scaleway/scaleway provider 2.93, its documentation read on 2026-11-27.
# The vendor credential and the connection's credentials land in Terraform state: keep state in an
# encrypted backend with restricted access.
# Creating the connection needs the Owner or Integration owner organization role in Costnative.
terraform {
  required_providers {
    costnative = {
      source  = "costnative/costnative"
      version = "~> 0.1.0"
    }
    scaleway = {
      source  = "scaleway/scaleway"
      version = "~> 2.93"
    }
  }
}

variable "workspace_id" {
  type        = string
  description = "The Costnative workspace that shows the cost, such as wsp_0000000000000000000001."
}

variable "organization_id" {
  type        = string
  description = "Your Scaleway organization's ID."
}

variable "key_expires_at" {
  type        = string
  default     = null
  description = "When the API key expires, in RFC 3339, if your organization requires one: a key that expires stops the connection."
}

resource "scaleway_iam_application" "costnative" {
  name            = "Costnative"
  organization_id = var.organization_id
}

resource "scaleway_iam_policy" "costnative" {
  name            = "Costnative billing read"
  organization_id = var.organization_id
  application_id  = scaleway_iam_application.costnative.id
  rule {
    organization_id      = var.organization_id
    permission_set_names = ["BillingReadOnly"]
  }
}

resource "scaleway_iam_api_key" "costnative" {
  application_id = scaleway_iam_application.costnative.id
  description    = "Costnative"
  expires_at     = var.key_expires_at
}

resource "costnative_connection" "scaleway" {
  provider_key = "scaleway"
  name         = "Scaleway"
  credentials = {
    organization_id = var.organization_id
  }
  secret_credentials = {
    secret_key = scaleway_iam_api_key.costnative.secret_key
  }

  depends_on = [scaleway_iam_policy.costnative]
}

resource "costnative_workspace_connection" "scaleway" {
  workspace_id  = var.workspace_id
  connection_id = costnative_connection.scaleway.id
}

# MongoDB Atlas: a service account holding only the Organization Billing Viewer role, its secret,
# and the connection.
# Written against the mongodb/mongodbatlas provider 2.22, its documentation read on 2026-11-27.
# The vendor credential and the connection's credentials land in Terraform state: keep state in an
# encrypted backend with restricted access.
# Creating the connection needs the Owner or Integration owner organization role in Costnative.
terraform {
  required_providers {
    costnative = {
      source  = "costnative/costnative"
      version = "~> 0.1.0"
    }
    mongodbatlas = {
      source  = "mongodb/mongodbatlas"
      version = "~> 2.22"
    }
  }
}

variable "workspace_id" {
  type        = string
  description = "The Costnative workspace that shows the cost, such as wsp_0000000000000000000001."
}

variable "organization_id" {
  type        = string
  description = "Your Atlas organization's ID: 24 lowercase hexadecimal digits."
}

variable "secret_expires_after_hours" {
  type        = number
  default     = 8760
  description = "Hours until the secret stops working, within your organization's limits: replace it before then."
}

resource "mongodbatlas_service_account" "costnative" {
  org_id                 = var.organization_id
  name                   = "Costnative"
  description            = "Reads the organization's invoices for Costnative"
  roles                  = ["ORG_BILLING_READ_ONLY"]
  without_initial_secret = true
}

resource "mongodbatlas_service_account_secret" "costnative" {
  org_id                     = var.organization_id
  client_id                  = mongodbatlas_service_account.costnative.client_id
  secret_expires_after_hours = var.secret_expires_after_hours
}

resource "costnative_connection" "mongodb_atlas" {
  provider_key = "mongoDbAtlas"
  name         = "MongoDB Atlas"
  credentials = {
    client_id       = mongodbatlas_service_account.costnative.client_id
    organization_id = var.organization_id
  }
  secret_credentials = {
    client_secret = mongodbatlas_service_account_secret.costnative.secret
  }
}

resource "costnative_workspace_connection" "mongodb_atlas" {
  workspace_id  = var.workspace_id
  connection_id = costnative_connection.mongodb_atlas.id
}

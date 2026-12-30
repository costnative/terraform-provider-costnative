variable "azure_tenant_id" {
  type = string
}

variable "azure_client_id" {
  type = string
}

variable "azure_client_secret" {
  type      = string
  sensitive = true
}

# The role must trust the principal_arn of data.costnative_provider_trust_identity for aws, with its external_id.
# Costnative adds the external ID itself, so the credentials carry only the role.
resource "costnative_connection" "aws_main" {
  provider_key = "aws"
  name         = "AWS Production"
  credentials = {
    role_arn = "arn:aws:iam::123456789012:role/CostnativeBillingRole"
  }
  settings = {
    export_bucket        = "acme-costnative-export"
    export_bucket_region = "us-east-1"
  }
}

# Plans show credentials and hide secret_credentials.
resource "costnative_connection" "azure" {
  provider_key = "azure"
  name         = "Azure Production"
  credentials = {
    tenant_id = var.azure_tenant_id
    client_id = var.azure_client_id
  }
  secret_credentials = {
    client_secret = var.azure_client_secret
  }
}

# A provider of your own takes the cost files you upload. column_mapping reads a CSV that is not in the FOCUS layout.
resource "costnative_connection" "hosting" {
  provider_key = "custom"
  name         = "Hosting invoices"
  custom_provider = {
    upload_format = "mappedCsv"
    column_mapping = {
      columns = {
        ChargePeriodStart = "Date"
        ServiceName       = "Product"
        BilledCost        = "Net amount"
      }
      values = {
        BillingCurrency = "EUR"
        ChargeCategory  = "Usage"
      }
      delimiter = ";"
    }
  }
}

resource "costnative_workspace" "payments" {
  name     = "Payments"
  currency = "USD"
}

resource "costnative_connection" "aws_payer" {
  provider_key = "aws"
  name         = "AWS Organization"
  credentials = {
    role_arn = "arn:aws:iam::123456789012:role/CostnativeBillingRole"
  }
  settings = {
    export_bucket        = "acme-costnative-export"
    export_bucket_region = "us-east-1"
  }
}

# The payments workspace reads only the payments team's member accounts of the organization.
# Other workspaces can enable the same connection for their own accounts.
resource "costnative_workspace_connection" "payments_aws" {
  workspace_id  = costnative_workspace.payments.id
  connection_id = costnative_connection.aws_payer.id
  account_ids   = ["210987654321", "345678901234"]
}

# Without account_ids the workspace reads the whole connection, including accounts discovered later.
resource "costnative_workspace_connection" "finance_aws" {
  workspace_id  = "wsp_0000000000000000000002"
  connection_id = costnative_connection.aws_payer.id
}

# Ten percent off every AWS connection, which a reseller grants outside the AWS bill.
resource "costnative_cost_adjustment" "reseller" {
  name         = "Reseller discount"
  percent      = -10
  priority     = 20
  start_date   = "2026-07-01"
  provider_key = "aws"
}

resource "costnative_connection" "production" {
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

# Eight percent of support on one connection's EC2, through the contract's last day. Its lower priority
# is tried first, so that EC2 cost takes this adjustment and not the reseller's.
resource "costnative_cost_adjustment" "support" {
  name          = "Managed support"
  percent       = 8
  priority      = 10
  start_date    = "2026-01-01"
  end_date      = "2026-12-31"
  connection_id = costnative_connection.production.id
  service_names = ["Amazon Elastic Compute Cloud"]
}

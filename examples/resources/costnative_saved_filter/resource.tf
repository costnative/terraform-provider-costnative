# A saved filter written as CQL text. The API stores and returns it as its JSON document; the
# configured text stays in state while it means the stored filter.
resource "costnative_saved_filter" "production" {
  name   = "Production Only"
  filter = "tags->>'Environment' = 'production'"
}

# AWS compute filter, written as the JSON document
resource "costnative_saved_filter" "aws_compute" {
  name = "AWS Compute"
  filter = jsonencode([
    { field = "provider", operator = "in", values = ["aws"] },
    { field = "serviceName", operator = "in", values = ["Amazon Elastic Compute Cloud"] },
  ])
}

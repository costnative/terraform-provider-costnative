# What an AWS role must trust before Costnative can connect it. Pass both values to the
# costnative/cost-access/aws module's trusted_principal_arn and external_id inputs.
data "costnative_provider_trust_identity" "aws" {
  provider_key = "aws"
}

output "principal_arn" {
  value = data.costnative_provider_trust_identity.aws.principal_arn
}

output "external_id" {
  value = data.costnative_provider_trust_identity.aws.external_id
}

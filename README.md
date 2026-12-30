# Costnative Terraform Provider

Terraform provider for managing Costnative cloud cost management resources.

Guide: <https://docs.costnative.com/developers/terraform>.

## Requirements

- [Terraform](https://developer.hashicorp.com/terraform/downloads) >= 1.0
- [Go](https://golang.org/doc/install) >= 1.26 (for building)

## Install

### From Terraform Registry (recommended)

```hcl
terraform {
  required_providers {
    costnative = {
      source  = "costnative/costnative"
      version = "~> 0.1.0"
    }
  }
}
```

Every release raises only the last number of the version, so `~> 0.1.0`, as the `version` line above
has it, takes each new one, and a release only adds to what a configuration can say. The
[release notes](https://github.com/costnative/terraform-provider-costnative/releases) say what a
release changes.

### Verifying a release

Terraform checks each provider zip against the release's GPG-signed `SHA256SUMS`. Each release also
carries a build provenance attestation, which shows that its zips, its `SHA256SUMS` and the SPDX SBOM
beside each zip (`<zip>.sbom.json`) were built from the tagged source by this repository's release
workflow.

```bash
gh attestation verify terraform-provider-costnative_<version>_<os>_<arch>.zip --repo costnative/terraform-provider-costnative
```

### Local Development

```bash
make install
```

This builds the provider into the directory `go env GOBIN` prints, or `bin` under `go env GOPATH` when
that is empty. To have Terraform use it instead of a release, name the directory in `~/.terraformrc`, or in
`%APPDATA%\terraform.rc` on Windows:

```text
provider_installation {
  dev_overrides {
    "costnative/costnative" = "/home/you/go/bin"
  }
  direct {}
}
```

Then run `terraform plan` without `terraform init` in a configuration that uses only this provider. Terraform
warns that the override is in effect.

## Quick start

Create an API token in Costnative under **Settings**, **API tokens**. Then put this beside the block above, which
reads and changes nothing:

```hcl
data "costnative_workspaces" "all" {}

output "workspaces" {
  value = { for workspace in data.costnative_workspaces.all.workspaces : workspace.id => workspace.name }
}
```

```bash
export COSTNATIVE_TERRAFORM_TOKEN=<token>
terraform init
terraform plan
```

The plan shows the ID and the name of each workspace the token reads.

## Names

A name comes from the operation's address in the [API reference](https://docs.costnative.com/api), so one you
know gives you the others. `GET /v1/costs/summary`, the operation `GetCostSummary`, is:

- Go: `client.GetCostSummary`, the operation itself
- Python, TypeScript: `client.costs.get_summary`, `client.costs.getSummary`, the address's first word, then the rest
- MCP tool: `get_cost_summary`, the operation in snake case
- Command: `costnative cost get-summary`, the Python name in the singular, with hyphens
- Terraform: `costnative_cost_summary`, the operation without its verb

`GET /v1/costs`, the cost by service, region or tag, is `QueryCosts`: `costs.query`, `query_costs`, `cost query`,
`costnative_costs`.

A resource takes the name of the operation that makes or sets its object, and a data source that of the one it
reads with.

## Configuration

```hcl
provider "costnative" {
  api_token    = var.costnative_api_token     # or COSTNATIVE_TERRAFORM_TOKEN
  workspace_id = "wsp_0000000000000000000001" # optional default workspace, or COSTNATIVE_WORKSPACE_ID
  base_url     = "https://api.costnative.com" # optional, or COSTNATIVE_BASE_URL
  timeout      = 30                           # optional, seconds for each request
}
```

### Environment Variables

| Variable | Description |
|----------|-------------|
| `COSTNATIVE_TERRAFORM_TOKEN` | API token: an organization token (`cf_org_`), or a workspace token (`cf_ws_`) whose list data sources return its workspace alone; organization-level resources need an organization token |
| `COSTNATIVE_WORKSPACE_ID` | Default workspace ID for workspace-scoped resources |
| `COSTNATIVE_BASE_URL` | API base URL override |

## Resources and data sources

The [provider's documentation in the Terraform Registry](https://registry.terraform.io/providers/costnative/costnative/latest/docs)
lists every resource and data source, each with its arguments, an example and the capabilities its
API token needs.

## Example Usage

### Basic Workspace Setup

```hcl
resource "costnative_workspace" "production" {
  name     = "Production"
  currency = "EUR"
}

data "costnative_provider_trust_identity" "this" {
  provider_key = "aws"
}

module "costnative_aws" {
  source  = "costnative/cost-access/aws"
  version = "~> 0.1.0"

  trusted_principal_arn = data.costnative_provider_trust_identity.this.principal_arn
  external_id           = data.costnative_provider_trust_identity.this.external_id
}

resource "costnative_connection" "aws" {
  provider_key = "aws"
  name         = "Production AWS"
  credentials  = module.costnative_aws.credentials
  settings     = module.costnative_aws.settings
}
```

### Budget with Alerts

```hcl
resource "costnative_budget" "monthly" {
  workspace_id  = costnative_workspace.production.id
  name          = "Monthly Budget"
  amount        = "10000"
  currency      = "EUR"
  start_date    = "2026-12-01" # the first of a month, for calendar months
  interval_unit = "month"

  alerts = [
    { threshold_percent = 80 },
    { threshold_percent = 100 },
  ]
}
```

### Cost Data Query

```hcl
data "costnative_costs" "september" {
  start_date = "2026-09-01"
  end_date   = "2026-09-30"
  group_by   = [{ dimension = "serviceName" }, { dimension = "tag", key = "team" }]
  limit      = 5000
}

output "daily_by_service" {
  value = data.costnative_costs.september.costs
}
```

## Development

```bash
# Build
make build

# Run tests
make test

# Run acceptance tests (requires COSTNATIVE_TERRAFORM_TOKEN)
make testacc

# Regenerate docs/ from the schema and examples/ (requires terraform on PATH)
make docs

# Lint
make lint
```

## Versions

Versions are `v0.1.N`, and every release raises only the last number. A release adds resources, data
sources and attributes, and does not rename or remove one, so a configuration that works today keeps
working after an update. The [release notes](https://github.com/costnative/terraform-provider-costnative/releases) say what each adds.

## Support

Questions, bugs, ideas and vulnerabilities all go to <https://costnative.com/contact>. Name the version you
use and the message you saw, and leave out tokens. [SECURITY.md](https://github.com/costnative/terraform-provider-costnative/blob/main/SECURITY.md)
says what else a vulnerability report needs.

## Documentation for AI agents

The documentation is Markdown too. The guide to this package is
<https://docs.costnative.com/developers/terraform.md>, and <https://docs.costnative.com/llms.txt> is where an
agent starts. Every guide is Markdown at its address with `.md` at the end, and
<https://docs.costnative.com/llms-full.txt> holds them all in one file to search. It holds the page of
each resource and data source of this provider too.

## License

Apache-2.0, see [LICENSE](LICENSE).

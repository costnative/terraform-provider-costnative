terraform {
  required_providers {
    costnative = {
      source  = "costnative/costnative"
      version = "~> 0.1.0"
    }
  }
}

provider "costnative" {
  # api_token    = var.costnative_api_token          # Or set COSTNATIVE_TERRAFORM_TOKEN
  # workspace_id = "wsp_0000000000000000000001"      # Or set COSTNATIVE_WORKSPACE_ID
}

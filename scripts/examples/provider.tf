terraform {
  required_providers {
    hetrixtools = {
      source = "registry.terraform.io/abtme/hetrixtools"
    }
  }
}

# Token from the HETRIXTOOLS_API_TOKEN environment variable.
provider "hetrixtools" {}

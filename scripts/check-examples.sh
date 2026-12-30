#!/usr/bin/env bash
# Validate every documented example against the provider's own schema.
#
# The examples are what the Terraform Registry shows on each resource and data-source page, so a
# stale one is a published instruction that does not work. They drift silently: nothing in a Go
# build or test reads them, and `make docs` copies whatever it finds into docs/ without judgement.
# Every example here once used block syntax for attributes the schema had already moved to lists.
set -euo pipefail

PROVIDER_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

command -v terraform >/dev/null || { echo 'terraform is required to validate the examples' >&2; exit 1; }

# Every go command here reads this module, whatever directory the caller ran the script from.
cd "$PROVIDER_ROOT"

# The local build is mirrored at the version examples/provider/provider.tf's constraint names, read
# from it: a release preparation moves the constraint, and a mirror left behind sends Terraform to the
# registry for a version that is not published yet.
VERSION="$(sed -n 's/^ *version *= *"~> *\([0-9][0-9.]*\)".*/\1/p' examples/provider/provider.tf)"
[[ "$VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] \
  || { echo 'examples/provider/provider.tf names no "~> X.Y.Z" version to mirror the build at' >&2; exit 1; }
readonly VERSION
readonly NAMESPACE=costnative

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

mirror="$work/plugins/registry.terraform.io/$NAMESPACE/costnative/$VERSION/$(go env GOOS)_$(go env GOARCH)"
mkdir -p "$mirror"
go build -o "$mirror/terraform-provider-costnative_v$VERSION" "$PROVIDER_ROOT/cmd/terraform-provider-costnative"

# Whether the file holds a top-level provider "costnative" block without an alias.
configures_default_provider() {
  awk '
    /^provider "costnative" *\{/ { inside = 1; aliased = 0; next }
    inside && /^[[:space:]]*alias[[:space:]]*=/ { aliased = 1 }
    inside && /^\}/ { inside = 0; if (!aliased) found = 1 }
    END { exit found ? 0 : 1 }
  ' "$1"
}

failed=0
for example in "$PROVIDER_ROOT"/examples/*/*/*.tf "$PROVIDER_ROOT"/examples/provider/provider.tf; do
  [[ -f "$example" ]] || continue
  # A source example declares a vendor's provider, which -plugin-dir alone cannot install;
  # a separate check validates those roots against the registry's providers.
  [[ "$example" == "$PROVIDER_ROOT"/examples/sources/* ]] && continue
  name="$(basename "$(dirname "$example")")"
  dir="$work/$name"
  mkdir -p "$dir"
  cp "$example" "$dir/"
  # The files beside an example stay behind: its page shows the .tf files alone, so an example that reads
  # another file fails here as it does for whoever copies it.

  # The provider example declares its own terraform block; every other one needs one, plus a key,
  # because a provider that cannot configure itself fails validation before reaching the example.
  # An example that configures the provider itself, as one needing a longer timeout does, keeps its
  # own configuration: Terraform refuses a second default configuration of one provider.
  if [[ "$name" != provider || "$example" != *examples/provider/* ]]; then
    provider_block='
provider "costnative" {
  api_token = "validation-only"
}'
    if configures_default_provider "$example"; then
      provider_block=''
    fi
    cat > "$dir/zz-harness.tf" <<TF
terraform {
  required_providers {
    costnative = {
      source  = "$NAMESPACE/costnative"
      version = "$VERSION"
    }
  }
}
$provider_block
TF
  fi

  terraform -chdir="$dir" init -plugin-dir="$work/plugins" -input=false >/dev/null
  if ! output="$(terraform -chdir="$dir" validate -no-color 2>&1)"; then
    failed=1
    echo "── ${example#"$PROVIDER_ROOT"/}"
    echo "$output" | sed 's/^/    /'
  fi
done

(( failed == 0 )) || { echo "examples do not match the provider schema; fix them and run make docs" >&2; exit 1; }
echo "ok: every example validates against the provider schema"

resource "costnative_workspace" "production" {
  name     = "Production"
  currency = "USD"
}

resource "costnative_segment" "checkout" {
  workspace_id = costnative_workspace.production.id
  name         = "Checkout"
  product      = "Checkout"
  cost_center  = "CC-1001"
}

resource "costnative_segment" "data_platform" {
  workspace_id = costnative_workspace.production.id
  name         = "Data Platform"
  product      = "Ingestion"
  cost_center  = "CC-1002"
}

# Without a split, the pool's cost is spread across direct segments in proportion to their own.
resource "costnative_shared_segment" "support" {
  workspace_id = costnative_workspace.production.id
  name         = "Support plan"
}

# A shared pool split by fixed percents, which sum to exactly 100. The last target takes
# the rounding residual, so order matters. method = "even" gives each target the same share and
# takes no percents. Allocation is evaluated at query time, so changing a split restates every past
# month.
resource "costnative_shared_segment" "cluster" {
  workspace_id = costnative_workspace.production.id
  name         = "Kubernetes cluster"

  split = {
    method = "percent"
    targets = [
      { segment_id = costnative_segment.checkout.id, percent = 60 },
      { segment_id = costnative_segment.data_platform.id, percent = 40 },
    ]
  }
}

# A shared pool split day by day by a business metric's usage. Each value of the metric's
# label_column is a label, and a label goes to the first target whose name or match_values take it,
# compared without case, or whose match_pattern matches it, case as written unless it starts with
# (?i). Usage whose label no target takes leaves its cost unallocated. A business metric split names at
# least one target and no percents.
resource "costnative_shared_segment" "api_gateway" {
  workspace_id = costnative_workspace.production.id
  name         = "API gateway"

  split = {
    method             = "businessMetric"
    business_metric_id = "bmt_0000000000000000000001"
    label_column       = "team"
    targets = [
      { segment_id = costnative_segment.checkout.id, match_values = ["checkout", "payments"] },
      { segment_id = costnative_segment.data_platform.id, match_pattern = "^data-" },
    ]
  }
}

# A shared cluster split by a business metric labeled by team, cluster and node pool. join_keys weigh
# each cost row only by the usage of its own cluster and node pool, so a team that ran in one pool
# is charged nothing of another, and label_pattern reads "checkout-eu" as "checkout". A row whose
# group has no usage stays unallocated, and the coverage names that group.
resource "costnative_shared_segment" "kubernetes" {
  workspace_id = costnative_workspace.production.id
  name         = "Kubernetes"

  split = {
    method             = "businessMetric"
    business_metric_id = "bmt_0000000000000000000001"
    label_column       = "team"
    label_pattern      = "^([a-z]+)-"
    join_keys = [
      { field = "cluster", label_column = "cluster" },
      { field = "nodePool", label_column = "node_pool" },
    ]
    targets = [
      { segment_id = costnative_segment.checkout.id, match_values = ["checkout"] },
      { segment_id = costnative_segment.data_platform.id, match_values = ["data"] },
    ]
  }
}

# An AI bill split by the tokens a gateway counted per team. With is_measured_usage_only a
# group's day is shared only as far as the metric reaches the bill's own quantity in its unit, so requests
# that bypassed the gateway stay unallocated instead of being charged to the teams it did count.
resource "costnative_shared_segment" "claude" {
  workspace_id = costnative_workspace.production.id
  name         = "Claude API"

  split = {
    method                 = "businessMetric"
    business_metric_id     = "bmt_0000000000000000000001"
    label_column           = "team"
    is_measured_usage_only = true
    join_keys = [
      { field = "tag", tag_key = "ai:model", label_column = "ai:model" },
      { field = "tag", tag_key = "ai:token_type", label_column = "ai:token_type" },
    ]
    targets = [
      { segment_id = costnative_segment.checkout.id, match_values = ["checkout"] },
      { segment_id = costnative_segment.data_platform.id, match_values = ["data"] },
    ]
  }
}

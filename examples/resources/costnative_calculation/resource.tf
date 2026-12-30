# The share of prompt tokens read from the cache, as the console's ready-made "Cache hit rate" reads it:
# a cache write is prompt too, and a provider whose bill never names cached tokens is left out.
# Each input sums usage through its own filter, inside the filter of the report it is read on.
resource "costnative_calculation" "cache_hit_rate" {
  name    = "Cache hit rate"
  formula = "A / B"
  display = "percent"
  inputs = [
    { letter = "A", measure = "usage", filter = "tags->>'ai:token_type' = 'cache_read' AND costs.usage_unit = 'Tokens' AND costs.provider NOT IN ('openAi', 'mistral', 'gcp')" },
    { letter = "B", measure = "usage", filter = "tags->>'ai:token_type' IN ('input', 'cache_read', 'cache_write') AND costs.usage_unit = 'Tokens' AND costs.provider NOT IN ('openAi', 'mistral', 'gcp')" },
  ]
}

# Cost per million tokens: cost over token usage, read per 1,000,000 units.
resource "costnative_calculation" "cost_per_million_tokens" {
  name        = "Cost per 1M tokens"
  description = "What a million AI tokens cost, over every token type"
  formula     = "A / B"
  scale       = 1000000
  inputs = [
    { letter = "A" },
    { letter = "B", measure = "usage", filter = "costs.usage_unit = 'Tokens'" },
  ]
}

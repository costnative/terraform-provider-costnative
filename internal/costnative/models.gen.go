// Code generated from the Public API document. DO NOT EDIT.

package costnative

import (
	"time"
)

// AIUsageItemRequest is a part of [SendAIUsageRequest].
type AIUsageItemRequest struct {
	// When the tokens were used. Required. Usage is kept by UTC day, and an item more than seven days
	// old or more than a day ahead does not count. Required.
	UsedAt time.Time `json:"usedAt"`
	// The company that makes the model, in your own spelling, such as `anthropic`, `openai` or
	// `google`. It is no provider key. Left out, it is taken from the model. A value with an `@` or of
	// more than 256 characters is not kept.
	ModelProvider *string `json:"modelProvider,omitempty"`
	// The model's API ID, with or without its release date, such as `claude-sonnet-4-5`. Required. A
	// value with an `@` or of more than 256 characters is not kept. Required.
	Model string `json:"model"`
	// The input tokens, without those read from or written to the cache. OpenAI and Google count
	// cached tokens in their input figure, so subtract them. From 0 to 1,000,000,000,000.
	InputTokens *int64 `json:"inputTokens,omitempty"`
	// The output tokens. From 0 to 1,000,000,000,000.
	OutputTokens *int64 `json:"outputTokens,omitempty"`
	// The input tokens read from the cache. From 0 to 1,000,000,000,000.
	CacheReadTokens *int64 `json:"cacheReadTokens,omitempty"`
	// The input tokens written to the cache. From 0 to 1,000,000,000,000.
	CacheWriteTokens *int64 `json:"cacheWriteTokens,omitempty"`
	// The feature of your product the call was for. A value with an `@` or of more than 256 characters
	// is not kept.
	Feature *string `json:"feature,omitempty"`
	// The team the call was for. A value with an `@` or of more than 256 characters is not kept.
	Team *string `json:"team,omitempty"`
	// The ID of the customer account the call was for. Never send the name, address or ID of a person.
	// A value with an `@` or of more than 256 characters is not kept.
	CustomerID *string `json:"customerId,omitempty"`
	// Where the call ran, such as `production`. A value with an `@` or of more than 256 characters is
	// not kept.
	Environment *string `json:"environment,omitempty"`
	// What the call cost, in `Currency`, if you know. From 0 to 1,000,000,000. Left out, Costnative
	// works it out from the maker's list price, and the item has no cost when no price is known.
	EstimatedCost *Decimal `json:"estimatedCost,omitempty"`
	// The currency of `EstimatedCost`, as an ISO 4217 code. Only `USD` is taken, whatever the
	// workspace's currency. Required with `EstimatedCost`, and refused without it.
	Currency *string `json:"currency,omitempty"`
}

// AIUsageMetricQuery is a part of [BusinessMetricSourceQuery].
type AIUsageMetricQuery struct {
	// The metric that is read. Always `ai.tokens`.
	Metric string `json:"metric"`
	// The dimensions the value is split by, each filling the metric's label of that name: `team`,
	// `repository`, `feature`, `customer`, `environment`, `ai:model` or `ai:token_type`. Empty when
	// there is one value a day.
	GroupBy []string `json:"groupBy"`
	// The value a dimension must have, by dimension. Empty when nothing is filtered.
	Filters map[string]string `json:"filters"`
}

// AIUsageMetricQueryRequest is a part of [BusinessMetricSourceQueryRequest].
type AIUsageMetricQueryRequest struct {
	// The metric that is read. Always `ai.tokens`. Required.
	Metric string `json:"metric"`
	// The dimensions the value is split by, each filling the metric's label of that name: `team`,
	// `repository`, `feature`, `customer`, `environment`, `ai:model` or `ai:token_type`. Left out,
	// there is one value a day. At most 5.
	GroupBy *[]string `json:"groupBy,omitempty"`
	// The value a dimension must have, by dimension. Left out, nothing is filtered. At most 20.
	Filters *map[string]string `json:"filters,omitempty"`
}

// AIUsageMetrics is what [Client.SendAIUsageMetrics] answers.
type AIUsageMetrics struct {
	// Which data points were not counted. Sending them again does not change that. It is there only
	// when some were not.
	PartialSuccess *AIUsagePartialSuccess `json:"partialSuccess,omitempty"`
}

// AIUsageMetricsExport is the body [Client.SendAIUsageMetrics] sends.
type AIUsageMetricsExport struct {
	// The exported metrics by the resource they describe, as OTLP's JSON encoding writes them.
	ResourceMetrics *[]map[string]any `json:"resourceMetrics,omitempty"`
}

// AIUsagePartialSuccess is a part of [AIUsageMetrics].
type AIUsagePartialSuccess struct {
	// How many data points were not counted, as OTLP's JSON encoding writes a 64-bit number.
	RejectedDataPoints string `json:"rejectedDataPoints"`
	// Why, and what to change.
	ErrorMessage *string `json:"errorMessage,omitempty"`
}

// AIUsageReceipt is what [Client.SendAIUsage] answers.
type AIUsageReceipt struct {
	// The items in the workspace's daily sums. A request sent twice counts once and answers the same.
	CountedItemCount int `json:"countedItemCount"`
	// Items more than seven days old.
	TooOldItemCount int `json:"tooOldItemCount"`
	// Items dated more than a day ahead.
	TooFarAheadItemCount int `json:"tooFarAheadItemCount"`
	// Items of a day the organization has already sent its most usage for.
	PastDayLimitItemCount int `json:"pastDayLimitItemCount"`
}

// AWSMetricDimension is a part of [AWSMetricQuery].
type AWSMetricDimension struct {
	// The dimension's name, such as `FunctionName`.
	Name string `json:"name"`
	// Its value.
	Value string `json:"value"`
}

// AWSMetricDimensionRequest is a part of [AWSMetricQueryRequest].
type AWSMetricDimensionRequest struct {
	// The dimension's name, such as `FunctionName`. Required.
	Name string `json:"name"`
	// Its value. Required.
	Value string `json:"value"`
}

// AWSMetricFilter is a part of [AWSMetricQuery].
type AWSMetricFilter struct {
	// The label: a dimension, `tag.` and a tag key, or AWS.AccountId for the source account.
	Key string `json:"key"`
	// `=` for the value alone, or `!=` for every other.
	Operator AWSMetricFilterOperator `json:"operator"`
	// The value it is compared with.
	Value string `json:"value"`
}

// AWSMetricFilterRequest is a part of [AWSMetricQueryRequest].
type AWSMetricFilterRequest struct {
	// The label: a dimension, `tag.` and a tag key, or AWS.AccountId for the source account. Required.
	Key string `json:"key"`
	// `=` for the value alone, or `!=` for every other. Required.
	Operator AWSMetricFilterOperator `json:"operator"`
	// The value it is compared with. Required.
	Value string `json:"value"`
}

// AWSMetricQuery is a part of [BusinessMetricSourceQuery].
type AWSMetricQuery struct {
	// `metric`, one metric by its dimensions, or `insights`, an aggregate over the metrics of a
	// namespace.
	Type AWSMetricQueryType `json:"type"`
	// The Region that is read, such as `eu-central-1`.
	Region string `json:"region"`
	// The metric's namespace, such as `AWS/Lambda`.
	Namespace string `json:"namespace"`
	// The metric's name, such as `Invocations`.
	Metric string `json:"metric"`
	// The dimensions that identify the metric. Null with the type `insights`.
	Dimensions []AWSMetricDimension `json:"dimensions,omitzero"`
	// The day's statistic, such as `Sum`. Null with the type `insights`.
	Stat *AWSMetricStat `json:"stat,omitempty"`
	// The source account that is read. Null when it is the connection's own, and with the type
	// `insights`.
	AccountID *string `json:"accountId,omitempty"`
	// How the metrics are put together, such as `SUM`. Null with the type `metric`.
	Function *AWSMetricFunction `json:"function,omitempty"`
	// The dimension names a metric must have, and no other, to be read. Empty when those without a
	// dimension are. Null when every metric of the namespace is, and with the type `metric`.
	SchemaKeys []string `json:"schemaKeys,omitzero"`
	// What the metrics' labels must be. Null with the type `metric`.
	Filters []AWSMetricFilter `json:"filters,omitzero"`
	// The label the value is split by. Empty when there is one value a day, and null with the type
	// `metric`. At most 1.
	GroupBy []string `json:"groupBy,omitzero"`
}

// AWSMetricQueryRequest is a part of [BusinessMetricSourceQueryRequest].
type AWSMetricQueryRequest struct {
	// `metric`, one metric by its dimensions, or `insights`, an aggregate over the metrics of a
	// namespace. Required.
	Type AWSMetricQueryType `json:"type"`
	// The Region that is read, such as `eu-central-1`. Required.
	Region string `json:"region"`
	// The metric's namespace, such as `AWS/Lambda`. Required.
	Namespace string `json:"namespace"`
	// The metric's name, such as `Invocations`. Required.
	Metric string `json:"metric"`
	// The dimensions that identify the metric, only with the type `metric`. Left out, it has none. At
	// most 30.
	Dimensions *[]AWSMetricDimensionRequest `json:"dimensions,omitempty"`
	// The day's statistic: `Sum`, `Average`, `Minimum`, `Maximum` or `SampleCount`. Required with the
	// type `metric`, refused with `insights`.
	Stat *AWSMetricStat `json:"stat,omitempty"`
	// The source account that is read, as 12 digits, only with the type `metric`. Left out, it is the
	// connection's own.
	AccountID *string `json:"accountId,omitempty"`
	// How the metrics are put together: `SUM`, `AVG`, `MIN`, `MAX` or `COUNT`. Required with the type
	// `insights`, refused with `metric`.
	Function *AWSMetricFunction `json:"function,omitempty"`
	// The dimension names a metric must have, and no other, to be read, only with the type `insights`.
	// Left out or null, every metric of the namespace is read, and an empty list reads those without a
	// dimension. At most 10.
	SchemaKeys *[]string `json:"schemaKeys,omitempty"`
	// What the metrics' labels must be, only with the type `insights`. Left out, nothing is filtered.
	// At most 10.
	Filters *[]AWSMetricFilterRequest `json:"filters,omitempty"`
	// The label the value is split by, only with the type `insights`: a dimension, `tag.` and a tag
	// key, or AWS.AccountId for the source account. Left out, there is one value a day. At most 1.
	GroupBy *[]string `json:"groupBy,omitempty"`
}

// AllocationCoverage is what [Client.GetAllocationCoverage] answers.
type AllocationCoverage struct {
	// The workspace whose cost is allocated.
	WorkspaceID string `json:"workspaceId"`
	// The first day of the window. As YYYY-MM-DD.
	StartDate string `json:"startDate"`
	// The last day of the window, itself included. As YYYY-MM-DD.
	EndDate string `json:"endDate"`
	// The first day the plan lets you read, when the window began before it. Null when the whole
	// window was read. As YYYY-MM-DD.
	HistoryStartDate *string `json:"historyStartDate,omitempty"`
	// Which cost is allocated: `billed` or `effective`.
	CostBasis CostBasis `json:"costBasis"`
	// The allocated cost for each billing currency. Amounts are never converted here.
	Currencies []AllocationCoverageCurrency `json:"currencies"`
}

// AllocationCoverageCurrency is a part of [AllocationCoverage].
type AllocationCoverageCurrency struct {
	// The currency the provider bills in, as an ISO 4217 code. Every amount beside it is in it.
	Currency string `json:"currency"`
	// The cost over the window, allocated or not.
	TotalCost Decimal `json:"totalCost"`
	// The cost the rules assign to direct segments, before any share of a pool.
	DirectCost Decimal `json:"directCost"`
	// The cost the rules put in the pools of shared segments, before it is split.
	SharedCost Decimal `json:"sharedCost"`
	// The part of the shared cost that reached no segment. `UnallocatedCost` counts it too.
	UndistributedSharedCost Decimal `json:"undistributedSharedCost"`
	// The cost no segment has: what no enabled rule claims and the shared cost that reached no
	// segment.
	UnallocatedCost Decimal `json:"unallocatedCost"`
	// How many cost records no enabled rule claims, with those of a pool that reached no segment at
	// all.
	UnallocatedRecordCount int64 `json:"unallocatedRecordCount"`
	// How many cost records it covers.
	RecordCount int64 `json:"recordCount"`
	// The percent of the cost that is allocated to segments, to four decimals. Usually from 0 to 100,
	// and outside it when credits make part of the cost negative. Null when the window's cost is zero.
	CoveragePercent *float64 `json:"coveragePercent,omitempty"`
	// The direct segments with cost of their own or a share of a pool, the largest direct cost first.
	Segments []AllocationCoverageSegment `json:"segments"`
	// Each shared segment's pool and how it was split.
	Pools []AllocationCoveragePool `json:"pools"`
}

// AllocationCoverageGroup is a part of [AllocationCoverageUndistributed].
type AllocationCoverageGroup struct {
	// The group's values of the cost fields the split matches usage by, in their order. Empty when the
	// token may not read a restricted tag key among them.
	Values []string `json:"values"`
	// The group's cost, or the part of it the metric did not count, in the billing currency.
	Cost Decimal `json:"cost"`
	// Whether the group has usage but is beyond those the split weighs.
	IsBeyondCap bool `json:"isBeyondCap"`
}

// AllocationCoveragePool is a part of [AllocationCoverageCurrency].
type AllocationCoveragePool struct {
	// The shared segment's ID.
	SegmentID string `json:"segmentId"`
	// The shared segment's name. Null when it has none.
	SegmentName *string `json:"segmentName,omitempty"`
	// How the pool is split: by each direct segment's positive cost in the calendar month
	// (`proportional`), in equal shares (`even`), by fixed percentages (`percent`) or by a business
	// metric's usage each day (`businessMetric`).
	Method SegmentSplitMethod `json:"method"`
	// The cost the rules put in the pool.
	Cost Decimal `json:"cost"`
	// The part of the pool that reached segments. The shares add up to it exactly.
	DistributedCost Decimal `json:"distributedCost"`
	// The rounding remainder, which the last share holds so that the shares add up exactly.
	RoundingCost Decimal `json:"roundingCost"`
	// How many cost records are in the pool.
	RecordCount int64 `json:"recordCount"`
	// Each segment's share of the pool, in the order of the split.
	Shares []AllocationCoverageShare `json:"shares"`
	// Why part of a business metric split's pool reached no segment. Null for any other split.
	Undistributed *AllocationCoverageUndistributed `json:"undistributed,omitempty"`
}

// AllocationCoverageSegment is a part of [AllocationCoverageCurrency].
type AllocationCoverageSegment struct {
	// The segment's ID.
	SegmentID string `json:"segmentId"`
	// The name of the team or other owner of the segment.
	SegmentName string `json:"segmentName"`
	// The product the segment's cost is for.
	Product string `json:"product"`
	// The segment's cost center.
	CostCenter string `json:"costCenter"`
	// The cost the rules assign to the segment directly.
	DirectCost Decimal `json:"directCost"`
	// The segment's shares of the pools of shared segments.
	SharedCost Decimal `json:"sharedCost"`
	// The segment's direct cost and its shares of shared cost together.
	AllocatedCost Decimal `json:"allocatedCost"`
	// How many cost records the rules assign to the segment directly.
	RecordCount int64 `json:"recordCount"`
}

// AllocationCoverageShare is a part of [AllocationCoveragePool].
type AllocationCoverageShare struct {
	// The direct segment that receives the share.
	SegmentID string `json:"segmentId"`
	// The segment's share of the pool, as an amount.
	Cost Decimal `json:"cost"`
	// The segment's share in percent of the pool's cost, to four decimals. Null when that cost is
	// zero.
	Percent *float64 `json:"percent,omitempty"`
}

// AllocationCoverageUndistributed is a part of [AllocationCoveragePool].
type AllocationCoverageUndistributed struct {
	// The cost whose usage has labels no target takes.
	UnmappedLabelsCost Decimal `json:"unmappedLabelsCost"`
	// The cost without usage to share it by, because its group has none on the day or in the 31 days
	// before it.
	NoUsageCost Decimal `json:"noUsageCost"`
	// The cost of groups that have usage but are left out, because the split weighs only those with
	// the most usage.
	BeyondCapCost Decimal `json:"beyondCapCost"`
	// The cost of lines with no value for a cost field the split matches usage by.
	EmptyJoinValueCost Decimal `json:"emptyJoinValueCost"`
	// The cost whose usage the metric did not count. `0` unless the split divides only the usage the
	// metric counted.
	UnmeasuredCost Decimal `json:"unmeasuredCost"`
	// The groups with the most cost and no usage the split weighs, the largest first. At most 10. A
	// group with `isBeyondCap` has its cost in `BeyondCapCost`.
	NoUsageGroups []AllocationCoverageGroup `json:"noUsageGroups"`
	// The groups with the most cost whose usage the metric did not count, the largest first. At most
	// 10.
	UnmeasuredGroups []AllocationCoverageGroup `json:"unmeasuredGroups"`
	// How many groups have usage but are left out, because the split weighs only those with the most
	// usage.
	BeyondCapGroupCount int `json:"beyondCapGroupCount"`
	// The percent of the metric's usage the groups left out hold, from 0 to 100, to four decimals.
	BeyondCapUsagePercent float64 `json:"beyondCapUsagePercent"`
}

// AllocationRule is what [Client.GetAllocationRule] answers.
type AllocationRule struct {
	// The allocation rule's ID.
	ID string `json:"id"`
	// The workspace the allocation rule is in.
	WorkspaceID string `json:"workspaceId"`
	// The allocation rule's name.
	Name string `json:"name"`
	// The rule's place in the order. A lower one is tried first, and the older rule goes first when
	// two are equal.
	Priority int `json:"priority"`
	// The cost the rule claims, as the cost filter document.
	Filter string `json:"filter"`
	// Whether the claimed cost fills the pool of a shared segment, which is split across direct
	// segments, rather than going to one direct segment.
	IsSegmentShared bool `json:"isSegmentShared"`
	// The segment the claimed cost goes to.
	SegmentID string `json:"segmentId"`
	// The name of a direct segment's team or other owner, or a shared segment's own. Null when a
	// shared segment has no name.
	SegmentName *string `json:"segmentName,omitempty"`
	// The segment's cost center. Null for a shared segment.
	CostCenter *string `json:"costCenter,omitempty"`
	// Whether the rule claims cost. While it is off, the rule keeps its place in the order.
	IsEnabled bool `json:"isEnabled"`
	// When the allocation rule was created.
	CreatedAt time.Time `json:"createdAt"`
	// When the allocation rule last changed. Null before the first change.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`

	// ETag is the version this answer holds, for [IfMatch]. Empty on one read from a list.
	ETag string `json:"-"`
}

func (v *AllocationRule) setETag(etag string) { v.ETag = etag }

// AllocationRulePreview is what [Client.PreviewAllocationRule] answers.
type AllocationRulePreview struct {
	// The first day of the window. As YYYY-MM-DD.
	StartDate string `json:"startDate"`
	// The last day of the window, itself included. As YYYY-MM-DD.
	EndDate string `json:"endDate"`
	// The first day the plan lets you read, when the window began before it. Null when the whole
	// window was read. As YYYY-MM-DD.
	HistoryStartDate *string `json:"historyStartDate,omitempty"`
	// Which cost the rule is weighed on. Always `billed`.
	CostBasis CostBasis `json:"costBasis"`
	// What the rule would move in each billing currency.
	Currencies []AllocationRulePreviewCurrency `json:"currencies"`
}

// AllocationRulePreviewClaim is a part of [AllocationRulePreviewCurrency].
type AllocationRulePreviewClaim struct {
	// The allocation rule that claims the cost first.
	AllocationRuleID string `json:"allocationRuleId"`
	// The allocation rule's name.
	AllocationRuleName string `json:"allocationRuleName"`
	// The part of the matched cost the rule claims, in the preview's `currency`.
	Cost Decimal `json:"cost"`
}

// AllocationRulePreviewCurrency is a part of [AllocationRulePreview].
type AllocationRulePreviewCurrency struct {
	// The currency the provider bills in, as an ISO 4217 code. Every amount beside it is in it.
	Currency string `json:"currency"`
	// The billed cost the rule adds to what is allocated over the window. Negative when less is
	// allocated than before.
	MovedCost Decimal `json:"movedCost"`
	// How many cost records the rule adds to those allocated. Negative when fewer are.
	MovedRecordCount int64 `json:"movedRecordCount"`
	// The percent of the billed cost that is allocated without the change, to four decimals. Usually
	// from 0 to 100, and outside it when credits make part of the cost negative. Null when the
	// window's cost is zero.
	CoverageBeforePercent *float64 `json:"coverageBeforePercent,omitempty"`
	// The percent of the billed cost that would be allocated with the rule, to four decimals. Usually
	// from 0 to 100, and outside it when credits make part of the cost negative. Null when the
	// window's cost is zero.
	CoverageAfterPercent *float64 `json:"coverageAfterPercent,omitempty"`
	// The segments whose allocated cost would change, the largest change first.
	SegmentChanges []AllocationRulePreviewSegmentChange `json:"segmentChanges"`
	// The cost the rule's filter matches over the window, whichever rule claims it.
	MatchedCost Decimal `json:"matchedCost"`
	// The rules tried before it that claim part of the matched cost, the largest part first.
	EarlierClaims []AllocationRulePreviewClaim `json:"earlierClaims"`
}

// AllocationRulePreviewSegmentChange is a part of [AllocationRulePreviewCurrency].
type AllocationRulePreviewSegmentChange struct {
	// The direct segment whose allocated cost would change.
	SegmentID string `json:"segmentId"`
	// The name of the team or other owner of the segment.
	SegmentName string `json:"segmentName"`
	// The product the segment's cost is for.
	Product string `json:"product"`
	// The segment's cost center.
	CostCenter string `json:"costCenter"`
	// The cost allocated to the segment without the change, its shares of shared cost included.
	AllocatedCostBefore Decimal `json:"allocatedCostBefore"`
	// The cost that would be allocated to the segment with the rule, its shares of shared cost
	// included.
	AllocatedCostAfter Decimal `json:"allocatedCostAfter"`
	// The cost after less the cost before. Positive is a rise.
	Change Decimal `json:"change"`
}

// AmplitudeMetricQuery is a part of [BusinessMetricSourceQuery].
type AmplitudeMetricQuery struct {
	// What is counted: `users`, active or new, or `event`, the event named by `event`.
	Type AmplitudeMetricQueryType `json:"type"`
	// The event's name. Null with the type `users`.
	Event *string `json:"event,omitempty"`
	// What a day's value is: `active` or `new` with `users`, `uniques` or `totals` with `event`.
	Measure AmplitudeMetricMeasure `json:"measure"`
	// How many days back a day's unique users are counted over. Null when only the day itself is.
	RollingDays *int `json:"rollingDays,omitempty"`
	// The property the value is split by. Empty when there is one value a day. At most 1.
	GroupBy []string `json:"groupBy"`
}

// AmplitudeMetricQueryRequest is a part of [BusinessMetricSourceQueryRequest].
type AmplitudeMetricQueryRequest struct {
	// What is counted: `users`, active or new, or `event`, the event named by `event`. Required.
	Type AmplitudeMetricQueryType `json:"type"`
	// The event's name. Required with the type `event`, refused with `users`.
	Event *string `json:"event,omitempty"`
	// What a day's value is: `active` or `new` with `users`, `uniques` or `totals` with `event`.
	// Required.
	Measure AmplitudeMetricMeasure `json:"measure"`
	// How many days back a day's unique users are counted over: `7` or `30`, only with the measure
	// `uniques`. Left out, only the day itself is counted.
	RollingDays *int `json:"rollingDays,omitempty"`
	// The property the value is split by, one of Amplitude's own or `gp:` and a custom user property.
	// Left out, there is one value a day. At most 1.
	GroupBy *[]string `json:"groupBy,omitempty"`
}

// Anomaly is what [Client.GetAnomaly] answers.
type Anomaly struct {
	// The anomaly's ID.
	ID string `json:"id"`
	// The workspace the anomaly is in. A connection in two workspaces has an anomaly in each.
	WorkspaceID string `json:"workspaceId"`
	// The connection the anomaly comes from.
	ConnectionID string `json:"connectionId"`
	// The day the cost was charged for. For a `lastingIncrease`, the day it was confirmed on. As
	// YYYY-MM-DD.
	AnomalyDate string `json:"anomalyDate"`
	// About when a `lastingIncrease` began. For a cost that grew slowly, it is the middle of the rise.
	// Null for every other type. As YYYY-MM-DD.
	RiseStartDate *string `json:"riseStartDate,omitempty"`
	// The provider's name for the service.
	ServiceName string `json:"serviceName"`
	// The region that holds more than half of the increase. Null when none does.
	Region *string `json:"region,omitempty"`
	// What was found: `spike`, a day far above the 30 days before, `newSpend`, a service or region
	// that had no cost in the three months before, or `lastingIncrease`, a cost that rose and stayed
	// up for four weeks. More types can be added.
	Type AnomalyType `json:"type"`
	// How far the cost is above what was expected, from `low` through `medium` and `high` to
	// `critical`.
	Severity AnomalySeverity `json:"severity"`
	// What the day was expected to cost, in `Currency`. For `newSpend`, the day's cost without the new
	// part. For a `lastingIncrease`, the cost a day before the rise.
	ExpectedCost Decimal `json:"expectedCost"`
	// What the day cost, in `Currency`. For a `lastingIncrease`, the cost a day over the four weeks
	// after the rise.
	ActualCost Decimal `json:"actualCost"`
	// How far the actual cost is above the expected cost, in percent. Null when no cost was expected,
	// so there is nothing to be a percent of.
	DeviationPercent *float64 `json:"deviationPercent,omitempty"`
	// What happened, in words for a person to read.
	Description string `json:"description"`
	// The currency the provider bills in, as an ISO 4217 code. The amounts are in it.
	Currency string `json:"currency"`
	// Where the anomaly stands: `open`, `acknowledged`, `archived` or `ignored`.
	Status AnomalyStatus `json:"status"`
	// Why Costnative archived it by itself: `expired` when nobody answered it in time, `restated` when
	// corrected billing data no longer shows it, or `ended` when a lasting increase lost at least half
	// of its rise. Null when it did not.
	StatusReason *AnomalyStatusReason `json:"statusReason,omitempty"`
	// Why it is ignored, in the words of whoever did. Null unless `Status` is `ignored`.
	IgnoreReason *string `json:"ignoreReason,omitempty"`
	// When it was acknowledged. Null unless `Status` is `acknowledged`.
	AcknowledgedAt *time.Time `json:"acknowledgedAt,omitempty"`
	// When the anomaly was found.
	DetectedAt time.Time `json:"detectedAt"`
	// The ID on the provider's bill of the resource that holds more than half of the increase. Null
	// when none does.
	AttributedResourceID *string `json:"attributedResourceId,omitempty"`
	// The resources that added most to the increase, largest first. At most 3.
	ResourceContributors []AnomalyResourceContributor `json:"resourceContributors"`
	// The SKU that holds more than half of the increase, such as an AWS usage type, as a cost report
	// grouped by SKU names it. Null when none does.
	AttributedSKU *string `json:"attributedSku,omitempty"`
	// The SKUs that added most to the increase, largest first. At most 3.
	SKUContributors []AnomalySKUContributor `json:"skuContributors"`
	// The segment that holds more than half of the increase. Its notification channels, or its team's,
	// were told too. Null when none does.
	OwnerSegmentID *string `json:"ownerSegmentId,omitempty"`
	// What a `lastingIncrease` is made of, in amounts a day: the four weeks after the rise less the
	// eight before it. Null for every other type, and when the bill does not say enough to compare.
	RiseSplit *CostChangeSplit `json:"riseSplit,omitempty"`
	// The part that makes up more than half of a `lastingIncrease`. Null when none does.
	MainPart *AnomalyMainPart `json:"mainPart,omitempty"`

	// ETag is the version this answer holds, for [IfMatch]. Empty on one read from a list.
	ETag string `json:"-"`
}

func (v *Anomaly) setETag(etag string) { v.ETag = etag }

// AnomalyMainPart is a part of [Anomaly].
type AnomalyMainPart struct {
	// What the part is: `usage`, more use at the same price, `rate`, a higher price per unit,
	// `rateWithUsage`, a higher average price while use grew too, `move`, the same work on other SKUs
	// or models, or `new`, SKUs or models not used before.
	Part CostChangePart `json:"part"`
	// The part's share of the rise in percent, rounded to the nearest 5. From 95 percent on it is
	// `100`, the whole rise.
	Percent float64 `json:"percent"`
	// The part that lowered the cost meanwhile, such as `usage` for less use. Null when none did by
	// much.
	Offset *CostChangePart `json:"offset,omitempty"`
}

// AnomalyResourceContributor is a part of [Anomaly].
type AnomalyResourceContributor struct {
	// The provider's own ID of the account the resource is billed to. Null when the provider names
	// none.
	AccountID *string `json:"accountId,omitempty"`
	// The resource's ID on the provider's bill, such as an ARN.
	ResourceID string `json:"resourceId"`
	// What the resource added to the increase, in the anomaly's currency.
	Increase Decimal `json:"increase"`
}

// AnomalySKUContributor is a part of [Anomaly].
type AnomalySKUContributor struct {
	// The SKU, such as an AWS usage type, as a cost report grouped by SKU names it.
	SKU string `json:"sku"`
	// What the SKU added to the increase, in the anomaly's currency.
	Increase Decimal `json:"increase"`
}

// AppliedResourceRequest is a part of [ApplyCostEstimateRequest].
type AppliedResourceRequest struct {
	// The resource's address, as the estimate names it. Required.
	Address string `json:"address"`
	// The IDs the resource got, each of at most 512 characters. The estimate answers them as
	// `appliedResourceIds`. Each ID once, and none of spaces, hyphens and underscores alone. At least
	// 1 and at most 3. Required.
	ResourceIDs []string `json:"resourceIds"`
}

// ApplyCostEstimateRequest is the body [Client.ApplyCostEstimate] sends.
type ApplyCostEstimateRequest struct {
	// The workspace the estimate is in. Empty, it is the client's default workspace
	// ([WithWorkspaceID]).
	WorkspaceID string `json:"workspaceId"`
	// The repository the estimate was sent for. Goes with `PullRequest`, never with `Plan`.
	Repository *string `json:"repository,omitempty"`
	// The number of the pull request the estimate was sent for, from 1. Goes with `Repository`.
	PullRequest *int `json:"pullRequest,omitempty"`
	// The name of the planned change the estimate was sent for, when it has no pull request.
	Plan *string `json:"plan,omitempty"`
	// The created and replaced resources with their new IDs. One the estimate does not name as created
	// or replaced is ignored, and all of them are when the estimate has a tag. Without a tag, send
	// every one that was estimated to cost something: one left out is not found on the bill, and the
	// estimate ends as `inconclusive`. At most 2000.
	Resources *[]AppliedResourceRequest `json:"resources,omitempty"`
}

// AuditLogEntry is one item of what [Client.ListAuditLogs] lists.
type AuditLogEntry struct {
	// The entry's ID.
	ID string `json:"id"`
	// What happened, such as `team.created` or `budget.updated`.
	EventName AuditLogEventName `json:"eventName"`
	// The kind of object that changed, such as `budget`. `Before` and `After` then hold the object.
	// Null when the event is about no such object.
	ObjectType *AuditLogObjectType `json:"objectType,omitempty"`
	// The ID of the object, as `ObjectID` takes it to list all that was done to it. Null when the
	// event is about no such object, when its kind has no ID, and when the object was erased for good.
	// A deleted object keeps its ID here.
	ObjectID *string `json:"objectId,omitempty"`
	// The member who acted. Null when it was no member, such as an API token, and when the account no
	// longer exists.
	ActorUserID *string `json:"actorUserId,omitempty"`
	// The name of who acted. Null when it is not known.
	ActorName *string `json:"actorName,omitempty"`
	// Who acted: a `member`, an `apiToken`, which an app signed in for a member counts as, a
	// `partner`'s manager, `costnative` itself, the `system` or someone `anonymous`. Null on old
	// entries that did not record it.
	ActorType *AuditLogActorType `json:"actorType,omitempty"`
	// The name of the API token, or of the app, that acted. Null unless `ActorType` is `apiToken`.
	APITokenName *string `json:"apiTokenName,omitempty"`
	// The member the event was about, such as one whose role changed. Null when it was about no
	// member.
	TargetUserID *string `json:"targetUserId,omitempty"`
	// The name of the partner whose manager acted. Who it was, and from where, is left out. Null when
	// no partner's manager did.
	ManagedByPartnerName *string `json:"managedByPartnerName,omitempty"`
	// On a partner's own audit log, the name of the organization it manages in which one of its staff
	// acted. Null for every other entry.
	ManagedOrganizationName *string `json:"managedOrganizationName,omitempty"`
	// The IP address the request came from. Null when none was recorded.
	IPAddress *string `json:"ipAddress,omitempty"`
	// The browser or program that sent the request, as it names itself. Null when none was recorded.
	UserAgent *string `json:"userAgent,omitempty"`
	// The object before the change. Its fields differ by the kind of object, are for a person to read,
	// and more can be added. Null when the event created the object, and when it is about none.
	Before map[string]any `json:"before,omitzero"`
	// The object after the change, in fields as `Before` has them. Null when the event deleted the
	// object, and when it is about none.
	After map[string]any `json:"after,omitzero"`
	// What else the event recorded, such as why a sign-in failed. Its fields differ from event to
	// event, are for a person to read, and more can be added. Null when there is nothing else.
	Details map[string]any `json:"details,omitzero"`
	// When it happened.
	OccurredAt time.Time `json:"occurredAt"`
}

// BigQueryJob is a part of [BigQueryJobDetail].
type BigQueryJob struct {
	// The ID of the Google Cloud project the job ran in.
	ProjectID string `json:"projectId"`
	// The BigQuery location the job ran in, such as `EU`.
	Location string `json:"location"`
	// Google's ID of the job. It is unique only within its project and location.
	JobID string `json:"jobId"`
	// When the job was created. Its cost counts on that UTC day.
	CreatedAt time.Time `json:"createdAt"`
	// Google's name for the kind of statement, such as `SELECT`. Null when Google names none.
	StatementType *string `json:"statementType,omitempty"`
	// Whether the job ran on a reservation and is priced by its slots. `false` when it is priced on
	// demand, by the data billed.
	IsOnReservation bool `json:"isOnReservation"`
	// Whether the job was answered from Google's cache, which costs nothing.
	IsCacheHit bool `json:"isCacheHit"`
	// Google's code for why the job failed or was stopped, such as `stopped`. Null when it succeeded.
	ErrorReason *string `json:"errorReason,omitempty"`
	// The job's labels, such as dbt's `node_id`. A label whose tag key the token may not read is left
	// out.
	Labels map[string]string `json:"labels"`
}

// BigQueryJobDetail is what [Client.GetBigQueryJob] answers.
type BigQueryJobDetail struct {
	// The currency of the job's cost, as an ISO 4217 code. Null when the day holds more than one
	// currency and the workspace converts none.
	Currency *string `json:"currency,omitempty"`
	// What Google states of the job.
	Job BigQueryJob `json:"job"`
	// The job's share of what Google billed for queries on its day, by the bytes billed on demand and
	// by the slot time on a reservation. Null when it is not known, and `0` when nothing was billed
	// for it.
	Cost *Decimal `json:"cost,omitempty"`
	// The computing the job used, in slot-hours. One slot at work for one hour is one.
	SlotHours float64 `json:"slotHours"`
	// The data Google billed the job for, in tebibytes.
	TebibytesBilled float64 `json:"tebibytesBilled"`
	// The slot-hours for each tebibyte billed. A high figure points to heavy joins or sorting. Null
	// when no data was billed.
	ComputeIntensity *float64 `json:"computeIntensity,omitempty"`
	// How long the job ran, in milliseconds.
	DurationMs int64 `json:"durationMs"`
	// The job's statement, tables and stages, read from Google for this request alone.
	Live BigQueryLiveJob `json:"live"`
}

// BigQueryJobPage is what [Client.ListBigQueryJobs] answers.
type BigQueryJobPage struct {
	Page[BigQueryJobRow]
	// What the whole window covers, not only this page.
	Meta BigQueryJobPageMeta `json:"meta"`
}

// BigQueryJobPageMeta is a part of [BigQueryJobPage].
type BigQueryJobPageMeta struct {
	// The workspace read.
	WorkspaceID string `json:"workspaceId"`
	// The first day of the window. As YYYY-MM-DD.
	StartDate string `json:"startDate"`
	// The last day of the window, itself included. As YYYY-MM-DD.
	EndDate string `json:"endDate"`
	// The label the jobs are grouped by, as `GroupBy` takes it, such as `label:node_id`. Null when
	// each row is one job.
	GroupBy *string `json:"groupBy,omitempty"`
	// The currency of the amounts, as an ISO 4217 code. Null when the window holds more than one
	// currency and the workspace converts none. No figure is given then.
	Currency *string `json:"currency,omitempty"`
	// Whether the window holds more than the 500 rows the pages list. The totals count them too.
	IsTruncated bool `json:"isTruncated"`
	// All jobs of the window together.
	Total BigQueryJobTotal `json:"total"`
	// The jobs that failed or were stopped, which cost what they had used by then.
	FailedOrStopped BigQueryJobTotal `json:"failedOrStopped"`
	// The query cost on the bill that no job here explains. Null when it is not known.
	UnmatchedCost *Decimal `json:"unmatchedCost,omitempty"`
	// The cost in other billing currencies that no exchange rate converts, by currency. No other
	// figure counts it.
	Unconverted []CurrencyAmount `json:"unconverted"`
	// How the last read of each project's jobs went. Empty when no project's jobs are read.
	Projects []BigQueryJobProject `json:"projects"`
	// The first day the plan lets you read, when the window began before it. Null when the whole
	// window was read. As YYYY-MM-DD.
	HistoryStartDate *string `json:"historyStartDate,omitempty"`
}

// BigQueryJobProject is a part of [BigQueryJobPageMeta].
type BigQueryJobProject struct {
	// The ID of the Google Cloud project.
	ProjectID string `json:"projectId"`
	// The BigQuery location whose jobs are read, such as `EU`.
	Location string `json:"location"`
	// How the last read went: `collected`, `notConfigured` when the connection's setting is not valid,
	// or `refused` by Google.
	Outcome BigQueryProjectOutcome `json:"outcome"`
	// What to do about it, in words for a person to read. Null when the jobs were read.
	Detail *string `json:"detail,omitempty"`
	// When the jobs were last read.
	CollectedAt time.Time `json:"collectedAt"`
}

// BigQueryJobRow is one item of what [Client.ListBigQueryJobs] lists.
type BigQueryJobRow struct {
	// The job. Null when the jobs are grouped by a label.
	Job *BigQueryJob `json:"job,omitempty"`
	// The value of the label the jobs are grouped by. Null for the jobs without the label, and when
	// they are not grouped.
	LabelValue *string `json:"labelValue,omitempty"`
	// How many jobs the figures cover. `1` for a single job.
	JobCount int64 `json:"jobCount"`
	// The jobs' share of what Google billed for queries on their days, by the bytes billed on demand
	// and by the slot time on a reservation. Null when it is not known, and `0` when nothing was
	// billed for them.
	Cost *Decimal `json:"cost,omitempty"`
	// How many of the jobs have no price on the bill yet. The cost leaves them out.
	JobWithoutCostCount int64 `json:"jobWithoutCostCount"`
	// The computing the jobs used, in slot-hours. One slot at work for one hour is one.
	SlotHours float64 `json:"slotHours"`
	// The data Google billed the jobs for, in tebibytes.
	TebibytesBilled float64 `json:"tebibytesBilled"`
	// The slot-hours for each tebibyte billed. A high figure points to heavy joins or sorting. Null
	// when no data was billed.
	ComputeIntensity *float64 `json:"computeIntensity,omitempty"`
	// How long the jobs ran, added together, in milliseconds.
	DurationMs int64 `json:"durationMs"`
}

// BigQueryJobStageUsage is a part of [BigQueryLiveJob].
type BigQueryJobStageUsage struct {
	// Google's name for the stage.
	Name string `json:"name"`
	// The computing the stage used, in slot-milliseconds.
	SlotMs int64 `json:"slotMs"`
	// How many records the stage read.
	RecordsRead int64 `json:"recordsRead"`
	// How many records the stage wrote.
	RecordsWritten int64 `json:"recordsWritten"`
	// How much data the stage passed on to later stages, in bytes.
	ShuffleBytes int64 `json:"shuffleBytes"`
}

// BigQueryJobTotal is a part of [BigQueryJobPageMeta].
type BigQueryJobTotal struct {
	// How many jobs there are.
	JobCount int64 `json:"jobCount"`
	// What the jobs cost, as far as it is known. Null when the cost of none is.
	Cost *Decimal `json:"cost,omitempty"`
	// How many of the jobs have no price on the bill yet. The cost leaves them out.
	JobWithoutCostCount int64 `json:"jobWithoutCostCount"`
}

// BigQueryLiveJob is a part of [BigQueryJobDetail].
type BigQueryLiveJob struct {
	// Whether Google answered: `read`, or why there is nothing. `off` means the connection does not
	// read statements, `refused` that Google did not allow it, `notFound` that Google no longer has
	// the job, and `unavailable` that it cannot be read just now.
	Outcome BigQueryLiveJobOutcome `json:"outcome"`
	// The job's SQL. Null unless `Outcome` is `read`.
	Statement *string `json:"statement,omitempty"`
	// The tables the job read, in the projects the workspace covers. Empty unless `Outcome` is `read`.
	Tables []BigQueryTableReference `json:"tables"`
	// Whether the job also read tables in projects the workspace does not cover. `false` unless
	// `Outcome` is `read`.
	HasOtherTables bool `json:"hasOtherTables"`
	// The stages of the job's execution plan. Empty unless `Outcome` is `read`.
	Stages []BigQueryJobStageUsage `json:"stages"`
}

// BigQueryTableMetricQuery is a part of [BusinessMetricSourceQuery].
type BigQueryTableMetricQuery struct {
	// The table, as project.dataset.table.
	Table string `json:"table"`
	// The column that holds the day.
	DateColumn string `json:"dateColumn"`
	// The column that holds the value.
	ValueColumn string `json:"valueColumn"`
	// How a day's rows are put together: `sum`, `average`, `minimum`, `maximum` or `count`.
	Aggregation MetricSourceAggregation `json:"aggregation"`
	// The columns that fill the metric's label columns. Empty when none does.
	LabelColumns []string `json:"labelColumns"`
}

// BigQueryTableMetricQueryRequest is a part of [BusinessMetricSourceQueryRequest].
type BigQueryTableMetricQueryRequest struct {
	// The table, as project.dataset.table. Required.
	Table string `json:"table"`
	// The column that holds the day. Required.
	DateColumn string `json:"dateColumn"`
	// The column that holds the value. Required.
	ValueColumn string `json:"valueColumn"`
	// How a day's rows are put together: `sum`, `average`, `minimum`, `maximum` or `count`. Required.
	Aggregation MetricSourceAggregation `json:"aggregation"`
	// The columns that fill the metric's label columns. Left out, none does. At most 5.
	LabelColumns *[]string `json:"labelColumns,omitempty"`
}

// BigQueryTableReference is a part of [BigQueryLiveJob].
type BigQueryTableReference struct {
	// The ID of the Google Cloud project the table is in.
	ProjectID string `json:"projectId"`
	// The dataset the table is in.
	Dataset string `json:"dataset"`
	// The table's name.
	Table string `json:"table"`
}

// BilledResource is one item of what [Client.ListBilledResources] lists.
type BilledResource struct {
	// The resource's ID on the provider's bill, such as an ARN. It names only one resource within an
	// account.
	ResourceID string `json:"resourceId"`
	// The resource's name on the bill. Null when the bill states none.
	ResourceName *string `json:"resourceName,omitempty"`
	// The provider's key, such as `aws`.
	Provider ProviderKey `json:"provider"`
	// The provider's own ID of the account, such as a 12-digit AWS account ID. Null when the bill
	// names none.
	AccountID *string `json:"accountId,omitempty"`
	// The account's name. Null when it has none.
	AccountName *string `json:"accountName,omitempty"`
	// The provider's name for the service of the resource's largest charge. Null when the bill names
	// none.
	ServiceName *string `json:"serviceName,omitempty"`
	// The provider's region. Null when the bill names none.
	Region *string `json:"region,omitempty"`
	// The cost over the last 30 days, today included, in `Currency`.
	Cost Decimal `json:"cost"`
	// The currency of the cost, as an ISO 4217 code: the one the workspace shows, or the billing
	// currency of cost that is not converted.
	Currency string `json:"currency"`
	// The first of the 30 days the resource was charged on. As YYYY-MM-DD.
	FirstBilledDate string `json:"firstBilledDate"`
	// Whether the resource may be older than `FirstBilledDate`, because it was already charged on the
	// first day read.
	IsPossiblyOlder bool `json:"isPossiblyOlder"`
	// The last day the resource was charged on. The cost of the latest days is still arriving. As
	// YYYY-MM-DD.
	LastBilledDate string `json:"lastBilledDate"`
	// The owner a member named on one of its savings findings. Null when nobody did, and
	// `OwnerSegmentName` can still say whose cost it is. Null too for a token that may not view
	// findings.
	OwnerName *string `json:"ownerName,omitempty"`
	// The segment most of its cost goes to. Null when no segment holds that much, and when `OwnerName`
	// names an owner. A token that may not view savings findings gets the segment either way.
	OwnerSegmentID *string `json:"ownerSegmentId,omitempty"`
	// The name of that segment. Null when there is none.
	OwnerSegmentName *string `json:"ownerSegmentName,omitempty"`
	// Whether its charges of the last billed day carry the tags the workspace's tag policy asks for.
	// Null when the policy has no rule.
	IsTagCompliant *bool `json:"isTagCompliant,omitempty"`
	// The resource's open and accepted savings findings, the largest saving first. Null when the token
	// may not see findings.
	SavingsFindings []BilledResourceSavingsFinding `json:"savingsFindings,omitzero"`
	// The cost of this resource alone as CQL, for the `filter` of `GET /v1/costs`. Null when its ID is
	// longer than a filter takes.
	FilterQuery *string `json:"filterQuery,omitempty"`
}

// BilledResourcePage is what [Client.ListBilledResources] answers.
type BilledResourcePage struct {
	Page[BilledResource]
	// The days and the cost the figures of every page cover.
	Meta BilledResourcePageMeta `json:"meta"`
}

// BilledResourcePageMeta is a part of [BilledResourcePage].
type BilledResourcePageMeta struct {
	// The workspace whose bills name the resources.
	WorkspaceID string `json:"workspaceId"`
	// The first day read. As YYYY-MM-DD.
	StartDate string `json:"startDate"`
	// The last day read, itself included. As YYYY-MM-DD.
	EndDate string `json:"endDate"`
	// The first day the plan lets you read, when the last 30 days began before it. Null when they were
	// read whole. As YYYY-MM-DD.
	HistoryStartDate *string `json:"historyStartDate,omitempty"`
	// Which cost is counted: `billed`, `effective`, `list` or `contracted`.
	CostBasis CostBasis `json:"costBasis"`
	// Whether credits count.
	IncludeCredits bool `json:"includeCredits"`
	// Whether refunds and corrections count.
	IncludeRefunds bool `json:"includeRefunds"`
	// Whether tax counts.
	IncludeTax bool `json:"includeTax"`
}

// BilledResourceSavingsFinding is a part of [BilledResource].
type BilledResourceSavingsFinding struct {
	// The savings finding's ID.
	SavingsFindingID string `json:"savingsFindingId"`
	// What the savings finding suggests, in one line.
	Title string `json:"title"`
	// Where the savings finding stands: `open` or `accepted`.
	Status SavingsFindingStatus `json:"status"`
	// What acting on it is expected to save each month, in `Currency`.
	EstimatedMonthlySaving Decimal `json:"estimatedMonthlySaving"`
	// The currency of the saving, as an ISO 4217 code.
	Currency string `json:"currency"`
}

// BilledThroughConnection is a part of [CostDataMeta].
type BilledThroughConnection struct {
	// The connection's ID.
	ConnectionID string `json:"connectionId"`
	// The connection's name.
	ConnectionName string `json:"connectionName"`
	// The provider's key, such as `aws`.
	Provider ProviderKey `json:"provider"`
	// The last day the connection is billed through. Null before its first bill. As YYYY-MM-DD.
	BilledThroughDate *string `json:"billedThroughDate,omitempty"`
}

// Budget is what [Client.GetBudget] answers.
type Budget struct {
	// The budget's ID.
	ID string `json:"id"`
	// The workspace the budget is in.
	WorkspaceID string `json:"workspaceId"`
	// The budget's name.
	Name string `json:"name"`
	// The amount of every period. Null when the periods have different amounts.
	Amount *Decimal `json:"amount,omitempty"`
	// The currency of the amounts, as an ISO 4217 code such as `EUR`. The amounts of a usage budget
	// are quantities in `usageUnit` instead.
	Currency string `json:"currency"`
	// What the budget counts: `cost` in `Currency`, or `usage`, a quantity in `usageUnit`. It applies
	// to every amount, spend and projection of the budget.
	Measure BudgetMeasure `json:"measure"`
	// The unit a usage budget counts, such as `Tokens`. Null for a cost budget.
	UsageUnit *string `json:"usageUnit,omitempty"`
	// The first day of the first period. As YYYY-MM-DD.
	StartDate string `json:"startDate"`
	// How many of `IntervalUnit` each period lasts, so a quarter is 3 months.
	IntervalCount int `json:"intervalCount"`
	// The unit a period's length is counted in: `day`, `week`, `month` or `year`.
	IntervalUnit BudgetIntervalUnit `json:"intervalUnit"`
	// The periods that have an amount of their own, in order. When `IsOpenEnded` is `true`, every
	// later period has the last one's amount.
	Periods []BudgetPeriod `json:"periods"`
	// Where the current period stands: `onTrack`, `atRisk` when the spend is ahead of
	// `BudgetedToDate`, `over` once it passes the period's whole amount, `notStarted` before the first
	// period, `ended` after the last one, or `unknown` when there is no spend to compare.
	Status BudgetStatus `json:"status"`
	// The period that holds today in the workspace's calendar. Null before the budget starts and after
	// it has ended.
	CurrentPeriod *BudgetPeriod `json:"currentPeriod,omitempty"`
	// The segment whose cost the budget counts. Null when it counts a cost report or the whole
	// workspace.
	SegmentID *string `json:"segmentId,omitempty"`
	// The cost report whose cost the budget counts. Null when it counts a segment or the whole
	// workspace.
	CostReportID *string `json:"costReportId,omitempty"`
	// The spend so far in the current period. Null when no period holds today, and unless
	// `SpendAvailability` is `computed`.
	CurrentSpend *Decimal `json:"currentSpend,omitempty"`
	// The part of the current period's amount that falls on its days through today. Null when the
	// spend is, and when no period holds today.
	BudgetedToDate *Decimal `json:"budgetedToDate,omitempty"`
	// What the current period will have cost by its end if the spend goes on at the pace so far. It is
	// not the forecast an alert on `forecast` is held against, which the budget's grid answers. Null
	// when the spend is, and when no period holds today.
	ProjectedSpend *Decimal `json:"projectedSpend,omitempty"`
	// The spend so far in percent of the current period's whole amount. Null when the spend is, and
	// when no period holds today.
	UsedPercent *float64 `json:"usedPercent,omitempty"`
	// Whether the spend is known. Only `computed` comes with a spend, while a period holds today.
	// `unavailable` means the budget's cost report or segment is gone or, in the answer to a create or
	// a change, that the spend could not be read there, `outsidePlan` that the period is older than
	// the cost history of your plan, `noUsage` that a usage budget found nothing in its unit, and
	// `restricted` that the token may not read costs (`viewCosts`).
	SpendAvailability SpendAvailability `json:"spendAvailability"`
	// The cost in other billing currencies that no exchange rate converts, by currency. No other
	// figure counts it.
	Unconverted []CurrencyAmount `json:"unconverted"`
	// The first day the plan lets you read, when the current period began before it. The spend counts
	// from that day. Null when the whole period was read. As YYYY-MM-DD.
	HistoryStartDate *string `json:"historyStartDate,omitempty"`
	// The alert thresholds, those on the spend first, then those on the forecast, each lowest first.
	Alerts []BudgetAlert `json:"alerts"`
	// When the budget was created.
	CreatedAt time.Time `json:"createdAt"`
	// When the budget last changed. Null before the first change.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// The dimension the budget's lines divide its cost by. Null when it is not split.
	SplitBy *ReportGrouping `json:"splitBy,omitempty"`
	// Whether the last period's amount goes on for the periods after it. With `false` the budget ends
	// with its last period.
	IsOpenEnded bool `json:"isOpenEnded"`
	// Whether the notification channels of the budget's alerts and lines get a summary of where it
	// stands every Monday.
	SendWeeklySummary bool `json:"sendWeeklySummary"`
	// The note in the message a crossed threshold sends. Null when there is none.
	MessageNote *string `json:"messageNote,omitempty"`
	// The member the message of a crossed threshold names. Null when it names nobody.
	NotifyUserID *string `json:"notifyUserId,omitempty"`
	// The budget's lines, each for one value of `SplitBy`, sorted by that value. What they leave of a
	// period's amount is the budget for everything else.
	Lines []BudgetLine `json:"lines"`
	// The saved versions of the budget's amounts, oldest first.
	Versions []BudgetVersion `json:"versions"`
	// Which cost the budget counts: `billed`, `effective`, `list` or `contracted`. Null for a budget
	// on a cost report, which counts the report's own choice, and for a usage budget.
	CostBasis *CostBasis `json:"costBasis,omitempty"`
	// The providers whose bills state no list or contracted cost, each with the effective cost in the
	// current period that `CurrentSpend` leaves out for it. Empty when it leaves nothing out, as for
	// `billed` and `effective`. Null when it was not read: in a list of budgets, and when the token
	// may not read costs (`viewCosts`).
	ProvidersWithoutCostBasis []ProviderUnstatedCost `json:"providersWithoutCostBasis,omitzero"`

	// ETag is the version this answer holds, for [IfMatch]. Empty on one read from a list.
	ETag string `json:"-"`
}

func (v *Budget) setETag(etag string) { v.ETag = etag }

// BudgetAlert is a part of [Budget].
type BudgetAlert struct {
	// The percent of the period's amount that sets the alert off, a whole number.
	ThresholdPercent float64 `json:"thresholdPercent"`
	// What is compared with the threshold: `actual`, the spend so far, or `forecast`, the spend
	// forecast for the end of the period.
	Basis BudgetAlertBasis `json:"basis"`
	// The notification channels this threshold is sent to, in the order of their IDs.
	ChannelIDs []string `json:"channelIds"`
	// Whether the threshold was crossed in the current period. Null when the token may not read costs
	// (`viewCosts`).
	HasFired *bool `json:"hasFired,omitempty"`
	// When the threshold was crossed. Null when it was not, and when the token may not read costs
	// (`viewCosts`).
	FiredAt *time.Time `json:"firedAt,omitempty"`
}

// BudgetAlertRequest is a part of [CreateBudgetRequest].
type BudgetAlertRequest struct {
	// The percent of the period's amount that sets the alert off. A whole number from 1 to 200.
	// Required.
	ThresholdPercent float64 `json:"thresholdPercent"`
	// What is compared with the threshold: `actual`, the spend so far, or `forecast`, the spend
	// forecast for the end of the period, which a usage budget refuses. Left out, it is `actual`.
	Basis *BudgetAlertBasis `json:"basis,omitempty"`
	// The notification channels this threshold is sent to. An empty list means none. Left out, a new
	// budget's threshold has none, one the budget already has keeps its own, and one added later takes
	// the channels when all the others share the same. At most 20.
	ChannelIDs *[]string `json:"channelIds,omitempty"`
}

// BudgetGrid is what [Client.GetBudgetGrid] answers.
type BudgetGrid struct {
	// The budget's ID.
	BudgetID string `json:"budgetId"`
	// The budget's name.
	BudgetName string `json:"budgetName"`
	// The currency of the amounts, as an ISO 4217 code such as `EUR`.
	Currency string `json:"currency"`
	// The saved version whose amounts the grid shows as the budget. Null when it shows the budget's
	// current amounts.
	BudgetVersionID *string `json:"budgetVersionId,omitempty"`
	// The periods shown, in order.
	Periods []BudgetGridPeriod `json:"periods"`
	// The rows: the total first, then each line sorted by its value, then everything else.
	Rows []BudgetGridRow `json:"rows"`

	// ETag is the version this answer holds, for [IfMatch]. Empty on one read from a list.
	ETag string `json:"-"`
}

func (v *BudgetGrid) setETag(etag string) { v.ETag = etag }

// BudgetGridCell is a part of [BudgetGridRow].
type BudgetGridCell struct {
	// The row's budget for the period.
	BudgetAmount Decimal `json:"budgetAmount"`
	// The cost in the period, through today. Null for a period that has not started, when the cost
	// cannot be measured, and when the token may not read costs (`viewCosts`).
	ActualCost *Decimal `json:"actualCost,omitempty"`
	// What the period is forecast to have cost by its end. Only the total has one, for the current
	// period and for later ones that end within six months. Null otherwise, and when the token may not
	// read costs (`viewCosts`).
	ForecastCost *Decimal `json:"forecastCost,omitempty"`
	// The low end of the forecast's range. Null when there is no forecast.
	ForecastLowerBound *Decimal `json:"forecastLowerBound,omitempty"`
	// The high end of the forecast's range. Null when there is no forecast.
	ForecastUpperBound *Decimal `json:"forecastUpperBound,omitempty"`
	// The actual cost less the budget, or the forecast less the budget where there is no actual cost
	// yet. Positive is over budget. Null when there is neither.
	Variance *Decimal `json:"variance,omitempty"`
	// Whether the actual cost is known, in the values a budget's `SpendAvailability` has. Null for a
	// period that has not started.
	SpendAvailability *SpendAvailability `json:"spendAvailability,omitempty"`
}

// BudgetGridPeriod is a part of [BudgetGrid].
type BudgetGridPeriod struct {
	// The first day of the period. As YYYY-MM-DD.
	StartDate string `json:"startDate"`
	// The last day of the period, itself included. As YYYY-MM-DD.
	EndDate string `json:"endDate"`
}

// BudgetGridRow is a part of [BudgetGrid].
type BudgetGridRow struct {
	// What the row is for: the `total`, one `line`, or `everythingElse`, the cost no line names.
	Type BudgetGridRowType `json:"type"`
	// The value of the split the line is for. Null for the total and for everything else.
	Value *string `json:"value,omitempty"`
	// The team that answers for the line. Null when there is none, and for the total and everything
	// else.
	TeamID *string `json:"teamId,omitempty"`
	// The row's figures, one for each of the grid's `periods` in the same order.
	Cells []BudgetGridCell `json:"cells"`
}

// BudgetLine is a part of [Budget].
type BudgetLine struct {
	// The value of the split the line is for, such as a service's name.
	Value string `json:"value"`
	// The team that answers for the line. Null when there is none.
	TeamID *string `json:"teamId,omitempty"`
	// The notification channels the line's own alerts are sent to, in the order of their IDs.
	ChannelIDs []string `json:"channelIds"`
	// The line's amount for every period. Null when the periods have different amounts.
	Amount *Decimal `json:"amount,omitempty"`
	// The line's amount for each period in the budget's `periods`.
	Amounts []BudgetLineAmount `json:"amounts"`
}

// BudgetLineAmount is a part of [BudgetLine].
type BudgetLineAmount struct {
	// The first day of the period the amount is for. As YYYY-MM-DD.
	StartDate string `json:"startDate"`
	// The line's amount for the period, in the budget's currency.
	Amount Decimal `json:"amount"`
}

// BudgetLineAmountRequest is a part of [BudgetLineRequest].
type BudgetLineAmountRequest struct {
	// The first day of the period the amount is for. As YYYY-MM-DD. Required.
	StartDate string `json:"startDate"`
	// The line's amount for the period, in the budget's currency. 0 or more, below 10^16 and with at
	// most two decimals. Required.
	Amount Decimal `json:"amount"`
}

// BudgetLineRequest is a part of [CreateBudgetRequest].
type BudgetLineRequest struct {
	// The value of the split the line is for, such as a service's name. Each value can stand in one
	// line. At most 512 characters. Required.
	Value string `json:"value"`
	// The team that answers for the line. Left out, there is none.
	TeamID *string `json:"teamId,omitempty"`
	// The notification channels the line's own alerts are sent to. Left out, there are none. At most
	// 20.
	ChannelIDs *[]string `json:"channelIds,omitempty"`
	// One amount for every period. Give this or `Amounts`. Both are taken only when every one of
	// `Amounts` is this amount. 0 or more, below 10^16 and with at most two decimals.
	Amount *Decimal `json:"amount,omitempty"`
	// An amount for each of the budget's periods. Give this or `Amount`. Both are taken only when
	// every one of these is that amount.
	Amounts *[]BudgetLineAmountRequest `json:"amounts,omitempty"`
}

// BudgetPeriod is a part of [Budget].
type BudgetPeriod struct {
	// The first day of the period. As YYYY-MM-DD.
	StartDate string `json:"startDate"`
	// The last day of the period, itself included. As YYYY-MM-DD.
	EndDate string `json:"endDate"`
	// The budget for the period, in its currency or its usage unit.
	Amount Decimal `json:"amount"`
}

// BudgetPeriodRequest is a part of [CreateBudgetRequest].
type BudgetPeriodRequest struct {
	// The first day of the period. The first period starts on the budget's `StartDate`, each later one
	// on the day after the period before ends, as the budget's cadence has it. As YYYY-MM-DD.
	// Required.
	StartDate string `json:"startDate"`
	// The budget for the period, in its currency or its usage unit. More than 0, below 10^16 and with
	// at most two decimals. Required.
	Amount Decimal `json:"amount"`
}

// BudgetVersion is one item of what [Client.ListBudgetVersions] lists.
type BudgetVersion struct {
	// The version's ID.
	ID string `json:"id"`
	// The version's name.
	Name string `json:"name"`
	// Whether it is the version in use. A change to the budget's amounts then changes the version too.
	IsActive bool `json:"isActive"`
	// When the version was saved.
	CreatedAt time.Time `json:"createdAt"`
}

// BudgetVersionDetail is what [Client.GetBudgetVersion] answers.
type BudgetVersionDetail struct {
	// The version's ID.
	ID string `json:"id"`
	// The version's name.
	Name string `json:"name"`
	// Whether it is the version in use. A change to the budget's amounts then changes the version too.
	IsActive bool `json:"isActive"`
	// When the version was saved.
	CreatedAt time.Time `json:"createdAt"`
	// The amount the version keeps for each period, in order.
	Periods []BudgetPeriod `json:"periods"`
	// The amounts the version keeps for the budget's lines, sorted by value. Empty when it keeps none.
	// A line the budget no longer has is not in it.
	Lines []BudgetVersionLine `json:"lines"`

	// ETag is the version this answer holds, for [IfMatch]. Empty on one read from a list.
	ETag string `json:"-"`
}

func (v *BudgetVersionDetail) setETag(etag string) { v.ETag = etag }

// BudgetVersionLine is a part of [BudgetVersionDetail].
type BudgetVersionLine struct {
	// The value of the split the line is for, such as a service's name.
	Value string `json:"value"`
	// The line's amount for every period. Null when the periods have different amounts.
	Amount *Decimal `json:"amount,omitempty"`
	// The line's amount for each period in the version's `periods`.
	Amounts []BudgetLineAmount `json:"amounts"`
}

// BudgetWidget is a part of [DashboardWidget].
type BudgetWidget struct {
	// The budget the widget shows. Null once the budget is deleted.
	BudgetID *string `json:"budgetId,omitempty"`
	// How the widget is drawn: `kpi`, or `table` with a row for each line of the budget.
	Display WidgetDisplay `json:"display"`
}

// BudgetWidgetRequest is a part of [CreateDashboardWidgetRequest].
type BudgetWidgetRequest struct {
	// The budget the widget shows. Required.
	BudgetID string `json:"budgetId"`
	// How the widget is drawn: `kpi`, or `table` with a row for each line of a budget that has lines.
	// `chart` and `changes` are refused. Left out, it is `kpi`.
	Display *WidgetDisplay `json:"display,omitempty"`
}

// BulkUpdateCostAlertsRequest is the body [Client.BulkUpdateCostAlerts] sends.
type BulkUpdateCostAlertsRequest struct {
	// The workspace the cost alerts are in. Empty, it is the client's default workspace
	// ([WithWorkspaceID]).
	WorkspaceID string `json:"workspaceId"`
	// The cost alerts to change. When one of them is not found, none changes. From 1 to 100. Required.
	CostAlertIDs []string `json:"costAlertIds"`
	// Whether the alerts are on. `false` pauses them until they are resumed, `true` resumes those that
	// are paused. Left out, each stays as it is.
	IsEnabled *bool `json:"isEnabled,omitempty"`
	// Whether the alerts are archived. An archived alert keeps its firings and is never checked.
	// `false` brings the archived ones back and resumes them, unless `IsEnabled` is `false` as well.
	// Left out, each stays as it is.
	IsArchived *bool `json:"isArchived,omitempty"`
	// How urgent the alerts are: `info`, `warning` or `critical`. Left out, each stays as it is.
	Severity *CostAlertSeverity `json:"severity,omitempty"`
	// The notification channels every alert is sent to, in place of its current ones. An empty list
	// removes them all. Left out, each keeps its own. At most 20.
	ChannelIDs *[]string `json:"channelIds,omitempty"`
}

// BulkUpdateReportSchedulesRequest is the body [Client.BulkUpdateReportSchedules] sends.
type BulkUpdateReportSchedulesRequest struct {
	// The workspace the report schedules are in. Empty, it is the client's default workspace
	// ([WithWorkspaceID]).
	WorkspaceID string `json:"workspaceId"`
	// The report schedules to change. When one of them is not found, none changes. From 1 to 100.
	// Required.
	ReportScheduleIDs []string `json:"reportScheduleIds"`
	// Whether the report schedules are on. While one is off, no delivery of it is planned. Left out,
	// each stays as it is.
	IsEnabled *bool `json:"isEnabled,omitempty"`
	// The email, Slack or Teams notification channels every report schedule is sent to, in place of
	// its current ones. Left out, each keeps its own. 1 to 20.
	ChannelIDs *[]string `json:"channelIds,omitempty"`
}

// BusinessMetric is what [Client.GetBusinessMetric] answers.
type BusinessMetric struct {
	// The business metric's ID.
	ID string `json:"id"`
	// The workspace the business metric is in.
	WorkspaceID string `json:"workspaceId"`
	// The business metric's name.
	Name string `json:"name"`
	// What the metric counts, in the singular, such as `customer`.
	Unit string `json:"unit"`
	// The labels each value can carry, such as `customer` or `region`.
	LabelColumns []string `json:"labelColumns"`
	// When the business metric was created.
	CreatedAt time.Time `json:"createdAt"`
	// When the business metric last changed. Null before the first change.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// How days add up to a longer period in a cost report: `sum`, `average`, `maximum`, `minimum` or
	// `last`.
	RollUp MetricRollUp `json:"rollUp"`
	// What a day without a value counts as: `none`, `zero`, or `carryForward` for the last value of
	// the 92 days before.
	GapFill MetricGapFill `json:"gapFill"`
	// What each value is for: a `day`, or an `hour` in UTC. A day of a metric by the hour is made from
	// its hours as `RollUp` says.
	Granularity MetricGranularity `json:"granularity"`
	// What the metric is filled from: a connection, or the workspace's own AI usage. Its values cannot
	// be imported meanwhile. Null when nothing fills it.
	Source *BusinessMetricSource `json:"source,omitempty"`

	// ETag is the version this answer holds, for [IfMatch]. Empty on one read from a list.
	ETag string `json:"-"`
}

func (v *BusinessMetric) setETag(etag string) { v.ETag = etag }

// BusinessMetricImport is what [Client.ImportBusinessMetricValues] answers.
type BusinessMetricImport struct {
	// How many of the values are new to the metric.
	CreatedCount int `json:"createdCount"`
	// How many of the values took the place of a different amount.
	UpdatedCount int `json:"updatedCount"`
	// How many of the values the metric already had with the same amount.
	UnchangedCount int `json:"unchangedCount"`
}

// BusinessMetricSource is what [Client.SetBusinessMetricSource] answers.
type BusinessMetricSource struct {
	// What fills the metric: `connection`, one of the organization's connections, or `aiUsage`, the AI
	// usage the workspace's own tools report.
	Type BusinessMetricSourceType `json:"type"`
	// The connection the metric is filled from. Null when the workspace's own AI usage fills it.
	ConnectionID *string `json:"connectionId,omitempty"`
	// The connection's name. Null when the workspace's own AI usage fills the metric.
	ConnectionName *string `json:"connectionName,omitempty"`
	// The connection's provider, such as `metronome`, which names the form `Query` has. Null when the
	// workspace's own AI usage fills the metric.
	Provider *ProviderKey `json:"provider,omitempty"`
	// What is read, under the name of its source. It is in normal form, with every field filled in, so
	// it can differ from what was sent.
	Query BusinessMetricSourceQuery `json:"query"`
	// How far the reading is: `pending` until every finished day is read, then `current`, or `failed`
	// when the last read failed. The values read before a failure stay.
	Status BusinessMetricSourceStatus `json:"status"`
	// The first day that is read. As YYYY-MM-DD.
	ReadFromDate string `json:"readFromDate"`
	// The last day read in full. Null until the first read succeeds. As YYYY-MM-DD.
	CompleteThroughDate *string `json:"completeThroughDate,omitempty"`
	// When a read last succeeded. Null before the first one does.
	LastSucceededAt *time.Time `json:"lastSucceededAt,omitempty"`
	// When a read was last tried. Null before the first one.
	LastAttemptAt *time.Time `json:"lastAttemptAt,omitempty"`
	// The code of the failure, such as `query_refused`, `connection_refused`, `scope_missing`,
	// `throttled` or `unavailable`. New codes can be added. Null unless `Status` is `failed`.
	LastErrorCode *BusinessMetricSourceErrorCode `json:"lastErrorCode,omitempty"`
	// What went wrong, in one sentence for a person to read. Null unless `Status` is `failed`.
	LastErrorMessage *string `json:"lastErrorMessage,omitempty"`
}

// BusinessMetricSourceQuery is a part of [BusinessMetricSource].
type BusinessMetricSourceQuery struct {
	// An Amplitude query: the users of a project, or one event.
	Amplitude *AmplitudeMetricQuery `json:"amplitude,omitempty"`
	// An Amazon CloudWatch query: one metric's daily statistic, or an aggregate of many with Metrics
	// Insights.
	AWS *AWSMetricQuery `json:"aws,omitempty"`
	// The columns of a BigQuery table.
	BigQueryTable *BigQueryTableMetricQuery `json:"bigQueryTable,omitempty"`
	// A ClickHouse Cloud query endpoint.
	ClickHouseCloud *ClickHouseCloudMetricQuery `json:"clickHouseCloud,omitempty"`
	// A usage metric Cursor reports.
	Cursor *CursorMetricQuery `json:"cursor,omitempty"`
	// A Datadog query: one metric, or the pipelines of CI Visibility.
	Datadog *DatadogMetricQuery `json:"datadog,omitempty"`
	// A usage metric GitHub reports.
	GitHub *GitHubMetricQuery `json:"gitHub,omitempty"`
	// A Google Cloud Monitoring query: a time series by its filter, or PromQL.
	GCP *GCPMetricQuery `json:"gcp,omitempty"`
	// The columns of a sheet.
	GoogleSheets *GoogleSheetsMetricQuery `json:"googleSheets,omitempty"`
	// The tokens or the cost Langfuse recorded, by feature.
	Langfuse *LangfuseMetricQuery `json:"langfuse,omitempty"`
	// A usage metric a LiteLLM proxy reports.
	LiteLlm *LiteLlmMetricQuery `json:"liteLlm,omitempty"`
	// What Metronome invoiced, or the usage it metered.
	Metronome *MetronomeMetricQuery `json:"metronome,omitempty"`
	// The columns of Parquet files.
	ParquetFiles *ParquetFilesMetricQuery `json:"parquetFiles,omitempty"`
	// The columns of a Snowflake table.
	Snowflake *SnowflakeMetricQuery `json:"snowflake,omitempty"`
	// A Tsuga query over metrics, logs or traces.
	Tsuga *TsugaMetricQuery `json:"tsuga,omitempty"`
	// The AI usage the workspace's own tools report.
	AIUsage *AIUsageMetricQuery `json:"aiUsage,omitempty"`
}

// BusinessMetricSourceQueryRequest is a part of [SetBusinessMetricSourceRequest].
type BusinessMetricSourceQueryRequest struct {
	// An Amplitude query: the users of a project, or one event.
	Amplitude *AmplitudeMetricQueryRequest `json:"amplitude,omitempty"`
	// An Amazon CloudWatch query: one metric's daily statistic, or an aggregate of many with Metrics
	// Insights.
	AWS *AWSMetricQueryRequest `json:"aws,omitempty"`
	// The columns of a BigQuery table.
	BigQueryTable *BigQueryTableMetricQueryRequest `json:"bigQueryTable,omitempty"`
	// A ClickHouse Cloud query endpoint.
	ClickHouseCloud *ClickHouseCloudMetricQueryRequest `json:"clickHouseCloud,omitempty"`
	// A usage metric Cursor reports.
	Cursor *CursorMetricQueryRequest `json:"cursor,omitempty"`
	// A Datadog query: one metric, or the pipelines of CI Visibility.
	Datadog *DatadogMetricQueryRequest `json:"datadog,omitempty"`
	// A usage metric GitHub reports.
	GitHub *GitHubMetricQueryRequest `json:"gitHub,omitempty"`
	// A Google Cloud Monitoring query: a time series by its filter, or PromQL.
	GCP *GCPMetricQueryRequest `json:"gcp,omitempty"`
	// The columns of a sheet.
	GoogleSheets *GoogleSheetsMetricQueryRequest `json:"googleSheets,omitempty"`
	// The tokens or the cost Langfuse recorded, by feature.
	Langfuse *LangfuseMetricQueryRequest `json:"langfuse,omitempty"`
	// A usage metric a LiteLLM proxy reports.
	LiteLlm *LiteLlmMetricQueryRequest `json:"liteLlm,omitempty"`
	// What Metronome invoiced, or the usage it metered.
	Metronome *MetronomeMetricQueryRequest `json:"metronome,omitempty"`
	// The columns of Parquet files.
	ParquetFiles *ParquetFilesMetricQueryRequest `json:"parquetFiles,omitempty"`
	// The columns of a Snowflake table.
	Snowflake *SnowflakeMetricQueryRequest `json:"snowflake,omitempty"`
	// A Tsuga query over metrics, logs or traces.
	Tsuga *TsugaMetricQueryRequest `json:"tsuga,omitempty"`
	// The AI usage the workspace's own tools report.
	AIUsage *AIUsageMetricQueryRequest `json:"aiUsage,omitempty"`
}

// BusinessMetricValue is one item of what [Client.ListBusinessMetricValues] lists.
type BusinessMetricValue struct {
	// The day the value is for. As YYYY-MM-DD.
	Date string `json:"date"`
	// The quantity of the day, or of the hour when `Hour` names one, in the metric's unit.
	Amount Decimal `json:"amount"`
	// The value's labels, by the names in the metric's `labelColumns`. An empty label is left out.
	Labels map[string]string `json:"labels"`
	// The hour, as the UTC instant it starts at. Null for a figure by the day.
	Hour *time.Time `json:"hour,omitempty"`
}

// BusinessMetricValueRequest is a part of [ImportBusinessMetricValuesRequest].
type BusinessMetricValueRequest struct {
	// The day the value is for, from 2000-01-01 to 2100-12-31. Required. As YYYY-MM-DD. Required.
	Date string `json:"date"`
	// The hour the value is for, as the UTC instant it starts at, such as `2026-12-01T14:00:00Z`. It
	// is a whole hour and has to fall on `Date` in UTC. Required for a metric by the hour, refused for
	// one by the day.
	Hour *time.Time `json:"hour,omitempty"`
	// The quantity of the day or hour. Required, 0 or more, below 10^20 and with at most 8 decimal
	// places. Required.
	Amount Decimal `json:"amount"`
	// The value's labels, by the names in the metric's `labelColumns`. A label left out stays empty,
	// null is refused, and spaces around a value are removed. At most 100 characters each.
	Labels *map[string]string `json:"labels,omitempty"`
}

// BusinessMetricValuesDeleted is what [Client.DeleteBusinessMetricValues] answers.
type BusinessMetricValuesDeleted struct {
	// How many values by the day were deleted. The hours of a metric by the hour go with their days
	// and are not counted.
	DeletedCount int `json:"deletedCount"`
}

// CSVColumnMapping is a part of [CustomProviderSetup].
type CSVColumnMapping struct {
	// The header of the column each FOCUS cost field is read from, by the field's name, such as
	// `BilledCost`. `ChargePeriodStart` and `BilledCost` are required here, and `BillingCurrency`,
	// `ServiceName` and `ChargeCategory` either here or in `Values`. A header has at most 255
	// characters.
	Columns map[string]string `json:"columns"`
	// The value each FOCUS cost field has on every row, by the field's name. A date and an amount come
	// from a column. A value has at most 500 characters.
	Values map[string]string `json:"values"`
	// The headers of the columns to keep as tags, each header the tag's key. At most 128, of at most
	// 128 characters each.
	Tags []string `json:"tags"`
	// What separates the columns: a comma, a semicolon, a tab or a vertical bar.
	Delimiter string `json:"delimiter"`
	// What separates the decimals of a number: a point or a comma.
	DecimalSeparator string `json:"decimalSeparator"`
	// How dates are written, such as `dd.MM.yyyy` for 31.12.2026. `iso8601` is a date and time as ISO
	// 8601 writes it, year first.
	DateFormat CSVDateFormat `json:"dateFormat"`
	// Whether the column of `ChargePeriodEnd` names the last day a charge covers instead of the day
	// after it.
	IsPeriodEndInclusive bool `json:"isPeriodEndInclusive"`
	// The text encoding of the file: `utf-8` or `windows-1252`.
	Encoding CSVEncoding `json:"encoding"`
}

// CSVColumnMappingRequest is a part of [CustomProviderSetupRequest].
type CSVColumnMappingRequest struct {
	// The header of the column each FOCUS cost field is read from, by the field's name, such as
	// `BilledCost`. `ChargePeriodStart` and `BilledCost` are required here, and `BillingCurrency`,
	// `ServiceName` and `ChargeCategory` either here or in `Values`. A header has at most 255
	// characters. Required.
	Columns map[string]string `json:"columns"`
	// The value each FOCUS cost field has on every row, by the field's name. A date and an amount come
	// from a column. Left out, it is empty. A value has at most 500 characters.
	Values *map[string]string `json:"values,omitempty"`
	// The headers of the columns to keep as tags, each header the tag's key. Left out, it is empty. At
	// most 128, of at most 128 characters each.
	Tags *[]string `json:"tags,omitempty"`
	// What separates the columns: a comma, a semicolon, a tab or a vertical bar. Left out, it is a
	// comma.
	Delimiter *string `json:"delimiter,omitempty"`
	// What separates the decimals of a number: a point or a comma. Left out, it is a point.
	DecimalSeparator *string `json:"decimalSeparator,omitempty"`
	// How dates are written, such as `dd.MM.yyyy` for 31.12.2026. `iso8601` is a date and time as ISO
	// 8601 writes it, year first. Left out, it is `yyyy-MM-dd`.
	DateFormat *CSVDateFormat `json:"dateFormat,omitempty"`
	// Whether the column of `ChargePeriodEnd` names the last day a charge covers instead of the day
	// after it. Left out, it is `false`.
	IsPeriodEndInclusive *bool `json:"isPeriodEndInclusive,omitempty"`
	// The text encoding of the file: `utf-8` or `windows-1252`. Left out, it is `utf-8`.
	Encoding *CSVEncoding `json:"encoding,omitempty"`
}

// Calculation is what [Client.GetCalculation] answers.
type Calculation struct {
	// The calculation's ID.
	ID string `json:"id"`
	// The workspace the calculation is in.
	WorkspaceID string `json:"workspaceId"`
	// The calculation's name.
	Name string `json:"name"`
	// What the calculation is for, in the words of whoever keeps it. Null when it has none.
	Description *string `json:"description,omitempty"`
	// The inputs of the formula, in the order of their letters.
	Inputs []CalculationInput `json:"inputs"`
	// The formula, such as `A / (A + B)`. Its letters name the inputs.
	Formula string `json:"formula"`
	// How the figure is shown: as a `number`, or as a `percent`, whose formula gives a part of 1, so a
	// result of 0.75 is answered as `75`.
	Display CalculationDisplay `json:"display"`
	// How many units the figure is for: 1, 100, 1000, 1000000 or 1000000000. Always `1` for a
	// `percent`.
	Scale int `json:"scale"`
	// When the calculation was created.
	CreatedAt time.Time `json:"createdAt"`
	// When the calculation last changed. Null before the first change.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`

	// ETag is the version this answer holds, for [IfMatch]. Empty on one read from a list.
	ETag string `json:"-"`
}

func (v *Calculation) setETag(etag string) { v.ETag = etag }

// CalculationData is what [Client.GetCalculationData] answers.
type CalculationData struct {
	// The calculation's ID.
	CalculationID string `json:"calculationId"`
	// The calculation's name.
	CalculationName string `json:"calculationName"`
	// How the figure is shown: as a `number`, or as a `percent`, whose every figure here is in
	// percent, so `75` is 75 percent.
	Display CalculationDisplay `json:"display"`
	// How many units the figure is for. Every figure here is already multiplied by it.
	Scale int `json:"scale"`
	// The unit of the figure: a currency code, a usage unit, or one per the other. Null for a plain
	// ratio.
	Unit *string `json:"unit,omitempty"`
	// The figure over the whole window. Null when there is none, such as after a division by zero.
	Total *Decimal `json:"total,omitempty"`
	// The figure in each bin of the cost report. Empty for a report that shows a running total, and
	// when `ErrorMessage` says why there is no figure.
	Series []ReportFormulaPoint `json:"series"`
	// The figure over the window the cost report compares with, through the matching day when
	// `ComparedThroughDate` is set. Null when the report compares none, and when the plan cut one of
	// the two windows.
	PreviousTotal *Decimal `json:"previousTotal,omitempty"`
	// The figure over the window through `ComparedThroughDate`, to compare with `PreviousTotal`. Null
	// when the whole windows are compared, where `Total` is that figure.
	ComparedTotal *Decimal `json:"comparedTotal,omitempty"`
	// The last day the comparison covers, when the window holds later days whose cost is still
	// arriving. Null when the whole windows are compared. As YYYY-MM-DD.
	ComparedThroughDate *string `json:"comparedThroughDate,omitempty"`
	// The first day of the window. As YYYY-MM-DD.
	StartDate string `json:"startDate"`
	// The last day of the window, itself included. As YYYY-MM-DD.
	EndDate string `json:"endDate"`
	// The first day the plan lets you read, when the window began before it. Null when the whole
	// window was read. As YYYY-MM-DD.
	HistoryStartDate *string `json:"historyStartDate,omitempty"`
	// How the figure is split over time, such as `day` or `month`.
	Granularity Granularity `json:"granularity"`
	// The figure over the whole window for each group of the cost report, worked out from the group's
	// own cost. Empty when the report has no grouping, and when an input cannot be read.
	Breakdown []ReportFormulaGroup `json:"breakdown"`
	// Why there is no figure, such as an input the token may not read or units that cannot be
	// combined. Null when nothing is wrong.
	ErrorMessage *string `json:"errorMessage,omitempty"`
}

// CalculationInput is a part of [Calculation].
type CalculationInput struct {
	// The letter the formula names the input by, from `A` to `D`.
	Letter string `json:"letter"`
	// Which of the cost report's cost the input counts, as the cost filter document. Null when it
	// counts all of it.
	Filter *string `json:"filter,omitempty"`
	// What the input adds up: `cost`, `usage`, `normalizedUsage` or `count`.
	Measure CostMeasure `json:"measure"`
}

// CalculationInputRequest is a part of [CreateCalculationRequest].
type CalculationInputRequest struct {
	// The letter the formula names the input by, from `A` to `D`. Each can stand once. Required.
	Letter string `json:"letter"`
	// Which of the cost report's cost the input counts, as CQL such as `tags->>'ai:token_type' =
	// 'cache_read'` or as the cost filter document. Left out, it counts all of it.
	Filter *string `json:"filter,omitempty"`
	// What the input adds up: `cost`, `usage`, `normalizedUsage` or `count`. Left out, it is `cost`.
	Measure *CostMeasure `json:"measure,omitempty"`
}

// ChangeEvent is one item of what [Client.ListChangeEvents] lists.
type ChangeEvent struct {
	// The change event's ID. It stays the same each time the event is read again from its source.
	ID string `json:"id"`
	// The connection the change event was read through.
	ConnectionID string `json:"connectionId"`
	// What happened: a `deployment` to production, a `pullRequestMerged` into the default branch, a
	// `commitmentStarted` or a `commitmentEnded`.
	Type ChangeEventType `json:"type"`
	// What it happened to: the repository, as `owner/name`, or the commitment's name, or its ID when
	// it has none.
	Subject string `json:"subject"`
	// The environment of a deployment, the number of a pull request such as `#42`, or the type of a
	// commitment, as `GET /v1/commitments` has it, and `commitment` for one of no known type.
	Label string `json:"label"`
	// The address of the deployment or pull request. Null for a commitment, which has none.
	URL *string `json:"url,omitempty"`
	// When it happened. A chart marks it on that UTC day.
	OccurredAt time.Time `json:"occurredAt"`
}

// ClickHouseCloudMetricQuery is a part of [BusinessMetricSourceQuery].
type ClickHouseCloudMetricQuery struct {
	// The ID of the query endpoint, a UUID.
	EndpointID string `json:"endpointId"`
}

// ClickHouseCloudMetricQueryRequest is a part of [BusinessMetricSourceQueryRequest].
type ClickHouseCloudMetricQueryRequest struct {
	// The ID of the query endpoint, a UUID. Required.
	EndpointID string `json:"endpointId"`
}

// CollectionMonth is a part of [CollectionStatus].
type CollectionMonth struct {
	// The month, as `YYYY-MM`.
	Month string `json:"month"`
	// Whether any cost was collected for the month.
	IsImported bool `json:"isImported"`
	// Whether some of the month's days are being collected now. Its records and amounts are what has
	// arrived so far.
	IsImporting bool `json:"isImporting"`
	// How many cost records the month has now. It does not prove the month is complete.
	RecordCount int64 `json:"recordCount"`
	// When cost of the month was last imported. Null when none was.
	LastImportedAt *time.Time `json:"lastImportedAt,omitempty"`
	// Whether the month is older than the first collection reached, so that only a sync with
	// `isFullSync` collects it.
	IsOnRequest bool `json:"isOnRequest"`
	// The latest time the month was collected again after it closed. Null when it was not.
	Restatement *Restatement `json:"restatement,omitempty"`
	// The month's billed cost, one amount per billing currency. Empty when the month has no records,
	// null when amounts are withheld.
	Amounts []CurrencyAmount `json:"amounts,omitzero"`
	// How the month compares with the provider's own total.
	ProviderTotal ProviderTotal `json:"providerTotal"`
	// For cost billed by the month, what the month's days were estimated at before the bill came,
	// against what was billed, one entry per billing currency. Empty when nothing was estimated, null
	// when amounts are withheld.
	Settlements []MonthSettlement `json:"settlements,omitzero"`
}

// CollectionStatus is what [Client.GetConnectionCollectionStatus] answers.
type CollectionStatus struct {
	// How fresh the connection's cost is and what is expected next.
	Summary CollectionStatusSummary `json:"summary"`
	// Why every amount is null for this token: `partOfConnection` when it reads only a part of the
	// connection's cost or none. Null when amounts are shown, which takes managing connections
	// (`manageConnections`) or reading the connection's whole cost in your workspaces (`viewCosts`).
	AmountsWithheldReason *AmountsWithheldReason `json:"amountsWithheldReason,omitempty"`
	// The months your plan reaches back to, the current one first.
	Months []CollectionMonth `json:"months"`
	// The days, or whole months for cost that arrives by the month, that nothing was collected for,
	// oldest first. A missing range does not mean the provider had no cost. Always empty for uploads.
	MissingRanges []MissingRange `json:"missingRanges"`
}

// CollectionStatusSummary is one item of what [Client.ListCollectionStatus] lists.
type CollectionStatusSummary struct {
	// The connection's ID.
	ConnectionID string `json:"connectionId"`
	// The connection's name.
	ConnectionName string `json:"connectionName"`
	// The provider's key, such as `aws`.
	Provider ProviderKey `json:"provider"`
	// Where the connection stands: `pending`, `connecting`, `active`, `syncing`, `error` or
	// `disabled`. A disabled one is not collected.
	Status ConnectionStatus `json:"status"`
	// How the cost arrives: `hourly`, `daily`, `monthToDate` for the running month read again each
	// time, `monthlyInvoice` once the provider has billed the month, or `onUpload` when you send it.
	Cadence DeliveryCadence `json:"cadence"`
	// What one delivery covers: a `day` or a `month`.
	Period DeliveryPeriod `json:"period"`
	// Whether Costnative also reads the provider's own total for each month, to compare its figures
	// with.
	HasProviderTotal bool `json:"hasProviderTotal"`
	// When cost was last imported. Null before the first import.
	LastImportedAt *time.Time `json:"lastImportedAt,omitempty"`
	// The latest day with imported cost. Null before the first import. As YYYY-MM-DD.
	DataThroughDate *string `json:"dataThroughDate,omitempty"`
	// The delivery expected next. Null while the connection is not collecting, and for uploads until
	// they follow a rhythm.
	NextDelivery *NextDelivery `json:"nextDelivery,omitempty"`
	// How many days the next delivery is past its due day, negative before that day. Null when none is
	// due.
	DaysOverdue *int `json:"daysOverdue,omitempty"`
	// Whether the next delivery is so far overdue that Costnative sends a notice about it.
	IsLate bool `json:"isLate"`
	// Whether the first import has not finished yet.
	IsAwaitingFirstImport bool `json:"isAwaitingFirstImport"`
	// How the last collection ended: `completed`, `partiallyCompleted` when it left rows out, or
	// `failed`. Null before the first.
	LastSyncStatus *SyncRunStatus `json:"lastSyncStatus,omitempty"`
	// What made the last collection fail: `throttled`, `quotaExceeded`, `restatementRefused`,
	// `collectionStopped` or `processingFailed`. Null when it did not fail, and for any other failure.
	LastSyncFailureReason *SyncFailureReason `json:"lastSyncFailureReason,omitempty"`
	// Why an enabled connection collects nothing on its own: `connectionLimit` when your organization
	// has more connections than its plan allows, or `automaticSyncOffInWorkspaces` when every
	// workspace it feeds turned automatic syncing off. Null while nothing holds it back.
	NotCollectingReason *NotCollectingReason `json:"notCollectingReason,omitempty"`
}

// Commitment is one item of what [Client.ListCommitments] lists.
type Commitment struct {
	// The provider's own ID of the commitment, such as a Savings Plan's ARN or an Azure reservation's
	// resource ID.
	ID string `json:"id"`
	// The connection the commitment comes from.
	ConnectionID string `json:"connectionId"`
	// The connection's name.
	ConnectionName string `json:"connectionName"`
	// The provider's key, such as `aws`.
	Provider ProviderKey `json:"provider"`
	// What the commitment is: `reservation`, `savingsPlan`, `committedUseDiscount`, or
	// `consumptionCommitment` for an amount to spend with Azure.
	Type CommitmentType `json:"type"`
	// What the commitment is for, as the provider names it. Null when it names nothing.
	Description *string `json:"description,omitempty"`
	// The provider's own ID of the account that holds the commitment. Null when the provider names
	// none.
	AccountID *string `json:"accountId,omitempty"`
	// The provider's region. Null when the provider names none.
	Region *string `json:"region,omitempty"`
	// The provider's name for the service. Null when the provider names none.
	ServiceName *string `json:"serviceName,omitempty"`
	// How close the commitment is to its end: `active`, `expiring` within the workspace's notice
	// period, `expired`, or `unknown` when the provider states no end.
	Status CommitmentExpiryStatus `json:"status"`
	// The provider's own word for its state, such as `Active` or `Retired`. Null when it states none.
	ProviderStatus *string `json:"providerStatus,omitempty"`
	// When the commitment starts. Null when the provider does not say.
	StartsAt *time.Time `json:"startsAt,omitempty"`
	// When the commitment ends. Null when the provider does not say.
	EndsAt *time.Time `json:"endsAt,omitempty"`
	// How many whole days are left until it ends. Negative once it has ended. Null when it has no end.
	DaysUntilExpiry *int `json:"daysUntilExpiry,omitempty"`
	// How many years it runs: `1`, `3` or `5`. Null for any other length, and when its start or end is
	// not known.
	TermYears *int `json:"termYears,omitempty"`
	// How it is paid: `allUpfront`, `partialUpfront` or `noUpfront`. Null when the provider does not
	// say.
	PaymentOption *CommitmentPaymentOption `json:"paymentOption,omitempty"`
	// What the commitment costs an hour, in `Currency`. Null when it is not known, and for a
	// `consumptionCommitment`.
	HourlyCommitment *Decimal `json:"hourlyCommitment,omitempty"`
	// What the commitment costs from start to end, in `Currency`. For a `consumptionCommitment`, the
	// amount to spend. Null when it is not known.
	FullTermCost *Decimal `json:"fullTermCost,omitempty"`
	// How much of the commitment was used from `UtilizationStartDate` to `UtilizationEndDate`, in
	// percent. For a `consumptionCommitment`, how much of the amount is spent. Null when the provider
	// does not say.
	UtilizationPercent *float64 `json:"utilizationPercent,omitempty"`
	// What the unused part cost from `UtilizationStartDate` to `UtilizationEndDate`, in `Currency`.
	// Null when it is not known.
	UnusedCost *Decimal `json:"unusedCost,omitempty"`
	// What is left to spend of a `consumptionCommitment`, in `Currency`. Null for every other type,
	// and when the provider does not say.
	RemainingAmount *Decimal `json:"remainingAmount,omitempty"`
	// The currency of the amounts, as an ISO 4217 code. Null when neither the provider nor the bill
	// states one.
	Currency *string `json:"currency,omitempty"`
	// The first day of the 30-day window the use was measured over. As YYYY-MM-DD.
	UtilizationStartDate string `json:"utilizationStartDate"`
	// The last day of the window the use was measured over, itself included. As YYYY-MM-DD.
	UtilizationEndDate string `json:"utilizationEndDate"`
	// When the commitment was last read from the provider.
	LastReadAt time.Time `json:"lastReadAt"`
}

// CommitmentCoverage is what [Client.GetCommitmentCoverage] answers.
type CommitmentCoverage struct {
	// The workspace read.
	WorkspaceID string `json:"workspaceId"`
	// The first day of the window. As YYYY-MM-DD.
	StartDate string `json:"startDate"`
	// The last day of the window, itself included. As YYYY-MM-DD.
	EndDate string `json:"endDate"`
	// The currency of the amounts, as an ISO 4217 code. Null when the window holds more than one
	// currency and the workspace converts none.
	Currency *string `json:"currency,omitempty"`
	// How the figures are split over time, such as `day` or `month`.
	Granularity Granularity `json:"granularity"`
	// What each entry is for beside its provider, such as `region`. With `provider` it is the provider
	// alone.
	GroupBy CommitmentGrouping `json:"groupBy"`
	// The figures for each date, provider and group, oldest first.
	Series []CommitmentFigures `json:"series"`
	// The figures over the whole window for each provider and group, the largest group first, or by
	// provider name when grouped by provider.
	Totals []CommitmentFigures `json:"totals"`
	// How many of the smallest groups both lists leave out.
	OmittedGroupCount int `json:"omittedGroupCount"`
	// The first day the plan lets you read, when the window began before it. Null when the whole
	// window was read. As YYYY-MM-DD.
	HistoryStartDate *string `json:"historyStartDate,omitempty"`
	// The cost in other billing currencies that no exchange rate converts, by currency. No other
	// figure counts it.
	Unconverted []CurrencyAmount `json:"unconverted"`
}

// CommitmentFigures is a part of [CommitmentCoverage].
type CommitmentFigures struct {
	// The first day the figures cover, in steps of `granularity`. Null for the whole window. As
	// YYYY-MM-DD.
	Date *string `json:"date,omitempty"`
	// The provider's key, such as `aws`.
	Provider ProviderKey `json:"provider"`
	// The account, service, region, commitment type or commitment the figures are for. Null when they
	// are grouped by provider alone.
	Group *CommitmentGroup `json:"group,omitempty"`
	// What the usage a commitment covered would have cost on demand.
	CoveredOnDemandCost Decimal `json:"coveredOnDemandCost"`
	// What the eligible usage would have cost on demand, covered or not. Eligible is the usage of the
	// services a commitment covered in the window, or all usage with `onDemandScope=all`, without Spot
	// and marketplace purchases. Grouped by commitment type or commitment, only the covered usage
	// counts.
	EligibleOnDemandCost Decimal `json:"eligibleOnDemandCost"`
	// What the eligible usage cost as effective cost, with commitment fees and the unused part of the
	// commitments. Grouped by account, service or region, the unused part is left out.
	ActualCost Decimal `json:"actualCost"`
	// The effective cost of the usage a commitment covered.
	UsedCommitmentCost Decimal `json:"usedCommitmentCost"`
	// What was paid for commitments nobody used. Null when the provider does not say, when grouped by
	// account, service or region, with a `filter`, and when the token does not see all of the
	// workspace's cost.
	UnusedCost *Decimal `json:"unusedCost,omitempty"`
	// How much of `EligibleOnDemandCost` a commitment covered, in percent. Null when nothing was
	// eligible, and when grouped by commitment type or commitment.
	CoveragePercent *float64 `json:"coveragePercent,omitempty"`
	// How much less the eligible usage cost than on demand, in percent. Null when nothing was
	// eligible, and for a Google Cloud account, service or region with a commitment fee of the older
	// billing model.
	EffectiveSavingsRatePercent *float64 `json:"effectiveSavingsRatePercent,omitempty"`
	// How much of the commitments was used, in percent. Null when `UnusedCost` is, so also with a
	// `filter`, and when no commitment was billed.
	UtilizationPercent *float64 `json:"utilizationPercent,omitempty"`
}

// CommitmentGroup is a part of [CommitmentFigures].
type CommitmentGroup struct {
	// The group's value, such as an account's ID. Empty for cost that names none, such as usage
	// without a region.
	Value string `json:"value"`
	// The account's name on the bill. Null when it has none, and for every other grouping.
	Name *string `json:"name,omitempty"`
}

// CommitmentPage is what [Client.ListCommitments] answers.
type CommitmentPage struct {
	Page[Commitment]
	// What the whole workspace's list leaves out, whatever the page and the filters.
	Meta CommitmentPageMeta `json:"meta"`
}

// CommitmentPageMeta is a part of [CommitmentPage].
type CommitmentPageMeta struct {
	// The workspace's Azure connections whose last check was refused the commitments they hold, by
	// name. The list has none of theirs, so an empty list does not mean that they hold none. Only
	// Azure connections are named today: a connection of another provider that refuses the read is
	// not. Empty when no check was refused.
	UnreadConnections []UnreadCommitmentConnection `json:"unreadConnections"`
}

// Connection is what [Client.GetConnection] answers.
type Connection struct {
	// The connection's ID.
	ID string `json:"id"`
	// What kind of provider it is: `cloud`, `platform`, `saas` or `custom`.
	Category ProviderCategory `json:"category"`
	// The provider's key, such as `aws`.
	Provider ProviderKey `json:"provider"`
	// The connection's name, which is the provider's name until someone gives it another. Several
	// connections may share one.
	Name string `json:"name"`
	// What the connection is for, in the words of whoever keeps it. Null when it has none.
	Description *string `json:"description,omitempty"`
	// Where the connection stands: `pending`, `connecting`, `active`, `syncing`, `error` or
	// `disabled`. A disabled one is not collected.
	Status ConnectionStatus `json:"status"`
	// The provider's own ID of the connected account, such as an AWS account ID or an Azure tenant ID.
	// Null when none is known.
	AccountID *string `json:"accountId,omitempty"`
	// When the last collection ended, whether or not it brought cost. Null before the first.
	LastSyncAt *time.Time `json:"lastSyncAt,omitempty"`
	// How the last collection ended: `completed`, `partiallyCompleted` when it left rows out, or
	// `failed`. Null before the first.
	LastSyncStatus *SyncRunStatus `json:"lastSyncStatus,omitempty"`
	// What made the last collection fail: `throttled`, `quotaExceeded`, `restatementRefused`,
	// `collectionStopped` or `processingFailed`. Null when it did not fail, and for any other failure,
	// which `LastSyncErrorMessage` explains.
	LastSyncFailureReason *SyncFailureReason `json:"lastSyncFailureReason,omitempty"`
	// Why the last collection failed. Null when it did not.
	LastSyncErrorMessage *string `json:"lastSyncErrorMessage,omitempty"`
	// When the next collection is due. Null when none is scheduled.
	NextSyncAt *time.Time `json:"nextSyncAt,omitempty"`
	// Why an enabled connection collects nothing on its own: `connectionLimit` when your organization
	// has more connections than its plan allows, or `automaticSyncOffInWorkspaces` when every
	// workspace it feeds turned automatic syncing off. Null while nothing holds it back.
	NotCollectingReason *NotCollectingReason `json:"notCollectingReason,omitempty"`
	// How often the connection is collected on its own, in minutes. It is kept, and has no effect,
	// while `IsAutomaticSyncEnabled` is `false`.
	SyncIntervalMinutes int `json:"syncIntervalMinutes"`
	// Whether Costnative collects the connection on its own. Off, it is collected only on request.
	IsAutomaticSyncEnabled bool `json:"isAutomaticSyncEnabled"`
	// Whether the connection's cost is also kept by the UTC hour, for the past 62 days, to read with
	// `granularity=hour`.
	CollectHourly bool `json:"collectHourly"`
	// Whether totals and tracked spend leave the connection's cost out unless a read names it, because
	// it repeats the bill of another connection.
	RepeatsConnectedBill bool `json:"repeatsConnectedBill"`
	// How the connection signs in: `federated`, where your account trusts Costnative and no secret is
	// stored, or `providerDefault`, the provider's own way, which is also the answer where nothing
	// signs in.
	AuthenticationMethod ConnectionAuthenticationMethod `json:"authenticationMethod"`
	// What the last check found of the credentials: `working`, `degraded` when they work but expire
	// within days or miss a permission, `failed`, or `unchecked` before the first check and where
	// there are none.
	CredentialStatus ConnectionCredentialStatus `json:"credentialStatus"`
	// When the credentials were last checked. Null before the first check.
	CredentialCheckedAt *time.Time `json:"credentialCheckedAt,omitempty"`
	// What the connection reads and how, by the names in the provider's `settingFields`, as a create
	// and an update take them. Empty when it has none. The credentials are never answered.
	Settings map[string]string `json:"settings"`
	// What the uploads of a custom provider hold and how they are read. Null for every other provider.
	CustomProvider *CustomProviderSetup `json:"customProvider,omitempty"`
	// Whether it is the sample connection a new organization starts with. Its cost is made up, it
	// takes no upload, and it is removed once the organization adds a connection of its own.
	IsSample bool `json:"isSample"`
	// When the connection was created.
	CreatedAt time.Time `json:"createdAt"`
	// When the connection last changed. Null before the first change.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`

	// ETag is the version this answer holds, for [IfMatch]. Empty on one read from a list.
	ETag string `json:"-"`
}

func (v *Connection) setETag(etag string) { v.ETag = etag }

// ConnectionCost is a part of [CostSummary].
type ConnectionCost struct {
	// The connection's ID.
	ConnectionID string `json:"connectionId"`
	// The connection's name.
	ConnectionName string `json:"connectionName"`
	// The provider's key, such as `aws`.
	Provider ProviderKey `json:"provider"`
	// The billing currency of the cost, as an ISO 4217 code. Null unless the window holds more than
	// one currency and the workspace converts none, when a connection billed in several has an entry
	// for each.
	Currency *string `json:"currency,omitempty"`
	// The connection's cost over the window.
	Cost Decimal `json:"cost"`
}

// ConnectionSync is what [Client.SyncConnection] answers.
type ConnectionSync struct {
	// The sync's ID. Null until it ends.
	ID *string `json:"id,omitempty"`
	// Where the sync stands: `pending` from when it was asked for until it ends, `completed`,
	// `partiallyCompleted` when some rows could not be imported, or `failed`.
	Status ConnectionSyncStatus `json:"status"`
	// When the sync started, or was asked for while it is `pending`.
	StartedAt time.Time `json:"startedAt"`
	// When the sync ended. Null until then, and when no end was recorded.
	CompletedAt *time.Time `json:"completedAt,omitempty"`
	// How many cost records the sync imported. `0` until it ends.
	RecordCount int64 `json:"recordCount"`
	// How many rows of the provider's data could not be imported. With any, the sync's cost is
	// incomplete. `0` until it ends.
	RejectedRowCount int `json:"rejectedRowCount"`
	// Why the sync failed, in the words of the collection. Null when it recorded no error.
	ErrorMessage *string `json:"errorMessage,omitempty"`
}

// ConnectionTest is what [Client.TestConnection] answers.
type ConnectionTest struct {
	// Whether the provider accepted the connection's credentials and settings.
	IsSuccessful bool `json:"isSuccessful"`
	// Why the test failed. Null when it passed.
	ErrorMessage *string `json:"errorMessage,omitempty"`
	// The cause of a failure a program can act on: `gcp_access_pending`, `aws_access_pending` or
	// `azure_access_pending` while access you granted is still spreading at the provider, so a test a
	// few minutes later can pass, or `provider_unreachable`. Null when the test passed, and for any
	// other failure, which `ErrorMessage` explains.
	ErrorCode *string `json:"errorCode,omitempty"`
	// The provider's own ID of the account the credentials reach. Null when the test learned none.
	AccountID *string `json:"accountId,omitempty"`
}

// CostAdjustment is what [Client.GetCostAdjustment] answers.
type CostAdjustment struct {
	// The cost adjustment's ID.
	ID string `json:"id"`
	// The cost adjustment's name, by which a cost report names it.
	Name string `json:"name"`
	// What is added to effective cost, in percent of it, such as `-10` for ten percent less.
	Percent float64 `json:"percent"`
	// The first day whose charges are adjusted. As YYYY-MM-DD.
	StartDate string `json:"startDate"`
	// The last day whose charges are adjusted, itself included. Null when the cost adjustment has no
	// end. As YYYY-MM-DD.
	EndDate *string `json:"endDate,omitempty"`
	// The provider whose connections are all adjusted, those added later too, such as `aws`. Null when
	// only one connection is.
	Provider *ProviderKey `json:"provider,omitempty"`
	// The one connection that is adjusted. Null when every one of a provider is. Deleting the
	// connection deletes the cost adjustment.
	ConnectionID *string `json:"connectionId,omitempty"`
	// The only services that are adjusted, by the provider's name for them. Null when every one is.
	ServiceNames []string `json:"serviceNames,omitzero"`
	// The only accounts that are adjusted, by the provider's own ID of them. Null when every one is.
	AccountIDs []string `json:"accountIds,omitzero"`
	// The cost adjustment's place in the order, from 1. A lower one is tried first, and a charge takes
	// the first one that covers it and no other. Gaps are allowed. Of two that are equal, the one
	// given it last goes first.
	Priority int `json:"priority"`
	// When the cost adjustment was created.
	CreatedAt time.Time `json:"createdAt"`
	// When the cost adjustment last changed. Null before the first change.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`

	// ETag is the version this answer holds, for [IfMatch]. Empty on one read from a list.
	ETag string `json:"-"`
}

func (v *CostAdjustment) setETag(etag string) { v.ETag = etag }

// CostAlert is what [Client.GetCostAlert] answers.
type CostAlert struct {
	// The cost alert's ID.
	ID string `json:"id"`
	// The workspace the cost alert is in.
	WorkspaceID string `json:"workspaceId"`
	// The cost alert's name.
	Name string `json:"name"`
	// Whether only those the cost alert is shared with, the organization's Owners and its service
	// tokens can open it.
	IsRestricted bool `json:"isRestricted"`
	// The connections whose cost counts. Null when all of the workspace's do.
	ConnectionIDs []string `json:"connectionIds,omitzero"`
	// Which cost counts, as the cost filter document. Null when all of the workspace's cost does.
	Filter *string `json:"filter,omitempty"`
	// What the alert watches: `cost`, the figure `Condition` describes, `tagCoverage`, the workspace's
	// tag coverage falling under a percent, or `anomaly`, a day out of a value's usual pattern.
	Type CostAlertType `json:"type"`
	// The figure that sets the alert off. One of its fields has a value.
	Threshold CostAlertThreshold `json:"threshold"`
	// The currency of the alert's amounts, as an ISO 4217 code: the one the workspace showed when the
	// alert was created.
	Currency string `json:"currency"`
	// The smallest change worth an alert, in `Currency`, in `usageUnit` for a condition on `usage`, or
	// in percentage points for one on `grossMargin`. Null when every change counts.
	MinAmount *Decimal `json:"minAmount,omitempty"`
	// The notification channels it is sent to.
	ChannelIDs []string `json:"channelIds"`
	// How many minutes lie between two checks of the alert.
	EvaluationIntervalMinutes int `json:"evaluationIntervalMinutes"`
	// When the alert was last checked. Null before the first check.
	LastEvaluatedAt *time.Time `json:"lastEvaluatedAt,omitempty"`
	// Why the last check could not measure the alert: `tooManyRows`, `scopeUnresolved` when its filter
	// or grouping names something that is gone, `filterTooLarge`, `metricHasNoValue`, `metricDeleted`,
	// `currencyNotConvertible`, `noEligibleCost`, `historyTooShort`, or `noUsageInUnit` when nothing
	// it reads has had its `usageUnit` in the last 90 days. The alert cannot be set off meanwhile,
	// except by the other groups of an alert whose reason is about one group. With `newValuesNotRead`
	// only new values are missed. Null when the check succeeded, and when the token may not read costs
	// (`viewCosts`).
	NotEvaluatedReason *CostAlertNotEvaluatedReason `json:"notEvaluatedReason,omitempty"`
	// Where the alert stands: `armed`, `firing` while its threshold is crossed, or `paused`. A change
	// to an alert answers `withheld` in place of the first two when the token may not read costs
	// (`viewCosts`).
	Status CostAlertStatus `json:"status"`
	// Whether the alert is on. `false` while it is paused, whether or not the token may read costs.
	IsEnabled bool `json:"isEnabled"`
	// When the pause ends. The first check after it resumes the alert. Null when the alert is not
	// paused, and when it is paused until it is resumed.
	ResumesAt *time.Time `json:"resumesAt,omitempty"`
	// When the cost alert was created.
	CreatedAt time.Time `json:"createdAt"`
	// When the cost alert last changed, which a check can do too. Null before the first change, and
	// when the token may not read costs (`viewCosts`).
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// What the cost is divided by. Null when the alert divides by nothing.
	UnitCost *CostAlertUnitCost `json:"unitCost,omitempty"`
	// The saved filter the cost is read through, on top of the alert's own filter. Null when there is
	// none.
	SavedFilterID *string `json:"savedFilterId,omitempty"`
	// What a `cost` alert measures and when it is set off. Null for every other kind.
	Condition *CostAlertCondition `json:"condition,omitempty"`
	// The dimension whose values are checked one by one, each setting the alert off on its own. Holds
	// one at most, and is empty when one figure is checked.
	GroupBy []ReportGrouping `json:"groupBy"`
	// How urgent the alert is: `info`, `warning` or `critical`.
	Severity CostAlertSeverity `json:"severity"`
	// Whether the alert is archived.
	IsArchived bool `json:"isArchived"`
	// When the alert was archived. An archived alert is never checked, and a list leaves it out unless
	// asked for. Null when it is not archived.
	ArchivedAt *time.Time `json:"archivedAt,omitempty"`
	// Which cost the alert measures: `billed`, `effective`, `list` or `contracted`. Null for
	// `tagCoverage`, `anomaly` and a condition on `commitmentCoverage` or `usage`, which take none.
	CostBasis *CostBasis `json:"costBasis,omitempty"`
	// The breakdowns the message adds after its figures, in order. Empty when there are none.
	Blocks []CostAlertMessageBlock `json:"blocks"`
	// Whether yesterday and today are checked too, while their cost is still arriving.
	IncludeUnsettledDays bool `json:"includeUnsettledDays"`
	// Whether the notification channels are also told when it is over.
	NotifyOnRecovery bool `json:"notifyOnRecovery"`
	// On how many days in a row the threshold has to be crossed before it sets the alert off.
	ConsecutiveDays int `json:"consecutiveDays"`
	// The smallest cost worth an alert, in `Currency`. The larger of the two costs compared has to
	// reach it. Null when every cost counts.
	MinSpend *Decimal `json:"minSpend,omitempty"`
	// After how many days without cost a value counts as new again, so that an `anomaly` alert tells
	// of it. Null when new values are not told.
	NewValueDays *int `json:"newValueDays,omitempty"`
	// The note in the message the alert sends. Null when there is none.
	MessageNote *string `json:"messageNote,omitempty"`
	// The member the message names. Null when it names nobody.
	NotifyUserID *string `json:"notifyUserId,omitempty"`

	// ETag is the version this answer holds, for [IfMatch]. Empty on one read from a list.
	ETag string `json:"-"`
}

func (v *CostAlert) setETag(etag string) { v.ETag = etag }

// CostAlertCondition is a part of [CostAlert].
type CostAlertCondition struct {
	// How many days the window covers, up to the last one checked. Null when `PeriodToDate` names the
	// window.
	RollingDays *int `json:"rollingDays,omitempty"`
	// The period whose days so far are the window: `week`, `month` or `quarter`. Null when
	// `RollingDays` gives the window.
	PeriodToDate *CostAlertToDate `json:"periodToDate,omitempty"`
	// The days of the week that count, such as `saturday` and `sunday`, in order from `monday`. Null
	// when every day counts.
	DaysOfWeek []DayOfWeek `json:"daysOfWeek,omitzero"`
	// What the figure is compared with: `none` when it is held against the threshold as it is,
	// `shiftDays` for the same number of days earlier, `sameDayLastMonth` for as many days up to the
	// same day of the month before, `previousPeriod` for the same days of the period before, or
	// `filter` for the cost of a second filter.
	ComparisonMode CostAlertComparisonMode `json:"comparisonMode"`
	// How many days earlier the window compared with lies. Null unless `ComparisonMode` is
	// `shiftDays`.
	ShiftDays *int `json:"shiftDays,omitempty"`
	// The second filter, as the cost filter document. Null unless `ComparisonMode` is `filter`.
	ComparisonFilter *string `json:"comparisonFilter,omitempty"`
	// Which way the figure has to move: it `increases`, `decreases` or `both`. With `ComparisonMode`
	// `none`, `increases` means at or above the threshold and `decreases` means below it.
	Direction ChangeDirection `json:"direction"`
	// What is measured: `cost`, `unitCost`, `grossMargin`, `commitmentCoverage` or `usage`.
	Measure CostAlertMeasure `json:"measure"`
	// The unit a condition on `usage` counts, spelled as on the provider's bill. Null unless `Measure`
	// is `usage`.
	UsageUnit *string `json:"usageUnit,omitempty"`
}

// CostAlertConditionRequest is a part of [CreateCostAlertRequest].
type CostAlertConditionRequest struct {
	// How many days the window covers, up to the last one checked. Give this or `PeriodToDate`, not
	// both. From 1 to 90.
	RollingDays *int `json:"rollingDays,omitempty"`
	// The period whose days so far are the window: `week`, `month` or `quarter`. Give this or
	// `RollingDays`, not both.
	PeriodToDate *CostAlertToDate `json:"periodToDate,omitempty"`
	// The days of the week that count, such as `saturday` and `sunday`. They need a condition on cost
	// and `RollingDays` of at least 7. Left out or null, every day counts, and naming all seven is
	// refused. From 1 to 6.
	DaysOfWeek *[]DayOfWeek `json:"daysOfWeek,omitempty"`
	// What the figure is compared with: `none` to hold it against the threshold as it is, `shiftDays`
	// for the same number of days earlier and `sameDayLastMonth` for as many days up to the same day
	// of the month before, which both need `RollingDays`, `previousPeriod` for the same days of the
	// period before, which needs `PeriodToDate`, or `filter` for the cost of a second filter.
	// Required.
	ComparisonMode CostAlertComparisonMode `json:"comparisonMode"`
	// How many days earlier the window compared with lies. Required with `shiftDays`, refused
	// otherwise. From 1 to 365.
	ShiftDays *int `json:"shiftDays,omitempty"`
	// The second filter, as CQL or as the cost filter document. It has to differ from the alert's own.
	// Required with `filter`, refused otherwise.
	ComparisonFilter *string `json:"comparisonFilter,omitempty"`
	// Which way the figure has to move: it `increases`, `decreases` or `both`. With `ComparisonMode`
	// `none`, `increases` means at or above the threshold, `decreases` means below it, and `both` is
	// refused. Required.
	Direction ChangeDirection `json:"direction"`
	// What is measured: `cost`, `unitCost` or `grossMargin`, which need the alert's `unitCost`,
	// `commitmentCoverage`, which takes only `ComparisonMode` `none`, or `usage`, a quantity of
	// `UsageUnit`. Required.
	Measure CostAlertMeasure `json:"measure"`
	// The unit a condition on `usage` counts, spelled as on the provider's bill, such as `Tokens`.
	// Usage in any other unit does not count. Required for `usage`, refused for every other measure.
	// From 1 to 50 characters.
	UsageUnit *string `json:"usageUnit,omitempty"`
}

// CostAlertFiring is one item of what [Client.ListCostAlertFirings] lists.
type CostAlertFiring struct {
	// The firing's ID.
	ID string `json:"id"`
	// When the alert was set off.
	FiredAt time.Time `json:"firedAt"`
	// What the alert watched at that time: `cost`, `tagCoverage` or `anomaly`.
	Type CostAlertType `json:"type"`
	// What of a `cost` alert's condition was recorded when it was set off. Null for every other type.
	Condition *CostAlertFiringCondition `json:"condition,omitempty"`
	// The currency of the firing's amounts, as an ISO 4217 code. Null when they are percentages, for
	// `tagCoverage` and a condition on `grossMargin` or `commitmentCoverage`, and when they are
	// quantities, for a condition on `usage`.
	Currency *string `json:"currency,omitempty"`
	// The unit of the business metric a unit cost is per, such as a request, or the unit the values of
	// a condition on `usage` count, such as `Tokens`. Null when the alert measured neither, and for
	// old firings that did not record it.
	Unit *string `json:"unit,omitempty"`
	// How many of `Unit` a unit cost is for, such as `1000`. Null when the alert measured no unit
	// cost.
	Scale *int `json:"scale,omitempty"`
	// The alert's threshold at that time. One of its fields has a value.
	Threshold CostAlertThreshold `json:"threshold"`
	// What was measured: an amount in `Currency`, for `Scale` of `Unit` where it is a unit cost, a
	// quantity of `Unit` for a condition on `usage`, or else a percent.
	ActualValue Decimal `json:"actualValue"`
	// What it was compared with, such as the cost of the period before or the usual daily cost. Null
	// when the alert compares with nothing.
	ComparisonValue *Decimal `json:"comparisonValue,omitempty"`
	// The connections the alert was limited to at that time. Null when it covered all of the
	// workspace's.
	AffectedConnectionIDs []string `json:"affectedConnectionIds,omitzero"`
	// Where the firing stands: `open`, `acknowledged` once someone has seen to it, or `resolved` once
	// it is over.
	Status CostAlertFiringStatus `json:"status"`
	// The member who acknowledged it. Null when nobody has, and when an API token that is no member's
	// did.
	AcknowledgedByUserID *string `json:"acknowledgedByUserId,omitempty"`
	// When it was acknowledged. Null when it was not.
	AcknowledgedAt *time.Time `json:"acknowledgedAt,omitempty"`
	// When it was over, because the figure came back within the threshold or the alert was archived or
	// changed. Null until then.
	ResolvedAt *time.Time `json:"resolvedAt,omitempty"`
	// The value of the alert's grouping that set it off. Null when the alert checks one figure.
	GroupValue *string `json:"groupValue,omitempty"`
	// The last day that was measured. Null for a tag coverage alert and for old firings that did not
	// record it. As YYYY-MM-DD.
	MeasuredThroughDate *string `json:"measuredThroughDate,omitempty"`
	// Whether that day's cost was still arriving, so that the figures may have grown since.
	IsStillArriving bool `json:"isStillArriving"`
	// The last day of the note that says to expect this cost. Null when there is none. As YYYY-MM-DD.
	ExpectedUntilDate *string `json:"expectedUntilDate,omitempty"`
	// Whether the notification channels were not told, because a note says to expect the cost. `false`
	// again once they were told that it went on for longer.
	IsMessageHeldBack bool `json:"isMessageHeldBack"`
}

// CostAlertFiringCondition is a part of [CostAlertFiring].
type CostAlertFiringCondition struct {
	// What was measured: `cost`, `unitCost`, `grossMargin`, `commitmentCoverage` or `usage`.
	Measure CostAlertMeasure `json:"measure"`
}

// CostAlertFiringMarkedExpected is what [Client.MarkCostAlertFiringExpected] answers.
type CostAlertFiringMarkedExpected struct {
	// The firing, with who acknowledged it. One that was over stays `resolved`.
	Firing CostAlertFiring `json:"firing"`
	// The note that was left. Deleting it takes the note back, and with an `expectedUntilDate` ends
	// the quiet. Null when no cost report shows the alert's cost, so none was left, and when none that
	// does is shared with you.
	NoteID *string `json:"noteId,omitempty"`
	// The cost reports that show the alert's cost, now carry the note and are shared with you. One not
	// shared with you carries it too but is not listed. At most 10.
	CostReports []NoteCostReport `json:"costReports"`

	// ETag is the version this answer holds, for [IfMatch]. Empty on one read from a list.
	ETag string `json:"-"`
}

func (v *CostAlertFiringMarkedExpected) setETag(etag string) { v.ETag = etag }

// CostAlertMessageBlock is a part of [CostAlert].
type CostAlertMessageBlock struct {
	// What the breakdown shows: `topGroups`, the largest groups, or `changes`, what changed most.
	Type CostAlertMessageBlockType `json:"type"`
	// How many groups the breakdown lists: the number sent, or else `5` for `topGroups` and `10` for
	// `changes`.
	Limit *int `json:"limit,omitempty"`
	// The dimensions the cost is broken down by, in order, one level each for `changes`.
	GroupBy []ReportGrouping `json:"groupBy"`
	// The smallest change shown, up or down, in the alert's currency. Null for `topGroups`.
	MinAmount *Decimal `json:"minAmount,omitempty"`
	// The smallest change shown, up or down, in percent of the cost before. Null for `topGroups`.
	MinPercent *float64 `json:"minPercent,omitempty"`
	// Which changes are shown: `both`, `increases` or `decreases`. Null for `topGroups`.
	Direction *ChangeDirection `json:"direction,omitempty"`
	// How the changes are laid out: a `tree`, or a `table` of the deepest level with its full path.
	// Null for `topGroups`.
	Layout *ChangeLayout `json:"layout,omitempty"`
}

// CostAlertMessageBlockRequest is a part of [CreateCostAlertRequest].
type CostAlertMessageBlockRequest struct {
	// What the breakdown shows: `topGroups`, the largest groups, or `changes`, what changed most,
	// which only an alert that compares two windows takes. Required.
	Type CostAlertMessageBlockType `json:"type"`
	// How many groups the breakdown lists. Left out, it is `5` for `topGroups` and `10` for `changes`.
	// From 5 to 20.
	Limit *int `json:"limit,omitempty"`
	// The dimensions the cost is broken down by, in order, one level each for `changes`. From 1 to 3
	// for `topGroups` and from 1 to 4 for `changes`. Required.
	GroupBy []ReportGroupingRequest `json:"groupBy"`
	// The smallest change shown, up or down, in the alert's currency. Only `changes` takes it. 0 or
	// more. Left out, it is `0`.
	MinAmount *Decimal `json:"minAmount,omitempty"`
	// The smallest change shown, up or down, in percent of the cost before. Only `changes` takes it. 0
	// or more. Left out, it is `0`.
	MinPercent *float64 `json:"minPercent,omitempty"`
	// Which changes are shown: `both`, `increases` or `decreases`. Only `changes` takes it. Left out,
	// it is `both`.
	Direction *ChangeDirection `json:"direction,omitempty"`
	// How the changes are laid out: a `tree`, or a `table` of the deepest level with its full path.
	// Only `changes` takes it. Left out, it is `tree`.
	Layout *ChangeLayout `json:"layout,omitempty"`
}

// CostAlertPreview is what [Client.PreviewCostAlert] answers.
type CostAlertPreview struct {
	// The currency of the amounts, as an ISO 4217 code such as `EUR`. It is the workspace's, which a
	// new alert takes. For an alert on `usage`, the values of the days are quantities of its
	// `usageUnit`, not money.
	Currency string `json:"currency"`
	// The first day replayed. As YYYY-MM-DD.
	StartDate string `json:"startDate"`
	// The last day replayed, which is the last day whose cost has settled. As YYYY-MM-DD.
	EndDate string `json:"endDate"`
	// On how many days the threshold was crossed, whether or not a message would have been sent.
	FiredDayCount int `json:"firedDayCount"`
	// How many times the alert would have been sent. It is sent once each time the threshold is
	// crossed anew.
	NotificationCount int `json:"notificationCount"`
	// The days replayed, oldest first.
	Days []CostAlertPreviewDay `json:"days"`
	// The values of the grouping that were replayed, largest first. Empty when the alert checks one
	// figure. At most 8.
	Groups []CostAlertPreviewGroup `json:"groups"`
	// Whether the grouping has more values than `Groups` lists. The preview leaves them out, but the
	// alert itself checks them.
	HasGroupsLeftOut bool `json:"hasGroupsLeftOut"`
	// The message the alert would have sent on the day asked for. Null when it would have sent none.
	Message *CostAlertPreviewMessage `json:"message,omitempty"`
	// The providers whose bills state no list or contracted cost, each with the effective cost that is
	// left out for it. Empty for `billed` and `effective`.
	ProvidersWithoutCostBasis []ProviderUnstatedCost `json:"providersWithoutCostBasis"`
}

// CostAlertPreviewDay is a part of [CostAlertPreview].
type CostAlertPreviewDay struct {
	// The last day measured, and the day the check stands for. As YYYY-MM-DD.
	Date string `json:"date"`
	// What was measured up to that day. For an alert with a grouping, it is the value the message
	// would name first. Null when it could not be measured.
	ActualValue *Decimal `json:"actualValue,omitempty"`
	// What it was compared with. Null when the alert compares with nothing, and when it could not be
	// measured.
	ComparisonValue *Decimal `json:"comparisonValue,omitempty"`
	// Whether the threshold was crossed, by any value of a grouping. Null when the day could not be
	// measured.
	IsBreached *bool `json:"isBreached,omitempty"`
	// Whether the threshold was crossed anew, so that the alert would have been sent.
	IsNotified bool `json:"isNotified"`
	// Whether the threshold was still crossed from a day before, so that nothing would have been sent.
	IsSuppressed bool `json:"isSuppressed"`
	// The day for each value of the grouping, in the order of the preview's `Groups`. Empty when the
	// alert checks one figure.
	Groups []CostAlertPreviewGroupDay `json:"groups"`
}

// CostAlertPreviewGroup is a part of [CostAlertPreview].
type CostAlertPreviewGroup struct {
	// The value of the grouping, which each day's `groups` name it by.
	Value string `json:"value"`
	// The value's name for a person to read, such as an account's name. The same as `Value` when it
	// has none.
	Name string `json:"name"`
}

// CostAlertPreviewGroupDay is a part of [CostAlertPreviewDay].
type CostAlertPreviewGroupDay struct {
	// The value of the grouping, as the preview's `groups` name it.
	Value string `json:"value"`
	// What was measured for the value up to that day. Null when it could not be measured.
	ActualValue *Decimal `json:"actualValue,omitempty"`
	// What it was compared with. Null when the alert compares with nothing, and when it could not be
	// measured.
	ComparisonValue *Decimal `json:"comparisonValue,omitempty"`
	// Whether the value crossed the threshold. Null when it could not be measured.
	IsBreached *bool `json:"isBreached,omitempty"`
	// Whether the value crossed the threshold anew that day, so that the day's message would name it.
	IsNotified bool `json:"isNotified"`
	// For a value told as new that day, the day its cost began. Null otherwise. As YYYY-MM-DD.
	FirstUsedDate *string `json:"firstUsedDate,omitempty"`
}

// CostAlertPreviewMessage is a part of [CostAlertPreview].
type CostAlertPreviewMessage struct {
	// The day the message is about. As YYYY-MM-DD.
	Date string `json:"date"`
	// The kind of notification channel the message is written for.
	ChannelType NotificationChannelType `json:"channelType"`
	// The language of the message. Always `en` here.
	Language MessageLanguage `json:"language"`
	// The message's subject.
	Subject string `json:"subject"`
	// The message's text, line by line. For a `webhook`, each line is a field of its body as `name:
	// value`.
	Lines []string `json:"lines"`
	// The label of the message's button.
	LinkLabel string `json:"linkLabel"`
	// The address of the cost report the button opens. Null when it opens the Alerts page.
	ReportURL *string `json:"reportUrl,omitempty"`
}

// CostAlertThreshold is a part of [CostAlert].
type CostAlertThreshold struct {
	// An amount in the alert's currency, or a quantity of `usageUnit` for a condition on `usage`: a
	// level of `cost`, `unitCost` or `usage`, how much one of them has to change, or for `anomaly` the
	// smallest rise over the usual daily cost. Null when the threshold has another unit.
	Amount *Decimal `json:"amount,omitempty"`
	// A percent: the change relative to what the figure is compared with, or a level of `grossMargin`,
	// `commitmentCoverage` or tag coverage. Null when the threshold has another unit.
	Percent *float64 `json:"percent,omitempty"`
	// By how many percentage points `grossMargin` has to change. Null when the threshold has another
	// unit.
	PercentagePoints *float64 `json:"percentagePoints,omitempty"`
}

// CostAlertThresholdRequest is a part of [CreateCostAlertRequest].
type CostAlertThresholdRequest struct {
	// An amount in the alert's currency, or a quantity of `usageUnit` for a condition on `usage`. A
	// condition on `cost`, `unitCost` or `usage` takes it: with `comparisonMode` `none` it is the
	// level, otherwise how much the figure has to change. For `anomaly` it is the smallest rise over
	// the usual daily cost worth an alert, and `0` takes every one. 0 or more, below 10^20 and with at
	// most 8 decimal places.
	Amount *Decimal `json:"amount,omitempty"`
	// A percent. For a condition that compares it is the change relative to what the figure is
	// compared with. With `comparisonMode` `none` it is the level of `grossMargin` or
	// `commitmentCoverage`. For `tagCoverage` it is the coverage the alert is set off under, at most
	// 100.
	Percent *float64 `json:"percent,omitempty"`
	// By how many percentage points the margin has to change. Only a condition on `grossMargin` that
	// compares takes it.
	PercentagePoints *float64 `json:"percentagePoints,omitempty"`
}

// CostAlertUnitCost is a part of [CostAlert].
type CostAlertUnitCost struct {
	// The business metric. For `unitCost` the cost is divided by it, for `grossMargin` it is the
	// revenue.
	BusinessMetricID string `json:"businessMetricId"`
	// Which of the business metric's values count: those whose label is one of the values listed for
	// every key. Null when all of them do.
	LabelFilter []UnitCostLabelCondition `json:"labelFilter,omitzero"`
	// How many units of the business metric the cost is for.
	Scale int `json:"scale"`
}

// CostAlertUnitCostRequest is a part of [CreateCostAlertRequest].
type CostAlertUnitCostRequest struct {
	// The business metric. For `unitCost` the cost is divided by it, for `grossMargin` it is the
	// revenue. Required.
	BusinessMetricID string `json:"businessMetricId"`
	// Which of the business metric's values count: those whose label is one of the values listed for
	// every key. Spaces around keys and values are dropped. Left out or null, all of them do. From 1
	// to 5 keys.
	LabelFilter *[]UnitCostLabelConditionRequest `json:"labelFilter,omitempty"`
	// How many units the cost is for: 1, 100, 1000, 1000000 or 1000000000. Left out, it is `1`.
	Scale *int `json:"scale,omitempty"`
}

// CostAlertsBulkUpdated is what [Client.BulkUpdateCostAlerts] answers.
type CostAlertsBulkUpdated struct {
	// How many cost alerts changed. One that was already as asked is not counted.
	UpdatedCount int `json:"updatedCount"`
}

// CostChange is what [Client.GetCostChange] answers.
type CostChange struct {
	// The workspace whose cost is compared.
	WorkspaceID string `json:"workspaceId"`
	// What the change is broken down by: `serviceName`, `resourceName`, `subAccount` or `segment`, the
	// one an allocation rule assigns the cost to.
	GroupBy CostChangeDimension `json:"groupBy"`
	// The month explained, as `YYYY-MM`.
	Month string `json:"month"`
	// The first day of the month. As YYYY-MM-DD.
	StartDate string `json:"startDate"`
	// The last day compared, itself included, which is the month's last settled day while later ones
	// are still arriving. It is the day before `StartDate` when no day of the month has settled yet.
	// As YYYY-MM-DD.
	EndDate string `json:"endDate"`
	// The first day of the period compared with. It has as many days as are compared of the month and
	// ends just before it. As YYYY-MM-DD.
	PreviousStartDate string `json:"previousStartDate"`
	// The last day of the period compared with, itself included, which is the day before the month
	// begins. As YYYY-MM-DD.
	PreviousEndDate string `json:"previousEndDate"`
	// Which cost is compared: `billed` or `effective`.
	CostBasis CostBasis `json:"costBasis"`
	// Whether credits count.
	IncludeCredits bool `json:"includeCredits"`
	// Whether refunds and corrections count.
	IncludeRefunds bool `json:"includeRefunds"`
	// Whether tax counts.
	IncludeTax bool `json:"includeTax"`
	// The change for each billing currency. Amounts are never converted here.
	Currencies []CostChangeCurrency `json:"currencies"`
}

// CostChangeComponent is a part of [CostChangeCurrency].
type CostChangeComponent struct {
	// The service, resource, account ID or segment, as a cost filter names it. Empty for cost without
	// one, such as a charge that names no resource.
	Value string `json:"value"`
	// The cost over the days compared of the month.
	Cost Decimal `json:"cost"`
	// The cost over the period before.
	PreviousCost Decimal `json:"previousCost"`
	// The cost less the cost before. Positive is a rise.
	Change Decimal `json:"change"`
	// How the cost moved: `added` when there was none before, `removed` when there is none now,
	// `increased`, `decreased` or `unchanged`.
	Type CostChangeType `json:"type"`
	// The day of the month the cost began and then stayed, for two days or more. Null when it was
	// there from the first day, stopped again, began on the last day compared, or had come and gone
	// earlier in the month and has not since run for 3 days and longer than before. As YYYY-MM-DD.
	CostStartDate *string `json:"costStartDate,omitempty"`
	// What the component costs over the whole month at its daily cost since `CostStartDate`. Null
	// without a `CostStartDate`, and until it has run for 3 days.
	RunRate *CostRunRate `json:"runRate,omitempty"`
	// Why the cost moved: usage, rate or mix. Null when it could not be read.
	Split *CostChangeSplit `json:"split,omitempty"`
}

// CostChangeCurrency is a part of [CostChange].
type CostChangeCurrency struct {
	// The currency the provider bills in, as an ISO 4217 code. Every amount beside it is in it.
	Currency string `json:"currency"`
	// The cost over the days compared of the month.
	Cost Decimal `json:"cost"`
	// The cost over the period before.
	PreviousCost Decimal `json:"previousCost"`
	// The cost less the cost before. Positive is a rise.
	Change Decimal `json:"change"`
	// The change of everything past `Components`, added together. The two add up to `Change`.
	OtherChange Decimal `json:"otherChange"`
	// How many services, resources, accounts or segments `OtherChange` adds together.
	OtherComponentCount int `json:"otherComponentCount"`
	// The largest changes, up or down, the largest first. `limit` of the request says how many.
	Components []CostChangeComponent `json:"components"`
	// Why the total moved: usage, rate or mix. Null when it could not be read.
	Split *CostChangeSplit `json:"split,omitempty"`
	// Why `OtherChange` moved: usage, rate or mix. Null when it could not be read.
	OtherSplit *CostChangeSplit `json:"otherSplit,omitempty"`
}

// CostChangeSplit is a part of [Anomaly].
type CostChangeSplit struct {
	// The part that comes from using more or less, at the price per unit of the period before. AI
	// tokens count together, at their average price. Null when nothing could be split.
	UsageChange *Decimal `json:"usageChange,omitempty"`
	// The part that comes from paying more or less per unit, whether through a list price, a discount,
	// a commitment or a free tier. Null when nothing could be split.
	RateChange *Decimal `json:"rateChange,omitempty"`
	// The part that comes from cost that started or stopped between the two periods, and for AI tokens
	// from a move between models or token types. Null when nothing could be split.
	MixChange *Decimal `json:"mixChange,omitempty"`
	// The part that could not be split, such as cost whose bill states no SKU or quantity. The four
	// parts add up to the change, up to rounding.
	UnsplitChange Decimal `json:"unsplitChange"`
}

// CostChangeTree is what [Client.GetCostChangeTree] answers.
type CostChangeTree struct {
	// The workspace whose cost is compared.
	WorkspaceID string `json:"workspaceId"`
	// The first day of the window. As YYYY-MM-DD.
	StartDate string `json:"startDate"`
	// The last day of the window that is compared, itself included. It is the last settled day when
	// later ones are still arriving. As YYYY-MM-DD.
	EndDate string `json:"endDate"`
	// The first day of the window compared with. As YYYY-MM-DD.
	PreviousStartDate string `json:"previousStartDate"`
	// The last day of the window compared with, itself included. As YYYY-MM-DD.
	PreviousEndDate string `json:"previousEndDate"`
	// Which cost is compared: `billed`, `effective`, `list` or `contracted`.
	CostBasis CostBasis `json:"costBasis"`
	// Whether credits count.
	IncludeCredits bool `json:"includeCredits"`
	// Whether refunds and corrections count.
	IncludeRefunds bool `json:"includeRefunds"`
	// Whether tax counts.
	IncludeTax bool `json:"includeTax"`
	// The tree's levels, the first one first.
	GroupBy []ReportGrouping `json:"groupBy"`
	// The providers whose bills state no `list` or `contracted` cost, each with the effective cost of
	// the window that every other figure leaves out. Empty when billed or effective cost is compared.
	ProvidersWithoutCostBasis []ProviderUnstatedCost `json:"providersWithoutCostBasis"`
	// The currency of the amounts, as an ISO 4217 code. Null when the windows hold more than one
	// currency and the workspace converts none, and `Nodes` is then empty.
	Currency *string `json:"currency,omitempty"`
	// What rose and then what fell, each node followed by the ones below it.
	Nodes []CostChangeTreeNode `json:"nodes"`
	// The cost of both windows in other billing currencies that no exchange rate converts, by
	// currency. No other figure counts it.
	Unconverted []CurrencyAmount `json:"unconverted"`
	// The first day the plan lets you read, when one of the windows began before it. `Nodes` is then
	// empty. Null when both windows were read whole. As YYYY-MM-DD.
	HistoryStartDate *string `json:"historyStartDate,omitempty"`
	// Whether the read reached its limit of 5,000 rows, so the smallest values of the last grouping
	// are missing, or all of them.
	IsTruncated bool `json:"isTruncated"`
}

// CostChangeTreeNode is a part of [CostChangeTree].
type CostChangeTreeNode struct {
	// Whether the node's cost rose (`increases`) or fell (`decreases`).
	Direction ChangeDirection `json:"direction"`
	// The node's level, from 1 for the first grouping to the number of groupings.
	Depth int `json:"depth"`
	// The node's value for each grouping down to its level, in order.
	Path []CostChangeTreeStep `json:"path"`
	// The cost over the window, in `currency`.
	Cost Decimal `json:"cost"`
	// The cost over the window before.
	PreviousCost Decimal `json:"previousCost"`
	// The cost less the cost before. Positive is a rise.
	Change Decimal `json:"change"`
	// The change in percent of the cost before. Null when there was no cost before.
	ChangePercent *float64 `json:"changePercent,omitempty"`
}

// CostChangeTreeStep is a part of [CostChangeTreeNode].
type CostChangeTreeStep struct {
	// The dimension of the grouping, as the rows of `GET /v1/costs` name it, such as `serviceName` or
	// `tag:team`.
	Dimension string `json:"dimension"`
	// The value of the dimension. Empty for cost without one.
	Value string `json:"value"`
	// The name of the account, resource, cluster or connection that `Value` names. Null when it has
	// none, and for any other dimension.
	Name *string `json:"name,omitempty"`
}

// CostData is what [Client.QueryCosts] answers.
type CostData struct {
	Page[CostDataPoint]
	// What the whole read covers, not only this page: its window, totals and currency, and how the
	// cost is counted.
	Meta CostDataMeta `json:"meta"`
}

// CostDataMeta is a part of [CostData].
type CostDataMeta struct {
	// The workspace the read names, itself or by a workspace token. Null when it covers every
	// workspace the token reads.
	WorkspaceID *string `json:"workspaceId,omitempty"`
	// Which cost `cost` and `TotalCost` count: `billed`, `effective`, `list` or `contracted`. Unless
	// the request names one, it is the workspace's report default, and effective cost without a
	// workspace.
	CostBasis CostBasis `json:"costBasis"`
	// Whether credits count toward the figures.
	IncludeCredits bool `json:"includeCredits"`
	// Whether refunds and corrections count toward the figures.
	IncludeRefunds bool `json:"includeRefunds"`
	// Whether tax counts toward the figures.
	IncludeTax bool `json:"includeTax"`
	// The providers whose bills state no `list` or `contracted` cost, each with the effective cost
	// that every other figure leaves out. Empty when the read counts billed or effective cost.
	ProvidersWithoutCostBasis []ProviderUnstatedCost `json:"providersWithoutCostBasis"`
	// The first day of the window. As YYYY-MM-DD.
	StartDate string `json:"startDate"`
	// The last day of the window, itself included. As YYYY-MM-DD.
	EndDate string `json:"endDate"`
	// The window as a named range, such as `last30Days`. Null when the request sent dates.
	DateRange *DateRange `json:"dateRange,omitempty"`
	// The IANA time zone whose day a named range ends on, such as `Europe/Berlin`: the workspace's, or
	// `UTC` when the read names no workspace.
	TimeZone string `json:"timeZone"`
	// How the cost is split over time, such as `day` or `month`.
	Granularity Granularity `json:"granularity"`
	// The dimensions the cost is split by, in the order they were asked for. Empty for an ungrouped
	// read.
	GroupBy []ReportGrouping `json:"groupBy"`
	// What is measured: `cost`, `usage`, `normalizedUsage` or `count`. For anything but `cost`, each
	// row's `quantity` holds it.
	Measure CostMeasure `json:"measure"`
	// The dimension whose distinct values a `count` counts. Null when it counts resources, and for any
	// other measure.
	CountOf *ReportGrouping `json:"countOf,omitempty"`
	// How many rows the read has, over all its pages.
	TotalRowCount int `json:"totalRowCount"`
	// The cost over the window on `CostBasis`, in `Currency`. It never counts an estimate. Null when
	// the window holds more than one currency and the workspace converts none.
	TotalCost *Decimal `json:"totalCost,omitempty"`
	// The estimates for the days connections billed by the month have not billed yet, on top of
	// `TotalCost`. Left out unless asked for with `includeEstimates=true`, and when `TotalCost` is
	// null.
	TotalEstimatedCost *Decimal `json:"totalEstimatedCost,omitempty"`
	// The currency of the total and the rows, as an ISO 4217 code. A row of cost no exchange rate
	// converts keeps its billing currency. Null when the window holds more than one currency and the
	// workspace converts none.
	Currency *string `json:"currency,omitempty"`
	// How the amounts were converted, and the cost no exchange rate converts.
	CurrencyConversion CurrencyConversionSummary `json:"currencyConversion"`
	// Where effective cost counts commitment discounts: `asApplied` on the usage the provider applied
	// each one to, or `spread` across each day's eligible AWS usage. Billed cost is always as applied.
	CommitmentDiscountPlacement CommitmentDiscountPlacement `json:"commitmentDiscountPlacement"`
	// Whether effective cost counts a cost adjustment of the organization, which it does when one
	// covers a connection and a day of the read. Billed, list and contracted cost never count one.
	HasCostAdjustments bool `json:"hasCostAdjustments"`
	// How the figures show a Kubernetes cluster's idle capacity: `off` as a line of its own,
	// `byCluster` and `byNode` shared each day among what ran on the cluster or the node, in
	// proportion to its cost. A cluster's total stays the same. By the hour it is always `off`.
	IdleCapacitySpread IdleCapacitySpread `json:"idleCapacitySpread"`
	// The first day the plan lets you read, when the window began before it. Null when the whole
	// window was read. As YYYY-MM-DD.
	HistoryStartDate *string `json:"historyStartDate,omitempty"`
	// The connections with no hourly cost in a window read by the hour. Their cost is missing from
	// every hour, not zero. Empty for every other bin.
	ConnectionsWithoutHours []string `json:"connectionsWithoutHours"`
	// The latest day every connection billed by the day has delivered cost for. A later day may still
	// change. Null until one has delivered. As YYYY-MM-DD.
	DataThroughDate *string `json:"dataThroughDate,omitempty"`
	// The last day whose cost has settled. A later day still misses part of its cost, so less on it is
	// no drop in spend. As YYYY-MM-DD.
	SettledThroughDate string `json:"settledThroughDate"`
	// The connections billed by the month, each with the last day it is billed through. A later day
	// holds no cost of theirs yet, which is no drop in spend.
	ConnectionsBilledByMonth []BilledThroughConnection `json:"connectionsBilledByMonth"`
	// Whether some or all of the cost is the made-up sample data a new organization starts with.
	HasSampleData bool `json:"hasSampleData"`
	// A mark of the data this page was read from, the same on every page until the data changes, and
	// with estimates until midnight UTC. Sent back as `DataVersion`, it has a later page refused with
	// 409 rather than read from changed data.
	DataVersion string `json:"dataVersion"`
}

// CostDataPoint is one item of what [Client.QueryCosts] lists.
type CostDataPoint struct {
	// The first day of the row's bin. For a `cumulative` read, the day the row adds up to. As
	// YYYY-MM-DD.
	Date string `json:"date"`
	// The hour, as the UTC instant it starts at. Null for a figure by the day.
	Hour *time.Time `json:"hour,omitempty"`
	// The row's cost on the read's `costBasis`, effective cost unless the request names another, in
	// `Currency`. It never counts an estimate, so a row known only from estimates answers `0`.
	Cost Decimal `json:"cost"`
	// The row's list cost, in `Currency`.
	ListCost Decimal `json:"listCost"`
	// The row's effective cost, in `Currency`.
	EffectiveCost Decimal `json:"effectiveCost"`
	// The estimate for the bin's days a connection billed by the month has not billed yet, on top of
	// `Cost`. It is `0` when there is nothing to estimate, by the hour and for any measure but `Cost`.
	// Left out unless asked for with `includeEstimates=true`.
	EstimatedCost *Decimal `json:"estimatedCost,omitempty"`
	// The currency of the row's amounts, as an ISO 4217 code. It is the billing currency for cost no
	// exchange rate converts and when the workspace converts none.
	Currency string `json:"currency"`
	// The row's value for each dimension of `groupBy`, by dimension, such as `serviceName` or
	// `tag:team`. A value is empty for cost without one, such as a charge without the tag. The object
	// is empty for a read with no grouping.
	Dimensions map[string]string `json:"dimensions"`
	// The quantity used, in `Unit`, or for the measure `count` the number counted. Null when the read
	// measures cost.
	Quantity *float64 `json:"quantity,omitempty"`
	// The unit the quantity is counted in, such as `GB-Mo`. Null unless the read measures usage.
	Unit *string `json:"unit,omitempty"`
}

// CostDimensionValue is one item of what [Client.ListDimensionValues] lists.
type CostDimensionValue struct {
	// The value as a cost filter takes it, such as a service's name or an account's ID.
	Value string `json:"value"`
	// The account's name, from its connection or the bill, or the connection's name for `connection`.
	// Null when it has none, and for any other dimension.
	Name *string `json:"name,omitempty"`
	// The value's cost over the window, in `meta.currency`. Null when `meta.currency` is.
	Cost *Decimal `json:"cost,omitempty"`
}

// CostDimensionValuePage is what [Client.ListDimensionValues] answers.
type CostDimensionValuePage struct {
	Page[CostDimensionValue]
	// What the values are of, on every page the same.
	Meta CostDimensionValuePageMeta `json:"meta"`
}

// CostDimensionValuePageMeta is a part of [CostDimensionValuePage].
type CostDimensionValuePageMeta struct {
	// The workspace the values are read from.
	WorkspaceID string `json:"workspaceId"`
	// The dimension listed, as the rows of `GET /v1/costs` name it, such as `serviceName` or
	// `tag:team`.
	Dimension string `json:"dimension"`
	// Which cost ranks the values: `billed`, `effective`, `list` or `contracted`.
	CostBasis CostBasis `json:"costBasis"`
	// Whether credits count.
	IncludeCredits bool `json:"includeCredits"`
	// Whether refunds and corrections count.
	IncludeRefunds bool `json:"includeRefunds"`
	// Whether tax counts.
	IncludeTax bool `json:"includeTax"`
	// The first day of the window. As YYYY-MM-DD.
	StartDate string `json:"startDate"`
	// The last day of the window, itself included. As YYYY-MM-DD.
	EndDate string `json:"endDate"`
	// The window as a named range, such as `last30Days`. Null when the request sent dates.
	DateRange *DateRange `json:"dateRange,omitempty"`
	// The first day the plan lets you read, when the window began before it. Null when the whole
	// window was read. As YYYY-MM-DD.
	HistoryStartDate *string `json:"historyStartDate,omitempty"`
	// The currency of the amounts, as an ISO 4217 code. Null when the window holds more than one
	// currency and the workspace converts none.
	Currency *string `json:"currency,omitempty"`
}

// CostEntry is a part of [SubmitCustomCostsRequest].
type CostEntry struct {
	// The first day of the charge. No more than 13 months ago and no more than one month ahead. As
	// YYYY-MM-DD. Required.
	ChargePeriodStart string `json:"chargePeriodStart"`
	// What kind of charge it is: `Usage`, `Purchase`, `Tax`, `Credit` or `Adjustment`. `Fee` counts as
	// a purchase, `Discount` as a credit and `Refund` as a correction. Required.
	ChargeCategory string `json:"chargeCategory"`
	// The name of the service the charge is for. At most 500 characters. Required.
	ServiceName string `json:"serviceName"`
	// What was billed for the charge, in `BillingCurrency`. This and every other amount is below
	// 10^26. Required.
	BilledCost Decimal `json:"billedCost"`
	// Your ID for the line. A later entry with the same one, on the same day and with the same
	// dimensions, corrects this one, and entries with different ones add up. One that starts with
	// `recurring-cost:` is refused. At most 255 characters.
	LineItemID *string `json:"lineItemId,omitempty"`
	// The day after the last day of the charge: one for 1 September ends on 2 September. The cost is
	// spread evenly over the days, at most three years of them. Left out, or the same day as
	// `ChargePeriodStart`, the charge lasts one day. As YYYY-MM-DD.
	ChargePeriodEnd *string `json:"chargePeriodEnd,omitempty"`
	// The currency of the entry's amounts, as an ISO 4217 code such as `EUR`. Required. Required.
	BillingCurrency string `json:"billingCurrency"`
	// The category of the service, such as `Compute`. Left out or empty, it is `Other`. At most 255
	// characters.
	ServiceCategory *string `json:"serviceCategory,omitempty"`
	// The ID of the resource the charge is for. At most 500 characters.
	ResourceID *string `json:"resourceId,omitempty"`
	// The type of the resource, such as `Virtual machine`.
	ResourceType *string `json:"resourceType,omitempty"`
	// The ID of the region the charge arose in, such as `eu-central-1`.
	RegionID *string `json:"regionId,omitempty"`
	// How much was used, in `ConsumedUnit`.
	ConsumedQuantity *float64 `json:"consumedQuantity,omitempty"`
	// The unit the quantity is counted in, such as `Hours`. Required with `ConsumedQuantity`.
	ConsumedUnit *string `json:"consumedUnit,omitempty"`
	// The tags of the charge, as names and values. At most 128.
	Tags *map[string]string `json:"tags,omitempty"`
	// The ID of the account within the billing account that the charge belongs to.
	SubAccountID *string `json:"subAccountId,omitempty"`
	// The name of that account.
	SubAccountName *string `json:"subAccountName,omitempty"`
	// The ID of the item on the provider's price list.
	SKUID *string `json:"skuId,omitempty"`
	// The charge after commitments and prepayments are spread over what they cover, in
	// `BillingCurrency`. Left out, it is `BilledCost`.
	EffectiveCost *Decimal `json:"effectiveCost,omitempty"`
	// What the charge is, in words. Left out or empty, it is `ServiceName`.
	ChargeDescription *string `json:"chargeDescription,omitempty"`
	// The ID of the commitment that discounts the charge, such as a reservation.
	CommitmentDiscountID *string `json:"commitmentDiscountId,omitempty"`
	// The type of that commitment, in the provider's words.
	CommitmentDiscountType *string `json:"commitmentDiscountType,omitempty"`
	// The name of the resource the charge is for.
	ResourceName *string `json:"resourceName,omitempty"`
	// The name of the region the charge arose in.
	RegionName *string `json:"regionName,omitempty"`
	// The subcategory of the service, within its category.
	ServiceSubcategory *string `json:"serviceSubcategory,omitempty"`
	// The ID of the account the charge is billed to. Left out or empty, it is the custom provider's
	// own.
	BillingAccountID *string `json:"billingAccountId,omitempty"`
	// The charge at list price, in `BillingCurrency`. Left out, it is `BilledCost`.
	ListCost *Decimal `json:"listCost,omitempty"`
	// The ID of the invoice that bills the charge, which invoice reconciliation matches it by. At most
	// 255 characters.
	InvoiceID *string `json:"invoiceId,omitempty"`
	// The availability zone the charge arose in. At most 255 characters.
	AvailabilityZone *string `json:"availabilityZone,omitempty"`
}

// CostEstimate is what [Client.GetCostEstimate] answers.
type CostEstimate struct {
	// The estimate's ID.
	ID string `json:"id"`
	// The workspace the estimate is in.
	WorkspaceID string `json:"workspaceId"`
	// The repository of the pull request the estimate is for. Null for a named plan.
	Repository *string `json:"repository,omitempty"`
	// The number of the pull request the estimate is for. Null for a named plan.
	PullRequest *int `json:"pullRequest,omitempty"`
	// The name of the planned change the estimate is for. Null for a pull request.
	Plan *string `json:"plan,omitempty"`
	// The tool that made the estimate, such as `infracost`.
	Source string `json:"source"`
	// The version of that tool. Null when it was not sent.
	SourceVersion *string `json:"sourceVersion,omitempty"`
	// The commit the estimate was made at. Null when it was not sent.
	Commit *string `json:"commit,omitempty"`
	// Where a person can read the change. Null when it was not sent.
	URL *string `json:"url,omitempty"`
	// The currency of the amounts, as an ISO 4217 code such as `EUR`.
	Currency string `json:"currency"`
	// The tag the change is measured by as a whole. Null when it is measured resource by resource, and
	// when the tag's key is restricted and the token may not read it.
	Tag *CostEstimateTag `json:"tag,omitempty"`
	// How far the change is: `proposed`, `applied`, `reconciled` once its cost was measured,
	// `inconclusive` when it could not be, or `expired` when it was neither posted again nor applied
	// for 90 days. A later post makes an expired one `proposed` again.
	Status CostEstimateStatus `json:"status"`
	// The day the change was applied, in the workspace's calendar. The cost before it and from it on
	// is compared. Null until it is applied. As YYYY-MM-DD.
	AppliedDate *string `json:"appliedDate,omitempty"`
	// What came of measuring the change: `reconciled`, or why it was inconclusive. Null until then,
	// when it expired, and when the token may not read costs (`viewCosts`).
	Outcome *CostEstimateOutcome `json:"outcome,omitempty"`
	// What the change was estimated to cost a month, over the resources that have a price.
	Planned CostEstimatePlanned `json:"planned"`
	// What the change was measured to cost a month. Null until it is reconciled, and when the token
	// may not read costs (`viewCosts`) or the key of its tag.
	Actual *CostEstimateActual `json:"actual,omitempty"`
	// Why `Actual` is left out for this token: `missingCapability` when it may not read costs
	// (`viewCosts`), which leaves out `Outcome` and `Resources` too, or `restrictedTagKey` when the
	// change was measured through a tag key the token may not read. Null when nothing is left out.
	AmountsWithheldReason *AmountsWithheldReason `json:"amountsWithheldReason,omitempty"`
	// How many resources the estimate holds.
	ResourceCount int `json:"resourceCount"`
	// The estimate's resources. Null in a list of estimates, and when the token may not read costs
	// (`viewCosts`).
	Resources []CostEstimateResource `json:"resources,omitzero"`
	// When the estimate was created.
	CreatedAt time.Time `json:"createdAt"`
	// When the estimate last changed. Null before the first change.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// When the estimate was reconciled, found inconclusive or expired. Null while it is open.
	ClosedAt *time.Time `json:"closedAt,omitempty"`
}

// CostEstimateActual is a part of [CostEstimate].
type CostEstimateActual struct {
	// What was measured over the 30 days before the change was applied, as effective cost a month in
	// the estimate's currency.
	MonthlyCostBefore Decimal `json:"monthlyCostBefore"`
	// What was measured over the 30 days from the day the change was applied, as effective cost a
	// month in the estimate's currency.
	MonthlyCostAfter Decimal `json:"monthlyCostAfter"`
	// The measured monthly cost after the change less the one before. Positive is a rise.
	MonthlyChange Decimal `json:"monthlyChange"`
	// The measured change less the planned one. Positive means the change cost more than planned.
	MonthlyVariance Decimal `json:"monthlyVariance"`
	// The currency the provider bills in, as an ISO 4217 code. Null when no cost was found.
	BillingCurrency *string `json:"billingCurrency,omitempty"`
	// How many units of the estimate's currency one unit of `BillingCurrency` was converted into. It
	// is one when nothing had to be converted.
	ExchangeRate *Decimal `json:"exchangeRate,omitempty"`
}

// CostEstimatePlanned is a part of [CostEstimate].
type CostEstimatePlanned struct {
	// What the resources cost a month before the change, in the estimate's currency.
	MonthlyCostBefore Decimal `json:"monthlyCostBefore"`
	// What the resources will cost a month after the change, in the estimate's currency.
	MonthlyCostAfter Decimal `json:"monthlyCostAfter"`
	// The monthly cost after the change less the one before. Positive is a rise.
	MonthlyChange Decimal `json:"monthlyChange"`
	// How many resources the tool found no price for. They are left out of these figures.
	UnpricedResourceCount int `json:"unpricedResourceCount"`
}

// CostEstimateResource is a part of [CostEstimate].
type CostEstimateResource struct {
	// The resource's Terraform address, such as `module.web.aws_instance.app[0]`.
	Address string `json:"address"`
	// The type of the resource, such as `aws_instance`.
	Type string `json:"type"`
	// What the change does to the resource: `create`, `update`, `replace` or `delete`.
	Change CostEstimateChange `json:"change"`
	// What the resource was estimated to cost a month before the change, in the estimate's currency.
	// Null when no price was sent, and always null for a created resource.
	MonthlyCostBefore *Decimal `json:"monthlyCostBefore,omitempty"`
	// What the resource was estimated to cost a month after the change, in the estimate's currency.
	// Null when no price was sent, and always null for a deleted resource.
	MonthlyCostAfter *Decimal `json:"monthlyCostAfter,omitempty"`
	// The estimated monthly cost after the change less the one before. Null when the resource has no
	// price.
	MonthlyChange *Decimal `json:"monthlyChange,omitempty"`
	// The IDs that find the resource on the bill as it was before the change. Empty for a created
	// resource.
	ResourceIDs []string `json:"resourceIds"`
	// The IDs the resource got when the change was applied. Empty when none were sent.
	AppliedResourceIDs []string `json:"appliedResourceIds"`
	// Whether the resource was found on the bill: `matched`, `unmatched`, or `noCost` when none was
	// planned and none was found. Null until it is measured. It stays null in an estimate measured by
	// its tag, and in an inconclusive one whose `outcome` is not about its resources, such as
	// `mixedCurrencies`.
	Match *CostEstimateResourceMatch `json:"match,omitempty"`
	// What the resource was measured to cost a month before the change, in the estimate's currency.
	// Null when it was not measured.
	ActualMonthlyCostBefore *Decimal `json:"actualMonthlyCostBefore,omitempty"`
	// What the resource was measured to cost a month after the change, in the estimate's currency.
	// Null when it was not measured.
	ActualMonthlyCostAfter *Decimal `json:"actualMonthlyCostAfter,omitempty"`
	// The measured monthly cost after the change less the one before. Null when it was not measured.
	ActualMonthlyChange *Decimal `json:"actualMonthlyChange,omitempty"`
}

// CostEstimateResourceRequest is a part of [SubmitCostEstimateRequest].
type CostEstimateResourceRequest struct {
	// The resource's Terraform address, such as `module.web.aws_instance.app[0]`. At most 1024
	// characters. Required.
	Address string `json:"address"`
	// The type of the resource, such as `aws_instance`. At most 200 characters. Required.
	Type string `json:"type"`
	// What the change does to the resource: `create`, `update`, `replace` or `delete`. Required.
	Change CostEstimateChange `json:"change"`
	// What the resource costs a month before the change, in the estimate's currency. Left out for a
	// created resource, for which any cost but zero is refused, and where the tool found no price. At
	// most 9,999,999,999.99999999, above or below zero.
	MonthlyCostBefore *Decimal `json:"monthlyCostBefore,omitempty"`
	// What the resource will cost a month after the change, in the estimate's currency. Left out for a
	// deleted resource, for which any cost but zero is refused, and where the tool found no price. At
	// most 9,999,999,999.99999999, above or below zero.
	MonthlyCostAfter *Decimal `json:"monthlyCostAfter,omitempty"`
	// The IDs that find the resource on the bill as it was before the change, such as its `id`, `arn`
	// or `self_link`, each of at most 512 characters. Refused for a created resource and with a `tag`.
	// Each ID once, and none of spaces, hyphens and underscores alone. At most 3.
	ResourceIDs *[]string `json:"resourceIds,omitempty"`
}

// CostEstimateTag is a part of [CostEstimate].
type CostEstimateTag struct {
	// The tag's key. At most 142 characters. Required.
	Key string `json:"key"`
	// The tag's value. At most 512 characters. Required.
	Value string `json:"value"`
}

// CostFilterTranslation is what [Client.TranslateCostFilter] answers.
type CostFilterTranslation struct {
	// The cost filter document. Null when the text sent holds no filter.
	Filter *string `json:"filter,omitempty"`
	// The same filter as CQL. Null when the text sent holds no filter.
	FilterQuery *string `json:"filterQuery,omitempty"`
}

// CostForecast is what [Client.GetCostForecast] answers.
type CostForecast struct {
	// The workspace whose cost is forecast.
	WorkspaceID string `json:"workspaceId"`
	// Which cost is forecast: `billed`, `effective`, `list` or `contracted`.
	CostBasis CostBasis `json:"costBasis"`
	// Whether credits count.
	IncludeCredits bool `json:"includeCredits"`
	// Whether refunds and corrections count.
	IncludeRefunds bool `json:"includeRefunds"`
	// Whether tax counts.
	IncludeTax bool `json:"includeTax"`
	// The providers whose bills state no `list` or `contracted` cost, each with the effective cost of
	// the current month that every other figure leaves out. Empty when billed or effective cost is
	// forecast.
	ProvidersWithoutCostBasis []ProviderUnstatedCost `json:"providersWithoutCostBasis"`
	// The cost of the current month so far, in the currency the workspace shows. Null when the month
	// holds more than one currency and the workspace converts none.
	CurrentMonthCost *Decimal `json:"currentMonthCost,omitempty"`
	// Whether there is a forecast. When there is none, such as for too short a history, every forecast
	// figure is `null` and `Months` is empty.
	IsAvailable bool `json:"isAvailable"`
	// What the current month is expected to cost: the cost so far and the forecast for the days to
	// come. Null without a forecast.
	CurrentMonthForecastCost *Decimal `json:"currentMonthForecastCost,omitempty"`
	// How the forecast is made. Null without a forecast.
	Method *CostForecastMethod `json:"method,omitempty"`
	// The currency of the amounts, as an ISO 4217 code. Null when `CurrentMonthCost` is, and answered
	// without a forecast too.
	Currency *string `json:"currency,omitempty"`
	// How well the forecast's model fits the days it was fitted on, from 0 to 100. It does not say how
	// often the forecast is right. Null without a forecast.
	ModelFitPercent *float64 `json:"modelFitPercent,omitempty"`
	// When the forecast was calculated, which is the time of the request. Null without a forecast.
	GeneratedAt *time.Time `json:"generatedAt,omitempty"`
	// The forecast of each month, the current one first. Empty without a forecast.
	Months []ForecastMonth `json:"months"`
	// The current month's cost in other billing currencies that no exchange rate converts, by
	// currency. No other figure counts it.
	Unconverted []CurrencyAmount `json:"unconverted"`
	// How close the forecast came in past months. Null unless asked for with `includeAccuracy=true`.
	Accuracy *ForecastAccuracy `json:"accuracy,omitempty"`
	// The current month's days of unusual cost that count in `CurrentMonthCost` but not in the
	// forecast for the days to come, newest first. At most 3.
	ExcludedDays []ForecastExcludedDay `json:"excludedDays"`
}

// CostLineTrace is what [Client.TraceCostLine] answers.
type CostLineTrace struct {
	// The value each virtual tag of the workspace gives the line, by key.
	VirtualTags []TracedVirtualTag `json:"virtualTags"`
	// The value the virtual tag's draft gives the line. Null when the request names no draft.
	Draft *TracedVirtualTag `json:"draft,omitempty"`
	// The allocation rule that claims the line and the segment it goes to. Each is `null` when no rule
	// claims it.
	Allocation TracedAllocation `json:"allocation"`
	// Whether the rule in the request would claim the line at its priority. Null when the request has
	// none.
	IsClaimedByCandidate *bool `json:"isClaimedByCandidate,omitempty"`
	// The value each column of the workspace's lookup tables gives the line, by table name and then in
	// column order.
	Lookups []TracedLookupColumn `json:"lookups"`
}

// CostReport is what [Client.GetCostReport] answers.
type CostReport struct {
	// The cost report's ID.
	ID string `json:"id"`
	// The workspace the cost report is in.
	WorkspaceID string `json:"workspaceId"`
	// The cost report's name.
	Name string `json:"name"`
	// The folder that holds the cost report. Null when it is in no folder.
	FolderID *string `json:"folderId,omitempty"`
	// Which cost counts, as the cost filter document. Null when all of the workspace's cost does.
	Filter *string `json:"filter,omitempty"`
	// The saved filter the report is read through, on top of its own filter. Null when there is none.
	SavedFilterID *string `json:"savedFilterId,omitempty"`
	// The dimensions the cost is split by, in order. Empty for a report that shows one total.
	GroupBy []ReportGrouping `json:"groupBy"`
	// The window as a named range, such as `last30Days`, or `custom` for the days of `StartDate` and
	// `EndDate`.
	DateRange DateRange `json:"dateRange"`
	// The first day of a custom window. Null for a named window. As YYYY-MM-DD.
	StartDate *string `json:"startDate,omitempty"`
	// The last day of a custom window, itself included. Null for a named window. As YYYY-MM-DD.
	EndDate *string `json:"endDate,omitempty"`
	// How the report is drawn, such as `line`, `stackedBar` or `table`.
	ChartType ChartType `json:"chartType"`
	// Whether the chart runs along time (`date`) or draws one bar per group (`group`).
	ChartAxis ChartAxis `json:"chartAxis"`
	// What the chart draws: `amount`, or `percentOfTotal` for each group's share of its bin's total.
	ChartValues ChartValues `json:"chartValues"`
	// How the cost is split over time, such as `day` or `month`.
	Granularity Granularity `json:"granularity"`
	// What the report counts and shows beside its window and groups.
	Settings CostReportSettings `json:"settings"`
	// When the cost report was created.
	CreatedAt time.Time `json:"createdAt"`
	// When the cost report last changed. Null before the first change.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// Whether it is All costs, the report every workspace starts with. It cannot be deleted and keeps
	// its name, folder and filter.
	IsBuiltIn bool `json:"isBuiltIn"`
	// Whether only those the cost report is shared with, the organization's Owners and its service
	// tokens can open it.
	IsRestricted bool `json:"isRestricted"`
	// The workspace's calculations the report shows over its own cost, in the order of its headline
	// figures. Empty when it shows none.
	Calculations []CostReportCalculation `json:"calculations"`

	// ETag is the version this answer holds, for [IfMatch]. Empty on one read from a list.
	ETag string `json:"-"`
}

func (v *CostReport) setETag(etag string) { v.ETag = etag }

// CostReportCalculation is a part of [CostReport].
type CostReportCalculation struct {
	// The calculation's ID.
	CalculationID string `json:"calculationId"`
	// Whether the calculation is drawn as a line on the chart's right axis.
	IsOnChart bool `json:"isOnChart"`
}

// CostReportCalculationRequest is a part of [CreateCostReportRequest].
type CostReportCalculationRequest struct {
	// The calculation's ID. Required.
	CalculationID string `json:"calculationId"`
	// Whether the calculation is drawn as a line on the chart's right axis. Left out, it is `false`.
	IsOnChart *bool `json:"isOnChart,omitempty"`
}

// CostReportComparison is a part of [CostReportSettings].
type CostReportComparison struct {
	// Which window it is: `previousPeriod`, the period before, `samePeriodLastYear`, the same days a
	// year earlier, `custom` for the days of `StartDate` and `EndDate`, or `none`.
	Mode ComparisonMode `json:"mode"`
	// The first day of a custom comparison. Null for any other mode. As YYYY-MM-DD.
	StartDate *string `json:"startDate,omitempty"`
	// The last day of a custom comparison, itself included. Null for any other mode. As YYYY-MM-DD.
	EndDate *string `json:"endDate,omitempty"`
}

// CostReportComparisonRequest is a part of [CostReportSettingsRequest].
type CostReportComparisonRequest struct {
	// Which window it is: `previousPeriod`, the period before, `samePeriodLastYear`, the same days a
	// year earlier, `custom` for the days of `StartDate` and `EndDate`, or `none`. Required.
	Mode ComparisonMode `json:"mode"`
	// The first day of a custom comparison. Required with `custom`, refused with any other mode. As
	// YYYY-MM-DD.
	StartDate *string `json:"startDate,omitempty"`
	// The last day of a custom comparison, itself included. Required with `custom`, refused with any
	// other mode. As YYYY-MM-DD.
	EndDate *string `json:"endDate,omitempty"`
}

// CostReportData is what [Client.GetCostReportData] answers.
type CostReportData struct {
	// The workspace the report was read in.
	WorkspaceID string `json:"workspaceId"`
	// Which cost is counted: `billed`, `effective`, `list` or `contracted`.
	CostBasis CostBasis `json:"costBasis"`
	// Whether credits count.
	IncludeCredits bool `json:"includeCredits"`
	// Whether refunds and corrections count.
	IncludeRefunds bool `json:"includeRefunds"`
	// Whether tax counts.
	IncludeTax bool `json:"includeTax"`
	// How a report grouped by `segment` shows shared cost: `split` between the segments, or
	// `shownOnItsOwn` as unallocated cost. Null for a report not grouped by `segment`, for another
	// measure than `cost` and for a workspace without a shared segment.
	SharedCostDisplay *SharedCostDisplay `json:"sharedCostDisplay,omitempty"`
	// How the figures are split over time, such as `day` or `month`. On a dashboard widget it is the
	// dashboard's or the widget's own where one is set, not the report's.
	Granularity Granularity `json:"granularity"`
	// The dimensions the figures are split by, in the order of each group's `values`. Empty for one
	// total.
	GroupBy []ReportGrouping `json:"groupBy"`
	// The report's total over the window, its change, its currency and what it measures.
	Summary ReportSummary `json:"summary"`
	// What is measured over time: one point for each bin, with its largest groups and the remainder.
	Series []ReportSeriesPoint `json:"series"`
	// What is measured by group over the whole window, the largest first, with the remainder as one
	// item.
	Breakdown []ReportBreakdownItem `json:"breakdown"`
	// What rose and fell on a dashboard widget drawn as `Changes`, down to the groups behind it. Null
	// for a report and for every other widget.
	Changes *CostChangeTree `json:"changes,omitempty"`
	// Why a widget drawn as `Changes` has none: `notCompared` when nothing is compared, `notCost` when
	// the report does not measure cost, or `notInPlan`. Null otherwise.
	ChangesUnavailableReason *ReportChangesUnavailableReason `json:"changesUnavailableReason,omitempty"`
	// The first day of the window. As YYYY-MM-DD.
	StartDate string `json:"startDate"`
	// The last day of the window, itself included. As YYYY-MM-DD.
	EndDate string `json:"endDate"`
	// The first day the plan lets you read, when the window began before it. Null when the whole
	// window was read. As YYYY-MM-DD.
	HistoryStartDate *string `json:"historyStartDate,omitempty"`
	// The window compared with and its figure beside each bin of the report. Null when the report's
	// `settings.comparison.mode` is `none`, when the plan does not let you read either window whole,
	// when the two windows are not in one currency or unit, and when the workspace has no connection
	// to read.
	Comparison *ReportComparison `json:"comparison,omitempty"`
	// The first day the plan lets you read, when the window compared with began before it.
	// `Comparison` is then `null`. Null when that window was read whole. As YYYY-MM-DD.
	ComparisonHistoryStartDate *string `json:"comparisonHistoryStartDate,omitempty"`
	// The connections with no hourly cost in a window read by the hour. Their cost is missing from
	// every hour, not zero. Empty for every other bin.
	ConnectionsWithoutHours []string `json:"connectionsWithoutHours"`
	// The providers whose bills state no `list` or `contracted` cost, each with the effective cost
	// that every other figure leaves out. Empty when the report counts billed or effective cost.
	ProvidersWithoutCostBasis []ProviderUnstatedCost `json:"providersWithoutCostBasis"`
	// The cost expected from the first day still arriving to the end of the window. Null when
	// `showForecast` is off, the report does not measure cost, the window ends today or earlier, the
	// window holds more than one currency and the workspace converts none, or the history is too short
	// to forecast.
	Forecast *ReportForecast `json:"forecast,omitempty"`
	// The forecast of each group a `line` chart draws, from that group's own history, so they need not
	// add up to `Forecast`. A group with no cost to forecast from is left out. Null when
	// `forecastByGroup` is off, the chart is not a grouped line, or there is no `Forecast`.
	ForecastGroups []ReportGroupForecast `json:"forecastGroups,omitzero"`
	// Where the largest groups will end the current month, whatever the report's window. Each is
	// forecast on its own, so they need not add up to `Forecast`. Null when the report has no
	// `Forecast` or no grouping, and on a dashboard widget.
	MonthEndForecast *ReportMonthEndForecast `json:"monthEndForecast,omitempty"`
	// Where the total moved to a new level and stayed there, in date order. A move counts when it is
	// at least 10% of the window's average, is more than the usual swings explain and lasts at least
	// three bins. Null when `showChangePoints` is off. At most 5.
	ChangePoints []ReportChangePoint `json:"changePoints,omitzero"`
	// The report's formula, worked out for each bin and each group. Null when it charts no formula,
	// and when the workspace has no connection to read.
	Formula *ReportFormulaResult `json:"formula,omitempty"`
	// Each further series of the report, over the whole report. Empty when there are none, and when
	// the workspace has no connection to read.
	SeriesFigures []ReportSeriesFigure `json:"seriesFigures"`
	// The report's calculations over its own cost, window and bins, and on a dashboard widget only the
	// one its chart draws. Empty when there are none, and when the token may not read cost reports
	// (`viewCostReports`).
	Calculations []ReportCalculationFigure `json:"calculations"`
	// The calculation a KPI widget shows. Null for a report and any other widget, when the calculation
	// was deleted, and when the token may not read cost reports (`viewCostReports`).
	KPICalculation *ReportCalculationFigure `json:"kpiCalculation,omitempty"`
	// The latest day every connection billed by the day has delivered cost for. A later day may still
	// change. Null until one has delivered. As YYYY-MM-DD.
	DataThroughDate *string `json:"dataThroughDate,omitempty"`
	// The connections billed by the month, each with the last day it is billed through. A later day
	// holds no cost of theirs yet, which is no drop in spend.
	ConnectionsBilledByMonth []BilledThroughConnection `json:"connectionsBilledByMonth"`
	// The last day whose cost has settled. A later day still misses part of its cost, so less on it is
	// no drop in spend. As YYYY-MM-DD.
	SettledThroughDate string `json:"settledThroughDate"`
	// Whether some or all of the cost is the made-up sample data a new organization starts with.
	HasSampleData bool `json:"hasSampleData"`
	// The business metric's line beside each bin of the report. Null when the report has no such
	// metric, it was deleted, or the report's measure or bin has no figure for it.
	UnitCost *ReportUnitCost `json:"unitCost,omitempty"`
	// The name of each resource in a report grouped by `resourceId`, by resource ID. One the bill does
	// not name is left out. Null when no resource has a name, and for any other grouping.
	ResourceNames map[string]string `json:"resourceNames,omitzero"`
	// The name of each account in a report grouped by `subAccount` or `billingAccount`, by account ID.
	// Null when no account has a name, and for any other grouping.
	AccountNames map[string]string `json:"accountNames,omitzero"`
	// The name of each cluster in a report grouped by `cluster`, by cluster ID. Null when no cluster
	// has a name, and for any other grouping.
	ClusterNames map[string]string `json:"clusterNames,omitzero"`
	// The name of each connection in a report grouped by `connection`, by its key in `Series` and
	// `Breakdown`. Null when none has a name, and for any other grouping.
	ConnectionNames map[string]string `json:"connectionNames,omitzero"`
	// The name of each commitment in a report grouped by `commitmentId`, by its ID in `Series` and
	// `Breakdown`: the latest name the bill gives it, else its provider's description. Null when none
	// has a name, and for any other grouping.
	CommitmentNames map[string]string `json:"commitmentNames,omitzero"`
}

// CostReportRecordedMonth is what [Client.GetCostReportRecordedMonth] answers.
type CostReportRecordedMonth struct {
	// The month, as `YYYY-MM`.
	Month string `json:"month"`
	// When the month was recorded.
	RecordedAt time.Time `json:"recordedAt"`
	// What the figures measure: `cost`, `usage`, `normalizedUsage` or `count`.
	Measure CostMeasure `json:"measure"`
	// The month's cost as the report read it then, in `Currency`. Null when the cost was in more than
	// one currency, and unless `Measure` is `cost`.
	TotalCost *Decimal `json:"totalCost,omitempty"`
	// The month's quantity or count as the report read it then. Null when it was in more than one
	// unit, and when `Measure` is `cost`.
	TotalQuantity *float64 `json:"totalQuantity,omitempty"`
	// The currency of the amounts, as an ISO 4217 code. Null when the cost was in more than one
	// currency.
	Currency *string `json:"currency,omitempty"`
	// How each converted amount was converted then, in English.
	ConversionNotes []string `json:"conversionNotes"`
	// The cost that `TotalCost` and `Breakdown` leave out, one amount per currency no exchange rate
	// converted when the month was recorded. Empty when they left nothing out. Null for a month
	// recorded before this was kept, where it is not known.
	Unconverted []CurrencyAmount `json:"unconverted,omitzero"`
	// The figures by group: the report's largest groups and the remainder.
	Breakdown []RecordedMonthRow `json:"breakdown"`
	// The connections that still read the month again after it was recorded, so the live report's
	// month may still move.
	ConnectionsReadAgain []RecordedMonthConnectionReadAgain `json:"connectionsReadAgain"`
	// What has changed since the month was recorded and can explain why the live report now differs.
	LaterChanges RecordedMonthLaterChanges `json:"laterChanges"`
}

// CostReportRecordedMonthSummary is one item of what [Client.ListCostReportRecordedMonths] lists.
type CostReportRecordedMonthSummary struct {
	// The month, as `YYYY-MM`.
	Month string `json:"month"`
	// When the month was recorded.
	RecordedAt time.Time `json:"recordedAt"`
	// What the figures measure: `cost`, `usage`, `normalizedUsage` or `count`.
	Measure CostMeasure `json:"measure"`
	// The month's cost as the report read it then, in `Currency`. Null when the cost was in more than
	// one currency, and unless `Measure` is `cost`.
	TotalCost *Decimal `json:"totalCost,omitempty"`
	// The month's quantity or count as the report read it then. Null when it was in more than one
	// unit, and when `Measure` is `cost`.
	TotalQuantity *float64 `json:"totalQuantity,omitempty"`
	// The currency of the amounts, as an ISO 4217 code. Null when the cost was in more than one
	// currency.
	Currency *string `json:"currency,omitempty"`
}

// CostReportSQL is what [Client.GetCostReportSQL] answers.
type CostReportSQL struct {
	// The SQL dialect asked for: `bigQuery`, `snowflake`, `athena`, `duckDb` or `clickHouse`.
	Dialect SQLDialect `json:"dialect"`
	// The query over your bucket export. It reads `FROM focus_costs`, which you replace with your own
	// table. Null when it cannot express one of the report's settings.
	SQL *string `json:"sql,omitempty"`
	// The report's settings the SQL cannot express. Empty when there is a query.
	Unsupported []CostReportSQLUnsupported `json:"unsupported"`
}

// CostReportSQLUnsupported is a part of [CostReportSQL].
type CostReportSQLUnsupported struct {
	// The setting: `settings.measure`, `settings.unitCost`, `settings.costBasis`, `settings.series`,
	// `settings.formula` or `granularity` of the report, `groupBy.` or `filter.` before a dimension,
	// such as `groupBy.segment`, the workspace's `spreadCommitmentDiscounts`, or `costAdjustments` for
	// the organization's cost adjustments.
	Setting string `json:"setting"`
	// Why, in one sentence for a person to read.
	Reason string `json:"reason"`
}

// CostReportSeries is a part of [CostReportSettings].
type CostReportSeries struct {
	// The letter `formula` names the series by, from `B` to `F`.
	Letter string `json:"letter"`
	// What the series shows: `cost`, a `businessMetric` or a `budget`.
	Type ReportSeriesType `json:"type"`
	// Which cost a `cost` series counts, as the cost filter document. Null when all of the workspace's
	// cost does, and for the other kinds.
	Filter *string `json:"filter,omitempty"`
	// What a `cost` series measures: `cost`, `usage`, `normalizedUsage` or `count`. Null for the other
	// kinds.
	Measure *CostMeasure `json:"measure,omitempty"`
	// Which cost a `cost` series counts: `billed`, `effective`, `list` or `contracted`. Null when it
	// is the report's.
	CostBasis *CostBasis `json:"costBasis,omitempty"`
	// How many of the report's bins back a `cost` series reads. The other kinds answer `0`.
	ShiftBins int `json:"shiftBins"`
	// The business metric a `businessMetric` series shows. Null for the other kinds.
	BusinessMetricID *string `json:"businessMetricId,omitempty"`
	// Which of a `businessMetric` series' values count: those whose label is one of the values listed
	// for every key. Null when all of them do, and for the other kinds.
	LabelFilter []UnitCostLabelCondition `json:"labelFilter,omitzero"`
	// The budget a `budget` series shows. Null for the other kinds.
	BudgetID *string `json:"budgetId,omitempty"`
}

// CostReportSeriesRequest is a part of [CostReportSettingsRequest].
type CostReportSeriesRequest struct {
	// The letter `formula` names the series by, from `B` to `F`, each used once. Required.
	Letter string `json:"letter"`
	// What the series shows: `cost`, a `businessMetric` or a `budget`. Required.
	Type ReportSeriesType `json:"type"`
	// Which cost a `cost` series counts, as CQL such as `costs.provider = 'aws'` or as the cost filter
	// document, in place of the report's own filter and saved filter. Left out, all of the workspace's
	// cost does.
	Filter *string `json:"filter,omitempty"`
	// What a `cost` series measures: `cost`, `usage`, `normalizedUsage` or `count`. Left out, it is
	// `cost`.
	Measure *CostMeasure `json:"measure,omitempty"`
	// Which cost a `cost` series counts: `billed`, `effective`, `list` or `contracted`. Left out, it
	// is the report's.
	CostBasis *CostBasis `json:"costBasis,omitempty"`
	// How many of the report's bins back a `cost` series reads, each lined up with the bin that many
	// later. Not in a `cumulative` bin. Left out, it is `0`. From 0 to 12.
	ShiftBins *int `json:"shiftBins,omitempty"`
	// The business metric a `businessMetric` series shows. Required for that kind. Not in an `hour`
	// bin.
	BusinessMetricID *string `json:"businessMetricId,omitempty"`
	// Which of a `businessMetric` series' values count: those whose label is one of the values listed
	// for every key. Left out or null, all of them do. From 1 to 5 keys.
	LabelFilter *[]UnitCostLabelConditionRequest `json:"labelFilter,omitempty"`
	// The budget a `budget` series shows, spread over the report's bins. Required for that kind. Not
	// in an `hour` or `cumulative` bin.
	BudgetID *string `json:"budgetId,omitempty"`
}

// CostReportSettings is a part of [CostReport].
type CostReportSettings struct {
	// Whether the report counts credits, such as promotional credits.
	IncludeCredits bool `json:"includeCredits"`
	// Whether the report counts refunds and corrections.
	IncludeRefunds bool `json:"includeRefunds"`
	// Whether the report counts tax.
	IncludeTax bool `json:"includeTax"`
	// Which cost the report counts: `billed`, `effective`, `list` or `contracted`.
	CostBasis CostBasis `json:"costBasis"`
	// Whether the report shows a forecast for the days to come.
	ShowForecast bool `json:"showForecast"`
	// What the report measures: `cost`, `usage` (the quantity used, each unit on its own),
	// `normalizedUsage` (AWS EC2 and RDS instance hours weighted by instance size) or `count`
	// (resources, or the distinct values of `CountOf`).
	Measure CostMeasure `json:"measure"`
	// The dimension whose distinct values a `count` counts in each group. Null when it counts
	// resources, and for any other measure.
	CountOf *ReportGrouping `json:"countOf,omitempty"`
	// The business metric the report shows beside its cost, and how. Null when it shows none.
	UnitCost *CostReportUnitCost `json:"unitCost,omitempty"`
	// The other window the report is shown beside.
	Comparison CostReportComparison `json:"comparison"`
	// Whether the report shows, beside the billed cost, an estimate for the days a connection billed
	// by the month has not billed yet. The API's report data holds the estimates only when asked with
	// `includeEstimates=true`.
	ShowEstimates bool `json:"showEstimates"`
	// Whether the report marks where its total moved to a new level and stayed there.
	ShowChangePoints bool `json:"showChangePoints"`
	// Whether the change points of a daily report leave out Saturdays and Sundays.
	ChangePointsIgnoreWeekends bool `json:"changePointsIgnoreWeekends"`
	// Further series beside the report's own, for `Formula` to name. The report's own is `A`. Empty
	// when there are none.
	Series []CostReportSeries `json:"series"`
	// What the report charts over its series, such as `(A + B) / C`. Null when it charts no formula.
	Formula *string `json:"formula,omitempty"`
	// Whether a `line` chart also forecasts each group it draws.
	ForecastByGroup bool `json:"forecastByGroup"`
	// How the report shows shared cost: `split` between the segments it is grouped by, or
	// `shownOnItsOwn` as unallocated cost, which a report not grouped by `segment` always is.
	SharedCostDisplay SharedCostDisplay `json:"sharedCostDisplay"`
}

// CostReportSettingsRequest is a part of [CreateCostReportRequest].
type CostReportSettingsRequest struct {
	// Whether the report counts credits, such as promotional credits. Left out, it is the workspace's
	// default.
	IncludeCredits *bool `json:"includeCredits,omitempty"`
	// Whether the report counts refunds and corrections. Left out, it is the workspace's default.
	IncludeRefunds *bool `json:"includeRefunds,omitempty"`
	// Whether the report counts tax. Left out, it is the workspace's default.
	IncludeTax *bool `json:"includeTax,omitempty"`
	// Which cost the report counts: `billed`, `effective`, `list` or `contracted`. `list` and
	// `contracted` count only cost whose source states them, and the report data's
	// `providersWithoutCostBasis` names the rest. Left out, it is the workspace's default.
	CostBasis *CostBasis `json:"costBasis,omitempty"`
	// Whether the report shows a forecast for the days to come. Left out, it is the workspace's
	// default.
	ShowForecast *bool `json:"showForecast,omitempty"`
	// What the report measures: `cost`, `usage` (the quantity used, each unit on its own),
	// `normalizedUsage` (AWS EC2 and RDS instance hours weighted by instance size) or `count`
	// (resources, or the distinct values of `CountOf`). `count` has no `cumulative` bin. Left out, it
	// is `cost`.
	Measure *CostMeasure `json:"measure,omitempty"`
	// The dimension whose distinct values a `count` counts in each group, such as `subAccount` for
	// accounts per team. Any dimension but `segment` and `resourceId`, and only with `count`. Left
	// out, it counts resources.
	CountOf *ReportGroupingRequest `json:"countOf,omitempty"`
	// The business metric the report shows beside its cost, and how. In any bin but `cumulative`, in
	// an `hour` bin only with a metric that has hourly values, and not beside a formula. Left out, the
	// report shows none.
	UnitCost *CostReportUnitCostRequest `json:"unitCost,omitempty"`
	// The other window the report is shown beside. Left out, it is the one the workspace's defaults
	// name.
	Comparison *CostReportComparisonRequest `json:"comparison,omitempty"`
	// Whether the report shows, beside the billed cost, an estimate for the days a connection billed
	// by the month has not billed yet. The API's report data holds the estimates only when asked with
	// `includeEstimates=true`. Left out, it is the workspace's default.
	ShowEstimates *bool `json:"showEstimates,omitempty"`
	// Whether the report marks where its total moved to a new level and stayed there. Left out, it is
	// `false`.
	ShowChangePoints *bool `json:"showChangePoints,omitempty"`
	// Whether the change points of a daily report leave out Saturdays and Sundays. Needs
	// `ShowChangePoints`. Left out, it is `false`.
	ChangePointsIgnoreWeekends *bool `json:"changePointsIgnoreWeekends,omitempty"`
	// Further series beside the report's own, for `Formula` to name. The report's own is `A`. At most
	// 5.
	Series *[]CostReportSeriesRequest `json:"series,omitempty"`
	// What the report charts over its series, such as `(A + B) / C`: the letters `A` to `F`, numbers,
	// `+ - * /` and parentheses. Series that are added or subtracted have the same unit. Not in a
	// `cumulative` bin or beside a unit cost metric. Spaces around it are dropped, and a blank one is
	// refused. At most 200 characters.
	Formula *string `json:"formula,omitempty"`
	// Whether a `line` chart also forecasts each group it draws, from that group's own history. Needs
	// `ShowForecast`. Left out, it is `false`.
	ForecastByGroup *bool `json:"forecastByGroup,omitempty"`
	// How a report grouped by `segment` shows shared cost: `split` divides each shared segment's cost
	// between the other segments by its own method, and `shownOnItsOwn` leaves it as unallocated cost.
	// `split` is refused without the `segment` grouping. Left out, it is the workspace's default on a
	// report grouped by `segment`.
	SharedCostDisplay *SharedCostDisplay `json:"sharedCostDisplay,omitempty"`
}

// CostReportUnitCost is a part of [CostReportSettings].
type CostReportUnitCost struct {
	// The business metric's ID.
	BusinessMetricID string `json:"businessMetricId"`
	// Which of the business metric's values count: those whose label is one of the values listed for
	// every key. Null when all of them do.
	LabelFilter []UnitCostLabelCondition `json:"labelFilter,omitzero"`
	// What the business metric's line shows: `perUnit`, the cost or usage for each unit of the metric,
	// `grossMargin`, the metric as revenue less the cost, in percent of the revenue, or `metricValue`,
	// the metric itself.
	Method UnitCostMethod `json:"method"`
	// How many of the metric's units a `perUnit` figure is for. Any other calculation answers `1`.
	Scale int `json:"scale"`
	// The low end of the target band: a cost or usage per `Scale` units, or a gross margin in percent.
	// Null when this end is open.
	TargetMin *Decimal `json:"targetMin,omitempty"`
	// The high end of the target band. Null when this end is open.
	TargetMax *Decimal `json:"targetMax,omitempty"`
	// The name the line shows in place of the computed one. Null when it shows the computed one.
	Name *string `json:"name,omitempty"`
}

// CostReportUnitCostRequest is a part of [CostReportSettingsRequest].
type CostReportUnitCostRequest struct {
	// The business metric, one of the report's workspace. Required.
	BusinessMetricID string `json:"businessMetricId"`
	// Which of the business metric's values count: those whose label is one of the values listed for
	// every key. Left out or null, all of them do. From 1 to 5 keys.
	LabelFilter *[]UnitCostLabelConditionRequest `json:"labelFilter,omitempty"`
	// What the business metric's line shows: `perUnit`, the cost or usage for each unit of the metric,
	// `grossMargin`, the metric as revenue less the cost, in percent of the revenue, or `metricValue`,
	// the metric itself. `perUnit` is refused when the report measures `count`, and `grossMargin` when
	// it measures anything but `cost`. `grossMargin` has no figures unless the metric's unit is the
	// currency of the report's cost. Left out, it is `perUnit`.
	Method *UnitCostMethod `json:"method,omitempty"`
	// How many of the metric's units a `perUnit` figure is for: 1, 100, 1000, 1000000 or 1000000000.
	// At 1000 it is the cost per thousand requests, for example. Any other calculation takes only 1.
	// Left out, it is `1`.
	Scale *int `json:"scale,omitempty"`
	// The low end of the target band: a cost or usage per `Scale` units, or a gross margin in percent.
	// 0 or more for `perUnit`, while `grossMargin` can be below 0. `metricValue` takes none. Left out,
	// this end is open.
	TargetMin *Decimal `json:"targetMin,omitempty"`
	// The high end of the target band, at least `TargetMin`. 0 or more for `perUnit`, while
	// `grossMargin` can be below 0. `metricValue` takes none. Left out, this end is open.
	TargetMax *Decimal `json:"targetMax,omitempty"`
	// The name the line shows in place of the computed one. Spaces around it are dropped, and a blank
	// one is refused. Left out, it shows the computed one. At most 100 characters.
	Name *string `json:"name,omitempty"`
}

// CostReportWidget is a part of [DashboardWidget].
type CostReportWidget struct {
	// The cost report the widget shows. Null once the report is deleted.
	CostReportID *string `json:"costReportId,omitempty"`
	// How the widget is drawn: `chart`, `table`, `kpi` or `changes`.
	Display WidgetDisplay `json:"display"`
	// The widget's settings.
	Options WidgetOptions `json:"options"`
}

// CostReportWidgetRequest is a part of [CreateDashboardWidgetRequest].
type CostReportWidgetRequest struct {
	// The cost report the widget shows. Required.
	CostReportID string `json:"costReportId"`
	// How the widget is drawn: `chart`, `table`, `kpi` or `changes`. Left out, it is `chart`.
	Display *WidgetDisplay `json:"display,omitempty"`
	// The widget's settings. Left out, it follows its report and the dashboard.
	Options *WidgetOptionsRequest `json:"options,omitempty"`
}

// CostRunRate is a part of [CostChangeComponent].
type CostRunRate struct {
	// The cost of the whole month at the average daily cost since the component began.
	ProjectedPeriodCost Decimal `json:"projectedPeriodCost"`
	// The cost of the whole month if every day cost as little as the cheapest day so far.
	LowerBound Decimal `json:"lowerBound"`
	// The cost of the whole month if every day cost as much as the dearest day so far.
	UpperBound Decimal `json:"upperBound"`
	// How many days with cost the projection is based on.
	ObservedDays int `json:"observedDays"`
	// How many days the month has.
	PeriodDays int `json:"periodDays"`
	// How the projection is made.
	Method CostRunRateMethod `json:"method"`
}

// CostSummary is what [Client.GetCostSummary] answers.
type CostSummary struct {
	// The workspace the read names, itself or by a workspace token. Null when it covers every
	// workspace the token reads.
	WorkspaceID *string `json:"workspaceId,omitempty"`
	// The first day of the window. As YYYY-MM-DD.
	StartDate string `json:"startDate"`
	// The last day of the window, itself included. As YYYY-MM-DD.
	EndDate string `json:"endDate"`
	// The window as a named range, such as `last30Days`. Null when the request sent dates.
	DateRange *DateRange `json:"dateRange,omitempty"`
	// The IANA time zone whose day a named range ends on, such as `Europe/Berlin`: the workspace's, or
	// `UTC` when the read names no workspace.
	TimeZone string `json:"timeZone"`
	// The cost over the window on `CostBasis`, in `Currency`. It never counts an estimate. Null when
	// the window holds more than one currency and the workspace converts none.
	TotalCost *Decimal `json:"totalCost,omitempty"`
	// The list cost over the window, in `Currency`. Null when `TotalCost` is.
	TotalListCost *Decimal `json:"totalListCost,omitempty"`
	// The effective cost over the window, in `Currency`. Null when `TotalCost` is.
	TotalEffectiveCost *Decimal `json:"totalEffectiveCost,omitempty"`
	// The estimates for the days connections billed by the month have not billed yet, on top of
	// `TotalCost`. Left out unless asked for with `includeEstimates=true`, and when `TotalCost` is
	// null.
	TotalEstimatedCost *Decimal `json:"totalEstimatedCost,omitempty"`
	// The currency of the amounts, as an ISO 4217 code. Null when the window holds more than one
	// currency and the workspace converts none.
	Currency *string `json:"currency,omitempty"`
	// Which cost `TotalCost` counts: `billed`, `effective`, `list` or `contracted`.
	CostBasis CostBasis `json:"costBasis"`
	// Whether credits count toward the figures.
	IncludeCredits bool `json:"includeCredits"`
	// Whether refunds and corrections count toward the figures.
	IncludeRefunds bool `json:"includeRefunds"`
	// Whether tax counts toward the figures.
	IncludeTax bool `json:"includeTax"`
	// The providers whose bills state no `list` or `contracted` cost, each with the effective cost
	// that every other figure leaves out. Empty when the read counts billed or effective cost.
	ProvidersWithoutCostBasis []ProviderUnstatedCost `json:"providersWithoutCostBasis"`
	// The cost of the earlier window over the days compared, in `Currency`. Null when nothing is
	// compared, and when `TotalCost` is null.
	PreviousCost *Decimal `json:"previousCost,omitempty"`
	// The cost of this window over the days compared, in `Currency`: `TotalCost`, or its part through
	// `ComparedThroughDate` when that cuts the window short. `Change` is this less `PreviousCost`.
	// Null when `PreviousCost` is.
	ComparedCost *Decimal `json:"comparedCost,omitempty"`
	// The first day of the earlier window. Null when nothing is compared. As YYYY-MM-DD.
	PreviousStartDate *string `json:"previousStartDate,omitempty"`
	// The last day of the earlier window that is compared, itself included. Null when nothing is
	// compared. As YYYY-MM-DD.
	PreviousEndDate *string `json:"previousEndDate,omitempty"`
	// The cost less the cost of the earlier window it is compared with: the same days of the month,
	// quarter or week before for a `DateRange` that runs to today, as many whole months before for one
	// that runs to the end of a month, quarter or year, and otherwise the days right before the
	// window. Positive is a rise. When `ComparedThroughDate` cuts the window short, only as many days
	// of the earlier one count. Null when nothing is compared.
	Change *Decimal `json:"change,omitempty"`
	// The change in percent of the cost it is compared with. Null when that is zero or nothing is
	// compared.
	ChangePercent *float64 `json:"changePercent,omitempty"`
	// How the amounts were converted, and the cost no exchange rate converts.
	CurrencyConversion CurrencyConversionSummary `json:"currencyConversion"`
	// Where effective cost counts commitment discounts: `asApplied` on the usage the provider applied
	// each one to, or `spread` across each day's eligible AWS usage. Billed cost is always as applied.
	CommitmentDiscountPlacement CommitmentDiscountPlacement `json:"commitmentDiscountPlacement"`
	// Whether effective cost counts a cost adjustment of the organization, which it does when one
	// covers a connection and a day of the read. Billed, list and contracted cost never count one.
	HasCostAdjustments bool `json:"hasCostAdjustments"`
	// How the figures show a Kubernetes cluster's idle capacity: `off` as a line of its own,
	// `byCluster` and `byNode` shared each day among what ran on the cluster or the node, in
	// proportion to its cost. A cluster's total stays the same.
	IdleCapacitySpread IdleCapacitySpread `json:"idleCapacitySpread"`
	// The services with the largest cost, the largest first. At most 10.
	TopServices []ServiceCost `json:"topServices"`
	// The cost of each connection, the largest first.
	Connections []ConnectionCost `json:"connections"`
	// The first day the plan lets you read, when the window began before it. Null when the whole
	// window was read. As YYYY-MM-DD.
	HistoryStartDate *string `json:"historyStartDate,omitempty"`
	// The latest day every connection billed by the day has delivered cost for. A later day may still
	// change. Null until one has delivered. As YYYY-MM-DD.
	DataThroughDate *string `json:"dataThroughDate,omitempty"`
	// The last day whose cost has settled. A later day still misses part of its cost, so less on it is
	// no drop in spend. As YYYY-MM-DD.
	SettledThroughDate string `json:"settledThroughDate"`
	// The connections billed by the month, each with the last day it is billed through. A later day
	// holds no cost of theirs yet, which is no drop in spend.
	ConnectionsBilledByMonth []BilledThroughConnection `json:"connectionsBilledByMonth"`
	// Whether some or all of the cost is the made-up sample data a new organization starts with.
	HasSampleData bool `json:"hasSampleData"`
	// The last day the change covers, when the window holds later days whose cost is still arriving.
	// Null when the whole windows are compared. As YYYY-MM-DD.
	ComparedThroughDate *string `json:"comparedThroughDate,omitempty"`
}

// CreateAllocationRuleRequest is the body [Client.CreateAllocationRule] sends.
type CreateAllocationRuleRequest struct {
	// The workspace to create the allocation rule in. Empty, it is the client's default workspace
	// ([WithWorkspaceID]).
	WorkspaceID string `json:"workspaceId"`
	// The allocation rule's name. Spaces around it are removed. At most 200 characters. Required.
	Name string `json:"name"`
	// The rule's place in the order. A lower one is tried first, and the older rule goes first when
	// two are equal. Left out, it is `100`. From -1000000 to 1000000.
	Priority *int `json:"priority,omitempty"`
	// The cost the rule claims, as CQL such as `costs.service = 'Amazon Elastic Compute Cloud' AND
	// costs.region = 'eu-central-1'` or as the cost filter document. It needs at least one condition
	// and cannot read a virtual tag, a segment, tag compliance or a connection. The workspace's
	// enabled rules read at most 8 lookup table columns between them, and a rule past that is refused.
	// Required.
	Filter string `json:"filter"`
	// The segment the claimed cost goes to, one of the same workspace. Required.
	SegmentID string `json:"segmentId"`
	// Whether the rule claims cost. Left out, it is `true`.
	IsEnabled *bool `json:"isEnabled,omitempty"`
}

// CreateBudgetRequest is the body [Client.CreateBudget] sends.
type CreateBudgetRequest struct {
	// The workspace to create the budget in. Empty, it is the client's default workspace
	// ([WithWorkspaceID]).
	WorkspaceID string `json:"workspaceId"`
	// The budget's name. From 1 to 200 characters, and it cannot contain `<script`. Required.
	Name string `json:"name"`
	// The currency of the amounts, as an ISO 4217 code such as `USD`. A usage budget's amounts are
	// quantities, which no currency applies to. Left out, it is the currency the workspace shows its
	// cost in. Cost that no exchange rate converts to it does not count, and the budget's
	// `unconverted` names that cost.
	Currency *string `json:"currency,omitempty"`
	// What the amounts count: `cost` in `Currency`, or `usage`, a quantity of `usageUnit` in the cost
	// report `CostReportID` names. It cannot change later. Left out, it is `cost`.
	Measure *BudgetMeasure `json:"measure,omitempty"`
	// The unit a usage budget counts, spelled as on the provider's bill, such as `Tokens` or
	// `GPU-Hours`. Usage in any other unit does not count. Required for `usage`, refused for `cost`.
	// At most 64 characters.
	UsageUnit *string `json:"usageUnit,omitempty"`
	// Which cost the budget counts: `billed`, `effective`, `list` or `contracted`. Left out, it is
	// `effective`. Refused for a budget on a cost report, which counts the report's own choice, and
	// for a usage budget.
	CostBasis *CostBasis `json:"costBasis,omitempty"`
	// The first day of the first period, on or before 2100-12-31. A day so far back that the budget
	// would pass 1000 periods by today is refused. Left out, it is today in the workspace's calendar,
	// so a monthly budget made on the 27th runs from the 27th to the 26th. For calendar months, give
	// the first of a month. As YYYY-MM-DD.
	StartDate *string `json:"startDate,omitempty"`
	// How many of `IntervalUnit` each period lasts, so a quarter is 3 months. Left out, it is `1`.
	// From 1 to 366.
	IntervalCount *int `json:"intervalCount,omitempty"`
	// The unit a period's length is counted in: `day`, `week`, `month` or `year`. Left out, it is
	// `month`.
	IntervalUnit *BudgetIntervalUnit `json:"intervalUnit,omitempty"`
	// One amount for every period, from the first through the one after today's. Give this or
	// `Periods`, or both when every period has this amount. More than 0, below 10^16 and with at most
	// two decimals.
	Amount *Decimal `json:"amount,omitempty"`
	// An amount for each period, in order from the first and without a gap. Give this or `Amount`, or
	// both when every period has that amount. At most 1000, and none may start after 2100-12-31.
	Periods *[]BudgetPeriodRequest `json:"periods,omitempty"`
	// The alert thresholds. A percent can stand once for the spend and once for the forecast. Left
	// out, the budget alerts at 50, 80 and 100 percent of the amount spent. An empty list is refused.
	Alerts *[]BudgetAlertRequest `json:"alerts,omitempty"`
	// The segment whose cost the budget counts. Left out, and without a `CostReportID`, it counts all
	// of the workspace's cost.
	SegmentID *string `json:"segmentId,omitempty"`
	// The cost report whose cost the budget counts, with the report's filter and settings. Give this
	// or `SegmentID`, not both. A cost report can have one cost budget and one usage budget. Required
	// for a usage budget.
	CostReportID *string `json:"costReportId,omitempty"`
	// The dimension the budget's lines divide its cost by. Required with `Lines`, and refused for a
	// usage budget.
	SplitBy *ReportGroupingRequest `json:"splitBy,omitempty"`
	// The budget's lines, each for one value of `SplitBy`. Together they cannot be more than a
	// period's amount, and what they leave is the budget for everything else. At most 50, and at most
	// 6000 amounts in all, which is the number of lines times the number of periods.
	Lines *[]BudgetLineRequest `json:"lines,omitempty"`
	// Whether the last period's amount goes on for the periods after it. With `false` the budget ends
	// with its last period. Left out, it is `true`.
	IsOpenEnded *bool `json:"isOpenEnded,omitempty"`
	// Whether the notification channels of the budget's alerts and lines get a summary of where it
	// stands every Monday from 08:00 in the workspace's time zone. A channel gets one message for all
	// its budgets. Left out, it is `false`.
	SendWeeklySummary *bool `json:"sendWeeklySummary,omitempty"`
	// A note for the message a crossed threshold sends, on one line. Spaces around it are removed.
	// Everyone who reads the channel sees it. Left out, there is none. At most 300 characters.
	MessageNote *string `json:"messageNote,omitempty"`
	// The member the message of a crossed threshold names, and mentions in Slack when they linked
	// their account. They have to be able to see the workspace. Left out, it names nobody.
	NotifyUserID *string `json:"notifyUserId,omitempty"`
}

// CreateBudgetVersionRequest is the body [Client.CreateBudgetVersion] sends.
type CreateBudgetVersionRequest struct {
	// The version's name. The budget cannot have another version of that name, whatever its casing.
	// Spaces around it are removed. From 1 to 100 characters. Required.
	Name string `json:"name"`
}

// CreateBusinessMetricRequest is the body [Client.CreateBusinessMetric] sends.
type CreateBusinessMetricRequest struct {
	// The workspace to create the business metric in. Empty, it is the client's default workspace
	// ([WithWorkspaceID]).
	WorkspaceID string `json:"workspaceId"`
	// The business metric's name. Spaces around it are removed. From 1 to 200 characters. Required.
	Name string `json:"name"`
	// What the metric counts, in the singular, such as `customer` or `transaction`. Spaces around it
	// are removed. From 1 to 50 characters. Required.
	Unit string `json:"unit"`
	// The labels each value can carry, such as `customer` or `region`. They cannot change later.
	// Spaces around them are removed, they differ by more than case, and none is `date`, `amount` or,
	// for a metric by the hour, `hour`. Left out, there are none. At most 5, each of at most 100
	// characters.
	LabelColumns *[]string `json:"labelColumns,omitempty"`
	// How days add up to a longer period in a cost report: `sum` for a volume such as transactions, or
	// `average`, `maximum`, `minimum` or `last` for a count such as active users. Left out, it is
	// `sum`.
	RollUp *MetricRollUp `json:"rollUp,omitempty"`
	// What a day without a value counts as: `none`, `zero`, or `carryForward` for the last value of
	// the 92 days before, which `sum` refuses. Left out, it is `none`.
	GapFill *MetricGapFill `json:"gapFill,omitempty"`
	// What each value is for: a `day`, or an `hour` in UTC, which lets a cost report by the hour use
	// the metric. It cannot change later. Left out, it is `day`.
	Granularity *MetricGranularity `json:"granularity,omitempty"`
}

// CreateCalculationRequest is the body [Client.CreateCalculation] sends.
type CreateCalculationRequest struct {
	// The workspace to create the calculation in. Empty, it is the client's default workspace
	// ([WithWorkspaceID]).
	WorkspaceID string `json:"workspaceId"`
	// The calculation's name, unique in the workspace whatever its casing. Spaces around it are
	// removed. At most 200 characters. Required.
	Name string `json:"name"`
	// What the calculation is for, in the words of whoever keeps it. Spaces around it are removed.
	// Left out or blank, it has none. At most 500 characters.
	Description *string `json:"description,omitempty"`
	// The inputs of the formula, one for each letter it names. They are answered in the order of their
	// letters. At most 4. Required.
	Inputs []CalculationInputRequest `json:"inputs"`
	// The formula, such as `A / (A + B)`. It has to name every input and no other. At most 200
	// characters. Required.
	Formula string `json:"formula"`
	// How the figure is shown: as a `number` or as a `percent`, whose formula gives a part of 1 and
	// whose figure is 75 for a result of 0.75. Left out, it is `number`.
	Display *CalculationDisplay `json:"display,omitempty"`
	// How many units the figure is for: 1, 100, 1000, 1000000 or 1000000000. A `percent` takes only 1.
	// Left out, it is `1`.
	Scale *int `json:"scale,omitempty"`
}

// CreateConnectionRequest is the body [Client.CreateConnection] sends.
type CreateConnectionRequest struct {
	// The provider to connect, by its key, such as `aws`. `custom` creates a custom provider, which
	// takes your own cost. Required.
	Provider ProviderKey `json:"provider"`
	// The connection's name. Spaces around it are removed. Left out, it is the provider's name.
	// Required for a custom provider. At most 255 characters.
	Name *string `json:"name,omitempty"`
	// What the connection is for, in the words of whoever keeps it. At most 1000 characters.
	Description *string `json:"description,omitempty"`
	// The provider's own ID of the account, such as an Azure tenant ID. Where the credentials prove
	// the account, they must prove this one. Left out, it is the one they prove. Metronome names no
	// account and takes none. At most 255 characters.
	AccountID *string `json:"accountId,omitempty"`
	// How the connection signs in: `federated`, where your account trusts Costnative and no secret is
	// stored, or `providerDefault`, the provider's own way. The provider's `authenticationMethods`
	// lists the ones it takes. Left out, it is `providerDefault`.
	AuthenticationMethod *ConnectionAuthenticationMethod `json:"authenticationMethod,omitempty"`
	// What Costnative signs in to the provider with, by the names the provider's
	// `authenticationMethods` lists for the method. A name it does not list is refused with 400. No
	// answer ever shows them. Empty for a custom provider, which takes none. Required.
	Credentials map[string]string `json:"credentials"`
	// What the connection reads and how, by the names in the provider's `settingFields`. A name not
	// listed there is refused with 400. An AWS connection that names an `export_bucket` without
	// `export_prefix` or `export_name` stores the default of each, and answers with it.
	Settings *map[string]string `json:"settings,omitempty"`
	// What the uploads of a custom provider hold and how they are read. Left out, it takes FOCUS CSV
	// files. Refused with 400 for every other provider.
	CustomProvider *CustomProviderSetupRequest `json:"customProvider,omitempty"`
	// How often the connection is collected on its own, in minutes. Some providers allow no less than
	// several hours. Left out, it is `1440`, once a day. From 60 to 10080.
	SyncIntervalMinutes *int `json:"syncIntervalMinutes,omitempty"`
	// Whether Costnative collects the connection on its own. Off, it is collected, and its credentials
	// are checked, only on request, after a first import that always runs. Left out, it is `true`.
	IsAutomaticSyncEnabled *bool `json:"isAutomaticSyncEnabled,omitempty"`
	// Whether to also keep the connection's cost by the UTC hour, for the past 62 days. For AWS and
	// Google Cloud only. Left out, it is `false`.
	CollectHourly *bool `json:"collectHourly,omitempty"`
	// Whether totals and tracked spend leave the connection's cost out unless a read names it, because
	// another connection already brings the same bill. For LiteLLM only. Left out, it is `false`.
	RepeatsConnectedBill *bool `json:"repeatsConnectedBill,omitempty"`
}

// CreateCostAdjustmentRequest is the body [Client.CreateCostAdjustment] sends.
type CreateCostAdjustmentRequest struct {
	// The cost adjustment's name, by which a cost report names it. Spaces around it are dropped, and
	// it cannot be blank. At most 100 characters. Required.
	Name string `json:"name"`
	// What is added to effective cost, in percent of it, such as `-10` for ten percent less. It has at
	// most two decimals and is not 0. From -90 to 100. Required.
	Percent float64 `json:"percent"`
	// The first day whose charges are adjusted. From 2000-01-01 to 2099-12-31. As YYYY-MM-DD.
	// Required.
	StartDate string `json:"startDate"`
	// The last day whose charges are adjusted, itself included. Left out, the cost adjustment has no
	// end. From `StartDate` to 2099-12-31. As YYYY-MM-DD.
	EndDate *string `json:"endDate,omitempty"`
	// The provider whose connections are all adjusted, those added later too, such as `aws`. Send this
	// or `ConnectionID`, never both.
	Provider *ProviderKey `json:"provider,omitempty"`
	// The one connection that is adjusted. Send this or `Provider`, never both.
	ConnectionID *string `json:"connectionId,omitempty"`
	// The only services that are adjusted, by the provider's name for them. Left out or null, every
	// one is. From 1 to 50, each named once, none blank and each at most 512 characters.
	ServiceNames *[]string `json:"serviceNames,omitempty"`
	// The only accounts that are adjusted, by the provider's own ID of them. Left out or null, every
	// one is. From 1 to 50, each named once, none blank and each at most 512 characters.
	AccountIDs *[]string `json:"accountIds,omitempty"`
	// The cost adjustment's place in the order. A lower one is tried first, and a charge takes the
	// first one that covers it and no other. Of two that are equal, the one given it last goes first.
	// Gaps are allowed, and the others keep theirs. Left out, it comes after all the others. Send one
	// when another has 1000000 already. From 1 to 1000000.
	Priority *int `json:"priority,omitempty"`
}

// CreateCostAlertRequest is the body [Client.CreateCostAlert] sends.
type CreateCostAlertRequest struct {
	// The workspace to create the cost alert in. Empty, it is the client's default workspace
	// ([WithWorkspaceID]).
	WorkspaceID string `json:"workspaceId"`
	// The cost alert's name. At most 255 characters. Required.
	Name string `json:"name"`
	// What the alert watches: `cost`, the figure `Condition` describes, `tagCoverage`, the workspace's
	// tag coverage falling under a percent, or `anomaly`, a day out of a value's usual pattern.
	// Required.
	Type CostAlertType `json:"type"`
	// The figure that sets the alert off, as exactly one of `amount`, `percent` and
	// `percentagePoints`. Which one the alert takes follows from `Type` and `Condition`. Any other is
	// refused. Required.
	Threshold CostAlertThresholdRequest `json:"threshold"`
	// The smallest change worth an alert, in the alert's currency, in `usageUnit` for a condition on
	// `usage`, or in percentage points for one on `grossMargin`. Only a condition that compares and
	// has a threshold in percent takes one. Above 0, below 10^20 and with at most 8 decimal places.
	// Left out, every change counts.
	MinAmount *Decimal `json:"minAmount,omitempty"`
	// The connections whose cost counts. Left out or null, all of the workspace's do. From 1 to 100.
	ConnectionIDs *[]string `json:"connectionIds,omitempty"`
	// Which cost counts, as CQL such as `costs.provider = 'aws'` or as the cost filter document. Left
	// out, all of the workspace's cost does.
	Filter *string `json:"filter,omitempty"`
	// The notification channels it is sent to. Left out, there are none. At most 20.
	ChannelIDs *[]string `json:"channelIds,omitempty"`
	// How many minutes lie between two checks of the alert. Left out, it is `60`. From 15 to 1440.
	EvaluationIntervalMinutes *int `json:"evaluationIntervalMinutes,omitempty"`
	// What a `cost` alert measures and when it is set off. Required for that kind, refused for the
	// others.
	Condition *CostAlertConditionRequest `json:"condition,omitempty"`
	// The dimension whose values are checked one by one, each setting the alert off on its own.
	// Required for `anomaly`, and otherwise only for a condition on cost without `daysOfWeek` or a
	// second filter. Left out or empty, one figure is checked. At most 1.
	GroupBy *[]ReportGroupingRequest `json:"groupBy,omitempty"`
	// How urgent the alert is: `info`, `warning` or `critical`. Its messages and webhooks say so. Left
	// out, it is `warning`.
	Severity *CostAlertSeverity `json:"severity,omitempty"`
	// What the cost is divided by. Required for a condition on `unitCost` or `grossMargin`, refused
	// for every other alert.
	UnitCost *CostAlertUnitCostRequest `json:"unitCost,omitempty"`
	// Whether yesterday and today are checked too, while their cost is still arriving, so a rise is
	// told sooner. Only the cost that has arrived counts. Taken by `anomaly` and by a condition on
	// `cost` whose direction is `increases` and that has no second filter. Left out, it is `false`.
	IncludeUnsettledDays *bool `json:"includeUnsettledDays,omitempty"`
	// Whether the notification channels are also told when it is over, at most once a day for the
	// alert or for each value of its grouping. Left out, it is `false`.
	NotifyOnRecovery *bool `json:"notifyOnRecovery,omitempty"`
	// On how many days in a row the threshold has to be crossed before it sets the alert off. An
	// `anomaly` alert takes only `1`. Left out, it is `1`. From 1 to 6.
	ConsecutiveDays *int `json:"consecutiveDays,omitempty"`
	// The smallest cost worth an alert, in the alert's currency. The larger of the two costs compared
	// has to reach it, for each value of the grouping on its own. Only a condition on `cost` that
	// compares and has a threshold in percent takes one. Above 0, below 10^20 and with at most 8
	// decimal places. Left out, every cost counts.
	MinSpend *Decimal `json:"minSpend,omitempty"`
	// After how many days without cost a value counts as new again, so that an `anomaly` alert tells
	// of it. Every other kind refuses it. Left out, new values are not told. From 7 to 90.
	NewValueDays *int `json:"newValueDays,omitempty"`
	// Which cost the alert measures: `billed`, `effective`, `list` or `contracted`. Refused for
	// `tagCoverage`, `anomaly` and a condition on `commitmentCoverage` or `usage`. Left out, it is
	// `effective`.
	CostBasis *CostBasis `json:"costBasis,omitempty"`
	// The breakdowns the message adds after its figures, in order: `topGroups` for the largest groups,
	// and `changes` for what changed most, which only an alert that compares two windows takes. Left
	// out, there are none. At most 3.
	Blocks *[]CostAlertMessageBlockRequest `json:"blocks,omitempty"`
	// The saved filter the cost is read through, on top of the alert's own filter. A later change to
	// the saved filter changes what the alert measures. Left out, there is none.
	SavedFilterID *string `json:"savedFilterId,omitempty"`
	// A note for the message the alert sends, on one line. Everyone who reads the channel sees it.
	// Spaces around it are dropped, and an empty one is refused. Left out, there is none. At most 300
	// characters.
	MessageNote *string `json:"messageNote,omitempty"`
	// The member the message names, and mentions in Slack when they linked their account. They have to
	// be able to see the workspace. Left out, it names nobody.
	NotifyUserID *string `json:"notifyUserId,omitempty"`
	// Whether the alert is on. With `false` it starts paused and is not checked until it is resumed.
	// Left out, it is `true`.
	IsEnabled *bool `json:"isEnabled,omitempty"`
	// When the pause ends, after now and at most 7 days ahead. The first check after it resumes the
	// alert. Refused unless `IsEnabled` is `false`. Left out, the pause lasts until the alert is
	// resumed.
	ResumesAt *time.Time `json:"resumesAt,omitempty"`
	// Whether the alert starts archived. An archived alert is never checked, and a list leaves it out
	// unless asked for. Left out, it is `false`.
	IsArchived *bool `json:"isArchived,omitempty"`
}

// CreateCostReportRequest is the body [Client.CreateCostReport] sends.
type CreateCostReportRequest struct {
	// The workspace to create the cost report in. Empty, it is the client's default workspace
	// ([WithWorkspaceID]).
	WorkspaceID string `json:"workspaceId"`
	// The cost report's name. At most 200 characters. Required.
	Name string `json:"name"`
	// The folder to keep the cost report in. Left out, it is in no folder.
	FolderID *string `json:"folderId,omitempty"`
	// Which cost counts, as CQL such as `costs.provider = 'aws'` or as the cost filter document. Left
	// out, all of the workspace's cost does.
	Filter *string `json:"filter,omitempty"`
	// The dimensions the cost is split by, in order. Left out, it is split by `serviceName`, and an
	// empty list shows one total. At most 4.
	GroupBy *[]ReportGroupingRequest `json:"groupBy,omitempty"`
	// The window as a named range, such as `last30Days`, or `custom` for the days of `StartDate` and
	// `EndDate`. Left out, it is the workspace's default window.
	DateRange *DateRange `json:"dateRange,omitempty"`
	// The first day of a custom window. Required with `custom`, refused with a named window. As
	// YYYY-MM-DD.
	StartDate *string `json:"startDate,omitempty"`
	// The last day of a custom window, itself included. Required with `custom`, refused with a named
	// window. Not before `StartDate`, and at most 2100-12-31. As YYYY-MM-DD.
	EndDate *string `json:"endDate,omitempty"`
	// How the report is drawn, such as `line`, `stackedBar` or `table`. `waterfall` needs a
	// comparison. Left out, it is `stackedBar`.
	ChartType *ChartType `json:"chartType,omitempty"`
	// Whether the chart runs along time (`date`) or draws one bar per group (`group`). `group` needs a
	// `bar` or `stackedBar` chart, a grouping and any bin but `cumulative`. Left out, it is `date`.
	ChartAxis *ChartAxis `json:"chartAxis,omitempty"`
	// What the chart draws: `amount`, or `percentOfTotal` for each group's share of its bin's total. A
	// chart that cannot draw shares draws amounts. Left out, it is `amount`.
	ChartValues *ChartValues `json:"chartValues,omitempty"`
	// How the cost is split over time, such as `day` or `month`. `hour` needs a window of at most 31
	// days within the last 62, and so does the window compared with. It has no forecast, so a forecast
	// that is only the workspace's default is turned off. Left out, it is the workspace's default, or
	// `day` where a count, a unit cost, the group axis or a drawn calculation rules out a running
	// total, and where the window rules out `hour`. A formula, a shifted series or a budget series
	// needs a bin other than `cumulative`.
	Granularity *Granularity `json:"granularity,omitempty"`
	// What the report counts and shows beside its window and groups. A setting left out takes the
	// workspace's default.
	Settings *CostReportSettingsRequest `json:"settings,omitempty"`
	// The saved filter the report is read through, on top of its own filter and its folders'. A later
	// change to the saved filter changes the report too.
	SavedFilterID *string `json:"savedFilterId,omitempty"`
	// The workspace's calculations the report shows over its own cost, in the order of its headline
	// figures. Each is listed once. At most one is drawn on the chart, and none beside a unit cost, a
	// formula or a series on the right axis, or in a `cumulative` bin. The right axis takes every
	// series but a budget or a `cost` series that measures `cost`, both beside a report that measures
	// `cost`. At most 5.
	Calculations *[]CostReportCalculationRequest `json:"calculations,omitempty"`
}

// CreateDashboardRequest is the body [Client.CreateDashboard] sends.
type CreateDashboardRequest struct {
	// The workspace to create the dashboard in. Empty, it is the client's default workspace
	// ([WithWorkspaceID]).
	WorkspaceID string `json:"workspaceId"`
	// The dashboard's name. At most 200 characters. Required.
	Name string `json:"name"`
	// The window every report widget is read over, as a named range such as `last30Days`, or `custom`
	// for the days of `StartDate` and `EndDate`. Left out, it is `last30Days`.
	DateRange *DateRange `json:"dateRange,omitempty"`
	// How the cost is split over time, such as `day` or `month`. `hour` needs a window of at most 31
	// days within the last 62. Left out, it is `day`.
	Granularity *Granularity `json:"granularity,omitempty"`
	// The first day of a custom window. Required with `custom`, refused with a named range. As
	// YYYY-MM-DD.
	StartDate *string `json:"startDate,omitempty"`
	// The last day of a custom window, itself included. Required with `custom`, refused with a named
	// range. As YYYY-MM-DD.
	EndDate *string `json:"endDate,omitempty"`
	// What the dashboard is for, in the words of whoever keeps it. Spaces around it are removed, and a
	// blank one is kept as null. At most 500 characters.
	Description *string `json:"description,omitempty"`
	// The dashboard's labels, each at most 40 characters. Spaces around one are removed, and labels
	// that differ only in case are kept once, as first spelled. At most 10.
	Tags *[]string `json:"tags,omitempty"`
	// The member who looks after the dashboard, one who can view the workspace's dashboards. Left out,
	// it is the person who creates it, and none when an API token does.
	OwnerUserID *string `json:"ownerUserId,omitempty"`
	// What every report widget compares with: `previousPeriod`, the period before, or
	// `samePeriodLastYear`, the same days a year earlier. Left out, each report keeps its own
	// comparison. `none` and `custom` are refused.
	ComparisonMode *ComparisonMode `json:"comparisonMode,omitempty"`
	// The dimensions a widget with `useDashboardGrouping` is split by, in order. Left out or empty,
	// each report keeps its own. At most 4.
	GroupBy *[]ReportGroupingRequest `json:"groupBy,omitempty"`
	// Which cost every report widget counts: `billed`, `effective`, `list` or `contracted`. Left out,
	// each report keeps its own.
	CostBasis *CostBasis `json:"costBasis,omitempty"`
	// Which cost every report widget counts, as CQL such as `costs.provider = 'aws'` or as the cost
	// filter document, on top of its report's own filter. Its conditions are joined with `AND` only,
	// and its JSON document has at most 6,000 characters once URL-encoded. Left out, it narrows
	// nothing.
	Filter *string `json:"filter,omitempty"`
	// The folder to keep the dashboard in. Left out, it is in no folder.
	FolderID *string `json:"folderId,omitempty"`
	// The saved filter its cost reports are read through, on top of their own filters and `Filter`.
	SavedFilterID *string `json:"savedFilterId,omitempty"`
}

// CreateDashboardWidgetRequest is the body [Client.CreateDashboardWidget] sends.
type CreateDashboardWidgetRequest struct {
	// The widget's title. At most 200 characters. Required.
	Title string `json:"title"`
	// Where the widget sits on the dashboard's grid. Required.
	Position WidgetPositionRequest `json:"position"`
	// A saved cost report to show. A widget names exactly one of this, `Budget`, `SavingsView` and
	// `Text`.
	CostReport *CostReportWidgetRequest `json:"costReport,omitempty"`
	// A budget to show. A widget names exactly one of this, `CostReport`, `SavingsView` and `Text`.
	Budget *BudgetWidgetRequest `json:"budget,omitempty"`
	// A savings view to show. A widget names exactly one of this, `CostReport`, `Budget` and `Text`.
	SavingsView *SavingsViewWidgetRequest `json:"savingsView,omitempty"`
	// Words to show. A widget names exactly one of this, `CostReport`, `Budget` and `SavingsView`.
	Text *TextWidgetRequest `json:"text,omitempty"`
}

// CreateFolderRequest is the body [Client.CreateFolder] sends.
type CreateFolderRequest struct {
	// The workspace to create the folder in. Empty, it is the client's default workspace
	// ([WithWorkspaceID]).
	WorkspaceID string `json:"workspaceId"`
	// The folder's name. From 1 to 200 characters. Required.
	Name string `json:"name"`
	// The folder to create it in. Left out, it is at the top of the workspace. Folders nest at most 20
	// deep.
	ParentFolderID *string `json:"parentFolderId,omitempty"`
	// The saved filter its cost reports are read through, on top of their own filters.
	SavedFilterID *string `json:"savedFilterId,omitempty"`
}

// CreateLookupTableRequest is the body [Client.CreateLookupTable] sends.
type CreateLookupTableRequest struct {
	// The workspace to create the lookup table in. Empty, it is the client's default workspace
	// ([WithWorkspaceID]).
	WorkspaceID string `json:"workspaceId"`
	// The lookup table's name. Spaces around it are removed. At most 100 characters. Required.
	Name string `json:"name"`
	// The field of a cost line the table looks up: `subAccount`, `billingAccount`, `serviceName`,
	// `serviceCategory`, `region`, `resourceGroup`, `cluster`, `namespace` or `tag`. Required.
	KeyField LookupTableKeyField `json:"keyField"`
	// The tag key the table looks up. Required when `KeyField` is `tag`, refused otherwise. At most
	// 142 characters.
	KeyTagKey *string `json:"keyTagKey,omitempty"`
	// The table's columns, each with a name of its own, which cost reports, filters and allocation
	// rules can read. From 1 to 5. Required.
	Columns []LookupTableColumnRequest `json:"columns"`
	// Which cost the table applies to, as CQL such as `costs.provider = 'gcp'` or as the cost filter
	// document. It can read the provider and the fields `KeyField` takes. Left out, the table applies
	// to all cost. At most 5 conditions.
	Filter *string `json:"filter,omitempty"`
	// The values for each key. Left out, the table has no entries. At most 10,000.
	Entries *[]LookupTableEntryRequest `json:"entries,omitempty"`
	// The values for keys no entry in force names, in the order they are tried. Left out, the table
	// has no patterns. At most 100.
	Patterns *[]LookupTablePatternRequest `json:"patterns,omitempty"`
}

// CreateNoteRequest is the body [Client.CreateNote] sends.
type CreateNoteRequest struct {
	// The workspace to create the note in. Empty, it is the client's default workspace
	// ([WithWorkspaceID]).
	WorkspaceID string `json:"workspaceId"`
	// The day the note is on, on the workspace's calendar, or the first of them when it has an
	// `EndDate`. A note names exactly one of this and `OccurredAt`. As YYYY-MM-DD.
	StartDate *string `json:"startDate,omitempty"`
	// What the note says. At most 1,000 characters, not counting surrounding spaces. Required.
	Text string `json:"text"`
	// The cost reports the note is on, all of the same workspace. Left out or null, it is on the whole
	// workspace, so it shows on every cost report, as a deploy or an incident does. From 1 to 10.
	CostReportIDs *[]string `json:"costReportIds,omitempty"`
	// Words to find the note by, kept in lower case. One named twice, whatever its case, is refused.
	// Each has 1 to 40 letters, digits or `-_.:/`. At most 10.
	Tags *[]string `json:"tags,omitempty"`
	// An https link to read more, such as the pipeline run. Costnative never opens it. Spaces around
	// it are removed. At most 2,048 characters.
	URL *string `json:"url,omitempty"`
	// Further facts as keys and values, such as a commit or an environment, without spaces around
	// them, each key once whatever its case. At most 10.
	Context *[]NoteContextEntry `json:"context,omitempty"`
	// When what the note records happened. The note is then on that day in the workspace's time zone.
	// A note names exactly one of this and `StartDate`.
	OccurredAt *time.Time `json:"occurredAt,omitempty"`
	// Which cost a note on the whole workspace is about, as CQL such as `costs.provider = 'aws'` or as
	// the cost filter document. It takes up to 5 conditions, all of which must hold, each naming up to
	// 10 values of the provider, the service, the account, a tag or a virtual tag, by `=` or `IN`.
	// Left out, it is about all of the workspace's cost.
	Filter *string `json:"filter,omitempty"`
	// What the note is about: `business`, `technical` or `provider`. Left out, it has no category.
	Category *NoteCategory `json:"category,omitempty"`
	// The last day it goes on, itself included, from the note's own day to 90 days after it. On the
	// whole workspace it keeps the alerts it covers quiet until then, which takes the right to manage
	// alerts (`manageCostAlerts`) and to see all of that cost. Left out, the note is about its one
	// day. As YYYY-MM-DD.
	EndDate *string `json:"endDate,omitempty"`
	// Whether the note is created resolved, so it is not among the open ones and keeps no alert quiet.
	// Left out, it is `false`.
	IsResolved *bool `json:"isResolved,omitempty"`
}

// CreateNotificationChannelRequest is the body [Client.CreateNotificationChannel] sends.
type CreateNotificationChannelRequest struct {
	// The notification channel's name. At most 200 characters. Required.
	Name string `json:"name"`
	// Makes a channel that sends email. A request names exactly one of `Email`, `Slack`, `Teams` and
	// `Webhook`, and the channel stays of that type.
	Email *EmailChannelRequest `json:"email,omitempty"`
	// Makes a channel that posts to Slack.
	Slack *SlackChannelRequest `json:"slack,omitempty"`
	// Makes a channel that posts to Microsoft Teams.
	Teams *TeamsChannelRequest `json:"teams,omitempty"`
	// Makes a webhook, which posts events to an address of your own.
	Webhook *WebhookChannelRequest `json:"webhook,omitempty"`
}

// CreateReportScheduleRequest is the body [Client.CreateReportSchedule] sends.
type CreateReportScheduleRequest struct {
	// The workspace to create the report schedule in. Empty, it is the client's default workspace
	// ([WithWorkspaceID]).
	WorkspaceID string `json:"workspaceId"`
	// The cost report to send. Give this or `DashboardID`, not both.
	CostReportID *string `json:"costReportId,omitempty"`
	// The dashboard to send, as each widget's figure and a link to the dashboard. Give this or
	// `CostReportID`, not both.
	DashboardID *string `json:"dashboardId,omitempty"`
	// The report schedule's name. At most 200 characters. Required.
	Name string `json:"name"`
	// How often it is sent: `daily`, `weekdays` (Monday to Friday), `weekly`, `monthly`, or `onDemand`
	// for only when someone asks. Required.
	Frequency ReportScheduleFrequency `json:"frequency"`
	// The hour of the day it is sent at, in `TimeZone`. Left out, it is `9`. From 0 to 23.
	DeliveryHour *int `json:"deliveryHour,omitempty"`
	// The IANA time zone the schedule runs in, such as `Europe/Berlin`. Left out, it is the
	// workspace's.
	TimeZone *string `json:"timeZone,omitempty"`
	// The email, Slack or Teams notification channels it is sent to. 1 to 20. Required.
	ChannelIDs []string `json:"channelIds"`
	// The weekday a `weekly` schedule is sent on, or a `monthly` one together with `WeekOfMonth`. Left
	// out, a `weekly` one is sent on `monday`.
	DayOfWeek *DayOfWeek `json:"dayOfWeek,omitempty"`
	// The day of the month a `monthly` schedule is sent on. Left out with no `WeekOfMonth`, it is the
	// first. From 1 to 28.
	DayOfMonth *int `json:"dayOfMonth,omitempty"`
	// The week of the month a `monthly` schedule is sent in, on `DayOfWeek`: `first`, `second`,
	// `third`, `fourth` or `last`. Refused beside `DayOfMonth`.
	WeekOfMonth *WeekOfMonth `json:"weekOfMonth,omitempty"`
	// The message's sections, in order. Left out or empty, it is the standard message. Refused for a
	// dashboard. At most 10, of which at most 3 are `changes`.
	Blocks *[]ReportScheduleBlockRequest `json:"blocks,omitempty"`
	// Whether the report schedule is on. While it is off, no delivery is planned. Left out, it is
	// `true`.
	IsEnabled *bool `json:"isEnabled,omitempty"`
}

// CreateSavedFilterRequest is the body [Client.CreateSavedFilter] sends.
type CreateSavedFilterRequest struct {
	// The workspace to create the saved filter in. Empty, it is the client's default workspace
	// ([WithWorkspaceID]).
	WorkspaceID string `json:"workspaceId"`
	// The saved filter's name. At most 200 characters. Required.
	Name string `json:"name"`
	// Which cost counts, as CQL such as `costs.provider = 'aws'` or as the cost filter document.
	// Required.
	Filter string `json:"filter"`
}

// CreateSavingsDeclineRuleRequest is the body [Client.CreateSavingsDeclineRule] sends.
type CreateSavingsDeclineRuleRequest struct {
	// The workspace to create the decline rule in. Empty, it is the client's default workspace
	// ([WithWorkspaceID]).
	WorkspaceID string `json:"workspaceId"`
	// The source whose savings findings the rule declines, as a finding's `Source` names it. The
	// sources `manual` and `curated` are refused, because a person wrote those findings. Required.
	Source SavingsFindingSource `json:"source"`
	// What the source calls the recommendation, as a savings finding's `RecommendationType` names it,
	// compared exactly. Spaces around it are removed. From 1 to 200 characters. Required.
	RecommendationType string `json:"recommendationType"`
	// The one provider account whose savings findings the rule declines, as a finding's `AccountID`
	// names it, compared ignoring case. Left out or null, every account counts. Spaces around it are
	// removed. From 1 to 200 characters.
	AccountID *string `json:"accountId,omitempty"`
	// Why these savings findings are declined, which each of them then shows as its `declineReason`.
	// Spaces around it are removed. From 1 to 1,000 characters. Required.
	Reason string `json:"reason"`
	// The last day the rule stands, itself included, in the workspace's time zone, today or later.
	// Left out or null, it does not end. As YYYY-MM-DD.
	EndDate *string `json:"endDate,omitempty"`
}

// CreateSavingsViewRequest is the body [Client.CreateSavingsView] sends.
type CreateSavingsViewRequest struct {
	// The workspace to create the savings view in. Empty, it is the client's default workspace
	// ([WithWorkspaceID]).
	WorkspaceID string `json:"workspaceId"`
	// The savings view's name. Spaces around it are dropped, and it cannot be blank. At most 200
	// characters. Required.
	Name string `json:"name"`
	// The stage of the savings queue the view opens: `toReview`, `inProgress`, `verified` or `closed`.
	// Required.
	Stage SavingsFindingStage `json:"stage"`
	// Where the view's savings findings come from, such as `manual` for the workspace's own or
	// `awsCostOptimizationHub`, each named once. Left out or null, every source counts.
	Sources *[]SavingsFindingSource `json:"sources,omitempty"`
	// What the view's savings findings ask for, such as `rightsizing`, `idle` or `commitmentPurchase`,
	// each named once. Left out or null, every kind counts.
	Types *[]SavingsFindingType `json:"types,omitempty"`
	// The connections whose savings findings the view lists, each one the workspace reads and named
	// once. Left out or null, every connection counts. From 1 to 50.
	ConnectionIDs *[]string `json:"connectionIds,omitempty"`
	// The smallest estimated monthly saving the view lists, compared in each savings finding's own
	// currency. Left out, every saving counts. 0 or more, below 10^20 and with at most 8 decimal
	// places.
	MinMonthlySaving *Decimal `json:"minMonthlySaving,omitempty"`
	// The accounts, subscriptions, projects or clusters whose savings findings the view lists, as a
	// finding's `accountId` names them, whatever the casing. Left out or null, every account counts.
	// At most 50, each named once and of 1 to 256 characters.
	AccountIDs *[]string `json:"accountIds,omitempty"`
	// The regions whose savings findings the view lists, as a finding's `region` names them, whatever
	// the casing. Left out or null, every region counts, and so do findings without one. At most 50,
	// each named once and of 1 to 256 characters.
	Regions *[]string `json:"regions,omitempty"`
	// How many days back the view lists savings findings from, by the UTC day each was found, today
	// included. Left out, every finding counts. From 1 to 365.
	FoundWithinDays *int `json:"foundWithinDays,omitempty"`
	// The segment whose savings findings the view lists, without those assigned to another owner. Only
	// one of `OwnerSegmentID`, `OwnerName` and `WithoutOwner` can be set.
	OwnerSegmentID *string `json:"ownerSegmentId,omitempty"`
	// The assigned owner whose savings findings the view lists, whatever the casing. Only one of
	// `OwnerSegmentID`, `OwnerName` and `WithoutOwner` can be set. Spaces around it are dropped, and
	// it cannot be blank. At most 200 characters.
	OwnerName *string `json:"ownerName,omitempty"`
	// Whether the view lists only savings findings that have neither an assigned owner nor a segment.
	// Left out, it is `false`. Only one of `OwnerSegmentID`, `OwnerName` and `WithoutOwner` can be
	// set.
	WithoutOwner *bool `json:"withoutOwner,omitempty"`
	// The efforts of the savings findings the view lists: `low`, `medium` or `high`, each named once.
	// Left out or null, every effort counts.
	Efforts *[]SavingsFindingRating `json:"efforts,omitempty"`
}

// CreateSegmentRequest is the body [Client.CreateSegment] sends.
type CreateSegmentRequest struct {
	// The workspace to create the segment in. Empty, it is the client's default workspace
	// ([WithWorkspaceID]).
	WorkspaceID string `json:"workspaceId"`
	// The team that owns the segment. A segment names exactly one of this and `Name`. Refused for a
	// shared segment.
	TeamID *string `json:"teamId,omitempty"`
	// The segment's name: a shared segment's own, or the owner of a direct one that is not a team in
	// Costnative. A segment names exactly one of this and `TeamID`. No other shared segment of the
	// workspace can have a shared one's name, whatever its case. Spaces around it are removed. At most
	// 200 characters.
	Name *string `json:"name,omitempty"`
	// The product the segment's cost is for. Spaces around it are removed. Required for a direct
	// segment, refused for a shared one. At most 200 characters.
	Product *string `json:"product,omitempty"`
	// The cost center the segment's cost is booked to. Spaces around it are removed. Required for a
	// direct segment, refused for a shared one. At most 200 characters.
	CostCenter *string `json:"costCenter,omitempty"`
	// Whether it is a shared segment: a pool of cost that is split across direct segments and names no
	// team, product or cost center. Left out, it is `false`, which creates a direct segment.
	IsShared *bool `json:"isShared,omitempty"`
	// How a shared segment's pool is split across direct segments. Left out, it is split by their
	// direct cost (`proportional`). Refused for a direct segment.
	Split *SegmentSplitRequest `json:"split,omitempty"`
	// The notification channels that hear of anomalies in the segment, beside the workspace's own.
	// When it names none, those of its team stand in. At most 20.
	AnomalyChannelIDs *[]string `json:"anomalyChannelIds,omitempty"`
}

// CreateTeamRequest is the body [Client.CreateTeam] sends.
type CreateTeamRequest struct {
	// The team's name. At most 200 characters. Required.
	Name string `json:"name"`
	// What the team is for, in the words of whoever keeps it. Spaces around it are removed, and an
	// empty one is none. At most 500 characters.
	Description *string `json:"description,omitempty"`
	// Who can see the team: `organization` for every member who may view the organization's members,
	// or `members` for the team's own members and whoever manages teams. API tokens see every team.
	// Left out, it is `organization`.
	Visibility *TeamVisibility `json:"visibility,omitempty"`
	// The notification channels that hear of anomalies in the team's segments, beside the workspace's
	// own, for a segment that names none itself. Left out or an empty list, there is none. At most 20.
	AnomalyChannelIDs *[]string `json:"anomalyChannelIds,omitempty"`
}

// CreateVirtualTagRequest is the body [Client.CreateVirtualTag] sends.
type CreateVirtualTagRequest struct {
	// The workspace to create the virtual tag in. Empty, it is the client's default workspace
	// ([WithWorkspaceID]).
	WorkspaceID string `json:"workspaceId"`
	// The virtual tag's key, which reports show as its name. No other virtual tag of the workspace may
	// have it, and it cannot begin as the `k8s:` and `ai:` keys do. At most 128 characters. Required.
	Key string `json:"key"`
	// What the virtual tag is for, in the words of whoever keeps it. At most 1000 characters.
	Description *string `json:"description,omitempty"`
	// The value of cost that no tag key and no rule gives one. Left out, such cost has none. At most
	// 256 characters.
	DefaultValue *string `json:"defaultValue,omitempty"`
	// The providers' tag keys to read before the rules, in order. The first one that holds a value
	// gives the virtual tag its value. Without any, at least one rule is needed. At most 10.
	ProviderTagKeys *[]string `json:"providerTagKeys,omitempty"`
	// The rules, in order, for cost that no tag key gives a value. The first one that matches gives
	// its value. At most 50.
	Rules *[]VirtualTagRuleRequest `json:"rules,omitempty"`
	// The spellings that read as one value, whether a tag key, a rule or the default gave them. At
	// most 100.
	ValueMappings *[]VirtualTagValueMappingRequest `json:"valueMappings,omitempty"`
	// The member who answers for the virtual tag, who must be able to view the workspace's virtual
	// tags. Left out, it has no owner.
	OwnerUserID *string `json:"ownerUserId,omitempty"`
}

// CreateWorkspaceConnectionRequest is the body [Client.CreateWorkspaceConnection] sends.
type CreateWorkspaceConnectionRequest struct {
	// The workspace to add the connection to. Empty, it is the client's default workspace
	// ([WithWorkspaceID]).
	WorkspaceID string `json:"workspaceId"`
	// The connection to add. A workspace has each connection once. Required.
	ConnectionID string `json:"connectionId"`
	// The connection's accounts the workspace reads, by the provider's own IDs, such as AWS account
	// numbers or Azure subscription IDs. Null or left out, the workspace reads the whole connection,
	// accounts found later included. One not found in the connection yet is refused, a repeated one is
	// kept once, and an empty list is refused. At most 1000, each of at most 100 characters.
	AccountIDs *[]string `json:"accountIds,omitempty"`
	// Whether the workspace reads the connection's cost. `false` adds the connection switched off.
	// Left out, it is `true`.
	IsEnabled *bool `json:"isEnabled,omitempty"`
}

// CreateWorkspaceRequest is the body [Client.CreateWorkspace] sends.
type CreateWorkspaceRequest struct {
	// The workspace's name, which no other workspace of the organization has. At most 200 characters.
	// Required.
	Name string `json:"name"`
	// The workspace's currency, as an ISO 4217 code such as `EUR`: what every figure is converted into
	// while conversion is on, and what a figure is shown in where none is billed while it is off. One
	// of `EUR`, `USD`, `GBP`, `JPY`, `AUD`, `CAD`, `CHF`, `CNY`, `INR` and `BRL`. Required.
	Currency string `json:"currency"`
	// The IANA time zone the workspace's calendar follows, such as `Europe/Berlin`: its "today", its
	// budget and alert periods and the default of its report schedules. Left out, it is `UTC`.
	TimeZone *string `json:"timeZone,omitempty"`
	// Whether every figure is converted into the workspace's `Currency`. Off, figures keep their
	// billing currency. Left out, it is `true`.
	IsCurrencyConversionEnabled *bool `json:"isCurrencyConversionEnabled,omitempty"`
	// Which exchange rate converts a charge: `monthlyAverage`, the ECB average over the charge's
	// month, or `transactionDate`, the ECB rate on the charge's day. Left out, it is `monthlyAverage`.
	ConversionMethod *WorkspaceConversionMethod `json:"conversionMethod,omitempty"`
	// Whether Costnative collects from the workspace's connections on its own schedule. Off, a
	// connection is still collected on request, and on schedule while another workspace syncs it. Left
	// out, it is `true`.
	IsCollectionEnabled *bool `json:"isCollectionEnabled,omitempty"`
	// Whether the workspace's effective cost figures spread AWS Savings Plan and Reserved Instance
	// discounts evenly across each day's eligible usage. Billed figures, connection totals and
	// commitment coverage stay the same. Left out, it is `false`.
	SpreadCommitmentDiscounts *bool `json:"spreadCommitmentDiscounts,omitempty"`
	// How the workspace's figures show a Kubernetes cluster's idle capacity: `off` as a line of its
	// own, `byCluster` and `byNode` shared each day among what ran on the cluster or the node, in
	// proportion to its cost. A cluster's total and the Kubernetes efficiency figures stay the same.
	// Left out, it is `off`.
	IdleCapacitySpread *IdleCapacitySpread `json:"idleCapacitySpread,omitempty"`
	// What a new cost report in the workspace starts from, the workspace's first report included. A
	// part left out is what a new workspace starts with.
	ReportDefaults *WorkspaceReportDefaultsRequest `json:"reportDefaults,omitempty"`
	// Whether anomaly detection leaves out marketplace charges. Left out, it is `true`.
	AnomaliesExcludeMarketplace *bool `json:"anomaliesExcludeMarketplace,omitempty"`
	// Whether anomaly detection leaves out commitment fees: reservation and Savings Plan purchases and
	// their recurring fees. Left out, it is `true`.
	AnomaliesExcludeCommitmentFees *bool `json:"anomaliesExcludeCommitmentFees,omitempty"`
	// The smallest rise over the usual cost that notifies of an anomaly, for a lasting increase what
	// it adds a month, in the currency the workspace shows its figures in. Left out, it is `0`, which
	// notifies of every anomaly. 0 or more, below 10^20 and with at most 8 decimal places.
	AnomalyNotificationThreshold *Decimal `json:"anomalyNotificationThreshold,omitempty"`
	// Whether anyone is notified of the workspace's anomalies. Off, they are still found and listed.
	// Left out, it is `true`.
	IsAnomalyNotificationEnabled *bool `json:"isAnomalyNotificationEnabled,omitempty"`
	// The notification channels that hear of the workspace's anomalies. Left out, they are notified in
	// Costnative alone. At most 20.
	AnomalyChannelIDs *[]string `json:"anomalyChannelIds,omitempty"`
	// How many days before its end a commitment counts as expiring and the workspace is notified. Left
	// out, it is `30`. From 7 to 180.
	CommitmentExpiryNoticeDays *int `json:"commitmentExpiryNoticeDays,omitempty"`
	// The notification channels that hear of the workspace's expiring commitments. Left out, they are
	// notified in Costnative alone. At most 20.
	CommitmentExpiryChannelIDs *[]string `json:"commitmentExpiryChannelIds,omitempty"`
	// The day of the month, in the workspace's calendar, on which each saved cost report keeps a copy
	// of the month before. The live figures go on following the providers' corrections. Left out, it
	// is `16`. From 1 to 28.
	RecordDay *int `json:"recordDay,omitempty"`
}

// Currency is one item of what [Client.ListCurrencies] lists.
type Currency struct {
	// The currency, as an ISO 4217 code such as `EUR`.
	Code string `json:"code"`
}

// CurrencyAmount is a part of [BigQueryJobPageMeta].
type CurrencyAmount struct {
	// The currency of the amount, as an ISO 4217 code.
	Currency string `json:"currency"`
	// The amount, in `Currency`.
	Amount Decimal `json:"amount"`
}

// CurrencyConversion is a part of [CurrencyConversionSummary].
type CurrencyConversion struct {
	// The billing currency that was converted, as an ISO 4217 code.
	SourceCurrency string `json:"sourceCurrency"`
	// The cost in the billing currency.
	SourceAmount Decimal `json:"sourceAmount"`
	// The same cost in the currency it was converted into.
	ConvertedAmount Decimal `json:"convertedAmount"`
	// Which exchange rate converts a charge: `monthEndRate`, the one on the last day of its month,
	// `monthlyAverage`, the average over its month, or `transactionDate`, the one on its own day. When
	// the method changed within the window, it is that of the last month.
	Method ExchangeRateMethod `json:"method"`
	// Who publishes the exchange rates, such as `ECB`.
	Source string `json:"source"`
	// How the cost was converted, as a sentence in English.
	Description string `json:"description"`
}

// CurrencyConversionSummary is a part of [CostDataMeta].
type CurrencyConversionSummary struct {
	// Each billing currency whose cost was converted, and how. Empty when nothing was.
	Conversions []CurrencyConversion `json:"conversions"`
	// The cost in other billing currencies that no exchange rate converts, by currency. No total
	// counts it.
	Unconverted []CurrencyAmount `json:"unconverted"`
	// The total in each billing currency, when there is more than one and the workspace converts none.
	// Empty otherwise.
	TotalsByCurrency []CurrencyAmount `json:"totalsByCurrency"`
}

// CursorMetricQuery is a part of [BusinessMetricSourceQuery].
type CursorMetricQuery struct {
	// The metric that is read, one of Cursor, such as `ai.requests`.
	Metric string `json:"metric"`
	// The dimensions of the metric the value is split by, each filling the metric's label of that
	// name. Empty when there is one value a day.
	GroupBy []string `json:"groupBy"`
	// The value a dimension must have, by dimension. Empty when nothing is filtered.
	Filters map[string]string `json:"filters"`
}

// CursorMetricQueryRequest is a part of [BusinessMetricSourceQueryRequest].
type CursorMetricQueryRequest struct {
	// The metric that is read, one of Cursor, such as `ai.requests`. Required.
	Metric string `json:"metric"`
	// The dimensions of the metric the value is split by, each filling the metric's label of that
	// name. Left out, there is one value a day. At most 5.
	GroupBy *[]string `json:"groupBy,omitempty"`
	// The value a dimension must have, by dimension. Left out, nothing is filtered. At most 20.
	Filters *map[string]string `json:"filters,omitempty"`
}

// CustomCostError is a part of [CustomCostSubmission].
type CustomCostError struct {
	// The place of the entry in the batch's `costs`, counted from 0. Null for an upload, and when it
	// is no single entry, as for lines that conflict.
	EntryIndex *int `json:"entryIndex,omitempty"`
	// The row's line in the uploaded files, the header being line 1. Null for a batch, and when it is
	// no single line.
	LineNumber *int `json:"lineNumber,omitempty"`
	// The field of the entry, or the column of the file, that is wrong. Null when it is no single one.
	Field *string `json:"field,omitempty"`
	// What is wrong, in one sentence for a person to read.
	Reason string `json:"reason"`
	// What is wrong, for a program to read: `invalid_value` when `Field` does not hold what it must,
	// `conflicting_lines` when lines were left out because another line holds their place, or the code
	// for a file without the columns it needs. Null when only `Reason` says it.
	Code *CustomCostErrorCode `json:"code,omitempty"`
	// The values `Reason` names, by parameter. Null when it names none.
	Params map[string]string `json:"params,omitzero"`
}

// CustomCostSubmission is what [Client.SubmitCustomCosts] answers.
type CustomCostSubmission struct {
	// The ID of this submission. A repeat under the same `Idempotency-Key` answers the same one.
	BatchID string `json:"batchId"`
	// How many entries the request held.
	TotalRowCount int `json:"totalRowCount"`
	// How many entries were saved on every day they charge.
	AcceptedRowCount int `json:"acceptedRowCount"`
	// How many entries were refused, or conflicted with another line on at least one day they charge.
	RejectedRowCount int `json:"rejectedRowCount"`
	// What was wrong with the entries that were not accepted. Empty when every one was.
	Errors []CustomCostError `json:"errors"`
}

// CustomCostUpload is what [Client.GetCustomCostUpload] answers.
type CustomCostUpload struct {
	// The upload's ID.
	ID string `json:"id"`
	// How far the upload is: `pending`, `running`, `completed`, `partiallyCompleted` when some rows
	// were left out for another line or a later upload, or `failed` when nothing was saved.
	Status CustomCostUploadStatus `json:"status"`
	// The name of the file. For several files, the first one's name and how many more there were.
	FileName string `json:"fileName"`
	// The size of all its files together, in bytes.
	FileSizeBytes int64 `json:"fileSizeBytes"`
	// How many rows the upload held.
	TotalRowCount int `json:"totalRowCount"`
	// How many rows were saved on every day they charge. One that conflicts with another line on any
	// of its days does not count.
	AcceptedRowCount int `json:"acceptedRowCount"`
	// How many errors were found, of which one row can have several.
	ErrorCount int `json:"errorCount"`
	// The first day the upload has cost for. Once completed, a `focusCsv` or `mappedCsv` upload
	// replaces earlier uploads from this day to `CoveredEndDate`. Null until it is processed and when
	// it failed. As YYYY-MM-DD.
	CoveredStartDate *string `json:"coveredStartDate,omitempty"`
	// The last day the upload has cost for, itself included. Null until it is processed and when it
	// failed. As YYYY-MM-DD.
	CoveredEndDate *string `json:"coveredEndDate,omitempty"`
	// What the upload billed, one amount for each billing currency, by currency code. Null unless the
	// token may manage connections (`manageConnections`) or read the custom provider's whole cost in
	// its workspaces (`viewCosts`).
	BilledTotals []CurrencyAmount `json:"billedTotals,omitzero"`
	// Why `BilledTotals` and `invoice` are left out for this token: `partOfConnection` when it reads
	// only a part of the connection's cost or none. Null when it is shown both.
	AmountsWithheldReason *AmountsWithheldReason `json:"amountsWithheldReason,omitempty"`
	// What the upload holds: `focusCsv`, `mappedCsv`, `eInvoice` or `hetznerStatement`.
	Format CustomCostUploadFormat `json:"format"`
	// What the invoice of an e-invoice upload states. Null for every other upload, and whenever
	// `BilledTotals` is withheld.
	Invoice *CustomCostUploadInvoice `json:"invoice,omitempty"`
	// When the files were received.
	CreatedAt time.Time `json:"createdAt"`
	// When the upload was processed, or failed. Null until then.
	ProcessedAt *time.Time `json:"processedAt,omitempty"`
	// The first errors found, while `ErrorCount` counts them all. Empty when there are none. Null in a
	// list of uploads, which does not read them.
	Errors []CustomCostError `json:"errors,omitzero"`
}

// CustomCostUploadInvoice is a part of [CustomCostUpload].
type CustomCostUploadInvoice struct {
	// The invoice number (BT-1).
	Number string `json:"number"`
	// The document type code (BT-3): `380`, `326`, `384` or `381`.
	TypeCode string `json:"typeCode"`
	// What the document is: an `invoice`, a `creditNote`, whose lines lower the cost, or a
	// `correctedInvoice`, which replaces an earlier invoice.
	Type EInvoiceType `json:"type"`
	// The day the invoice was issued (BT-2). As YYYY-MM-DD.
	IssueDate string `json:"issueDate"`
	// The seller's name (BT-27).
	SellerName string `json:"sellerName"`
	// The number of the invoice this one credits or corrects (BT-25). Null when it names none.
	PrecedingInvoiceNumber *string `json:"precedingInvoiceNumber,omitempty"`
	// The currency of the invoice, as an ISO 4217 code such as `EUR` (BT-5).
	Currency string `json:"currency"`
	// The total without VAT in `Currency` (BT-109). This is the cost the upload adds.
	NetTotal Decimal `json:"netTotal"`
	// The VAT in `Currency` (BT-110). It never counts as cost.
	VATTotal Decimal `json:"vatTotal"`
	// The total with VAT in `Currency` (BT-112).
	GrossTotal Decimal `json:"grossTotal"`
	// The currency the VAT is accounted in, where it differs from `Currency` (BT-6). Null when it does
	// not.
	VATCurrency *string `json:"vatCurrency,omitempty"`
	// The VAT in `VATCurrency` (BT-111). Null without one.
	VATTotalInVATCurrency *Decimal `json:"vatTotalInVatCurrency,omitempty"`
	// The VAT by category and rate (BG-23).
	VATBreakdown []CustomCostUploadVATBreakdown `json:"vatBreakdown"`
	// Whether you account for the VAT yourself, because a line or the VAT breakdown has category `AE`.
	IsReverseCharge bool `json:"isReverseCharge"`
	// How many lines the invoice has.
	LineCount int `json:"lineCount"`
	// How many lines took their days from each of the dates an invoice can state.
	Placements CustomCostUploadLinePlacements `json:"placements"`
}

// CustomCostUploadLinePlacements is a part of [CustomCostUploadInvoice].
type CustomCostUploadLinePlacements struct {
	// How many lines took the days of their own period (BG-26).
	LinePeriodCount int `json:"linePeriodCount"`
	// How many lines state no period and took the invoice's (BG-14).
	InvoicePeriodCount int `json:"invoicePeriodCount"`
	// How many lines, with neither period stated, took the delivery date (BT-72).
	DeliveryDateCount int `json:"deliveryDateCount"`
	// How many lines, with none of these stated, took the day the invoice was issued (BT-2).
	IssueDateCount int `json:"issueDateCount"`
}

// CustomCostUploadVATBreakdown is a part of [CustomCostUploadInvoice].
type CustomCostUploadVATBreakdown struct {
	// The VAT category code, such as `S`, `AE` or `E` (BT-118).
	CategoryCode string `json:"categoryCode"`
	// The VAT rate in percent (BT-119). Null where the category has none.
	RatePercent *float64 `json:"ratePercent,omitempty"`
	// The amount the VAT is worked out on in the invoice's currency (BT-116).
	TaxableAmount Decimal `json:"taxableAmount"`
	// The VAT on that amount in the invoice's currency (BT-117).
	TaxAmount Decimal `json:"taxAmount"`
	// The code of the reason no VAT is charged, such as `VATEX-EU-AE` (BT-121). Null when none is
	// stated.
	ExemptionReasonCode *string `json:"exemptionReasonCode,omitempty"`
}

// CustomProviderSetup is a part of [Connection].
type CustomProviderSetup struct {
	// What an upload holds: `focusCsv`, `mappedCsv` for a CSV in another layout, `eInvoice` or
	// `hetznerStatement`. It cannot change while the provider has uploads.
	UploadFormat CustomCostUploadFormat `json:"uploadFormat"`
	// The Customer ID on your Hetzner invoices, a `K` and ten digits. Null for any format but
	// `hetznerStatement`. It cannot change while the provider has uploads.
	HetznerCustomerNumber *string `json:"hetznerCustomerNumber,omitempty"`
	// Which columns of the CSV fill which cost fields. Only for `mappedCsv`, which takes no upload
	// without one. It may change while the provider has uploads, and each upload keeps the one it was
	// read with.
	ColumnMapping *CSVColumnMapping `json:"columnMapping,omitempty"`
}

// CustomProviderSetupRequest is a part of [CreateConnectionRequest].
type CustomProviderSetupRequest struct {
	// What an upload holds: `focusCsv`, `mappedCsv` for a CSV in another layout, `eInvoice` or
	// `hetznerStatement`. It cannot change while the provider has uploads. Required.
	UploadFormat CustomCostUploadFormat `json:"uploadFormat"`
	// The Customer ID on your Hetzner invoices, a `K` and ten digits. Required for `hetznerStatement`,
	// and refused for any other format. It cannot change while the provider has uploads.
	HetznerCustomerNumber *string `json:"hetznerCustomerNumber,omitempty"`
	// Which columns of the CSV fill which cost fields. Only for `mappedCsv`, which takes no upload
	// without one. It may change while the provider has uploads, and each upload keeps the one it was
	// read with.
	ColumnMapping *CSVColumnMappingRequest `json:"columnMapping,omitempty"`
}

// Dashboard is what [Client.GetDashboard] answers.
type Dashboard struct {
	// The dashboard's ID.
	ID string `json:"id"`
	// The workspace the dashboard is in.
	WorkspaceID string `json:"workspaceId"`
	// The dashboard's name.
	Name string `json:"name"`
	// Whether only those the dashboard is shared with, the organization's Owners and its service
	// tokens can open it.
	IsRestricted bool `json:"isRestricted"`
	// The window every report widget is read over, as a named range such as `last30Days`, or `custom`
	// for the days of `StartDate` and `EndDate`.
	DateRange DateRange `json:"dateRange"`
	// How the cost is split over time, such as `day` or `month`.
	Granularity Granularity `json:"granularity"`
	// The first day of a custom window. Null for a named window. As YYYY-MM-DD.
	StartDate *string `json:"startDate,omitempty"`
	// The last day of a custom window, itself included. Null for a named window. As YYYY-MM-DD.
	EndDate *string `json:"endDate,omitempty"`
	// The saved filter its cost reports are read through, on top of their own filters. Null when there
	// is none.
	SavedFilterID *string `json:"savedFilterId,omitempty"`
	// Which cost every report widget counts, as the cost filter document, on top of its report's own
	// filter. Null when it narrows nothing.
	Filter *string `json:"filter,omitempty"`
	// What the dashboard is for, in the words of whoever keeps it. Null when it has none.
	Description *string `json:"description,omitempty"`
	// The dashboard's labels. Empty when it has none.
	Tags []string `json:"tags"`
	// The member who looks after the dashboard. Null when there is none or their account is gone.
	OwnerUserID *string `json:"ownerUserId,omitempty"`
	// The folder that holds the dashboard. Null when it is in no folder.
	FolderID *string `json:"folderId,omitempty"`
	// What every report widget compares with: `previousPeriod`, the period before, or
	// `samePeriodLastYear`, the same days a year earlier. Null when each report keeps its own
	// comparison.
	ComparisonMode *ComparisonMode `json:"comparisonMode,omitempty"`
	// The dimensions a widget with `useDashboardGrouping` is split by, in order. Empty when there are
	// none.
	GroupBy []ReportGrouping `json:"groupBy"`
	// Which cost every report widget counts: `billed`, `effective`, `list` or `contracted`. Null when
	// each report keeps its own.
	CostBasis *CostBasis `json:"costBasis,omitempty"`
	// The dashboard's widgets.
	Widgets []DashboardWidget `json:"widgets"`
	// When the dashboard was created.
	CreatedAt time.Time `json:"createdAt"`
	// When the dashboard last changed. A change to a widget does not count. Null before the first
	// change.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`

	// ETag is the version this answer holds, for [IfMatch]. Empty on one read from a list.
	ETag string `json:"-"`
}

func (v *Dashboard) setETag(etag string) { v.ETag = etag }

// DashboardRestored is what [Client.RestoreDashboardVersion] answers.
type DashboardRestored struct {
	// The dashboard after the restore.
	Dashboard Dashboard `json:"dashboard"`
	// The version's widgets left out, in the version's order. Empty when all of them came back.
	SkippedWidgets []SkippedWidget `json:"skippedWidgets"`
}

// DashboardVersion is one item of what [Client.ListDashboardVersions] lists.
type DashboardVersion struct {
	// The version's ID.
	ID string `json:"id"`
	// The name someone gave the version. Null when it has none.
	Name *string `json:"name,omitempty"`
	// The name of whoever made the version's changes. Null when it is not known or their account is
	// gone.
	AuthorName *string `json:"authorName,omitempty"`
	// When the version's first change was made.
	CreatedAt time.Time `json:"createdAt"`
	// When a later change was last folded into the version. Null when it holds its first alone.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// The dashboard's name in this version.
	DashboardName string `json:"dashboardName"`
	// How many widgets the dashboard has in this version.
	WidgetCount int `json:"widgetCount"`
}

// DashboardWidget is what [Client.GetDashboardWidget] answers.
type DashboardWidget struct {
	// The widget's ID.
	ID string `json:"id"`
	// The workspace the widget's dashboard is in.
	WorkspaceID string `json:"workspaceId"`
	// The dashboard the widget is on.
	DashboardID string `json:"dashboardId"`
	// What the widget shows: a `costReport`, a `text`, a `budget` or a `savingsView`.
	Type WidgetType `json:"type"`
	// Why the widget shows nothing: `sourceDeleted`, its cost report, budget or savings view was
	// deleted, or `notShared`, its cost report is not shared with you or the token may not view
	// savings (`viewSavingsFindings`). Null when the widget shows what it names.
	UnavailableReason *WidgetUnavailableReason `json:"unavailableReason,omitempty"`
	// The widget's title. Null when what it shows is not shared with you.
	Title *string `json:"title,omitempty"`
	// Where the widget sits on the dashboard's grid.
	Position WidgetPosition `json:"position"`
	// What a `costReport` widget shows. Null for every other type, and when the cost report is not
	// shared with you.
	CostReport *CostReportWidget `json:"costReport,omitempty"`
	// What a `budget` widget shows. Null for every other type.
	Budget *BudgetWidget `json:"budget,omitempty"`
	// What a `savingsView` widget shows. Null for every other type, and when the token may not view
	// savings (`viewSavingsFindings`).
	SavingsView *SavingsViewWidget `json:"savingsView,omitempty"`
	// What a `text` widget shows. Null for every other type.
	Text *TextWidget `json:"text,omitempty"`

	// ETag is the version this answer holds, for [IfMatch]. Empty on one read from a list.
	ETag string `json:"-"`
}

func (v *DashboardWidget) setETag(etag string) { v.ETag = etag }

// DataProcessingAgreementStatus is what [Client.GetDataProcessingAgreement] answers.
type DataProcessingAgreementStatus struct {
	// Whether the organization's plan comes with a signed data processing agreement.
	IsIncluded bool `json:"isIncluded"`
	// Whether an agreement is in force.
	IsInForce bool `json:"isInForce"`
	// The agreement in force. Null when there is none.
	Current *SignedDataProcessingAgreement `json:"current,omitempty"`
	// Every agreement on record, the latest signed first.
	History []SignedDataProcessingAgreement `json:"history"`
}

// DatadogMetricQuery is a part of [BusinessMetricSourceQuery].
type DatadogMetricQuery struct {
	// `metrics`, a metric query, or `ciPipelines`, the pipelines a search finds.
	Type DatadogMetricQueryType `json:"type"`
	// The metric query, in Datadog's syntax. Null with the type `ciPipelines`.
	Query *string `json:"query,omitempty"`
	// The search for pipelines, in Datadog's syntax. Null with the type `metrics`.
	Search *string `json:"search,omitempty"`
	// How a day's points are put together, such as `sum`.
	Aggregation MetricSourceAggregation `json:"aggregation"`
	// The measure that is aggregated. Null for the aggregation `count`, and with the type `metrics`.
	Measure *string `json:"measure,omitempty"`
	// The facets the value is split by. Null with the type `metrics`, whose query names its own
	// groups.
	GroupBy []string `json:"groupBy,omitzero"`
}

// DatadogMetricQueryRequest is a part of [BusinessMetricSourceQueryRequest].
type DatadogMetricQueryRequest struct {
	// `metrics`, a metric query, or `ciPipelines`, the pipelines a search finds. Required.
	Type DatadogMetricQueryType `json:"type"`
	// The metric query, in Datadog's syntax. Required with the type `metrics`, refused with
	// `ciPipelines`.
	Query *string `json:"query,omitempty"`
	// The search for pipelines, in Datadog's syntax, only with the type `ciPipelines`.
	Search *string `json:"search,omitempty"`
	// How a day's points are put together: `sum`, `average`, `minimum`, `maximum` or `count`.
	Aggregation *MetricSourceAggregation `json:"aggregation,omitempty"`
	// The measure that is aggregated, only with the type `ciPipelines`. Required but for the
	// aggregation `count`.
	Measure *string `json:"measure,omitempty"`
	// The facets the value is split by, only with the type `ciPipelines`. A metric query names its own
	// groups. At most 2.
	GroupBy *[]string `json:"groupBy,omitempty"`
}

// DeclineSavingsFindingRequest is the body [Client.DeclineSavingsFinding] sends.
type DeclineSavingsFindingRequest struct {
	// Why the savings finding is declined. Spaces around it are dropped, and it cannot be blank. At
	// most 1000 characters. Required.
	Reason string `json:"reason"`
}

// EmailChannel is a part of [NotificationChannel].
type EmailChannel struct {
	// The addresses the channel sends to.
	Recipients []string `json:"recipients"`
}

// EmailChannelRequest is a part of [CreateNotificationChannelRequest].
type EmailChannelRequest struct {
	// The addresses the channel sends to, one in each entry, from 1 to 25. Spaces around one are
	// removed, and one repeated in any case is stored once. Required.
	Recipients []string `json:"recipients"`
}

// Event is what [Client.GetEvent] answers.
type Event struct {
	// The event's ID, which every webhook delivery of it carries as `eventId`.
	ID string `json:"id"`
	// What happened, such as `budget_alert`, as a webhook's `Type` names it.
	Type EventType `json:"type"`
	// When the event happened, as a webhook's `OccurredAt`.
	OccurredAt time.Time `json:"occurredAt"`
	// The workspace the event happened in. Null for an event of a connection or of the organization.
	WorkspaceID *string `json:"workspaceId,omitempty"`
	// The connection the event is about. Null for every other event.
	ConnectionID *string `json:"connectionId,omitempty"`
	// What the event says, in the fields a webhook's `Data` has for its type. Costnative's
	// documentation has the JSON Schema of each type, and a new field can be added to any of them.
	// Null for an event whose details this API does not give.
	Data map[string]any `json:"data,omitzero"`
}

// ExchangeRate is what [Client.GetExchangeRate] answers.
type ExchangeRate struct {
	// The currency that is converted, as an ISO 4217 code.
	BaseCurrency string `json:"baseCurrency"`
	// The currency it is converted into, as an ISO 4217 code.
	TargetCurrency string `json:"targetCurrency"`
	// How many units of `TargetCurrency` one unit of `BaseCurrency` buys, as a decimal string rounded
	// to eight decimals. That leaves few digits where a unit is worth very little, such as `IDR` into
	// `EUR`, for which the inverse rate is more exact.
	Rate Decimal `json:"rate"`
	// The day the rate was published for. As YYYY-MM-DD.
	EffectiveDate string `json:"effectiveDate"`
	// Who publishes the rate, such as `ECB`.
	Source string `json:"source"`
}

// ExchangeRatePolicy is a part of [ExchangeRatePolicyStatus].
type ExchangeRatePolicy struct {
	// The exchange rate policy's ID.
	ID string `json:"id"`
	// Which exchange rate converts a charge: `monthEndRate`, the one on the last day of its month,
	// `monthlyAverage`, the average over its month, or `transactionDate`, the one on its own day.
	Method ExchangeRateMethod `json:"method"`
	// Who publishes the exchange rates, such as `ECB`.
	Source string `json:"source"`
	// The currency figures are converted into, as an ISO 4217 code.
	TargetCurrency string `json:"targetCurrency"`
	// The first day the policy is in force. As YYYY-MM-DD.
	StartDate string `json:"startDate"`
	// The last day the policy is in force, itself included. Null for the latest policy. As YYYY-MM-DD.
	EndDate *string `json:"endDate,omitempty"`
	// When the policy was set.
	SetAt time.Time `json:"setAt"`
	// How the policy converts figures, as a sentence in English.
	Description string `json:"description"`
}

// ExchangeRatePolicyStatus is what [Client.GetExchangeRatePolicy] answers.
type ExchangeRatePolicyStatus struct {
	// Whether the plan includes exchange rate policies. Without them no policy converts a figure.
	IsIncluded bool `json:"isIncluded"`
	// The policy in force today. Null when there is none and when the plan does not include them. The
	// workspace's own currency settings then convert.
	Current *ExchangeRatePolicy `json:"current,omitempty"`
	// Every policy of the workspace, the latest first.
	History []ExchangeRatePolicy `json:"history"`
}

// Folder is what [Client.GetFolder] answers.
type Folder struct {
	// The folder's ID.
	ID string `json:"id"`
	// The workspace the folder is in.
	WorkspaceID string `json:"workspaceId"`
	// The folder's name.
	Name string `json:"name"`
	// The folder that holds it. Null when it is at the top of the workspace.
	ParentFolderID *string `json:"parentFolderId,omitempty"`
	// How many cost reports are directly in the folder.
	CostReportCount int `json:"costReportCount"`
	// How many dashboards are directly in the folder.
	DashboardCount int `json:"dashboardCount"`
	// The saved filter the cost reports in it and in the folders below are read through, on top of
	// their own filters. Null when there is none.
	SavedFilterID *string `json:"savedFilterId,omitempty"`
	// Whether only those the folder is shared with, the organization's Owners and its service tokens
	// can open it and everything in it.
	IsRestricted bool `json:"isRestricted"`
	// When the folder was created.
	CreatedAt time.Time `json:"createdAt"`
	// When the folder last changed. Null before the first change.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`

	// ETag is the version this answer holds, for [IfMatch]. Empty on one read from a list.
	ETag string `json:"-"`
}

func (v *Folder) setETag(etag string) { v.ETag = etag }

// ForecastAccuracy is a part of [CostForecast].
type ForecastAccuracy struct {
	// How far off the forecast was on average, in percent of what the compared months cost. Too high
	// and too low do not cancel out. Null with fewer than two compared months.
	AverageErrorPercent *float64 `json:"averageErrorPercent,omitempty"`
	// How many months the average covers, which are those with a `differencePercent`.
	ComparedMonthCount int `json:"comparedMonthCount"`
	// The past months, the newest first. At most 6.
	Months []ForecastAccuracyMonth `json:"months"`
}

// ForecastAccuracyMonth is a part of [ForecastAccuracy].
type ForecastAccuracyMonth struct {
	// The month, as `YYYY-MM`.
	Month string `json:"month"`
	// The month's cost as forecast on its 15th.
	ForecastCost Decimal `json:"forecastCost"`
	// What the month cost, by today's data.
	ActualCost Decimal `json:"actualCost"`
	// The forecast less the actual cost, in percent of the actual cost. Positive when the forecast was
	// too high. Null when the month's cost is not above zero.
	DifferencePercent *float64 `json:"differencePercent,omitempty"`
}

// ForecastExcludedDay is a part of [CostForecast].
type ForecastExcludedDay struct {
	// The day. As YYYY-MM-DD.
	Date string `json:"date"`
	// What the day cost beyond its expected cost, in the same currency as the forecast. Negative for a
	// refund.
	Amount Decimal `json:"amount"`
}

// ForecastMonth is a part of [CostForecast].
type ForecastMonth struct {
	// The month, as `YYYY-MM`.
	Month string `json:"month"`
	// The cost expected over the month. For the current month it holds the cost so far.
	ForecastCost Decimal `json:"forecastCost"`
	// The low end of the likely range, which holds about four of five outcomes. More than three months
	// ahead it is a rough guide.
	LowerBound Decimal `json:"lowerBound"`
	// The high end of the likely range, which holds about four of five outcomes. More than three
	// months ahead it is a rough guide.
	UpperBound Decimal `json:"upperBound"`
}

// GCPMetricQuery is a part of [BusinessMetricSourceQuery].
type GCPMetricQuery struct {
	// `timeSeries`, a time series by its filter, or `promql`.
	Type GCPMetricQueryType `json:"type"`
	// The ID of the project that is read.
	ProjectID string `json:"projectId"`
	// The monitoring filter that finds the time series. Null with the type `promql`.
	Filter *string `json:"filter,omitempty"`
	// How a series' day is put together, such as `delta`. Null with the type `promql`.
	Aligner *GCPMetricAligner `json:"aligner,omitempty"`
	// How the series of a group are put together, such as `sum`. Null with the type `promql`.
	Reducer *GCPMetricReducer `json:"reducer,omitempty"`
	// The labels the value is split by. Null with the type `promql`, whose query names its own.
	GroupBy []string `json:"groupBy,omitzero"`
	// The PromQL query. Null with the type `timeSeries`.
	Query *string `json:"query,omitempty"`
}

// GCPMetricQueryRequest is a part of [BusinessMetricSourceQueryRequest].
type GCPMetricQueryRequest struct {
	// `timeSeries`, a time series by its filter, or `promql`. Required.
	Type GCPMetricQueryType `json:"type"`
	// The ID of the project that is read. Required.
	ProjectID string `json:"projectId"`
	// The monitoring filter that finds the time series. Required with the type `timeSeries`, refused
	// with `promql`.
	Filter *string `json:"filter,omitempty"`
	// How a series' day is put together: `delta`, `sum`, `mean`, `min`, `max` or `count`. Required
	// with the type `timeSeries`, refused with `promql`.
	Aligner *GCPMetricAligner `json:"aligner,omitempty"`
	// How the series of a group are put together: `sum`, `mean`, `min`, `max` or `count`. Required
	// with the type `timeSeries`, refused with `promql`.
	Reducer *GCPMetricReducer `json:"reducer,omitempty"`
	// The labels the value is split by, only with the type `timeSeries`. A PromQL query names its own.
	// At most 2.
	GroupBy *[]string `json:"groupBy,omitempty"`
	// The PromQL query. Required with the type `promql`, refused with `timeSeries`.
	Query *string `json:"query,omitempty"`
}

// GitHubMetricQuery is a part of [BusinessMetricSourceQuery].
type GitHubMetricQuery struct {
	// The metric that is read, one of GitHub, such as `pull_requests.merged`.
	Metric string `json:"metric"`
	// The dimensions of the metric the value is split by, each filling the metric's label of that
	// name. Empty when there is one value a day.
	GroupBy []string `json:"groupBy"`
	// The value a dimension must have, by dimension. Empty when nothing is filtered.
	Filters map[string]string `json:"filters"`
}

// GitHubMetricQueryRequest is a part of [BusinessMetricSourceQueryRequest].
type GitHubMetricQueryRequest struct {
	// The metric that is read, one of GitHub, such as `pull_requests.merged`. Required.
	Metric string `json:"metric"`
	// The dimensions of the metric the value is split by, each filling the metric's label of that
	// name. Left out, there is one value a day. At most 5.
	GroupBy *[]string `json:"groupBy,omitempty"`
	// The value a dimension must have, by dimension. Left out, nothing is filtered. At most 20.
	Filters *map[string]string `json:"filters,omitempty"`
}

// GoogleSheetsMetricQuery is a part of [BusinessMetricSourceQuery].
type GoogleSheetsMetricQuery struct {
	// The ID of the spreadsheet, from its address.
	SpreadsheetID string `json:"spreadsheetId"`
	// The name of the sheet in it.
	Sheet string `json:"sheet"`
	// The column that holds the day.
	DateColumn string `json:"dateColumn"`
	// The column that holds the value.
	ValueColumn string `json:"valueColumn"`
	// The columns that fill the metric's label columns. Empty when none does.
	LabelColumns []string `json:"labelColumns"`
}

// GoogleSheetsMetricQueryRequest is a part of [BusinessMetricSourceQueryRequest].
type GoogleSheetsMetricQueryRequest struct {
	// The ID of the spreadsheet, from its address. Required.
	SpreadsheetID string `json:"spreadsheetId"`
	// The name of the sheet in it. Required.
	Sheet string `json:"sheet"`
	// The column that holds the day. Required.
	DateColumn string `json:"dateColumn"`
	// The column that holds the value. Required.
	ValueColumn string `json:"valueColumn"`
	// The columns that fill the metric's label columns. Left out, none does. At most 5.
	LabelColumns *[]string `json:"labelColumns,omitempty"`
}

// ImplementSavingsFindingRequest is the body [Client.ImplementSavingsFinding] sends.
type ImplementSavingsFindingRequest struct {
	// The day the change was made, in the workspace's time zone, from 90 days back to today. Left out
	// or null, it is today. As YYYY-MM-DD.
	ImplementedDate *string `json:"implementedDate,omitempty"`
}

// ImportBusinessMetricValuesRequest is the body [Client.ImportBusinessMetricValues] sends.
type ImportBusinessMetricValuesRequest struct {
	// The values to store. Each takes the place of the one the metric has for the same day or hour and
	// the same labels, so sending them again changes nothing. The same day or hour with the same
	// labels twice is refused, and one refused value refuses them all. From 1 to 10,000. Required.
	Values []BusinessMetricValueRequest `json:"values"`
}

// InviteUserRequest is the body [Client.InviteUser] sends.
type InviteUserRequest struct {
	// The email address the invitation goes to, which must be a valid one. It is stored and answered
	// in lower case. At most 255 characters. Required.
	Email string `json:"email"`
	// The person's first name. At most 100 characters. Required.
	FirstName string `json:"firstName"`
	// The person's last name. At most 100 characters. Required.
	LastName string `json:"lastName"`
	// The role in the organization the person joins with: `viewer`, `editor` or `integrationOwner`. An
	// invitation never makes an Owner. Required.
	Role InvitationRole `json:"role"`
}

// KubernetesEfficiency is what [Client.GetKubernetesEfficiency] answers.
type KubernetesEfficiency struct {
	// The workspace read.
	WorkspaceID string `json:"workspaceId"`
	// The first day of the window. As YYYY-MM-DD.
	StartDate string `json:"startDate"`
	// The last day of the window, itself included. As YYYY-MM-DD.
	EndDate string `json:"endDate"`
	// Which cost the amounts count. It is always `effective`, with commitment purchases spread over
	// the usage they cover.
	CostBasis CostBasis `json:"costBasis"`
	// The currency of the amounts, as an ISO 4217 code. Null when the window holds more than one
	// currency and the workspace converts none.
	Currency *string `json:"currency,omitempty"`
	// What each row is, as `GroupBy` takes it: a `cluster`, `namespace`, `workload`, `region` or
	// `nodePool`, or a value of the label in `label:<key>`.
	GroupBy string `json:"groupBy"`
	// The rows of the level, the largest cost first. At most 500.
	Rows []KubernetesEfficiencyRow `json:"rows"`
	// Whether more rows matched than `Rows` lists. Those with the smallest cost are left out.
	IsTruncated bool `json:"isTruncated"`
	// The first day the plan lets you read, when the window began before it. Null when the whole
	// window was read. As YYYY-MM-DD.
	HistoryStartDate *string `json:"historyStartDate,omitempty"`
	// The cost in other billing currencies that no exchange rate converts, by currency. No other
	// figure counts it.
	Unconverted []CurrencyAmount `json:"unconverted"`
	// All rows of the level added up, those `Rows` leaves out included. Null when no row matched, and
	// when the window holds more than one currency and the workspace converts none.
	Total *KubernetesEfficiencyTotal `json:"total,omitempty"`
}

// KubernetesEfficiencyHistory is what [Client.GetKubernetesEfficiencyHistory] answers.
type KubernetesEfficiencyHistory struct {
	// The workspace read.
	WorkspaceID string `json:"workspaceId"`
	// The first day of the window. As YYYY-MM-DD.
	StartDate string `json:"startDate"`
	// The last day of the window, itself included. As YYYY-MM-DD.
	EndDate string `json:"endDate"`
	// Which cost the amounts count. It is always `effective`, with commitment purchases spread over
	// the usage they cover.
	CostBasis CostBasis `json:"costBasis"`
	// The currency of the amounts, as an ISO 4217 code. Null when the window holds more than one
	// currency and the workspace converts none.
	Currency *string `json:"currency,omitempty"`
	// How the figures are split over time, such as `day` or `month`.
	Granularity Granularity `json:"granularity"`
	// One point for each bin with Kubernetes cost, the oldest first. A bin no cluster reported in has
	// none, which does not mean it cost nothing.
	Series []KubernetesEfficiencyPoint `json:"series"`
	// The first day the plan lets you read, when the window began before it. Null when the whole
	// window was read. As YYYY-MM-DD.
	HistoryStartDate *string `json:"historyStartDate,omitempty"`
	// The cost in other billing currencies that no exchange rate converts, by currency. No other
	// figure counts it.
	Unconverted []CurrencyAmount `json:"unconverted"`
}

// KubernetesEfficiencyPoint is a part of [KubernetesEfficiencyHistory].
type KubernetesEfficiencyPoint struct {
	// The first day of the bin. A week starts on Monday. As YYYY-MM-DD.
	Date string `json:"date"`
	// The cost over the bin without that of volumes, in `currency`.
	Cost Decimal `json:"cost"`
	// The part of the cost that is node capacity no pod was allocated.
	IdleCost Decimal `json:"idleCost"`
	// The part of the cost that pods requested beyond what they used. Not all of it can be saved,
	// since a request needs some headroom.
	UnusedCost Decimal `json:"unusedCost"`
	// The CPU requested and used, in core-hours.
	CPU ResourceEfficiency `json:"cpu"`
	// The memory requested and used, in GiB-hours.
	Memory ResourceEfficiency `json:"memory"`
}

// KubernetesEfficiencyRow is a part of [KubernetesEfficiency].
type KubernetesEfficiencyRow struct {
	// The cluster, as a cost filter names it. Null for a row by region or label, which spans clusters.
	Cluster *string `json:"cluster,omitempty"`
	// The namespace, or `__idle__` for idle capacity. Null for a row by cluster, node pool, region or
	// label, except the label row of idle capacity.
	Namespace *string `json:"namespace,omitempty"`
	// The workload, such as `Deployment/api`, or `Pod/job-x` for a pod without a controller. Null for
	// idle capacity and at any other level.
	Workload *string `json:"workload,omitempty"`
	// The provider's region of the nodes, or `Global` for nodes without one. Null at any other level
	// than `Region`.
	Region *string `json:"region,omitempty"`
	// The label's value. Null for cost without the label and at any other level than `Label`.
	Label *string `json:"label,omitempty"`
	// The node pool, by its GKE, EKS, AKS or Karpenter label. Null for nodes without one and at any
	// other level than `NodePool`.
	NodePool *string `json:"nodePool,omitempty"`
	// The cost over the window without that of volumes, in `currency`.
	Cost Decimal `json:"cost"`
	// The part of the cost that is node capacity no pod was allocated.
	IdleCost Decimal `json:"idleCost"`
	// The part of the cost that pods requested beyond what they used. Not all of it can be saved,
	// since a request needs some headroom.
	UnusedCost Decimal `json:"unusedCost"`
	// The CPU requested and used, in core-hours.
	CPU ResourceEfficiency `json:"cpu"`
	// The memory requested and used, in GiB-hours.
	Memory ResourceEfficiency `json:"memory"`
}

// KubernetesEfficiencyTotal is a part of [KubernetesEfficiency].
type KubernetesEfficiencyTotal struct {
	// The cost over the window without that of volumes, in `currency`.
	Cost Decimal `json:"cost"`
	// The part of the cost that is node capacity no pod was allocated.
	IdleCost Decimal `json:"idleCost"`
	// The part of the cost that pods requested beyond what they used. Not all of it can be saved,
	// since a request needs some headroom.
	UnusedCost Decimal `json:"unusedCost"`
	// The CPU requested and used, in core-hours.
	CPU ResourceEfficiency `json:"cpu"`
	// The memory requested and used, in GiB-hours.
	Memory ResourceEfficiency `json:"memory"`
}

// KubernetesRequestQuantity is a part of [KubernetesRequests].
type KubernetesRequestQuantity struct {
	// The request today, as a manifest writes it, such as `250m` or `512Mi`. Null when it is no whole
	// number of millicores or mebibytes.
	Current *string `json:"current,omitempty"`
	// The request to set, as a manifest writes it, such as `250m` or `512Mi`.
	Recommended string `json:"recommended"`
}

// KubernetesRequests is a part of [SavingsFindingRemediation].
type KubernetesRequests struct {
	// The cluster, as the savings finding's `accountId` names it.
	Cluster string `json:"cluster"`
	// The workload's namespace.
	Namespace string `json:"namespace"`
	// The workload's Kubernetes kind, such as `Deployment` or `StatefulSet`.
	Type string `json:"type"`
	// The workload's name.
	Name string `json:"name"`
	// The name of the container to change.
	Container string `json:"container"`
	// The CPU request to set. Null when it stays as it is.
	CPURequest *KubernetesRequestQuantity `json:"cpuRequest,omitempty"`
	// The memory request to set. Null when it stays as it is.
	MemoryRequest *KubernetesRequestQuantity `json:"memoryRequest,omitempty"`
}

// LangfuseMetricQuery is a part of [BusinessMetricSourceQuery].
type LangfuseMetricQuery struct {
	// What is read: `tokens` or `cost`.
	Measure LangfuseMetricMeasure `json:"measure"`
	// What names the feature: `traceName`, `promptName` or `tag`.
	Feature LangfuseMetricFeature `json:"feature"`
	// The start of the tags that name a feature. Null when none is set.
	TagPrefix *string `json:"tagPrefix,omitempty"`
}

// LangfuseMetricQueryRequest is a part of [BusinessMetricSourceQueryRequest].
type LangfuseMetricQueryRequest struct {
	// What is read: `tokens` or `cost`. Required.
	Measure LangfuseMetricMeasure `json:"measure"`
	// What names the feature: `traceName`, `promptName` or `tag`. Required.
	Feature LangfuseMetricFeature `json:"feature"`
	// The start of the tags that name a feature, only with the feature `tag`.
	TagPrefix *string `json:"tagPrefix,omitempty"`
}

// LiteLlmMetricQuery is a part of [BusinessMetricSourceQuery].
type LiteLlmMetricQuery struct {
	// The metric that is read, one of LiteLLM, such as `ai.tokens`.
	Metric string `json:"metric"`
	// The dimensions of the metric the value is split by, each filling the metric's label of that
	// name. Empty when there is one value a day.
	GroupBy []string `json:"groupBy"`
	// The value a dimension must have, by dimension. Empty when nothing is filtered.
	Filters map[string]string `json:"filters"`
}

// LiteLlmMetricQueryRequest is a part of [BusinessMetricSourceQueryRequest].
type LiteLlmMetricQueryRequest struct {
	// The metric that is read, one of LiteLLM, such as `ai.tokens`. Required.
	Metric string `json:"metric"`
	// The dimensions of the metric the value is split by, each filling the metric's label of that
	// name. Left out, there is one value a day. At most 5.
	GroupBy *[]string `json:"groupBy,omitempty"`
	// The value a dimension must have, by dimension. Left out, nothing is filtered. At most 20.
	Filters *map[string]string `json:"filters,omitempty"`
}

// LookupTable is what [Client.GetLookupTable] answers.
type LookupTable struct {
	// The lookup table's ID.
	ID string `json:"id"`
	// The workspace the lookup table is in.
	WorkspaceID string `json:"workspaceId"`
	// The lookup table's name.
	Name string `json:"name"`
	// The field of a cost line the table looks up: `subAccount`, `billingAccount`, `serviceName`,
	// `serviceCategory`, `region`, `resourceGroup`, `cluster`, `namespace` or `tag`.
	KeyField LookupTableKeyField `json:"keyField"`
	// The tag key the table looks up. Null unless `KeyField` is `tag`.
	KeyTagKey *string `json:"keyTagKey,omitempty"`
	// The table's columns, whose names its entries and patterns give their values by.
	Columns []LookupTableColumn `json:"columns"`
	// Which cost the table applies to, as the cost filter document. Null when all of the workspace's
	// cost does.
	Filter *string `json:"filter,omitempty"`
	// How many entries the table has. Null in a list of tables.
	EntryCount *int `json:"entryCount,omitempty"`
	// The table's entries, in the order they were sent. Null in a list of tables.
	Entries []LookupTableEntry `json:"entries,omitzero"`
	// The values for keys no entry in force names, in the order they are tried.
	Patterns []LookupTablePattern `json:"patterns"`
	// When the lookup table was created.
	CreatedAt time.Time `json:"createdAt"`
	// When the lookup table last changed. Null before the first change.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`

	// ETag is the version this answer holds, for [IfMatch]. Empty on one read from a list.
	ETag string `json:"-"`
}

func (v *LookupTable) setETag(etag string) { v.ETag = etag }

// LookupTableColumn is a part of [LookupTable].
type LookupTableColumn struct {
	// The column's name.
	Name string `json:"name"`
	// The value a cost line takes when no entry or pattern gives it one, or when the table's `filter`
	// leaves it out. It can be empty.
	DefaultValue string `json:"defaultValue"`
	// A tag key whose value on a cost line comes before any entry, pattern or default. Null when the
	// column reads no tag.
	PreferTagKey *string `json:"preferTagKey,omitempty"`
}

// LookupTableColumnRequest is a part of [CreateLookupTableRequest].
type LookupTableColumnRequest struct {
	// The column's name, such as `team`. Spaces around it are removed, and no two columns of a table
	// may differ only by case. The names `key`, `valid_from` and `valid_until` are refused, because
	// they head a table's own columns in a CSV file. At most 64 characters. Required.
	Name string `json:"name"`
	// The value a cost line takes when no entry or pattern gives it one, or when the table's `filter`
	// leaves it out. It can be empty. At most 256 characters. Required.
	DefaultValue string `json:"defaultValue"`
	// A tag key whose value on a cost line comes before any entry, pattern or default. Left out, the
	// column reads no tag. At most 142 characters.
	PreferTagKey *string `json:"preferTagKey,omitempty"`
}

// LookupTableEntry is a part of [LookupTable].
type LookupTableEntry struct {
	// The value of the key field the entry is for, matched exactly, such as an account ID.
	Key string `json:"key"`
	// The entry's values by the names of the table's columns, one for every column.
	Values map[string]string `json:"values"`
	// The first day the entry is in force. Null when it is in force on every day before its end. As
	// YYYY-MM-DD.
	StartDate *string `json:"startDate,omitempty"`
	// The last day the entry is in force, itself included. Null when it has no end. As YYYY-MM-DD.
	EndDate *string `json:"endDate,omitempty"`
}

// LookupTableEntryRequest is a part of [CreateLookupTableRequest].
type LookupTableEntryRequest struct {
	// The value of the key field the entry is for, matched exactly, such as an account ID. Two entries
	// for the same key cannot cover the same day. At most 256 characters. Required.
	Key string `json:"key"`
	// The entry's values by the names of the table's columns, one for every column, such as `{"team":
	// "web"}`. None can be empty. At most 256 characters each. Required.
	Values map[string]string `json:"values"`
	// The first day the entry is in force, from 1970-01-01 to 2149-06-05. Left out, it is in force on
	// every day before its end. As YYYY-MM-DD.
	StartDate *string `json:"startDate,omitempty"`
	// The last day the entry is in force, itself included, from 1970-01-01 to 2149-06-05. It cannot be
	// before `StartDate`. Left out, the entry has no end. As YYYY-MM-DD.
	EndDate *string `json:"endDate,omitempty"`
}

// LookupTablePattern is a part of [LookupTable].
type LookupTablePattern struct {
	// A regular expression in RE2 syntax for the keys the pattern is for. It matches anywhere in the
	// key and is case-sensitive unless it starts with `(?i)`.
	Pattern string `json:"pattern"`
	// The pattern's values by the names of the table's columns, one for every column.
	Values map[string]string `json:"values"`
	// The first day the pattern is in force. Null when it is in force on every day before its end. As
	// YYYY-MM-DD.
	StartDate *string `json:"startDate,omitempty"`
	// The last day the pattern is in force, itself included. Null when it has no end. As YYYY-MM-DD.
	EndDate *string `json:"endDate,omitempty"`
}

// LookupTablePatternRequest is a part of [CreateLookupTableRequest].
type LookupTablePatternRequest struct {
	// A regular expression in RE2 syntax for the keys the pattern is for. It matches anywhere in the
	// key and is case-sensitive unless it starts with `(?i)`. Two patterns with the same expression
	// cannot cover the same day. At most 256 characters. Required.
	Pattern string `json:"pattern"`
	// The pattern's values by the names of the table's columns, one for every column, such as
	// `{"team": "web"}`. None can be empty. At most 256 characters each. Required.
	Values map[string]string `json:"values"`
	// The first day the pattern is in force, from 1970-01-01 to 2149-06-05. Left out, it is in force
	// on every day before its end. As YYYY-MM-DD.
	StartDate *string `json:"startDate,omitempty"`
	// The last day the pattern is in force, itself included, from 1970-01-01 to 2149-06-05. It cannot
	// be before `StartDate`. Left out, the pattern has no end. As YYYY-MM-DD.
	EndDate *string `json:"endDate,omitempty"`
}

// MarkCostAlertFiringExpectedRequest is the body [Client.MarkCostAlertFiringExpected] sends.
type MarkCostAlertFiringExpectedRequest struct {
	// Why the cost was expected, as the text of the note left on the cost reports. Left out, the note
	// names the alert. At most 1000 characters.
	Note *string `json:"note,omitempty"`
	// The last day the cost is expected, from today and at most 90 days after the day the firing
	// measured. The note is then left on the whole workspace and keeps the alert quiet through that
	// day. Left out, the note is left on the cost reports that show the alert's cost, and a later rise
	// sets the alert off again. As YYYY-MM-DD.
	ExpectedUntilDate *string `json:"expectedUntilDate,omitempty"`
}

// Me is what [Client.GetMe] answers.
type Me struct {
	// The organization the token belongs to.
	OrganizationID string `json:"organizationId"`
	// The workspace the token is limited to. Null for a token of the whole organization.
	WorkspaceID *string `json:"workspaceId,omitempty"`
	// The workspace to use when none is named. For a workspace token it is its own. For an
	// organization token it is its creator's default while they are an active member who can view it,
	// otherwise the oldest workspace the token reaches. For a service token, which belongs to the
	// organization and to no person, it is always the oldest. Null when there is none.
	DefaultWorkspaceID *string `json:"defaultWorkspaceId,omitempty"`
	// What the token reaches: an `organization`, one `workspace`, or one Kubernetes `cluster` it
	// reports for.
	TokenType APITokenType `json:"tokenType"`
	// The token's name.
	TokenName string `json:"tokenName"`
	// The Kubernetes cluster a cluster token reports for, as its agent names it. Null for every other
	// token.
	ClusterID *string `json:"clusterId,omitempty"`
	// What the token can do now. It leaves out what the token's creator can no longer do themselves in
	// any workspace the token reaches, and what only an Owner can do once they are none.
	Capabilities []APITokenCapability `json:"capabilities"`
	// Whether the organization lets AI agents change objects. When `false`, a request with the
	// `Agent-Client` header can only read, whatever the token can do, and any other is refused with
	// `agent_writes_disabled`.
	IsAgentWriteAllowed bool `json:"isAgentWriteAllowed"`
	// The address of Costnative in the browser, without a slash at the end. Add a path such as
	// `/cost-reports/{id}` to link to an object.
	ConsoleURL string `json:"consoleUrl"`
}

// MetronomeMetricQuery is a part of [BusinessMetricSourceQuery].
type MetronomeMetricQuery struct {
	// `revenue`, the amounts invoiced, or `usage`, one billable metric.
	Type MetronomeMetricQueryType `json:"type"`
	// The currency of the revenue. Null with the type `usage`.
	Currency *string `json:"currency,omitempty"`
	// The ID of the billable metric. Null with the type `revenue`.
	BillableMetricID *string `json:"billableMetricId,omitempty"`
	// What the value is split by, which can only be `customer`. Empty when there is one value a day.
	// At most 1.
	GroupBy []MetronomeMetricGroupBy `json:"groupBy"`
}

// MetronomeMetricQueryRequest is a part of [BusinessMetricSourceQueryRequest].
type MetronomeMetricQueryRequest struct {
	// `revenue`, the amounts invoiced, or `usage`, one billable metric. Required.
	Type MetronomeMetricQueryType `json:"type"`
	// The currency of the revenue, as an ISO 4217 code such as `USD`, only with the type `revenue`.
	Currency *string `json:"currency,omitempty"`
	// The ID of the billable metric, a UUID. Required with the type `usage`, refused with `revenue`.
	BillableMetricID *string `json:"billableMetricId,omitempty"`
	// What the value is split by, which can only be `customer`. Left out, there is one value a day. At
	// most 1.
	GroupBy *[]MetronomeMetricGroupBy `json:"groupBy,omitempty"`
}

// MissingRange is a part of [CollectionStatus].
type MissingRange struct {
	// The first day missing. As YYYY-MM-DD.
	StartDate string `json:"startDate"`
	// The last day missing, itself included. As YYYY-MM-DD.
	EndDate string `json:"endDate"`
	// How many of the connection's accounts, subscriptions or projects miss every one of these days.
	AccountCount int `json:"accountCount"`
}

// MonthSettlement is a part of [CollectionMonth].
type MonthSettlement struct {
	// The currency of the amounts, as an ISO 4217 code such as `EUR`.
	Currency string `json:"currency"`
	// What the month's days were estimated at, from the last month billed before it, without tax.
	EstimatedCost Decimal `json:"estimatedCost"`
	// What the provider billed for the month, without tax.
	BilledCost Decimal `json:"billedCost"`
	// The billed cost less the estimate.
	Difference Decimal `json:"difference"`
}

// NextDelivery is a part of [CollectionStatusSummary].
type NextDelivery struct {
	// The first day the delivery covers. As YYYY-MM-DD.
	StartDate string `json:"startDate"`
	// The last day the delivery covers, itself included. As YYYY-MM-DD.
	EndDate string `json:"endDate"`
	// The day the delivery is due. As YYYY-MM-DD.
	DueDate string `json:"dueDate"`
}

// Note is what [Client.GetNote] answers.
type Note struct {
	// The note's ID.
	ID string `json:"id"`
	// The workspace the note is in.
	WorkspaceID string `json:"workspaceId"`
	// The day the note is on, on the workspace's calendar, or the first of them when it has an
	// `EndDate`. As YYYY-MM-DD.
	StartDate string `json:"startDate"`
	// Where it comes from: a member (`manual`), or a budget (`budgetAlert`) or cost alert
	// (`costAlert`) as it fired.
	Source NoteSource `json:"source"`
	// What the note says. Null for one of a budget or cost alert.
	Text *string `json:"text,omitempty"`
	// What the note is about: `business`, `technical` or `provider`. Null when it has no category.
	Category *NoteCategory `json:"category,omitempty"`
	// The cost reports the note is on, without deleted ones. Null for one on the whole workspace, and
	// empty once all of them are deleted.
	CostReportIDs []string `json:"costReportIds,omitzero"`
	// The budget that fired, which may be deleted since. Null for any other source.
	BudgetID *string `json:"budgetId,omitempty"`
	// The cost alert that fired, which may be deleted since. Null for any other source.
	CostAlertID *string `json:"costAlertId,omitempty"`
	// The name the budget or cost alert had when it fired. Null for a note a member wrote.
	SourceName *string `json:"sourceName,omitempty"`
	// The threshold that fired, in percent of the budget. Null for any other source than a budget.
	ThresholdPercent *float64 `json:"thresholdPercent,omitempty"`
	// What the threshold was compared with: the spend so far (`actual`) or the forecast (`forecast`).
	// Null for any other source than a budget.
	ThresholdBasis *BudgetAlertBasis `json:"thresholdBasis,omitempty"`
	// The member who wrote the note. Null when a budget or cost alert left it, when an API token wrote
	// it, or when the account is gone.
	CreatedByUserID *string `json:"createdByUserId,omitempty"`
	// Whether the note is resolved.
	IsResolved bool `json:"isResolved"`
	// When the note was resolved. Null while it is open.
	ResolvedAt *time.Time `json:"resolvedAt,omitempty"`
	// The member who resolved it. Null while it is open, when no member did or the account is gone.
	ResolvedByUserID *string `json:"resolvedByUserId,omitempty"`
	// When the note was created.
	CreatedAt time.Time `json:"createdAt"`
	// When the note last changed. Null before the first change.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// Whether the note is on the whole workspace, so it shows on every cost report and names none.
	IsWholeWorkspace bool `json:"isWholeWorkspace"`
	// Words to find the note by, in lower case. Empty when it has none.
	Tags []string `json:"tags"`
	// An https link to read more, such as the pipeline run. Null when it has none.
	URL *string `json:"url,omitempty"`
	// Further facts as keys and values, such as a commit or an environment, in the order they were
	// sent. Empty when it has none.
	Context []NoteContextEntry `json:"context"`
	// When what the note records happened. Null when only the day is known.
	OccurredAt *time.Time `json:"occurredAt,omitempty"`
	// Which cost a note on the whole workspace is about, as the cost filter document. Null when it is
	// about all of the workspace's cost.
	Filter *string `json:"filter,omitempty"`
	// The last day it goes on, itself included. Null when the note is about its one day. As
	// YYYY-MM-DD.
	EndDate *string `json:"endDate,omitempty"`
	// The cost alert whose firing a member marked as expected with this note, which may be deleted
	// since. The note keeps that alert quiet until its last day. Null for any other note.
	ExpectedCostAlertID *string `json:"expectedCostAlertId,omitempty"`

	// ETag is the version this answer holds, for [IfMatch]. Empty on one read from a list.
	ETag string `json:"-"`
}

func (v *Note) setETag(etag string) { v.ETag = etag }

// NoteContextEntry is a part of [CreateNoteRequest].
type NoteContextEntry struct {
	// What the value is, such as `commit`. From 1 to 40 letters, digits or `-_.:/`. Required.
	Key string `json:"key"`
	// The value, such as `3f2a9c1`. From 1 to 200 characters. Required.
	Value string `json:"value"`
}

// NoteCostReport is a part of [CostAlertFiringMarkedExpected].
type NoteCostReport struct {
	// The cost report's ID.
	CostReportID string `json:"costReportId"`
	// The cost report's name.
	CostReportName string `json:"costReportName"`
}

// NotificationChannel is what [Client.GetNotificationChannel] answers.
type NotificationChannel struct {
	// The notification channel's ID.
	ID string `json:"id"`
	// The type of the channel, which names the one of `email`, `slack`, `teams` and `webhook` that
	// holds its settings. The others are null.
	Type NotificationChannelType `json:"type"`
	// The notification channel's name.
	Name string `json:"name"`
	// Whether the channel delivers. `false` once Costnative's app was removed from the Slack workspace
	// of a channel added with Add to Slack, which gets nothing until the app is added again.
	IsEnabled bool `json:"isEnabled"`
	// Whether this API only reads the channel. `true` for a Slack channel added with Add to Slack,
	// which is renamed and deleted in the console.
	IsReadOnly bool `json:"isReadOnly"`
	// The settings of an email channel. Null for a channel of another type.
	Email *EmailChannel `json:"email,omitempty"`
	// The settings of a Slack channel. Null for a channel of another type.
	Slack *SlackChannel `json:"slack,omitempty"`
	// The settings of a Teams channel. Null for a channel of another type.
	Teams *TeamsChannel `json:"teams,omitempty"`
	// The settings of a webhook. Null for a channel of another type.
	Webhook *WebhookChannel `json:"webhook,omitempty"`
	// When the notification channel was created.
	CreatedAt time.Time `json:"createdAt"`
	// When the notification channel last changed. Null before the first change.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`

	// ETag is the version this answer holds, for [IfMatch]. Empty on one read from a list.
	ETag string `json:"-"`
}

func (v *NotificationChannel) setETag(etag string) { v.ETag = etag }

// ObjectAccess is what [Client.GetCostAlertAccess] answers.
type ObjectAccess struct {
	// The workspace the object belongs to.
	WorkspaceID string `json:"workspaceId"`
	// Whether only those it is shared with, the organization's Owners and its service tokens can open
	// it.
	IsRestricted bool `json:"isRestricted"`
	// Who it is shared with. Their order has no meaning. Empty while everyone in the workspace can
	// open it.
	Grants []ObjectGrantEntry `json:"grants"`
}

// ObjectGrantEntry is a part of [ObjectAccess].
type ObjectGrantEntry struct {
	// Who the object is shared with. Required.
	Principal ObjectGrantPrincipal `json:"principal"`
	// What they may do with it: `canView`, `canEdit` or `canManage`. Required.
	AccessLevel ObjectAccessLevel `json:"accessLevel"`
}

// ObjectGrantPrincipal is a part of [ObjectGrantEntry].
type ObjectGrantPrincipal struct {
	// Whether it is one member (`user`), a `team` or the whole `organization`. Required.
	Type ObjectGrantPrincipalType `json:"type"`
	// The ID of the member or the team. Null for the whole organization.
	ID *string `json:"id,omitempty"`
}

// OrganizationPlan is what [Client.GetPlan] answers.
type OrganizationPlan struct {
	// The organization's plan: `free`, `pro`, `business`, `scale` or `custom`.
	PlanCode PlanCode `json:"planCode"`
	// The plan's name.
	PlanName string `json:"planName"`
	// Where the subscription stands: `free`, `active`, `pastDue` or `canceled`.
	Status SubscriptionStatus `json:"status"`
	// The currency of the amounts, as an ISO 4217 code such as `EUR`.
	Currency string `json:"currency"`
	// The tracked spend a month the plan covers. Null when it has no limit.
	SpendCeiling *Decimal `json:"spendCeiling,omitempty"`
	// How many days back cost can be read. Null when there is no limit.
	HistoryDays *int `json:"historyDays,omitempty"`
	// How many connections the organization can have. Null when there is no limit.
	MaxConnections *int `json:"maxConnections,omitempty"`
	// How many allocation rules the organization can have. Null when there is no limit.
	MaxAllocationRules *int `json:"maxAllocationRules,omitempty"`
	// How many months back a new connection's cost can be collected. Null when there is no limit.
	MaxBackfillMonths *int `json:"maxBackfillMonths,omitempty"`
	// How many cost records can be imported a month. Null when there is no limit.
	MaxRecordsPerMonth *int64 `json:"maxRecordsPerMonth,omitempty"`
	// How much cost data can be imported a month, in bytes. Null when there is no limit.
	MaxBytesPerMonth *int64 `json:"maxBytesPerMonth,omitempty"`
	// What the organization can use beyond the basics, by names such as `slackChannel`.
	Features []PlanFeature `json:"features"`
	// The limits agreed for this organization that differ from its plan's, by names such as
	// `historyDays`.
	OverriddenLimits []PlanLimit `json:"overriddenLimits"`
	// Whether the collection of new cost is paused.
	IsCollectionPaused bool `json:"isCollectionPaused"`
	// What paused collection: `costnative` for Costnative, `unpaid` for an unpaid invoice, or
	// `trackedSpendAbovePlan` for tracked spend above what the Free plan covers. Null when it is not
	// paused.
	CollectionPauseReason *CollectionPauseReason `json:"collectionPauseReason,omitempty"`
	// Why collection is paused, for a person to read. Null when it is not, and when no reason was
	// given.
	CollectionPauseMessage *string `json:"collectionPauseMessage,omitempty"`
	// The plan that the organization's tracked spend calls for. Null until it was measured.
	SpendPlanCode *PlanCode `json:"spendPlanCode,omitempty"`
	// The first day of the current billing period. As YYYY-MM-DD.
	CurrentPeriodStartDate string `json:"currentPeriodStartDate"`
	// The last day of the current billing period, itself included. As YYYY-MM-DD.
	CurrentPeriodEndDate string `json:"currentPeriodEndDate"`
	// The plans to compare with, the organization's own included.
	Plans []Plan `json:"plans"`
}

// ParquetFilesMetricQuery is a part of [BusinessMetricSourceQuery].
type ParquetFilesMetricQuery struct {
	// The folder of the files in the connection's bucket, such as `metrics/orders/`.
	Path string `json:"path"`
	// The column that holds the day.
	DateColumn string `json:"dateColumn"`
	// The column that holds the value.
	ValueColumn string `json:"valueColumn"`
	// How a day's rows are put together: `sum`, `average`, `minimum`, `maximum` or `count`.
	Aggregation MetricSourceAggregation `json:"aggregation"`
	// The columns that fill the metric's label columns. Empty when none does.
	LabelColumns []string `json:"labelColumns"`
}

// ParquetFilesMetricQueryRequest is a part of [BusinessMetricSourceQueryRequest].
type ParquetFilesMetricQueryRequest struct {
	// The folder of the files in the connection's bucket, such as `metrics/orders/`. Required.
	Path string `json:"path"`
	// The column that holds the day. Required.
	DateColumn string `json:"dateColumn"`
	// The column that holds the value. Required.
	ValueColumn string `json:"valueColumn"`
	// How a day's rows are put together: `sum`, `average`, `minimum`, `maximum` or `count`. Required.
	Aggregation MetricSourceAggregation `json:"aggregation"`
	// The columns that fill the metric's label columns. Left out, none does. At most 5.
	LabelColumns *[]string `json:"labelColumns,omitempty"`
}

// Plan is a part of [OrganizationPlan].
type Plan struct {
	// The plan: `free`, `pro`, `business`, `scale` or `custom`.
	Code PlanCode `json:"code"`
	// The plan's name.
	Name string `json:"name"`
	// The currency of the spend ceiling, as an ISO 4217 code such as `EUR`.
	Currency string `json:"currency"`
	// The tracked spend a month the plan covers. Null when it has no limit.
	SpendCeiling *Decimal `json:"spendCeiling,omitempty"`
	// How many days back cost can be read. Null when there is no limit.
	HistoryDays *int `json:"historyDays,omitempty"`
	// How many connections an organization can have. Null when there is no limit.
	MaxConnections *int `json:"maxConnections,omitempty"`
	// How many allocation rules an organization can have. Null when there is no limit.
	MaxAllocationRules *int `json:"maxAllocationRules,omitempty"`
	// What the plan includes beyond the basics, by names such as `slackChannel`.
	Features []PlanFeature `json:"features"`
	// Whether you can move to the plan yourself at checkout.
	IsSelfServe bool `json:"isSelfServe"`
	// Every price the plan is sold at, one for each interval and currency, the monthly one first.
	// Empty for `custom`, whose price is agreed.
	Prices []PlanPrice `json:"prices"`
}

// PlanPrice is a part of [Plan].
type PlanPrice struct {
	// How often the price is billed: every `month` or every `year`.
	Interval BillingInterval `json:"interval"`
	// The currency of the price, as an ISO 4217 code such as `EUR`.
	Currency string `json:"currency"`
	// The price for one interval.
	Amount Decimal `json:"amount"`
}

// PreviewAllocationRuleRequest is the body [Client.PreviewAllocationRule] sends.
type PreviewAllocationRuleRequest struct {
	// The workspace whose cost to preview the rule on. Empty, it is the client's default workspace
	// ([WithWorkspaceID]).
	WorkspaceID string `json:"workspaceId"`
	// The first day of the window. As YYYY-MM-DD. Required.
	StartDate string `json:"startDate"`
	// The last day of the window, itself included. A window covers at most 366 days. As YYYY-MM-DD.
	// Required.
	EndDate string `json:"endDate"`
	// The cost the rule would claim, as CQL such as `costs.service = 'Amazon Elastic Compute Cloud'
	// AND costs.region = 'eu-central-1'` or as the cost filter document. It needs at least one
	// condition and cannot read a virtual tag, a segment, tag compliance or a connection. The
	// workspace's enabled rules read at most 8 lookup table columns between them, this one included.
	// Required.
	Filter string `json:"filter"`
	// The segment the claimed cost would go to, one of the same workspace. Required.
	SegmentID string `json:"segmentId"`
	// The rule's place in the order. A lower one is tried first, and the older rule goes first when
	// two are equal. Left out, it is `100`. From -1000000 to 1000000.
	Priority *int `json:"priority,omitempty"`
	// The allocation rule the preview edits, so the cost it already claims is not counted twice. Left
	// out, the preview is of a new rule.
	AllocationRuleID *string `json:"allocationRuleId,omitempty"`
}

// PreviewCostAlertRequest is the body [Client.PreviewCostAlert] sends.
type PreviewCostAlertRequest struct {
	// The workspace to read. Empty, it is the client's default workspace ([WithWorkspaceID]).
	WorkspaceID string `json:"workspaceId"`
	// What the alert watches: `cost`, the figure `Condition` describes, `tagCoverage`, the workspace's
	// tag coverage falling under a percent, or `anomaly`, a day out of a value's usual pattern. A
	// `tagCoverage` alert cannot be previewed. Required.
	Type CostAlertType `json:"type"`
	// The figure that sets the alert off, as exactly one of `amount`, `percent` and
	// `percentagePoints`. Which one the alert takes follows from `Type` and `Condition`. Any other is
	// refused. Required.
	Threshold CostAlertThresholdRequest `json:"threshold"`
	// The smallest change worth an alert, in the alert's currency, in `usageUnit` for a condition on
	// `usage`, or in percentage points for one on `grossMargin`. Only a condition that compares and
	// has a threshold in percent takes one. Above 0, below 10^20 and with at most 8 decimal places.
	// Left out, every change counts.
	MinAmount *Decimal `json:"minAmount,omitempty"`
	// The connections whose cost counts. Left out or null, all of the workspace's do. From 1 to 100.
	ConnectionIDs *[]string `json:"connectionIds,omitempty"`
	// Which cost counts, as CQL such as `costs.provider = 'aws'` or as the cost filter document. Left
	// out, all of the workspace's cost does.
	Filter *string `json:"filter,omitempty"`
	// How many days to replay, up to the last day whose cost has settled. Left out, it is `45`. From 1
	// to 90.
	DayCount *int `json:"dayCount,omitempty"`
	// What a `cost` alert measures and when it is set off. Required for that kind, refused for the
	// others. The preview takes a condition on `cost` or `usage`, or on `unitCost` with
	// `comparisonMode` `none`.
	Condition *CostAlertConditionRequest `json:"condition,omitempty"`
	// The dimension whose values are checked one by one, each setting the alert off on its own.
	// Required for `anomaly`, and otherwise only for a condition on cost without `daysOfWeek` or a
	// second filter. The preview reads the eight largest. Left out or empty, one figure is checked. At
	// most 1.
	GroupBy *[]ReportGroupingRequest `json:"groupBy,omitempty"`
	// What the cost is divided by. Required for a condition on `unitCost`, refused for every other
	// alert.
	UnitCost *CostAlertUnitCostRequest `json:"unitCost,omitempty"`
	// Whether yesterday and today are checked too, while their cost is still arriving, so a rise is
	// told sooner. Only the cost that has arrived counts. Taken by `anomaly` and by a condition on
	// `cost` whose direction is `increases` and that has no second filter. Left out, it is `false`.
	// The preview judges whole days, so the alert itself can come up to two days sooner.
	IncludeUnsettledDays *bool `json:"includeUnsettledDays,omitempty"`
	// On how many days in a row the threshold has to be crossed before it sets the alert off. An
	// `anomaly` alert takes only `1`. Left out, it is `1`. From 1 to 6.
	ConsecutiveDays *int `json:"consecutiveDays,omitempty"`
	// The smallest cost worth an alert, in the alert's currency. The larger of the two costs compared
	// has to reach it, for each value of the grouping on its own. Only a condition on `cost` that
	// compares and has a threshold in percent takes one. Above 0, below 10^20 and with at most 8
	// decimal places. Left out, every cost counts.
	MinSpend *Decimal `json:"minSpend,omitempty"`
	// After how many days without cost a value counts as new again, so that an `anomaly` alert tells
	// of it. Every other kind refuses it. Left out, new values are not told. From 7 to 90.
	NewValueDays *int `json:"newValueDays,omitempty"`
	// The cost alert's name, which the message states. Left out, it is `Preview`.
	Name *string `json:"name,omitempty"`
	// How urgent the alert is: `info`, `warning` or `critical`. Its messages and webhooks say so. Left
	// out, it is `warning`.
	Severity *CostAlertSeverity `json:"severity,omitempty"`
	// The day whose message to show. It has to be a day on which the alert would have been sent. Left
	// out, it is the latest one. As YYYY-MM-DD.
	MessageDate *string `json:"messageDate,omitempty"`
	// A note for the message the alert sends, on one line. Everyone who reads the channel sees it.
	// Spaces around it are dropped, and an empty one is refused. Left out, there is none. At most 300
	// characters.
	MessageNote *string `json:"messageNote,omitempty"`
	// The member the message names, and mentions in Slack when they linked their account. One who
	// cannot see the workspace is left out of the message. Left out, it names nobody.
	NotifyUserID *string `json:"notifyUserId,omitempty"`
	// The kind of notification channel to write the message for: `email`, `slack`, `teams` or
	// `webhook`. Left out, it is `email`.
	ChannelType *NotificationChannelType `json:"channelType,omitempty"`
	// The saved filter the cost is read through, on top of the alert's own filter. A later change to
	// the saved filter changes what the alert measures. The token also needs `viewCostReports` on the
	// workspace. Left out, there is none.
	SavedFilterID *string `json:"savedFilterId,omitempty"`
	// Which cost the alert measures: `billed`, `effective`, `list` or `contracted`. Refused for
	// `tagCoverage`, `anomaly` and a condition on `commitmentCoverage` or `usage`. Left out, it is
	// `effective`.
	CostBasis *CostBasis `json:"costBasis,omitempty"`
	// The breakdowns the message adds after its figures, in order: `topGroups` for the largest groups,
	// and `changes` for what changed most, which only an alert that compares two windows takes. Left
	// out, there are none. At most 3.
	Blocks *[]CostAlertMessageBlockRequest `json:"blocks,omitempty"`
}

// PreviewCostReportRequest is the body [Client.PreviewCostReport] sends.
type PreviewCostReportRequest struct {
	// The workspace to read. Empty, it is the client's default workspace ([WithWorkspaceID]).
	WorkspaceID string `json:"workspaceId"`
	// Which cost counts, as CQL such as `costs.provider = 'aws'` or as the cost filter document. Left
	// out, all of the workspace's cost does.
	Filter *string `json:"filter,omitempty"`
	// The dimensions the cost is split by, in order. Left out, it is split by `serviceName`, and an
	// empty list reads one total. At most 4.
	GroupBy *[]ReportGroupingRequest `json:"groupBy,omitempty"`
	// The window as a named range, such as `last30Days`, or `custom` for the days of `StartDate` and
	// `EndDate`. Left out, it is the workspace's default window.
	DateRange *DateRange `json:"dateRange,omitempty"`
	// The first day of a custom window. Required with `custom`, refused with a named window. As
	// YYYY-MM-DD.
	StartDate *string `json:"startDate,omitempty"`
	// The last day of a custom window, itself included. Required with `custom`, refused with a named
	// window. Not before `StartDate`, and at most 2100-12-31. As YYYY-MM-DD.
	EndDate *string `json:"endDate,omitempty"`
	// How the report is drawn, such as `line`, `stackedBar` or `table`. Without a comparison,
	// `waterfall` is read as if no chart type were named. Left out, it is `stackedBar`.
	ChartType *ChartType `json:"chartType,omitempty"`
	// Whether the chart runs along time (`date`) or draws one bar per group (`group`). It changes no
	// figure, and one the chart cannot draw is refused as Create cost report refuses it. Left out, it
	// is `date`.
	ChartAxis *ChartAxis `json:"chartAxis,omitempty"`
	// What the chart draws: `amount`, or `percentOfTotal` for each group's share of its bin's total.
	// It changes no figure. Left out, it is `amount`.
	ChartValues *ChartValues `json:"chartValues,omitempty"`
	// How the cost is split over time, such as `day` or `month`. `hour` needs a window of at most 31
	// days within the last 62, and so does the window compared with. It has no forecast, so a forecast
	// that is only the workspace's default is turned off. Left out, it is the workspace's default, or
	// `day` where a count, a unit cost or a drawn calculation rules out a running total, and where the
	// window rules out `hour`. A formula, a shifted series or a budget series needs a bin other than
	// `cumulative`.
	Granularity *Granularity `json:"granularity,omitempty"`
	// What the report counts and shows beside its window and groups. A setting left out takes the
	// workspace's default.
	Settings *CostReportSettingsRequest `json:"settings,omitempty"`
	// The saved filter the report is read through, on top of its own filter. The token also needs
	// `viewCostReports` on the workspace.
	SavedFilterID *string `json:"savedFilterId,omitempty"`
	// The workspace's calculations to read over the report's own cost, in order. Each is listed once.
	// At most one is drawn on the chart, and none beside a unit cost, a formula or a series on the
	// right axis, or in a `cumulative` bin. The right axis takes every series but a budget or a `cost`
	// series that measures `cost`, both beside a report that measures `cost`. One that reads something
	// this token may not read answers its `errorMessage` and no figure. At most 5.
	Calculations *[]CostReportCalculationRequest `json:"calculations,omitempty"`
}

// PreviewReportScheduleRequest is the body [Client.PreviewReportSchedule] sends.
type PreviewReportScheduleRequest struct {
	// The cost report the message is about. Required. Required.
	CostReportID string `json:"costReportId"`
	// How often it would be sent: `daily`, `weekdays` (Monday to Friday), `weekly`, `monthly`, or
	// `onDemand` for only when someone asks. Required.
	Frequency ReportScheduleFrequency `json:"frequency"`
	// The kind of notification channel to write the message for: `email`, `slack` or `teams`.
	// `webhook` has no preview. Left out, it is `email`.
	ChannelType *NotificationChannelType `json:"channelType,omitempty"`
	// The report schedule's name, which the message states. Left out, it is the cost report's name. At
	// most 200 characters.
	Name *string `json:"name,omitempty"`
	// The IANA time zone the schedule runs in, such as `Europe/Berlin`. Left out, it is the
	// workspace's.
	TimeZone *string `json:"timeZone,omitempty"`
	// The language of the message, `en` or `de`. Slack and Teams messages are always in English. Left
	// out, it is `en`.
	Language *MessageLanguage `json:"language,omitempty"`
	// The message's sections, in order. Left out or empty, it is the standard message. At most 10, of
	// which at most 3 are `changes`.
	Blocks *[]ReportScheduleBlockRequest `json:"blocks,omitempty"`
}

// PreviewVirtualTagRequest is the body [Client.PreviewVirtualTag] sends.
type PreviewVirtualTagRequest struct {
	// The workspace whose cost to read. Empty, it is the client's default workspace
	// ([WithWorkspaceID]).
	WorkspaceID string `json:"workspaceId"`
	// The virtual tag's key. At most 128 characters. Required.
	Key string `json:"key"`
	// The providers' tag keys to read before the rules, in order. The first one that holds a value
	// gives the virtual tag its value. Without any, at least one rule is needed. At most 10.
	ProviderTagKeys *[]string `json:"providerTagKeys,omitempty"`
	// The rules, in order, for cost that no tag key gives a value. The first one that matches gives
	// its value. At most 50.
	Rules *[]VirtualTagRuleRequest `json:"rules,omitempty"`
	// The spellings that read as one value, whether a tag key or a rule gave them. At most 100.
	ValueMappings *[]VirtualTagValueMappingRequest `json:"valueMappings,omitempty"`
	// The first day of the window. Left out, the window is the 30 days up to `EndDate`. As YYYY-MM-DD.
	StartDate *string `json:"startDate,omitempty"`
	// The last day of the window, itself included. Left out, it is today in the workspace's calendar.
	// As YYYY-MM-DD.
	EndDate *string `json:"endDate,omitempty"`
}

// Provider is one item of what [Client.ListProviders] lists.
type Provider struct {
	// The provider's key, such as `aws`.
	Provider ProviderKey `json:"provider"`
	// What kind of provider it is: `cloud`, `platform`, `saas` or `custom`.
	Category ProviderCategory `json:"category"`
	// The provider's name, such as `Amazon Web Services`.
	Name string `json:"name"`
	// The address of the provider's icon, an SVG image. Null when it has none.
	IconURL *string `json:"iconUrl,omitempty"`
	// The ways a connection of this provider can sign in, each with the entries `credentials` takes
	// for it. Empty for a provider that cannot be connected.
	AuthenticationMethods []ProviderAuthenticationMethod `json:"authenticationMethods"`
	// The entries `settings` takes. Empty when the provider has none, as a custom provider, which
	// `customProvider` sets up.
	SettingFields []ProviderField `json:"settingFields"`
	// How its cost gets into Costnative: `nativeConnector` collects it, `fileUpload` takes it as a
	// file sent to a custom provider, `agent` has an agent report it. A `metricSource` fills business
	// metrics and brings no cost, and an `unsupported` provider cannot be connected.
	Type ProviderType `json:"type"`
}

// ProviderAuthenticationMethod is a part of [Provider].
type ProviderAuthenticationMethod struct {
	// The value of `authenticationMethod` that signs in this way: `federated`, where your account
	// trusts Costnative and no secret is stored, or `providerDefault`, the provider's own way.
	Method ConnectionAuthenticationMethod `json:"method"`
	// The entries `credentials` takes to sign in this way. Empty when it needs none.
	CredentialFields []ProviderField `json:"credentialFields"`
}

// ProviderField is a part of [Provider].
type ProviderField struct {
	// The name of the entry, such as `role_arn`.
	Name string `json:"name"`
	// What the entry holds, in one sentence.
	Description string `json:"description"`
	// Whether every connection needs it. `false` when only some do, or none.
	IsRequired bool `json:"isRequired"`
	// Which value of another entry makes it needed. Null when every connection needs it, and when no
	// single value decides it, where the provider's setup page says which connections do.
	RequiredWhen *ProviderFieldCondition `json:"requiredWhen,omitempty"`
	// Whether it is a secret, to keep out of files and logs. No answer shows one.
	IsSecret bool `json:"isSecret"`
	// The only values it takes. Null when it takes any text of its form.
	Values []string `json:"values,omitzero"`
}

// ProviderFieldCondition is a part of [ProviderField].
type ProviderFieldCondition struct {
	// The name of the other entry.
	Field string `json:"field"`
	// The values of the other entry that need this one.
	Values []string `json:"values"`
}

// ProviderTotal is a part of [CollectionMonth].
type ProviderTotal struct {
	// Whether the two totals agree: `agrees`, `differs`, `noData` when neither side has cost,
	// `notCompared` yet, or `noProviderTotal` when none is read for this connection.
	Status ProviderTotalStatus `json:"status"`
	// Why there is no comparison, in one sentence for a person to read. Null when there is one.
	Reason *string `json:"reason,omitempty"`
	// The provider's own total for the month. Null without a comparison in one currency, and when
	// amounts are withheld.
	ProviderAmount *Decimal `json:"providerAmount,omitempty"`
	// The total of the month's collected cost. Null without a comparison in one currency, and when
	// amounts are withheld.
	TrackedAmount *Decimal `json:"trackedAmount,omitempty"`
	// The tracked amount less the provider's. Null without a comparison in one currency, and when
	// amounts are withheld.
	Difference *Decimal `json:"difference,omitempty"`
	// How far the two totals may differ and still agree. Null without a comparison in one currency,
	// and when amounts are withheld.
	Tolerance *Decimal `json:"tolerance,omitempty"`
	// The currency of the amounts, as an ISO 4217 code. Null without a comparison, and when the totals
	// are not in one currency.
	Currency *string `json:"currency,omitempty"`
	// When the month was last compared. Null when it has not been.
	ComparedAt *time.Time `json:"comparedAt,omitempty"`
}

// ProviderTrustIdentity is what [Client.GetProviderTrustIdentity] answers.
type ProviderTrustIdentity struct {
	// The provider the identity is for, by its key.
	Provider ProviderKey `json:"provider"`
	// The ARN of the Costnative role that your IAM role must trust. For AWS, null for every other
	// provider.
	PrincipalARN *string `json:"principalArn,omitempty"`
	// The external ID your IAM role's trust policy must require. Each organization has its own. For
	// AWS, null for every other provider.
	ExternalID *string `json:"externalId,omitempty"`
	// The address of the CloudFormation template that creates the role and the cost export. For AWS,
	// where it is null when there is none to offer, and null for every other provider.
	TemplateURL *string `json:"templateUrl,omitempty"`
	// The AWS region the template runs in and creates the cost export in. For AWS, null for every
	// other provider.
	Region *string `json:"region,omitempty"`
	// The issuer of the token Costnative signs in with, for your account to trust. Null for a provider
	// that takes no federated credential.
	Issuer *string `json:"issuer,omitempty"`
	// The subject of the token. Each organization has its own. Null for a provider that takes no
	// federated credential.
	Subject *string `json:"subject,omitempty"`
	// The audience of the token. Each provider has its own. Null for a provider that takes no
	// federated credential.
	Audience *string `json:"audience,omitempty"`
	// The email address of the service account. Share your Google Cloud billing export, BigQuery
	// dataset or spreadsheet with it. A provider that matches the federated token on an address beside
	// its subject answers it too. Null for every other provider.
	ServiceAccountEmail *string `json:"serviceAccountEmail,omitempty"`
	// Costnative's own Google Cloud organization ID, a number, to allow where your organization
	// restricts sharing by domain. Null when it is not known, and for a provider outside Google.
	GoogleOrganizationID *string `json:"googleOrganizationId,omitempty"`
	// Costnative's own Google Workspace customer ID, to allow where your organization restricts
	// sharing by domain. Null when it is not known, and for a provider outside Google.
	DirectoryCustomerID *string `json:"directoryCustomerId,omitempty"`
}

// ProviderUnstatedCost is a part of [Budget].
type ProviderUnstatedCost struct {
	// The provider's key, such as `aws`.
	Provider ProviderKey `json:"provider"`
	// The effective cost of the charges whose bill does not state the cost asked for. Null when the
	// window holds more than one currency and the workspace converts none.
	Cost *Decimal `json:"cost,omitempty"`
}

// RecordedMonthConnectionReadAgain is a part of [CostReportRecordedMonth].
type RecordedMonthConnectionReadAgain struct {
	// The connection's ID.
	ConnectionID string `json:"connectionId"`
	// The connection's name.
	ConnectionName string `json:"connectionName"`
	// The last day on which the connection reads the month again. As YYYY-MM-DD.
	ReadAgainThroughDate string `json:"readAgainThroughDate"`
}

// RecordedMonthLaterChanges is a part of [CostReportRecordedMonth].
type RecordedMonthLaterChanges struct {
	// The connections whose provider has restated the month since.
	Restatements []RecordedMonthRestatement `json:"restatements"`
	// The workspace's allocation rules, segments and virtual tags and the cost adjustments that were
	// created, changed or deleted since and change the month.
	RuleChanges []RecordedMonthRuleChange `json:"ruleChanges"`
	// Whether the report's filter, grouping or settings differ from those it was recorded with.
	IsDefinitionChanged bool `json:"isDefinitionChanged"`
}

// RecordedMonthRestatement is a part of [RecordedMonthLaterChanges].
type RecordedMonthRestatement struct {
	// The connection's ID.
	ConnectionID string `json:"connectionId"`
	// The connection's name.
	ConnectionName string `json:"connectionName"`
	// When the provider's latest restatement of the month arrived.
	RestatedAt time.Time `json:"restatedAt"`
}

// RecordedMonthRow is a part of [CostReportRecordedMonth].
type RecordedMonthRow struct {
	// The group's value for each dimension of `groupBy`, in order. Empty for a report with no grouping
	// and for the remainder.
	Values []string `json:"values"`
	// The billing currency of the group, as an ISO 4217 code. Null unless the cost was in more than
	// one currency.
	Currency *string `json:"currency,omitempty"`
	// Whether it is the remainder: every group past the largest ones, added together.
	IsOther bool `json:"isOther"`
	// The group's cost in the month. Null unless `measure` is `Cost`.
	Cost *Decimal `json:"cost,omitempty"`
	// The group's quantity or count in the month. Null when `measure` is `Cost`.
	Quantity *float64 `json:"quantity,omitempty"`
	// The unit `Quantity` is counted in, such as `GB-Mo`. Null for `Cost` and `count`.
	Unit *string `json:"unit,omitempty"`
}

// RecordedMonthRuleChange is a part of [RecordedMonthLaterChanges].
type RecordedMonthRuleChange struct {
	// What changed: `allocationRule`, `segment`, `virtualTag` or `costAdjustment`.
	Type ReportRuleType `json:"type"`
	// The ID of the allocation rule, segment, virtual tag or cost adjustment.
	ID string `json:"id"`
	// Its name, for a segment a team owns the team's. Null for a segment without a name, such as the
	// shared one left unnamed.
	Name *string `json:"name,omitempty"`
	// When it was last created, changed or deleted.
	ChangedAt time.Time `json:"changedAt"`
	// Whether it was deleted.
	IsDeleted bool `json:"isDeleted"`
}

// ReportBreakdownItem is a part of [CostReportData].
type ReportBreakdownItem struct {
	// The group's value for each dimension of `groupBy`, in order. Empty for a report with no grouping
	// and for the remainder.
	Values []string `json:"values"`
	// The billing currency of the group, as an ISO 4217 code. Null unless the window holds more than
	// one currency and the workspace converts none.
	Currency *string `json:"currency,omitempty"`
	// Whether it is the remainder: every group past the largest ones, added together.
	IsOther bool `json:"isOther"`
	// The group's cost over the window. It never counts an estimate, so a group known only from
	// estimates answers `0`. Null unless the report measures cost.
	Cost *Decimal `json:"cost,omitempty"`
	// The quantity used, in `Unit`, or the number counted. Null when the report measures cost.
	Quantity *float64 `json:"quantity,omitempty"`
	// The estimate for the window's days a connection billed by the month has not billed yet, on top
	// of `Cost`, `0` when it has none. The groups are then ordered by both together. Left out unless
	// asked for with `includeEstimates=true`, and when no connection in the window has a day to
	// estimate.
	EstimatedCost *Decimal `json:"estimatedCost,omitempty"`
	// How much of `Cost` is the segment's share of shared cost, `0` for cost no segment takes. Left
	// out unless `sharedCostDisplay` is `split`.
	SharedCost *Decimal `json:"sharedCost,omitempty"`
	// The group's share of the total in percent. For usage it is the share of its unit's total, and
	// with more than one currency the share of its currency's total.
	Percent float64 `json:"percent"`
	// The unit the group's quantity is counted in, such as `GB-Mo`. Null unless the report measures
	// usage.
	Unit *string `json:"unit,omitempty"`
	// The group's part of `summary.previousCost`, `0` when it had none. Null when the summary has no
	// such figure.
	PreviousCost *Decimal `json:"previousCost,omitempty"`
	// The group's part of `summary.previousQuantity`, `0` when it had none. Null when nothing is
	// compared and when the report measures cost.
	PreviousQuantity *float64 `json:"previousQuantity,omitempty"`
	// The group's part of `summary.comparedCost`. Null when the whole windows are compared, where
	// `Cost` is that figure, and unless the report measures cost.
	ComparedCost *Decimal `json:"comparedCost,omitempty"`
	// The group's part of `summary.comparedQuantity`. Null when the whole windows are compared, where
	// `Quantity` is that figure, and when the report measures cost.
	ComparedQuantity *float64 `json:"comparedQuantity,omitempty"`
	// The change in percent of `PreviousCost`, or of `PreviousQuantity`. Null when that is zero or
	// nothing is compared.
	ChangePercent *float64 `json:"changePercent,omitempty"`
	// The price of one `Unit`, in `summary.currency`: the group's cost divided by its quantity. A
	// decimal string with 12 decimals, because the price of one token has more than the eight of an
	// amount. Null unless the report measures usage, and when the quantity is zero or the cost cannot
	// be stated in one currency.
	UnitPrice *Decimal `json:"unitPrice,omitempty"`
}

// ReportCalculationFigure is a part of [CostReportData].
type ReportCalculationFigure struct {
	// The calculation's ID.
	CalculationID string `json:"calculationId"`
	// The calculation's name.
	CalculationName string `json:"calculationName"`
	// How the figure is shown: as a `number`, or as a `percent`, whose every figure here is in
	// percent, so `75` is 75 percent.
	Display CalculationDisplay `json:"display"`
	// How many units the figure is for. Every figure here is already multiplied by it.
	Scale int `json:"scale"`
	// The unit of the figure: a currency code, a usage unit, or one per the other. Null for a plain
	// ratio.
	Unit *string `json:"unit,omitempty"`
	// The figure over the whole window. Null when there is none, such as after a division by zero.
	Total *Decimal `json:"total,omitempty"`
	// The figure in each bin of the cost report. Empty for a report that shows a running total, and
	// when `ErrorMessage` says why there is no figure.
	Series []ReportFormulaPoint `json:"series"`
	// The figure over the window the cost report compares with, through the matching day when
	// `ComparedThroughDate` is set. Null when the report compares none.
	PreviousTotal *Decimal `json:"previousTotal,omitempty"`
	// The figure over the window through `ComparedThroughDate`, to compare with `PreviousTotal`. Null
	// when the whole windows are compared, where `Total` is that figure.
	ComparedTotal *Decimal `json:"comparedTotal,omitempty"`
	// The last day the comparison covers, when the window holds later days whose cost is still
	// arriving. Null when the whole windows are compared. As YYYY-MM-DD.
	ComparedThroughDate *string `json:"comparedThroughDate,omitempty"`
	// Whether the report's chart draws the figure as a line. `false` for a figure shown as a number
	// beside the chart.
	IsOnChart bool `json:"isOnChart"`
	// The figure over the whole window for each group of the cost report, worked out from the group's
	// own cost. Empty when the report has no grouping, and when an input cannot be read.
	Breakdown []ReportFormulaGroup `json:"breakdown"`
	// Why there is no figure, such as an input the token may not read or units that cannot be
	// combined. Null when nothing is wrong.
	ErrorMessage *string `json:"errorMessage,omitempty"`
}

// ReportChangePoint is a part of [CostReportData].
type ReportChangePoint struct {
	// The first bin of the new level, as `series` dates it. As YYYY-MM-DD.
	Date string `json:"date"`
	// The hour, as the UTC instant it starts at. Null unless the report is by the hour.
	Hour *time.Time `json:"hour,omitempty"`
	// The average of the bins before the change, back to the change point before it or the start of
	// the window.
	Before Decimal `json:"before"`
	// The average of the bins from the change on, up to the next change point or the end of the
	// window.
	After Decimal `json:"after"`
	// The change in percent of `Before`. Null when `Before` is zero.
	ChangePercent *float64 `json:"changePercent,omitempty"`
}

// ReportComparison is a part of [CostReportData].
type ReportComparison struct {
	// Which window it is: `previousPeriod`, the period before, `samePeriodLastYear`, the same days a
	// year earlier, or `custom` for the report's own days. A report that compares with `none` has no
	// comparison here.
	Mode ComparisonMode `json:"mode"`
	// The first day of the window compared with. As YYYY-MM-DD.
	StartDate string `json:"startDate"`
	// The last day of the window compared with, itself included. As YYYY-MM-DD.
	EndDate string `json:"endDate"`
	// The figure of the window compared with, one point for each of its bins that has one, beside the
	// report's bin. Empty when the bins of that window cannot be compared, though its total is.
	Series []ReportComparisonPoint `json:"series"`
}

// ReportComparisonPoint is a part of [ReportComparison].
type ReportComparisonPoint struct {
	// The first day of the report's bin the point sits beside. As YYYY-MM-DD.
	Date string `json:"date"`
	// The first day of the bin in the window compared with. As YYYY-MM-DD.
	PreviousDate string `json:"previousDate"`
	// The report's hour the point sits beside, as the UTC instant it starts at. Null unless the report
	// is by the hour.
	Hour *time.Time `json:"hour,omitempty"`
	// The hour in the window compared with, as the UTC instant it starts at. Null unless the report is
	// by the hour.
	PreviousHour *time.Time `json:"previousHour,omitempty"`
	// The cost of that earlier bin, every group together, in `summary.currency`. Null unless the
	// report measures cost.
	PreviousCost *Decimal `json:"previousCost,omitempty"`
	// The quantity used or the number counted in that earlier bin, every group together. Null when the
	// report measures cost.
	PreviousQuantity *float64 `json:"previousQuantity,omitempty"`
}

// ReportForecast is a part of [CostReportData].
type ReportForecast struct {
	// One point for each bin, from the first day whose cost is still arriving to the last day of the
	// window.
	Series []ReportForecastPoint `json:"series"`
	// Where the window's cost will land: the cost so far and the forecast for the days still to come.
	// Its range is narrower than the ranges of `Series` added together.
	Total ReportForecastTotal `json:"total"`
}

// ReportForecastPoint is a part of [ReportForecast].
type ReportForecastPoint struct {
	// The first day of the bin, as the report's `series` dates it. As YYYY-MM-DD.
	Date string `json:"date"`
	// The cost expected in the bin, in `summary.currency`: its cost so far, with each day still
	// arriving or to come counted at its forecast where that is higher.
	ForecastCost Decimal `json:"forecastCost"`
	// The low end of the bin's likely range.
	LowerBound Decimal `json:"lowerBound"`
	// The high end of the bin's likely range.
	UpperBound Decimal `json:"upperBound"`
}

// ReportForecastTotal is a part of [ReportForecast].
type ReportForecastTotal struct {
	// The cost expected over the whole window, in `summary.currency`.
	ForecastCost Decimal `json:"forecastCost"`
	// The low end of the likely range.
	LowerBound Decimal `json:"lowerBound"`
	// The high end of the likely range.
	UpperBound Decimal `json:"upperBound"`
	// The days of unusual cost that count in the cost so far but not in the forecast for the days to
	// come, newest first. At most 3.
	ExcludedDays []ForecastExcludedDay `json:"excludedDays"`
}

// ReportFormulaGroup is a part of [CalculationData].
type ReportFormulaGroup struct {
	// The group's value for each dimension of `groupBy`, in order. Empty for the remainder.
	Values []string `json:"values"`
	// The billing currency of the group, as an ISO 4217 code. Null unless the window holds more than
	// one currency and the workspace converts none.
	Currency *string `json:"currency,omitempty"`
	// Whether it is the remainder: every group past the largest ones, added together.
	IsOther bool `json:"isOther"`
	// The unit the group's quantity is counted in, such as `GB-Mo`. Null unless the report measures
	// usage.
	Unit *string `json:"unit,omitempty"`
	// The group's figure for the whole window. Null when it has none.
	Total *Decimal `json:"total,omitempty"`
}

// ReportFormulaLine is a part of [ReportFormulaResult].
type ReportFormulaLine struct {
	// The group's value for each dimension of `groupBy`, in order. Empty for the remainder.
	Values []string `json:"values"`
	// The billing currency of the group, as an ISO 4217 code. Null unless the window holds more than
	// one currency and the workspace converts none.
	Currency *string `json:"currency,omitempty"`
	// Whether it is the remainder: every group past the largest ones, added together.
	IsOther bool `json:"isOther"`
	// The unit the group's quantity is counted in, such as `GB-Mo`. Null unless the report measures
	// usage.
	Unit *string `json:"unit,omitempty"`
	// The group's figure in each bin.
	Series []ReportFormulaPoint `json:"series"`
}

// ReportFormulaPoint is a part of [CalculationData].
type ReportFormulaPoint struct {
	// The first day of the bin, as the report's `series` dates it. As YYYY-MM-DD.
	Date string `json:"date"`
	// The hour, as the UTC instant it starts at. Null unless the report is by the hour.
	Hour *time.Time `json:"hour,omitempty"`
	// The figure in the bin. Null when it has none.
	Value *Decimal `json:"value,omitempty"`
}

// ReportFormulaResult is a part of [CostReportData].
type ReportFormulaResult struct {
	// The formula, as it was written.
	Formula string `json:"formula"`
	// The unit of its figures: a currency code, a usage unit, what a count counts, such as `resources`
	// or `subAccount`, a business metric's unit, or one of them over another. Null for a plain ratio,
	// when a series holds more than one unit, when it adds counts of different things, and when
	// `ErrorMessage` says why there are no figures.
	Unit *string `json:"unit,omitempty"`
	// The formula's figure for the whole window. Null when it has none.
	Total *Decimal `json:"total,omitempty"`
	// The formula's figure in each bin, over the whole report.
	Series []ReportFormulaPoint `json:"series"`
	// The formula's figure in each bin for every group of the report's `Series`, the remainder
	// included. Empty for a report with no grouping.
	GroupSeries []ReportFormulaLine `json:"groupSeries"`
	// The formula's figure for the whole window for every item of the report's `Breakdown`. Empty for
	// a report with no grouping.
	Breakdown []ReportFormulaGroup `json:"breakdown"`
	// Why the formula has no figures, such as a deleted business metric or units that cannot be added.
	// Null when it has them.
	ErrorMessage *string `json:"errorMessage,omitempty"`
}

// ReportGroup is a part of [ReportSeriesPoint].
type ReportGroup struct {
	// The group's value for each dimension of `groupBy`, in order. Empty for a report with no grouping
	// and for the remainder.
	Values []string `json:"values"`
	// The billing currency of the group, as an ISO 4217 code. Null unless the window holds more than
	// one currency and the workspace converts none.
	Currency *string `json:"currency,omitempty"`
	// Whether it is the remainder: every group past the largest ones, added together.
	IsOther bool `json:"isOther"`
	// The group's cost in the bin. It never counts an estimate, so a group known only from estimates
	// answers `0`. Null unless the report measures cost.
	Cost *Decimal `json:"cost,omitempty"`
	// The quantity used, in `Unit`, or the number counted. Null when the report measures cost.
	Quantity *float64 `json:"quantity,omitempty"`
	// The estimate for the bin's days a connection billed by the month has not billed yet, on top of
	// `Cost`, `0` when it has none. Left out unless asked for with `includeEstimates=true`, and when
	// no connection in the window has a day to estimate.
	EstimatedCost *Decimal `json:"estimatedCost,omitempty"`
	// The unit the group's quantity is counted in, such as `GB-Mo`. Null unless the report measures
	// usage.
	Unit *string `json:"unit,omitempty"`
}

// ReportGroupForecast is a part of [CostReportData].
type ReportGroupForecast struct {
	// The group's value for each dimension of `groupBy`, in order.
	Values []string `json:"values"`
	// One point for each bin, from the first day whose cost is still arriving to the last day of the
	// window.
	Series []ReportForecastPoint `json:"series"`
}

// ReportGrouping is a part of [Budget].
type ReportGrouping struct {
	// The dimension, such as `serviceName`.
	Dimension CostGroupDimension `json:"dimension"`
	// The tag key for `tag`, the virtual tag's ID for `virtualTag`, or the lookup table's ID and the
	// column as `id.column` for `lookupColumn`. Null for every other dimension.
	Key *string `json:"key,omitempty"`
}

// ReportGroupingRequest is a part of [CostAlertMessageBlockRequest].
type ReportGroupingRequest struct {
	// The dimension, such as `serviceName`. Required.
	Dimension CostGroupDimension `json:"dimension"`
	// The tag key for `tag`, the virtual tag's ID for `virtualTag`, and the lookup table's ID and its
	// column as `id.column` for `lookupColumn`. Left out for every other dimension.
	Key *string `json:"key,omitempty"`
}

// ReportMonthEndForecast is a part of [CostReportData].
type ReportMonthEndForecast struct {
	// The last day of the current month, which the forecast runs to. As YYYY-MM-DD.
	MonthEndDate string `json:"monthEndDate"`
	// The report's largest groups, the largest first. One with no cost in the last 12 weeks is left
	// out. At most 8.
	Groups []ReportMonthEndGroup `json:"groups"`
}

// ReportMonthEndGroup is a part of [ReportMonthEndForecast].
type ReportMonthEndGroup struct {
	// The group's value for each dimension of `groupBy`, in order.
	Values []string `json:"values"`
	// The group's cost expected over the whole month, in `summary.currency`: the cost so far and the
	// forecast for the days still to come.
	ForecastCost Decimal `json:"forecastCost"`
	// The low end of the likely range, which holds about four of five outcomes.
	LowerBound Decimal `json:"lowerBound"`
	// The high end of the likely range, which holds about four of five outcomes.
	UpperBound Decimal `json:"upperBound"`
}

// ReportSchedule is what [Client.GetReportSchedule] answers.
type ReportSchedule struct {
	// The report schedule's ID.
	ID string `json:"id"`
	// The workspace the report schedule is in.
	WorkspaceID string `json:"workspaceId"`
	// The cost report it sends. Null when it sends a dashboard.
	CostReportID *string `json:"costReportId,omitempty"`
	// The dashboard it sends. Null when it sends a cost report.
	DashboardID *string `json:"dashboardId,omitempty"`
	// The report schedule's name.
	Name string `json:"name"`
	// How often it is sent: `daily`, `weekdays` (Monday to Friday), `weekly`, `monthly`, or `onDemand`
	// for only when someone asks.
	Frequency ReportScheduleFrequency `json:"frequency"`
	// The hour of the day it is sent at, in `TimeZone`.
	DeliveryHour int `json:"deliveryHour"`
	// The IANA time zone the schedule runs in, such as `Europe/Berlin`.
	TimeZone string `json:"timeZone"`
	// The notification channels it is sent to.
	ChannelIDs []string `json:"channelIds"`
	// Whether the report schedule is on. While it is off, no delivery is planned.
	IsEnabled bool `json:"isEnabled"`
	// When a scheduled send was last delivered. A send someone asked for does not count. Null before
	// the first.
	LastSentAt *time.Time `json:"lastSentAt,omitempty"`
	// When it is sent next. Null while it is off or `onDemand`.
	NextScheduledAt *time.Time `json:"nextScheduledAt,omitempty"`
	// When the report schedule was created.
	CreatedAt time.Time `json:"createdAt"`
	// When the report schedule last changed. A delivery counts as a change. Null before the first
	// change.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// The weekday a `weekly` schedule is sent on, or a `monthly` one together with `WeekOfMonth`. Null
	// for every other schedule.
	DayOfWeek *DayOfWeek `json:"dayOfWeek,omitempty"`
	// The day of the month a `monthly` schedule is sent on. Null for one that goes by `WeekOfMonth`,
	// and for every other schedule.
	DayOfMonth *int `json:"dayOfMonth,omitempty"`
	// The week of the month a `monthly` schedule is sent in, on `DayOfWeek`: `first`, `second`,
	// `third`, `fourth` or `last`. Null for one that goes by `DayOfMonth`, and for every other
	// schedule.
	WeekOfMonth *WeekOfMonth `json:"weekOfMonth,omitempty"`
	// The message's sections, in order. Empty for the standard message and for a dashboard.
	Blocks []ReportScheduleBlock `json:"blocks"`
	// When someone asked for a send that has not gone out yet. It goes out within five minutes. Null
	// when none is waiting.
	SendRequestedAt *time.Time `json:"sendRequestedAt,omitempty"`

	// ETag is the version this answer holds, for [IfMatch]. Empty on one read from a list.
	ETag string `json:"-"`
}

func (v *ReportSchedule) setETag(etag string) { v.ETag = etag }

// ReportScheduleBlock is a part of [ReportSchedule].
type ReportScheduleBlock struct {
	// What the section holds: the `summary`, the `topGroups`, the `changes`, the `alerts` that fired,
	// your own `text`, a `divider` or `savings`.
	Type ReportScheduleBlockType `json:"type"`
	// How many groups a `topGroups` or `changes` section lists. Null for every other section.
	Limit *int `json:"limit,omitempty"`
	// The dimensions a `changes` section is broken down by, one level each, in order. Empty for every
	// other section.
	GroupBy []ReportGrouping `json:"groupBy"`
	// The smallest change a `changes` section shows, up or down, in the report's currency. Null for
	// every other section.
	MinAmount *Decimal `json:"minAmount,omitempty"`
	// The smallest change a `changes` section shows, up or down, in percent of the cost before. Null
	// for every other section.
	MinPercent *float64 `json:"minPercent,omitempty"`
	// Which changes a `changes` section shows: `both`, `increases` or `decreases`. Null for every
	// other section.
	Direction *ChangeDirection `json:"direction,omitempty"`
	// How a `changes` section is laid out: a `tree`, or a `table` of the deepest level with its full
	// path. Null for every other section.
	Layout *ChangeLayout `json:"layout,omitempty"`
	// The plain text of a `text` section. Null for every other section.
	Text *string `json:"text,omitempty"`
	// The savings view a `savings` section lists. Null for every other section, and once the view is
	// deleted.
	SavingsViewID *string `json:"savingsViewId,omitempty"`
}

// ReportScheduleBlockRequest is a part of [CreateReportScheduleRequest].
type ReportScheduleBlockRequest struct {
	// What the section holds: the `summary`, the `topGroups`, the `changes`, the `alerts` that fired,
	// your own `text`, a `divider` or `savings`. Required.
	Type ReportScheduleBlockType `json:"type"`
	// How many groups a `topGroups` or `changes` section lists. Left out, it is `5` for `topGroups`
	// and `10` for `changes`. From 5 to 50.
	Limit *int `json:"limit,omitempty"`
	// The dimensions a `changes` section is broken down by, one level each, in order. Required for
	// that section, from 1 to 4. Every other takes none, so leave it out or send an empty list.
	GroupBy *[]ReportGroupingRequest `json:"groupBy,omitempty"`
	// The smallest change a `changes` section shows, up or down, in the report's currency. 0 or more.
	// Left out, it is `0`.
	MinAmount *Decimal `json:"minAmount,omitempty"`
	// The smallest change a `changes` section shows, up or down, in percent of the cost before. 0 or
	// more. Left out, it is `0`.
	MinPercent *float64 `json:"minPercent,omitempty"`
	// Which changes a `changes` section shows: `both`, `increases` or `decreases`. Left out, it is
	// `both`.
	Direction *ChangeDirection `json:"direction,omitempty"`
	// How a `changes` section is laid out: a `tree`, or a `table` of the deepest level with its full
	// path. Left out, it is `tree`.
	Layout *ChangeLayout `json:"layout,omitempty"`
	// The plain text of a `text` section, which requires it. Its line breaks are stored as `\n`. It
	// may hold the placeholders {report}, {schedule}, {period}, {total}, {change} and {dataThrough}.
	// At most 1,000 characters and 20 lines.
	Text *string `json:"text,omitempty"`
	// The savings view a `savings` section lists. Required for that section.
	SavingsViewID *string `json:"savingsViewId,omitempty"`
}

// ReportScheduleDelivery is a part of [ReportScheduleRun].
type ReportScheduleDelivery struct {
	// The notification channel it was sent to. Null when the channel has been deleted since.
	ChannelID *string `json:"channelId,omitempty"`
	// The notification channel's name. Null when the channel has been deleted since.
	ChannelName *string `json:"channelName,omitempty"`
	// How the delivery stands: `pending`, `running`, `completed`, `failed` or `skipped`.
	Status NotificationDeliveryStatus `json:"status"`
	// How many times the delivery has been tried.
	AttemptCount int `json:"attemptCount"`
	// How many times the delivery is tried before it counts as failed.
	MaxAttempts int `json:"maxAttempts"`
	// When the delivery was created.
	CreatedAt time.Time `json:"createdAt"`
	// When the message was delivered. Null until it has been.
	DeliveredAt *time.Time `json:"deliveredAt,omitempty"`
	// When the delivery is tried next. Null when no further try is planned.
	NextAttemptAt *time.Time `json:"nextAttemptAt,omitempty"`
}

// ReportSchedulePreview is what [Client.GetReportScheduleRunMessage] answers.
type ReportSchedulePreview struct {
	// The kind of notification channel the message is written for: `email`, `slack` or `teams`.
	ChannelType NotificationChannelType `json:"channelType"`
	// The language of the message, `en` or `de`.
	Language MessageLanguage `json:"language"`
	// The subject of the email, which names the report schedule and its cost report or dashboard.
	Subject string `json:"subject"`
	// The figures a `summary` section states. Null when `IsLinkOnly` is `true`.
	Figures *ReportSchedulePreviewFigures `json:"figures,omitempty"`
	// The message's sections, in order, as the channel shows them. A Slack message is shortened to
	// what Slack takes.
	Blocks []ReportSchedulePreviewBlock `json:"blocks"`
	// Whether the message would hold only a link, because the cost report could not be read. `Blocks`
	// is then empty.
	IsLinkOnly bool `json:"isLinkOnly"`
}

// ReportSchedulePreviewBlock is a part of [ReportSchedulePreview].
type ReportSchedulePreviewBlock struct {
	// What the section holds: the `summary`, the `topGroups`, the `changes`, the `alerts` that fired,
	// your own `text`, a `divider` or `savings`. A dashboard's run has one `widget` for each of its
	// widgets.
	Type ReportSchedulePreviewBlockType `json:"type"`
	// The section's heading. Null for a `summary`, a `text` and a `divider`.
	Title *string `json:"title,omitempty"`
	// The section's text, one line for each item, a deeper level of `changes` marked with `↳`. Empty
	// for a `divider` and for a `summary`, whose text is in `figures`.
	Text string `json:"text"`
}

// ReportSchedulePreviewFigures is a part of [ReportSchedulePreview].
type ReportSchedulePreviewFigures struct {
	// The first and the last day the cost report covers, as the message writes them. Null when no
	// widget of a dashboard has a period.
	Period *string `json:"period,omitempty"`
	// The cost over the window, as the message writes it. Null when it is in more than one currency.
	Total *string `json:"total,omitempty"`
	// The change from the window compared with, as an amount and in percent. Null when nothing is
	// compared.
	Change *string `json:"change,omitempty"`
	// The latest day cost has been delivered for, as the message writes it, which is what the
	// `{dataThrough}` of a `text` section stands for. Null until there is any.
	DataThroughText *string `json:"dataThroughText,omitempty"`
}

// ReportScheduleRun is one item of what [Client.ListReportScheduleRuns] lists.
type ReportScheduleRun struct {
	// The run's ID.
	ID string `json:"id"`
	// When the run was due, or when someone asked for the send.
	ScheduledAt time.Time `json:"scheduledAt"`
	// Whether someone asked for the send. `false` for one the schedule made.
	IsRequested bool `json:"isRequested"`
	// The delivery to each notification channel.
	Deliveries []ReportScheduleDelivery `json:"deliveries"`
}

// ReportScheduleRunResent is what [Client.ResendReportScheduleRun] answers.
type ReportScheduleRunResent struct {
	// How many failed deliveries are sent again.
	ResentCount int `json:"resentCount"`
	// How many notification channels the run was never sent to now get its message.
	AddedCount int `json:"addedCount"`
}

// ReportSchedulesBulkUpdated is what [Client.BulkUpdateReportSchedules] answers.
type ReportSchedulesBulkUpdated struct {
	// How many report schedules changed. One that already was as asked is not counted.
	UpdatedCount int `json:"updatedCount"`
}

// ReportSeriesFigure is a part of [CostReportData].
type ReportSeriesFigure struct {
	// The letter `formula` names the series by, from `B` to `F`.
	Letter string `json:"letter"`
	// What the series shows: `cost`, a `businessMetric` or a `budget`.
	Type ReportSeriesType `json:"type"`
	// The unit of its figures: a currency code, a usage unit, `resources` or the business metric's
	// unit. Null when it holds more than one.
	Unit *string `json:"unit,omitempty"`
	// Its figure for the whole window. Null when it has none or holds more than one currency or unit.
	Total *Decimal `json:"total,omitempty"`
	// How many of the report's bins back it was read.
	ShiftBins int `json:"shiftBins"`
	// Its figure in each bin.
	Series []ReportFormulaPoint `json:"series"`
}

// ReportSeriesPoint is a part of [CostReportData].
type ReportSeriesPoint struct {
	// The first day of the bin. As YYYY-MM-DD.
	Date string `json:"date"`
	// The hour, as the UTC instant it starts at. Null unless the report is by the hour.
	Hour *time.Time `json:"hour,omitempty"`
	// The largest groups in the bin and the remainder. One item without values for a report with no
	// grouping.
	Groups []ReportGroup `json:"groups"`
}

// ReportSummary is a part of [CostReportData].
type ReportSummary struct {
	// The cost over the window, in `Currency`. It never counts an estimate. Null when the window holds
	// more than one currency and the workspace converts none, and unless the report measures cost.
	TotalCost *Decimal `json:"totalCost,omitempty"`
	// The quantity used or the number counted over the window. Null when the report measures cost, and
	// when the quantities are in more than one unit, which `TotalsByUnit` lists.
	TotalQuantity *float64 `json:"totalQuantity,omitempty"`
	// The estimates for the days connections billed by the month have not billed yet, on top of
	// `TotalCost`. Left out unless asked for with `includeEstimates=true`, when no connection in the
	// window has a day to estimate, and when the estimates cannot be stated in the currency of
	// `TotalCost`.
	TotalEstimatedCost *Decimal `json:"totalEstimatedCost,omitempty"`
	// The cost over the window compared with. When `ComparedThroughDate` cuts the report's window
	// short, it covers only as many days of the earlier one. Null when nothing is compared, and unless
	// the report measures cost.
	PreviousCost *Decimal `json:"previousCost,omitempty"`
	// The quantity used or the number counted over the window compared with, cut short as
	// `PreviousCost` is. Null when nothing is compared and when the report measures cost.
	PreviousQuantity *float64 `json:"previousQuantity,omitempty"`
	// The change in percent of `PreviousCost`, or of `PreviousQuantity`. Null when that is zero or
	// nothing is compared.
	ChangePercent *float64 `json:"changePercent,omitempty"`
	// The last day the change covers, when the window holds later days whose cost is still arriving.
	// Null when the whole windows are compared. As YYYY-MM-DD.
	ComparedThroughDate *string `json:"comparedThroughDate,omitempty"`
	// The cost of the window through `ComparedThroughDate`, which `ChangePercent` compares with
	// `PreviousCost`. Null when the whole windows are compared, where `TotalCost` is that figure, and
	// unless the report measures cost.
	ComparedCost *Decimal `json:"comparedCost,omitempty"`
	// The quantity used or the number counted through `ComparedThroughDate`, which `ChangePercent`
	// compares with `PreviousQuantity`. Null when the whole windows are compared, where
	// `TotalQuantity` is that figure, and when the report measures cost.
	ComparedQuantity *float64 `json:"comparedQuantity,omitempty"`
	// The last day of the window compared with that `PreviousCost` or `PreviousQuantity` covers. Null
	// when the whole windows are compared, and when no day of the report's window has settled yet. As
	// YYYY-MM-DD.
	PreviousComparedThroughDate *string `json:"previousComparedThroughDate,omitempty"`
	// The currency of the amounts, as an ISO 4217 code. Null when the window holds more than one
	// currency and the workspace converts none.
	Currency *string `json:"currency,omitempty"`
	// How the amounts were converted, and the cost no exchange rate converts.
	CurrencyConversion CurrencyConversionSummary `json:"currencyConversion"`
	// What the report measures: `cost`, `usage`, `normalizedUsage` or `count`. For anything but
	// `cost`, `TotalQuantity` and its siblings hold the figures and the cost fields are `null`.
	Measure CostMeasure `json:"measure"`
	// The dimension whose distinct values a `count` counts. Null when it counts resources, and for any
	// other measure.
	CountOf *ReportGrouping `json:"countOf,omitempty"`
	// The quantity used, by unit. Empty unless the report measures usage.
	TotalsByUnit []UnitQuantity `json:"totalsByUnit"`
}

// ReportUnitCost is a part of [CostReportData].
type ReportUnitCost struct {
	// The business metric's ID.
	BusinessMetricID string `json:"businessMetricId"`
	// The business metric's name.
	BusinessMetricName string `json:"businessMetricName"`
	// The unit the business metric is counted in.
	Unit string `json:"unit"`
	// What each `value` is: `perUnit`, the cost or usage for each unit of the metric, `grossMargin`,
	// the metric as revenue less the cost, in percent of the revenue, or `metricValue`, the metric
	// itself.
	Method UnitCostMethod `json:"method"`
	// How many of the metric's units a `perUnit` figure is for. Any other calculation answers `1`.
	Scale int `json:"scale"`
	// The currency of a unit cost or a gross margin, as an ISO 4217 code. Null when the report does
	// not measure cost, for `metricValue`, and when the window holds more than one currency and the
	// workspace converts none.
	Currency *string `json:"currency,omitempty"`
	// The figure for the whole window, worked out from the totals of the bins that have one, a gross
	// margin in percent. Null when no bin has one, for `metricValue`, and for a gross margin when the
	// metric's unit is not the currency of the report's cost.
	Total *Decimal `json:"total,omitempty"`
	// The business metric's change in percent over the days `summary.changePercent` compares. Null
	// when the report compares with nothing, or the metric had no amount before.
	MetricChangePercent *float64 `json:"metricChangePercent,omitempty"`
	// The low end of the target band: a cost or usage per `Scale` units, or a gross margin in percent.
	// Null when this end is open.
	TargetMin *Decimal `json:"targetMin,omitempty"`
	// The high end of the target band: a cost or usage per `Scale` units, or a gross margin in
	// percent. Null when this end is open.
	TargetMax *Decimal `json:"targetMax,omitempty"`
	// The name the report gives the line in place of the computed one. Null when it shows the computed
	// one.
	Name *string `json:"name,omitempty"`
	// Where `Total` sits against the target band: `within`, `above` or `below`. Null without a band or
	// a total.
	TargetStatus *UnitCostTargetStatus `json:"targetStatus,omitempty"`
	// The figure in each bin.
	Series []ReportUnitCostPoint `json:"series"`
}

// ReportUnitCostPoint is a part of [ReportUnitCost].
type ReportUnitCostPoint struct {
	// The first day of the bin, as the report's `series` dates it. As YYYY-MM-DD.
	Date string `json:"date"`
	// The business metric's amount in the bin. Null when it has none.
	MetricAmount *Decimal `json:"metricAmount,omitempty"`
	// The bin's figure, as `method` says: a cost or usage per `scale` units, a gross margin in
	// percent, or the metric's amount. Null when the bin has none, and for a gross margin when the
	// metric's unit is not the currency of the report's cost.
	Value *Decimal `json:"value,omitempty"`
	// The hour, as the UTC instant it starts at. Null unless the report is by the hour.
	Hour *time.Time `json:"hour,omitempty"`
}

// ResendReportScheduleRunRequest is the body [Client.ResendReportScheduleRun] sends.
type ResendReportScheduleRunRequest struct {
	// The notification channels to send the run's message to again: those it failed to reach and those
	// it was never sent to. Left out, it goes to every channel it failed to reach. An empty list is
	// refused. At most 20.
	ChannelIDs *[]string `json:"channelIds,omitempty"`
}

// ResourceEfficiency is a part of [KubernetesEfficiencyPoint].
type ResourceEfficiency struct {
	// What containers requested, in core-hours for CPU and GiB-hours for memory.
	Requested float64 `json:"requested"`
	// What containers used, in core-hours for CPU and GiB-hours for memory.
	Used float64 `json:"used"`
	// What containers would have used at each one's highest usage of the day all day long, in
	// core-hours for CPU and GiB-hours for memory.
	Peak float64 `json:"peak"`
	// The usage in percent of the request, above 100 when containers used more. Null when nothing was
	// requested.
	UsedPercent *float64 `json:"usedPercent,omitempty"`
	// The peak in percent of the request. Above 100, containers need more at times than they request.
	// Null when nothing was requested.
	PeakPercent *float64 `json:"peakPercent,omitempty"`
}

// Restatement is a part of [CollectionMonth].
type Restatement struct {
	// When the month was last collected again.
	LastImportedAt time.Time `json:"lastImportedAt"`
	// How many cost records that collection brought for the month.
	RecordCount int64 `json:"recordCount"`
}

// SavedFilter is what [Client.GetSavedFilter] answers.
type SavedFilter struct {
	// The saved filter's ID.
	ID string `json:"id"`
	// The workspace the saved filter is in.
	WorkspaceID string `json:"workspaceId"`
	// The saved filter's name.
	Name string `json:"name"`
	// Which cost counts, as the cost filter document.
	Filter string `json:"filter"`
	// The same filter as CQL, such as `costs.provider = 'aws'`. A request may send either spelling as
	// `Filter`.
	FilterQuery string `json:"filterQuery"`
	// When the saved filter was created.
	CreatedAt time.Time `json:"createdAt"`
	// When the saved filter last changed. Null before the first change.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`

	// ETag is the version this answer holds, for [IfMatch]. Empty on one read from a list.
	ETag string `json:"-"`
}

func (v *SavedFilter) setETag(etag string) { v.ETag = etag }

// SavingsDeclineRule is what [Client.GetSavingsDeclineRule] answers.
type SavingsDeclineRule struct {
	// The decline rule's ID.
	ID string `json:"id"`
	// The workspace the decline rule is in.
	WorkspaceID string `json:"workspaceId"`
	// The source whose savings findings the rule declines.
	Source SavingsFindingSource `json:"source"`
	// What the source calls the recommendation, such as `Rightsize/Ec2Instance`.
	RecommendationType string `json:"recommendationType"`
	// The provider account whose savings findings the rule declines. Null for every account.
	AccountID *string `json:"accountId,omitempty"`
	// Why the savings findings are declined.
	Reason string `json:"reason"`
	// The last day the rule stands, itself included, in the workspace's time zone. Null when it does
	// not end. A rule past this day declines nothing, and stays until it is deleted or a new rule for
	// the same savings findings is created. As YYYY-MM-DD.
	EndDate *string `json:"endDate,omitempty"`
	// When the decline rule was created.
	CreatedAt time.Time `json:"createdAt"`
}

// SavingsFinding is what [Client.GetSavingsFinding] answers.
type SavingsFinding struct {
	// The savings finding's ID.
	ID string `json:"id"`
	// The workspace the savings finding is in.
	WorkspaceID string `json:"workspaceId"`
	// The savings finding's title.
	Title string `json:"title"`
	// Why the savings finding saves money, such as the usage it was read from.
	Evidence string `json:"evidence"`
	// What the change is estimated to save a month, in `Currency`.
	EstimatedMonthlySaving Decimal `json:"estimatedMonthlySaving"`
	// The currency of the amounts, as an ISO 4217 code such as `EUR`.
	Currency string `json:"currency"`
	// What the estimate was worked out from, in words, such as `Provider estimate`, `Billed cost` or
	// `Costnative estimate`. When `Source` is `manual` or `curated`, its author's own words.
	EstimateBasis string `json:"estimateBasis"`
	// The owner a member assigned, or the one its author named when `Source` is `manual` or `curated`.
	// Null when nobody is assigned, and `OwnerSegmentName` can still say whose cost it is.
	OwnerName *string `json:"ownerName,omitempty"`
	// The segment that more than half of the savings finding's cost belongs to, worked out once a day.
	// Null when no segment holds that much, and when `Source` is `manual` or `curated`.
	OwnerSegmentID *string `json:"ownerSegmentId,omitempty"`
	// The name of that segment. Null when there is none.
	OwnerSegmentName *string `json:"ownerSegmentName,omitempty"`
	// How sure the saving is: `low`, `medium` or `high`.
	Confidence SavingsFindingRating `json:"confidence"`
	// How risky the change is: `low`, `medium` or `high`.
	Risk SavingsFindingRating `json:"risk"`
	// How much work the change is: `low`, `medium` or `high`.
	Effort SavingsFindingRating `json:"effort"`
	// Where the savings finding stands: `open`, `accepted`, `implemented`, `verified` once a
	// measurement confirmed the saving, `declined`, or `withdrawn` when it is no longer recommended.
	Status SavingsFindingStatus `json:"status"`
	// Why the savings finding was declined. Null when it was not.
	DeclineReason *string `json:"declineReason,omitempty"`
	// The decline rule that declined the savings finding. Null when a person did, or nobody.
	SavingsDeclineRuleID *string `json:"savingsDeclineRuleId,omitempty"`
	// What a measurement confirmed the change to save a month, in `Currency`. Null until one did.
	VerifiedMonthlySaving *Decimal `json:"verifiedMonthlySaving,omitempty"`
	// Where the savings finding comes from: `manual` for the workspace's own, `curated` for one
	// Costnative wrote, or the recommendations or analysis that found it, such as
	// `awsCostOptimizationHub` or `billingAnalysis`.
	Source SavingsFindingSource `json:"source"`
	// What the savings finding asks for, such as `rightsizing`, `idle` or `commitmentPurchase`. Null
	// when `Source` is `manual` or `curated`.
	Type *SavingsFindingType `json:"type,omitempty"`
	// What `Source` calls the recommendation, such as `Rightsize/Ec2Instance`, which a decline rule
	// names. Null when `Source` is `manual` or `curated`.
	RecommendationType *string `json:"recommendationType,omitempty"`
	// The provider's ID of the resource the savings finding is about. Null when `Source` is `manual`
	// or `curated`.
	ResourceID *string `json:"resourceId,omitempty"`
	// The account, subscription, project or cluster the savings finding is in. Null when it names
	// none.
	AccountID *string `json:"accountId,omitempty"`
	// The provider's region. Null when the savings finding names none.
	Region *string `json:"region,omitempty"`
	// The cost a measurement of the savings finding reads, as CQL. Null when `Source` is `manual` or
	// `curated`.
	FilterQuery *string `json:"filterQuery,omitempty"`
	// When the savings finding was last recommended. Null when `Source` is `manual` or `curated`.
	LastSeenAt *time.Time `json:"lastSeenAt,omitempty"`
	// The latest measurement of the savings finding. Null when it was never measured.
	LastMeasurement *SavingsMeasurement `json:"lastMeasurement,omitempty"`
	// When the savings finding was accepted. Null when it was not.
	AcceptedAt *time.Time `json:"acceptedAt,omitempty"`
	// When the savings finding was marked implemented. Null when it was not.
	ImplementedAt *time.Time `json:"implementedAt,omitempty"`
	// The day the change was made, in the workspace's time zone, which later measurements start from.
	// Null until the savings finding is implemented, and for one marked implemented before this day
	// was recorded. As YYYY-MM-DD.
	ImplementedDate *string `json:"implementedDate,omitempty"`
	// When a measurement last confirmed the saving. A later one can have found it gone, so read
	// `Status` too. Null when none has.
	VerifiedAt *time.Time `json:"verifiedAt,omitempty"`
	// When the savings finding was declined. Null when it was not.
	DeclinedAt *time.Time `json:"declinedAt,omitempty"`
	// When the savings finding was created.
	CreatedAt time.Time `json:"createdAt"`
	// When the savings finding last changed. Null before the first change.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
}

// SavingsFindingRemediation is what [Client.GetSavingsFindingRemediation] answers.
type SavingsFindingRemediation struct {
	// The savings finding the steps are for.
	SavingsFindingID string `json:"savingsFindingId"`
	// What the steps are written for, such as `awsEc2`. `generic` when they can only point to the
	// provider's own pages.
	Family RemediationFamily `json:"family"`
	// The steps, in order. Two of them can be two ways to make the same change, such as a command and
	// its Terraform. Empty when Costnative has no steps for the savings finding.
	Steps []SavingsFindingRemediationStep `json:"steps"`
	// The steps that put the resource back as it was. Empty when the savings finding does not say how
	// it was.
	UndoSteps []SavingsFindingRemediationStep `json:"undoSteps"`
	// The CPU and memory requests to set on a Kubernetes container, for a program that edits its
	// manifest. Null for every other savings finding.
	KubernetesRequests *KubernetesRequests `json:"kubernetesRequests,omitempty"`
	// When the recommendation the steps are written from was last seen. Null when the savings
	// finding's `source` is `manual` or `curated`.
	LastSeenAt *time.Time `json:"lastSeenAt,omitempty"`
}

// SavingsFindingRemediationStep is a part of [SavingsFindingRemediation].
type SavingsFindingRemediationStep struct {
	// What the step is: `cli` for a command, `terraform`, `manifest` for Kubernetes, `console` for a
	// page of the provider, or `check` for something to look at first.
	Type RemediationStepType `json:"type"`
	// What the step does, such as `snapshot` or `delete`.
	Action RemediationAction `json:"action"`
	// The command, snippet or values to copy. It holds text from the provider, so read it before you
	// run it.
	Text string `json:"text"`
	// The provider's page the step opens. Null unless `Type` is `console`.
	URL *string `json:"url,omitempty"`
}

// SavingsMeasurement is a part of [SavingsFinding].
type SavingsMeasurement struct {
	// What it found: `realized`, `partial` for less than estimated, `notRealized`, or `inconclusive`
	// when the change cannot be told apart from the rest, which leaves the savings finding's status as
	// it is.
	Outcome SavingsVerificationOutcome `json:"outcome"`
	// The cost it read, as CQL.
	FilterQuery string `json:"filterQuery"`
	// The monthly saving it worked out, whatever its outcome. Null when it worked out none.
	MonthlySaving *Decimal `json:"monthlySaving,omitempty"`
	// When it was made.
	MeasuredAt time.Time `json:"measuredAt"`
}

// SavingsView is what [Client.GetSavingsView] answers.
type SavingsView struct {
	// The savings view's ID.
	ID string `json:"id"`
	// The workspace the savings view is in.
	WorkspaceID string `json:"workspaceId"`
	// The savings view's name.
	Name string `json:"name"`
	// The stage of the savings queue the view opens: `toReview`, `inProgress`, `verified` or `closed`.
	Stage SavingsFindingStage `json:"stage"`
	// Where the view's savings findings come from, such as `manual` for the workspace's own or
	// `awsCostOptimizationHub`. Null when every source counts.
	Sources []SavingsFindingSource `json:"sources,omitzero"`
	// What the view's savings findings ask for, such as `rightsizing`, `idle` or `commitmentPurchase`.
	// Null when every kind counts.
	Types []SavingsFindingType `json:"types,omitzero"`
	// The connections whose savings findings the view lists. They can name one that was removed. Null
	// when every connection counts.
	ConnectionIDs []string `json:"connectionIds,omitzero"`
	// The smallest estimated monthly saving the view lists, compared in each savings finding's own
	// currency. Null when every saving counts.
	MinMonthlySaving *Decimal `json:"minMonthlySaving,omitempty"`
	// The accounts, subscriptions, projects or clusters whose savings findings the view lists. Null
	// when every account counts.
	AccountIDs []string `json:"accountIds,omitzero"`
	// The regions whose savings findings the view lists. Null when every region counts.
	Regions []string `json:"regions,omitzero"`
	// How many days back the view lists savings findings from, by the UTC day each was found, today
	// included. Null when every finding counts.
	FoundWithinDays *int `json:"foundWithinDays,omitempty"`
	// The segment whose savings findings the view lists, without those assigned to another owner. A
	// view of a deleted segment lists none. Null when the view does not go by segment.
	OwnerSegmentID *string `json:"ownerSegmentId,omitempty"`
	// The assigned owner whose savings findings the view lists. Null when the view does not go by
	// assigned owner.
	OwnerName *string `json:"ownerName,omitempty"`
	// Whether the view lists only savings findings that have neither an assigned owner nor a segment.
	WithoutOwner bool `json:"withoutOwner"`
	// The efforts of the savings findings the view lists: `low`, `medium` or `high`. Null when every
	// effort counts.
	Efforts []SavingsFindingRating `json:"efforts,omitzero"`
	// When the savings view was created.
	CreatedAt time.Time `json:"createdAt"`
	// When the savings view last changed. Null before the first change.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`

	// ETag is the version this answer holds, for [IfMatch]. Empty on one read from a list.
	ETag string `json:"-"`
}

func (v *SavingsView) setETag(etag string) { v.ETag = etag }

// SavingsViewWidget is a part of [DashboardWidget].
type SavingsViewWidget struct {
	// The savings view the widget shows. Null once the savings view is deleted.
	SavingsViewID *string `json:"savingsViewId,omitempty"`
	// How the widget is drawn: `table` or `kpi`.
	Display WidgetDisplay `json:"display"`
}

// SavingsViewWidgetRequest is a part of [CreateDashboardWidgetRequest].
type SavingsViewWidgetRequest struct {
	// The savings view the widget shows. It needs the right to view savings (`viewSavingsFindings`).
	// Required.
	SavingsViewID string `json:"savingsViewId"`
	// How the widget is drawn: `table` or `kpi`. `chart` and `changes` are refused. Left out, it is
	// `table`.
	Display *WidgetDisplay `json:"display,omitempty"`
}

// Segment is what [Client.GetSegment] answers.
type Segment struct {
	// The segment's ID.
	ID string `json:"id"`
	// The workspace the segment is in.
	WorkspaceID string `json:"workspaceId"`
	// The team that owns the segment. Null when the owner is only a `Name`, and for a shared segment.
	TeamID *string `json:"teamId,omitempty"`
	// The segment's name: a shared segment's own, or the owner of a direct one that is not a team in
	// Costnative. Null when a team owns the segment, and for a shared segment without a name.
	Name *string `json:"name,omitempty"`
	// The name of the team that owns the segment. Null when `TeamID` is.
	TeamName *string `json:"teamName,omitempty"`
	// The product the segment's cost is for. Null for a shared segment.
	Product *string `json:"product,omitempty"`
	// The cost center the segment's cost is booked to. Null for a shared segment.
	CostCenter *string `json:"costCenter,omitempty"`
	// Whether it is a shared segment: a pool of cost that is split across direct segments and names no
	// team, product or cost center.
	IsShared bool `json:"isShared"`
	// How a shared segment's pool is split across direct segments. Null for a direct segment.
	Split *SegmentSplit `json:"split,omitempty"`
	// The notification channels that hear of anomalies in the segment, beside the workspace's own.
	// When it names none, those of its team stand in.
	AnomalyChannelIDs []string `json:"anomalyChannelIds"`
	// When the segment was created.
	CreatedAt time.Time `json:"createdAt"`
	// When the segment last changed. Null before the first change.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`

	// ETag is the version this answer holds, for [IfMatch]. Empty on one read from a list.
	ETag string `json:"-"`
}

func (v *Segment) setETag(etag string) { v.ETag = etag }

// SegmentSplit is a part of [Segment].
type SegmentSplit struct {
	// How the pool is split: by each direct segment's positive cost in the calendar month
	// (`proportional`), in equal shares (`even`), by fixed percentages (`percent`) or by a business
	// metric's usage each day (`businessMetric`).
	Method SegmentSplitMethod `json:"method"`
	// The direct segments that receive a share, in order, the last one taking the rounding remainder.
	// Empty for a proportional split.
	Targets []SegmentSplitTarget `json:"targets"`
	// The business metric a business metric split goes by. Null for any other split.
	BusinessMetricID *string `json:"businessMetricId,omitempty"`
	// The metric's label column whose values decide which target the usage belongs to. Null for any
	// other split.
	LabelColumn *string `json:"labelColumn,omitempty"`
	// A regular expression in RE2 syntax a business metric split reads each label through before it
	// looks for a target. Its one capture group is the value, or the whole match without one. Null
	// when each label is read whole and for any other split.
	LabelPattern *string `json:"labelPattern,omitempty"`
	// Whether a business metric split divides only the usage the metric counted, by the metric's own
	// unit. The rest of the pool's quantity in that unit stays undistributed. `false` when it divides
	// the whole pool and for any other split.
	IsMeasuredUsageOnly bool `json:"isMeasuredUsageOnly"`
	// The cost fields a business metric split matches usage to cost by. A cost line is shared only by
	// the usage whose labels hold its values of those fields. Empty when every line is shared by the
	// whole day's usage and for any other split.
	JoinKeys []SegmentSplitJoinKey `json:"joinKeys"`
}

// SegmentSplitJoinKey is a part of [SegmentSplit].
type SegmentSplitJoinKey struct {
	// The cost field whose value is matched, such as `cluster`.
	Field SegmentSplitJoinField `json:"field"`
	// The tag key to match by. Null unless `Field` is `tag`.
	TagKey *string `json:"tagKey,omitempty"`
	// The metric's label column whose values match the field's exactly.
	LabelColumn string `json:"labelColumn"`
}

// SegmentSplitJoinKeyRequest is a part of [SegmentSplitRequest].
type SegmentSplitJoinKeyRequest struct {
	// The cost field whose value is matched, such as `cluster`. Required.
	Field SegmentSplitJoinField `json:"field"`
	// The tag key to match by. Spaces around it are removed. Required when `Field` is `tag`, refused
	// otherwise. At most 142 characters.
	TagKey *string `json:"tagKey,omitempty"`
	// The metric's label column whose values match the field's exactly. It cannot be the one that
	// decides the targets, nor serve two fields. Spaces around it are removed. Required.
	LabelColumn string `json:"labelColumn"`
}

// SegmentSplitRequest is a part of [CreateSegmentRequest].
type SegmentSplitRequest struct {
	// How the pool is split: by each direct segment's positive cost in the calendar month
	// (`proportional`), in equal shares (`even`), by fixed percentages (`percent`) or by a business
	// metric's usage each day (`businessMetric`). A workspace holds at most 3 business metric splits.
	// Left out, it is `proportional`.
	Method *SegmentSplitMethod `json:"method,omitempty"`
	// The direct segments that receive a share, in order, the last one taking the rounding remainder.
	// An even split needs two or more, a percent or business metric split one or more, and a
	// proportional split takes none. At most 100.
	Targets *[]SegmentSplitTargetRequest `json:"targets,omitempty"`
	// The business metric a business metric split goes by, one of the same workspace. Required for a
	// business metric split, refused for any other.
	BusinessMetricID *string `json:"businessMetricId,omitempty"`
	// The metric's label column whose values decide which target the usage belongs to. A label goes to
	// the first target whose name, `matchValues` or `matchPattern` take it. Spaces around it are
	// removed. Required for a business metric split, refused for any other.
	LabelColumn *string `json:"labelColumn,omitempty"`
	// A regular expression in RE2 syntax a business metric split reads each label through before it
	// looks for a target. Its one capture group is the value, or the whole match without one, and a
	// label it does not match goes to no target. Left out, each label is read whole. Refused for any
	// other split. At most 500 characters.
	LabelPattern *string `json:"labelPattern,omitempty"`
	// The cost fields a business metric split matches usage to cost by. A cost line is then shared
	// only by the usage whose labels hold its values of those fields. Left out, every line is shared
	// by the whole day's usage. Refused for any other split. At most 3.
	JoinKeys *[]SegmentSplitJoinKeyRequest `json:"joinKeys,omitempty"`
	// Whether a business metric split divides only the usage the metric counted, by the metric's own
	// unit. The rest of the pool's quantity in that unit stays undistributed. Left out, it is `false`,
	// which divides the whole pool. `true` is refused for any other split.
	IsMeasuredUsageOnly *bool `json:"isMeasuredUsageOnly,omitempty"`
}

// SegmentSplitTarget is a part of [SegmentSplit].
type SegmentSplitTarget struct {
	// The direct segment that receives the share.
	SegmentID string `json:"segmentId"`
	// The target's percent of the pool in a percent split. Null for any other split.
	Percent *float64 `json:"percent,omitempty"`
	// The labels a business metric split gives this target besides the segment's own name, compared
	// without case. Empty when there are none.
	MatchValues []string `json:"matchValues"`
	// A regular expression in RE2 syntax for the labels a business metric split gives this target.
	// Null when it has none.
	MatchPattern *string `json:"matchPattern,omitempty"`
}

// SegmentSplitTargetRequest is a part of [SegmentSplitRequest].
type SegmentSplitTargetRequest struct {
	// The direct segment that receives the share, one of the same workspace. A shared segment is
	// refused, and so is one named twice. Required.
	SegmentID string `json:"segmentId"`
	// The target's percent of the pool in a percent split, with at most two decimals. The percentages
	// add up to exactly 100. Refused for any other split. Above 0 and at most 100.
	Percent *float64 `json:"percent,omitempty"`
	// The labels a business metric split gives this target besides the segment's own name, compared
	// without case. Spaces around one are removed, and one named twice, whatever its case, is refused.
	// Refused for any other split. At most 100, each from 1 to 100 characters.
	MatchValues *[]string `json:"matchValues,omitempty"`
	// A regular expression in RE2 syntax for the labels a business metric split gives this target,
	// case-sensitive unless it starts with `(?i)`. Refused for any other split. At most 500
	// characters.
	MatchPattern *string `json:"matchPattern,omitempty"`
}

// SendAIUsageRequest is the body [Client.SendAIUsage] sends.
type SendAIUsageRequest struct {
	// The usage to add. Required. One refused item refuses them all. At least 1 and at most 500.
	// Required.
	Items []AIUsageItemRequest `json:"items"`
}

// ServiceCost is a part of [CostSummary].
type ServiceCost struct {
	// The provider's name for the service.
	ServiceName string `json:"serviceName"`
	// The billing currency of the cost, as an ISO 4217 code. Null unless the window holds more than
	// one currency and the workspace converts none, when a service billed in several has an entry for
	// each.
	Currency *string `json:"currency,omitempty"`
	// The service's cost over the window, in its own `Currency`, or in the summary's when that is
	// null.
	Cost Decimal `json:"cost"`
	// The service's percent of the window's total cost, or of the total in its own currency when the
	// workspace converts none.
	Percent float64 `json:"percent"`
}

// SetBusinessMetricSourceRequest is the body [Client.SetBusinessMetricSource] sends.
type SetBusinessMetricSourceRequest struct {
	// What fills the metric: `connection`, one of the organization's connections, or `aiUsage`, the AI
	// usage the workspace's own tools report. Required.
	Type BusinessMetricSourceType `json:"type"`
	// The connection to fill the metric from, of a provider that can fill a business metric. Required
	// with the type `connection` and refused with `aiUsage`.
	ConnectionID *string `json:"connectionId,omitempty"`
	// What to read, under the name of the source it is for: the connection's `provider`, such as
	// `metronome`, or `aiUsage`. It is stored in a normal form, with the fields left out filled in. At
	// most 4,000 characters. Required.
	Query BusinessMetricSourceQueryRequest `json:"query"`
}

// SetObjectAccessRequest is the body [Client.SetCostAlertAccess] sends.
type SetObjectAccessRequest struct {
	// Whether only those the object is shared with, the organization's Owners and its service tokens
	// can open it. A restricted folder restricts everything in it too. Required.
	IsRestricted bool `json:"isRestricted"`
	// Who the object is shared with, in place of everyone it was shared with before. Required when
	// `IsRestricted` is `true`, where the grants of a member's token include that member at
	// `canManage`. Left out or empty when it is `false`. At most 100.
	Grants *[]ObjectGrantEntry `json:"grants,omitempty"`
}

// SetTagPolicyRequest is the body [Client.SetTagPolicy] sends.
type SetTagPolicyRequest struct {
	// The policy's rules, in place of the ones it has. Cost must meet every rule that applies to it.
	// An empty list removes them all. At most 20, whose keys, allowed values and account IDs take up
	// at most 32 KiB together. Required.
	Rules []TagPolicyRuleRequest `json:"rules"`
}

// SetTeamMemberRequest is the body [Client.SetTeamMember] sends.
type SetTeamMemberRequest struct {
	// What the member may do in the team's workspaces: `viewer` or `editor`. It never goes above their
	// role in the organization. Required.
	Role TeamRole `json:"role"`
	// Whether the member manages the team: adds and removes its members and edits its settings,
	// without a say in anyone's access to workspaces. Required.
	IsTeamManager bool `json:"isTeamManager"`
}

// SetTeamWorkspaceAccessRequest is the body [Client.SetTeamWorkspaceAccess] sends.
type SetTeamWorkspaceAccessRequest struct {
	// What the team's members may do in the workspace: `noAccess`, `canView` or `canEdit`. Required.
	AccessLevel WorkspaceAccessLevel `json:"accessLevel"`
	// The dashboard of the workspace that the team's members open after signing in, unless they chose
	// their own. Left out, the team has none, but one the token may not see stays.
	DefaultDashboardID *string `json:"defaultDashboardId,omitempty"`
	// What new reports of the team's members open with in the workspace. Left out, the team has none.
	ReportDefaults *TeamReportDefaultsRequest `json:"reportDefaults,omitempty"`
}

// SignedDataProcessingAgreement is a part of [DataProcessingAgreementStatus].
type SignedDataProcessingAgreement struct {
	// The agreement's ID.
	ID string `json:"id"`
	// The version of the document that was signed.
	DocumentVersion string `json:"documentVersion"`
	// The day it was signed. As YYYY-MM-DD.
	SignedDate string `json:"signedDate"`
	// The name of the person who signed for your organization.
	SignedByName string `json:"signedByName"`
	// That person's role in your organization.
	SignedByRole string `json:"signedByRole"`
	// When Costnative recorded the agreement.
	RecordedAt time.Time `json:"recordedAt"`
	// Whether this is the agreement in force.
	IsCurrent bool `json:"isCurrent"`
	// When a later agreement replaced it. Null while it is in force.
	SupersededAt *time.Time `json:"supersededAt,omitempty"`
}

// SkippedWidget is a part of [DashboardRestored].
type SkippedWidget struct {
	// What the widget showed: `costReport`, `budget` or `savingsView`. A `text` widget is never left
	// out.
	Type WidgetType `json:"type"`
	// The widget's title. Null for a `savingsView` when the token may not read savings findings.
	Title *string `json:"title,omitempty"`
	// Why it was left out: `sourceDeleted`, the cost report, budget or savings view it showed was
	// deleted.
	Reason WidgetSkipReason `json:"reason"`
}

// SlackChannel is a part of [NotificationChannel].
type SlackChannel struct {
	// The host of the address the channel posts to. The address itself is a credential and is not
	// shown. Null for a channel added with Add to Slack, which has no address.
	URLHost *string `json:"urlHost,omitempty"`
	// The Slack workspace the channel is in. Null for a channel with an address, and when Slack did
	// not name it.
	SlackWorkspaceName *string `json:"slackWorkspaceName,omitempty"`
	// The channel in Slack, or the person a direct message goes to. Null for a channel with an
	// address, and when Slack did not name it.
	SlackChannelName *string `json:"slackChannelName,omitempty"`
}

// SlackChannelRequest is a part of [CreateNotificationChannelRequest].
type SlackChannelRequest struct {
	// The address of an incoming webhook of Slack, on `hooks.slack.com`. It is a credential, so no
	// answer shows it. Required.
	WebhookURL string `json:"webhookUrl"`
}

// SnowflakeMetricQuery is a part of [BusinessMetricSourceQuery].
type SnowflakeMetricQuery struct {
	// The table, as DATABASE.SCHEMA.TABLE.
	Table string `json:"table"`
	// The column that holds the day.
	DateColumn string `json:"dateColumn"`
	// The column that holds the value.
	ValueColumn string `json:"valueColumn"`
	// How a day's rows are put together: `sum`, `average`, `minimum`, `maximum` or `count`.
	Aggregation MetricSourceAggregation `json:"aggregation"`
	// The columns that fill the metric's label columns. Empty when none does.
	LabelColumns []string `json:"labelColumns"`
}

// SnowflakeMetricQueryRequest is a part of [BusinessMetricSourceQueryRequest].
type SnowflakeMetricQueryRequest struct {
	// The table, as DATABASE.SCHEMA.TABLE. Required.
	Table string `json:"table"`
	// The column that holds the day. Required.
	DateColumn string `json:"dateColumn"`
	// The column that holds the value. Required.
	ValueColumn string `json:"valueColumn"`
	// How a day's rows are put together: `sum`, `average`, `minimum`, `maximum` or `count`. Required.
	Aggregation MetricSourceAggregation `json:"aggregation"`
	// The columns that fill the metric's label columns. Left out, none does. At most 5.
	LabelColumns *[]string `json:"labelColumns,omitempty"`
}

// SubmitCostEstimateRequest is the body [Client.SubmitCostEstimate] sends.
type SubmitCostEstimateRequest struct {
	// The workspace to create the estimate in, whose cost it is later measured against. Empty, it is
	// the client's default workspace ([WithWorkspaceID]).
	WorkspaceID string `json:"workspaceId"`
	// The repository of the pull request, such as `acme/infra`. Goes with `PullRequest`, never with
	// `Plan`. At most 200 characters.
	Repository *string `json:"repository,omitempty"`
	// The number of the pull request the estimate is for, from 1. Goes with `Repository`.
	PullRequest *int `json:"pullRequest,omitempty"`
	// Your name for the planned change, such as `prod-2026-12-25`, when it has no pull request. Give
	// each change a name of its own: once a change is applied, another estimate under its name answers
	// 409. At most 200 characters.
	Plan *string `json:"plan,omitempty"`
	// The tool that made the estimate, such as `infracost`. At most 100 characters. Required.
	Source string `json:"source"`
	// The version of that tool. At most 100 characters.
	SourceVersion *string `json:"sourceVersion,omitempty"`
	// The commit the estimate was made at. At most 64 characters.
	Commit *string `json:"commit,omitempty"`
	// Where a person can read the change, as an `https` address. Costnative links to it and never
	// opens it. At most 2048 characters.
	URL *string `json:"url,omitempty"`
	// The currency of every monthly cost in the estimate, as an ISO 4217 code such as `EUR`. Required.
	Currency string `json:"currency"`
	// The tag that every resource of the change carries, to measure the whole change by it rather than
	// resource by resource. The resources then name no `resourceIds`.
	Tag *CostEstimateTag `json:"tag,omitempty"`
	// The resources the change creates, updates, replaces or deletes, each address once. At least 1
	// and at most 2000. Required.
	Resources []CostEstimateResourceRequest `json:"resources"`
}

// SubmitCustomCostsRequest is the body [Client.SubmitCustomCosts] sends.
type SubmitCustomCostsRequest struct {
	// The cost entries to add or correct. At most 7500. Required.
	Costs []CostEntry `json:"costs"`
	// Whether each `lineItemId` sent replaces everything that line held before, on every day. It also
	// takes the right to manage connections (`manageConnections`). Left out, it is `false`, which adds
	// and corrects lines and removes none.
	ReplaceLines *bool `json:"replaceLines,omitempty"`
}

// SyncConnectionRequest is the body [Client.SyncConnection] sends.
type SyncConnectionRequest struct {
	// Whether to collect all the history your plan reaches back to, as far as the provider still holds
	// it, instead of the next days due. Left out, it is `false`.
	IsFullSync *bool `json:"isFullSync,omitempty"`
}

// TagKey is what [Client.GetTagKey] answers.
type TagKey struct {
	// The tag key's ID.
	ID string `json:"id"`
	// The key as the providers write it, such as `Environment`.
	Key string `json:"key"`
	// The providers whose cost carries the key, such as `aws`.
	Providers []ProviderKey `json:"providers"`
	// When an import last brought cost with the key. Null when that is not known.
	LastSeenAt *time.Time `json:"lastSeenAt,omitempty"`
	// When the key was first found.
	CreatedAt time.Time `json:"createdAt"`
	// Where the key stands in the menus to filter and group by: `shown`, `preferred` when it is listed
	// first there and in this list, or `hidden` when it is left out of them.
	Visibility TagKeyVisibility `json:"visibility"`
	// Whether only those who may manage tag keys (`manageTagKeys`) can list the key and read cost by
	// it. For everyone else such a read is refused with `tag_key_restricted`.
	IsRestricted bool `json:"isRestricted"`
}

// TagPolicy is what [Client.GetTagPolicy] answers.
type TagPolicy struct {
	// The policy's rules, in the order they were written. Empty when the workspace has no policy.
	Rules []TagPolicyRule `json:"rules"`
	// The cost report that lists the cost breaking the policy by account, created with the first
	// rules. One that was deleted is created again when rules are next saved. Null when there is none
	// this token may read.
	CostReportID *string `json:"costReportId,omitempty"`
	// When the policy was last saved. Null when it never was.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
}

// TagPolicyAllowedValues is a part of [TagPolicyRule].
type TagPolicyAllowedValues struct {
	// The required tag key.
	TagKey string `json:"tagKey"`
	// The values the key takes, as the provider writes them and in the order they were written. Null
	// when the key is restricted and this token may not read its values. A policy sent back with that
	// null keeps them.
	Values []string `json:"values,omitzero"`
}

// TagPolicyAllowedValuesRequest is a part of [TagPolicyRuleRequest].
type TagPolicyAllowedValuesRequest struct {
	// One of the rule's required tag keys, written exactly as there. Required.
	TagKey string `json:"tagKey"`
	// The values the key takes, compared as the provider wrote them, so `Prod` is not `prod`. From 1
	// to 50, each named once and of at most 256 characters, and at most 500 in one policy. Null only
	// for a restricted key whose values the token may not read: it keeps the values the rule has.
	Values *[]string `json:"values,omitempty"`
}

// TagPolicyRule is a part of [TagPolicy].
type TagPolicyRule struct {
	// The provider the rule applies to, by its key such as `aws`. Null when it applies to every
	// provider.
	Provider *ProviderKey `json:"provider,omitempty"`
	// The accounts the rule applies to, by the provider's own IDs. Null when it applies to every
	// account, and never empty.
	AccountIDs []string `json:"accountIds,omitzero"`
	// The tag keys that cost must carry with a value.
	RequiredTagKeys []string `json:"requiredTagKeys"`
	// The required keys that take only certain values, in the order of `RequiredTagKeys`. Cost with
	// another value there counts as cost without the key. Empty when every key takes any value.
	AllowedTagValues []TagPolicyAllowedValues `json:"allowedTagValues"`
}

// TagPolicyRuleRequest is a part of [SetTagPolicyRequest].
type TagPolicyRuleRequest struct {
	// The provider the rule applies to, by its key such as `aws`. Left out or null, it applies to
	// every provider.
	Provider *ProviderKey `json:"provider,omitempty"`
	// The accounts the rule applies to, by the provider's own IDs, each named once and of at most 256
	// characters. Null or left out, it applies to every account. An empty list is refused. At most 50.
	AccountIDs *[]string `json:"accountIds,omitempty"`
	// The tag keys that cost must carry with a value, each named once and of at most 142 characters.
	// From 1 to 20. Required.
	RequiredTagKeys []string `json:"requiredTagKeys"`
	// The required keys that take only certain values, each named once. Cost with another value there
	// counts as cost without the key. Left out, null or empty, every required key takes any value, so
	// a request that omits it clears the values the rule had. At most 20.
	AllowedTagValues *[]TagPolicyAllowedValuesRequest `json:"allowedTagValues,omitempty"`
}

// Team is what [Client.GetTeam] answers.
type Team struct {
	// The team's ID.
	ID string `json:"id"`
	// The team's name.
	Name string `json:"name"`
	// What the team is for, in the words of whoever keeps it. Null when it has none.
	Description *string `json:"description,omitempty"`
	// Who can see the team: `organization` for every member who may view the organization's members,
	// or `members` for the team's own members and whoever manages teams.
	Visibility TeamVisibility `json:"visibility"`
	// Whether it is the organization's Everyone team, which every member belongs to and nobody can
	// rename or delete.
	IsSystemTeam bool `json:"isSystemTeam"`
	// How many members the team has. `GET /v1/teams/{teamId}/members` lists them.
	MemberCount int `json:"memberCount"`
	// The notification channels that hear of anomalies in the team's segments, beside the workspace's
	// own, for a segment that names none itself.
	AnomalyChannelIDs []string `json:"anomalyChannelIds"`
	// When the team was created.
	CreatedAt time.Time `json:"createdAt"`
	// When the team last changed, its members and workspace access left aside. Null before the first
	// change.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`

	// ETag is the version this answer holds, for [IfMatch]. Empty on one read from a list.
	ETag string `json:"-"`
}

func (v *Team) setETag(etag string) { v.ETag = etag }

// TeamMember is what [Client.GetTeamMember] answers.
type TeamMember struct {
	// The member's ID.
	UserID string `json:"userId"`
	// The member's email address. Null in the answer to a change by a token without viewUsers.
	Email *string `json:"email,omitempty"`
	// The member's first name. Null in the answer to a change by a token without viewUsers.
	FirstName *string `json:"firstName,omitempty"`
	// The member's last name. Null in the answer to a change by a token without viewUsers.
	LastName *string `json:"lastName,omitempty"`
	// What the member may do in the team's workspaces: `viewer` or `editor`. It never goes above their
	// role in the organization.
	Role TeamRole `json:"role"`
	// Whether `Role` follows the member's role in the organization and cannot be set, as in the
	// Everyone team and for a member an SSO group maps to the team.
	FollowsOrganizationRole bool `json:"followsOrganizationRole"`
	// Whether the member manages the team: adds and removes its members and edits its settings,
	// without a say in anyone's access to workspaces.
	IsTeamManager bool `json:"isTeamManager"`
	// When the member was added to the team.
	JoinedAt time.Time `json:"joinedAt"`
}

// TeamReportDefaults is a part of [TeamWorkspaceAccess].
type TeamReportDefaults struct {
	// The saved filter that new reports of the team's members open with. Members can take it off, so
	// it does not limit what they see. Null when there is none.
	SavedFilterID *string `json:"savedFilterId,omitempty"`
	// Which cost new reports of the team's members count: `billed`, `effective`, `list` or
	// `contracted`. Null when they take the workspace's.
	CostBasis *CostBasis `json:"costBasis,omitempty"`
}

// TeamReportDefaultsRequest is a part of [SetTeamWorkspaceAccessRequest].
type TeamReportDefaultsRequest struct {
	// The saved filter that new reports of the team's members open with. Members can take it off, so
	// it does not limit what they see. Left out, they open with none.
	SavedFilterID *string `json:"savedFilterId,omitempty"`
	// Which cost new reports of the team's members count: `billed`, `effective`, `list` or
	// `contracted`. Left out, they take the workspace's.
	CostBasis *CostBasis `json:"costBasis,omitempty"`
}

// TeamWorkspaceAccess is what [Client.GetTeamWorkspaceAccess] answers.
type TeamWorkspaceAccess struct {
	// The workspace the access is to.
	WorkspaceID string `json:"workspaceId"`
	// The workspace's name.
	WorkspaceName string `json:"workspaceName"`
	// What the team's members may do in the workspace: `noAccess`, `canView` or `canEdit`.
	AccessLevel WorkspaceAccessLevel `json:"accessLevel"`
	// The dashboard of the workspace that the team's members open after signing in, unless they chose
	// their own. Null when there is none, or when the token may not see it.
	DefaultDashboardID *string `json:"defaultDashboardId,omitempty"`
	// What new reports of the team's members open with in the workspace.
	ReportDefaults TeamReportDefaults `json:"reportDefaults"`
}

// TeamsChannel is a part of [NotificationChannel].
type TeamsChannel struct {
	// The host of the address the channel posts to. The address itself is a credential and is not
	// shown.
	URLHost string `json:"urlHost"`
}

// TeamsChannelRequest is a part of [CreateNotificationChannelRequest].
type TeamsChannelRequest struct {
	// The address of a Teams Workflows webhook, on a subdomain of `environment.api.powerplatform.com`.
	// It is a credential, so no answer shows it. Required.
	WebhookURL string `json:"webhookUrl"`
}

// TextWidget is a part of [DashboardWidget].
type TextWidget struct {
	// The words, which may use Markdown emphasis.
	Content string `json:"content"`
}

// TextWidgetRequest is a part of [CreateDashboardWidgetRequest].
type TextWidgetRequest struct {
	// The words, which may use Markdown emphasis. At most 10,000 characters, and at most 20,000 in all
	// text widgets of the dashboard together. Required.
	Content string `json:"content"`
}

// TraceCandidateRule is a part of [TraceCostLineRequest].
type TraceCandidateRule struct {
	// The cost the rule would claim, as CQL such as `costs.service = 'Amazon Elastic Compute Cloud'
	// AND costs.region = 'eu-central-1'` or as the cost filter document. It needs at least one
	// condition and cannot read a virtual tag, a segment, tag compliance or a connection. Required.
	Filter string `json:"filter"`
	// The segment the claimed cost would go to, one of the same workspace. Required.
	SegmentID string `json:"segmentId"`
	// The rule's place in the order. A lower one is tried first, and the older rule goes first when
	// two are equal. Left out, it is `100`. From -1000000 to 1000000.
	Priority *int `json:"priority,omitempty"`
}

// TraceCostLineRequest is the body [Client.TraceCostLine] sends.
type TraceCostLineRequest struct {
	// The workspace whose virtual tags, lookup tables and allocation rules to trace the line through.
	// Empty, it is the client's default workspace ([WithWorkspaceID]).
	WorkspaceID string `json:"workspaceId"`
	// The cost line to trace. A field left out of it counts as empty. Required.
	CostLine TracedCostLine `json:"costLine"`
	// The virtual tag whose unpublished draft, which the console saves, to trace as well. It takes the
	// right to edit virtual tags (`manageTags`). Left out, no draft is traced.
	DraftVirtualTagID *string `json:"draftVirtualTagId,omitempty"`
	// An allocation rule that is not saved, to see whether it would claim the line, which takes the
	// right to read costs (`viewCosts`). Left out, none is tested.
	CandidateRule *TraceCandidateRule `json:"candidateRule,omitempty"`
}

// TracedAllocation is a part of [CostLineTrace].
type TracedAllocation struct {
	// The allocation rule that claims the line. Null when none does.
	AllocationRuleID *string `json:"allocationRuleId,omitempty"`
	// The allocation rule's name. Null when none claims the line.
	AllocationRuleName *string `json:"allocationRuleName,omitempty"`
	// The segment the line goes to. Null when no rule claims it.
	SegmentID *string `json:"segmentId,omitempty"`
	// The name of a direct segment's owner, or of a shared segment. Null when no rule claims the line,
	// and when the shared segment has no name.
	SegmentName *string `json:"segmentName,omitempty"`
	// Whether it is a shared segment, whose cost is split across direct segments. Null when no rule
	// claims the line.
	IsSegmentShared *bool `json:"isSegmentShared,omitempty"`
	// How the line is shared when its segment splits by a business metric. Null for any other segment
	// and when no rule claims the line.
	MetricPool *TracedMetricPool `json:"metricPool,omitempty"`
}

// TracedCostLine is a part of [TraceCostLineRequest].
type TracedCostLine struct {
	// The provider's key, such as `aws`.
	Provider *ProviderKey `json:"provider,omitempty"`
	// The provider's own ID of the account the line is billed to. At most 512 characters.
	BillingAccountID *string `json:"billingAccountId,omitempty"`
	// The provider's own ID of the account the line belongs to, such as a 12-digit AWS account ID. At
	// most 512 characters.
	SubAccountID *string `json:"subAccountId,omitempty"`
	// The provider's name for the service. At most 512 characters.
	ServiceName *string `json:"serviceName,omitempty"`
	// The category of the service, such as `Compute`. At most 512 characters.
	ServiceCategory *string `json:"serviceCategory,omitempty"`
	// The provider's region, by its ID or its name. At most 512 characters.
	Region *string `json:"region,omitempty"`
	// The Azure resource group. At most 512 characters.
	ResourceGroup *string `json:"resourceGroup,omitempty"`
	// The Kubernetes cluster, as a cost filter names it. At most 512 characters.
	Cluster *string `json:"cluster,omitempty"`
	// The Kubernetes namespace. At most 512 characters.
	Namespace *string `json:"namespace,omitempty"`
	// What kind of charge it is, such as `Tax`. Left out, it is `Usage`. At most 512 characters.
	ChargeCategory *string `json:"chargeCategory,omitempty"`
	// The day the line is charged on. Left out, it is today in UTC. As YYYY-MM-DD.
	ChargeDate *string `json:"chargeDate,omitempty"`
	// The line's tags, as names and values. At most 50, each name at most 142 characters and each
	// value at most 512.
	Tags *map[string]string `json:"tags,omitempty"`
	// The unit the quantity is counted in, such as `GB-Mo`. At most 512 characters.
	UsageUnit *string `json:"usageUnit,omitempty"`
}

// TracedLookupColumn is a part of [CostLineTrace].
type TracedLookupColumn struct {
	// The lookup table's ID.
	LookupTableID string `json:"lookupTableId"`
	// The lookup table's name.
	LookupTableName string `json:"lookupTableName"`
	// The column's name.
	Column string `json:"column"`
	// The column's value for the line, as a cost report grouped by the column shows it.
	Value string `json:"value"`
	// What gave the value: the line's own tag (`tag`), an entry of the table (`entry`), a pattern of
	// the table (`pattern`) or the column's default (`default`).
	Source LookupTableValueSource `json:"source"`
	// The key of the entry that applies to the line, or the expression of the pattern that does, even
	// when the line's own tag gives the value. Null when neither applies.
	EntryKey *string `json:"entryKey,omitempty"`
	// The first day that entry or pattern is in force. Null when it has no start or none applies. As
	// YYYY-MM-DD.
	StartDate *string `json:"startDate,omitempty"`
	// The last day that entry or pattern is in force, itself included. Null when it has no end or none
	// applies. As YYYY-MM-DD.
	EndDate *string `json:"endDate,omitempty"`
}

// TracedMetricPool is a part of [TracedAllocation].
type TracedMetricPool struct {
	// The line's values of the cost fields the split matches usage by, in their order. Empty when it
	// matches by none, and when the token may not read a restricted tag key among them.
	GroupValues []string `json:"groupValues"`
	// The day whose usage gave the shares, up to 31 days before the line's own. Null when the whole
	// line stays undistributed. As YYYY-MM-DD.
	WeighedDate *string `json:"weighedDate,omitempty"`
	// Each target's share of the line, in the order of the split. Empty when the whole line stays
	// undistributed.
	Shares []TracedMetricShare `json:"shares"`
	// The percent of the line, from 0 to 100, that stays undistributed because no target takes the
	// labels of its usage. Null when the whole line stays undistributed, for which
	// `UndistributedReason` says why.
	UnmappedLabelsPercent *float64 `json:"unmappedLabelsPercent,omitempty"`
	// The percent of the line, from 0 to 100, that stays undistributed because the metric did not
	// count its usage. `0` unless the split divides only the usage the metric counted.
	UnmeasuredPercent float64 `json:"unmeasuredPercent"`
	// Why the whole line stays undistributed: it has no value for a cost field the split matches by
	// (`emptyJoinValue`), its group has no usage (`noUsage`) or is beyond those the split weighs
	// (`beyondCap`), or the metric did not count its usage (`unmeasured`). Null when the shares apply.
	UndistributedReason *TracedMetricPoolReason `json:"undistributedReason,omitempty"`
}

// TracedMetricShare is a part of [TracedMetricPool].
type TracedMetricShare struct {
	// The direct segment that receives the share.
	SegmentID string `json:"segmentId"`
	// The segment's percent of the line, from 0 to 100.
	Percent float64 `json:"percent"`
}

// TracedVirtualTag is a part of [CostLineTrace].
type TracedVirtualTag struct {
	// The virtual tag's ID.
	VirtualTagID string `json:"virtualTagId"`
	// The virtual tag's key.
	Key string `json:"key"`
	// The value the virtual tag gives the line, after its value mappings. Null when no tag key and no
	// rule gives one and the virtual tag has no default.
	Value *string `json:"value,omitempty"`
	// What gave the value: a provider tag key the virtual tag collapses (`providerTagKey`), one of its
	// rules (`rule`) or its default (`default`), which stands too when there is no value.
	Source VirtualTagValueSource `json:"source"`
	// The provider tag key that gave the value. Null unless `Source` is `providerTagKey`.
	TagKey *string `json:"tagKey,omitempty"`
	// The rule that gave the value, counted from 0 in the virtual tag's order. Null unless `Source` is
	// `rule`.
	RuleIndex *int `json:"ruleIndex,omitempty"`
	// Whether one of the virtual tag's value mappings changed the value.
	IsValueMapped bool `json:"isValueMapped"`
}

// TranslateCostFilterRequest is the body [Client.TranslateCostFilter] sends.
type TranslateCostFilterRequest struct {
	// The filter as its JSON document or as CQL text. Omitted means no filter.
	Filter *string `json:"filter,omitempty"`
}

// TsugaMetricQuery is a part of [BusinessMetricSourceQuery].
type TsugaMetricQuery struct {
	// What is read: `metrics`, `logs` or `traces`.
	Signal TsugaMetricSignal `json:"signal"`
	// How a day is put together: `count`, `uniqueCount`, `sum`, `average`, `min`, `max` or
	// `percentile`.
	Aggregate TsugaMetricAggregate `json:"aggregate"`
	// The metric or the field that is read. Null when none is.
	Field *string `json:"field,omitempty"`
	// The percentile. Null for any aggregate but `percentile`.
	Percentile *int `json:"percentile,omitempty"`
	// How a metric's points are put together over time. Null when it is not set.
	TimeAggregate *TsugaMetricTimeAggregate `json:"timeAggregate,omitempty"`
	// What the points must match, in Tsuga's syntax. Empty when nothing is filtered.
	Filter string `json:"filter"`
	// The field the value is split by. Empty when there is one value a day. At most 1.
	GroupBy []string `json:"groupBy"`
	// The label the groups fill. Null without a `GroupBy`.
	Label *string `json:"label,omitempty"`
}

// TsugaMetricQueryRequest is a part of [BusinessMetricSourceQueryRequest].
type TsugaMetricQueryRequest struct {
	// What is read: `metrics`, `logs` or `traces`. Required.
	Signal TsugaMetricSignal `json:"signal"`
	// How a day is put together: `count`, `uniqueCount`, `sum`, `average`, `min`, `max` or
	// `percentile`. Required.
	Aggregate TsugaMetricAggregate `json:"aggregate"`
	// The metric or the field that is read. Required, but refused for a `count` of logs or traces.
	Field *string `json:"field,omitempty"`
	// The percentile: `50`, `95` or `99`. Required for the aggregate `percentile`, refused for any
	// other.
	Percentile *int `json:"percentile,omitempty"`
	// How a metric's points are put together over time: `avg`, `sum`, `min`, `max` or `last`. Only
	// with the signal `metrics`.
	TimeAggregate *TsugaMetricTimeAggregate `json:"timeAggregate,omitempty"`
	// What the points must match, in Tsuga's syntax. Left out, nothing is filtered.
	Filter *string `json:"filter,omitempty"`
	// The field the value is split by. Left out, there is one value a day. At most 1.
	GroupBy *[]string `json:"groupBy,omitempty"`
	// The label the groups fill, only beside a `GroupBy`. Left out, it is the field's name.
	Label *string `json:"label,omitempty"`
}

// UnitCostLabelCondition is a part of [CostAlertUnitCost].
type UnitCostLabelCondition struct {
	// The label's key, one of the business metric's own.
	Key string `json:"key"`
	// The label values that count, any one of them.
	Values []string `json:"values"`
}

// UnitCostLabelConditionRequest is a part of [CostAlertUnitCostRequest].
type UnitCostLabelConditionRequest struct {
	// The label's key, one of the business metric's own in any case, each listed once. Spaces around
	// it are dropped. At most 100 characters. Required.
	Key string `json:"key"`
	// The label values that count, any one of them, each listed once. From 1 to 100, each at most 100
	// characters. Spaces around a value are dropped. Required.
	Values []string `json:"values"`
}

// UnitQuantity is a part of [ReportSummary].
type UnitQuantity struct {
	// The unit the quantity is counted in, such as `GB-Mo`.
	Unit string `json:"unit"`
	// The quantity used over the window.
	Quantity float64 `json:"quantity"`
}

// UnreadCommitmentConnection is a part of [CommitmentPageMeta].
type UnreadCommitmentConnection struct {
	// The connection's ID.
	ConnectionID string `json:"connectionId"`
	// The connection's name.
	ConnectionName string `json:"connectionName"`
	// The provider's key, such as `azure`.
	Provider ProviderKey `json:"provider"`
	// What the provider refused and what to grant, in words for a person to read. Null when the check
	// recorded none.
	Detail *string `json:"detail,omitempty"`
}

// UpdateAllocationRuleRequest is the body [Client.UpdateAllocationRule] sends.
type UpdateAllocationRuleRequest struct {
	// The allocation rule's name. Spaces around it are removed. Left out, it stays as it is. At most
	// 200 characters.
	Name *string `json:"name,omitempty"`
	// The rule's place in the order. A lower one is tried first, and the older rule goes first when
	// two are equal. Left out, it stays as it is. From -1000000 to 1000000.
	Priority *int `json:"priority,omitempty"`
	// The cost the rule claims, as CQL such as `costs.service = 'Amazon Elastic Compute Cloud' AND
	// costs.region = 'eu-central-1'` or as the cost filter document. It needs at least one condition
	// and cannot read a virtual tag, a segment, tag compliance or a connection. The workspace's
	// enabled rules read at most 8 lookup table columns between them, and a change past that is
	// refused. Left out, it stays as it is.
	Filter *string `json:"filter,omitempty"`
	// The segment the claimed cost goes to, one of the same workspace. Left out, it stays as it is.
	SegmentID *string `json:"segmentId,omitempty"`
	// Whether the rule claims cost. While it is off, the rule keeps its place in the order. Left out,
	// it stays as it is.
	IsEnabled *bool `json:"isEnabled,omitempty"`
}

// UpdateAnomalyRequest is the body [Client.UpdateAnomaly] sends.
type UpdateAnomalyRequest struct {
	// Where the anomaly stands: `open`, `acknowledged`, `archived` or `ignored`, from any other of
	// them. Once it is set, Costnative no longer archives the anomaly by itself. Left out, it stays as
	// it is.
	Status *AnomalyStatus `json:"status,omitempty"`
	// Why the anomaly is ignored, in your own words. Required with the status `ignored` and refused
	// without it. Spaces around it are dropped, and it cannot be blank. At most 500 characters.
	IgnoreReason Nullable[string] `json:"ignoreReason,omitzero"`
}

// UpdateBudgetRequest is the body [Client.UpdateBudget] sends.
type UpdateBudgetRequest struct {
	// The budget's name. Left out, it stays as it is. From 1 to 200 characters, without `<script`.
	Name *string `json:"name,omitempty"`
	// One amount for every period. Give this or `Periods`, or both when every period has this amount.
	// Null is taken only when the periods have different amounts, and changes nothing. Left out, the
	// amounts stay as they are. More than 0, below 10^16 and with at most two decimals.
	Amount Nullable[Decimal] `json:"amount,omitzero"`
	// An amount for each period, in place of the current ones, in order from the first and without a
	// gap. The start date and the length of a period cannot change. Left out, they stay as they are.
	// At most 1000, and none may start after 2100-12-31.
	Periods *[]BudgetPeriodRequest `json:"periods,omitempty"`
	// The segment whose cost the budget counts from now on, in place of what it counts now. Null makes
	// a budget on a segment count all of the workspace's cost. Left out, that stays as it is. Refused
	// beside a `CostReportID`.
	SegmentID Nullable[string] `json:"segmentId,omitzero"`
	// The cost report whose cost the budget counts from now on, in place of what it counts now. A cost
	// report can have one cost budget and one usage budget. Null makes a budget on a cost report count
	// all of the workspace's cost, which a usage budget refuses. Left out, that stays as it is.
	CostReportID Nullable[string] `json:"costReportId,omitzero"`
	// The unit a usage budget counts from now on. The amounts stay as they are. Left out, it stays as
	// it is. Refused for a cost budget, whose null is taken. From 1 to 64 characters.
	UsageUnit Nullable[string] `json:"usageUnit,omitzero"`
	// Which cost the budget counts from now on: `billed`, `effective`, `list` or `contracted`. Left
	// out, it stays as it is. Refused for a budget on a cost report and for a usage budget, whose null
	// is taken.
	CostBasis Nullable[CostBasis] `json:"costBasis,omitzero"`
	// The alert thresholds, in place of the current ones. One that stays keeps its channels unless it
	// names others, and alerts again in this period only when the change puts the spend back under it.
	// Left out, they stay as they are.
	Alerts *[]BudgetAlertRequest `json:"alerts,omitempty"`
	// The dimension the budget's lines divide its cost by. Another dimension than the current one
	// removes the lines unless `Lines` gives new ones. Null removes the split and every line. It is
	// replaced whole, since its fields depend on each other, so send all of it. Left out, it stays as
	// it is.
	SplitBy Nullable[ReportGroupingRequest] `json:"splitBy,omitzero"`
	// The budget's lines, in place of the current ones. A line with the same value alerts again in
	// this period only when the change puts its spend back under a threshold. An empty list removes
	// them all and keeps the split. Left out, they stay as they are. At most 50, and at most 6000
	// amounts in all, which is the number of lines times the number of periods.
	Lines *[]BudgetLineRequest `json:"lines,omitempty"`
	// Whether the last period's amount goes on for the periods after it. With `false` the budget ends
	// with its last period. Left out, it stays as it is.
	IsOpenEnded *bool `json:"isOpenEnded,omitempty"`
	// Whether the notification channels of the budget's alerts and lines get a summary of where it
	// stands every Monday from 08:00 in the workspace's time zone. Left out, it stays as it is.
	SendWeeklySummary *bool `json:"sendWeeklySummary,omitempty"`
	// A note for the message a crossed threshold sends, on one line. Spaces around it are removed.
	// Null removes it. Left out, it stays as it is. At most 300 characters.
	MessageNote Nullable[string] `json:"messageNote,omitzero"`
	// The member the message of a crossed threshold names, and mentions in Slack when they linked
	// their account. They have to be able to see the workspace. Null names nobody. Left out, it stays
	// as it is.
	NotifyUserID Nullable[string] `json:"notifyUserId,omitzero"`
}

// UpdateBudgetWidgetRequest is a part of [UpdateDashboardWidgetRequest].
type UpdateBudgetWidgetRequest struct {
	// How the widget is drawn: `kpi`, or `table` with a row for each line of a budget that has lines.
	// `chart` and `changes` are refused. Left out, it stays as it is.
	Display *WidgetDisplay `json:"display,omitempty"`
}

// UpdateBusinessMetricRequest is the body [Client.UpdateBusinessMetric] sends.
type UpdateBusinessMetricRequest struct {
	// The business metric's name. Spaces around it are removed. Left out, it stays as it is. From 1 to
	// 200 characters.
	Name *string `json:"name,omitempty"`
	// What the metric counts, in the singular, such as `customer`. It cannot change while a shared
	// segment splits its cost by the metric. Spaces around it are removed. Left out, it stays as it
	// is. From 1 to 50 characters.
	Unit *string `json:"unit,omitempty"`
	// How days add up to a longer period in a cost report: `sum`, `average`, `maximum`, `minimum` or
	// `last`. Left out, it stays as it is.
	RollUp *MetricRollUp `json:"rollUp,omitempty"`
	// What a day without a value counts as: `none`, `zero`, or `carryForward` for the last value of
	// the 92 days before, which `sum` refuses. Left out, it stays as it is.
	GapFill *MetricGapFill `json:"gapFill,omitempty"`
}

// UpdateCalculationRequest is the body [Client.UpdateCalculation] sends.
type UpdateCalculationRequest struct {
	// The calculation's name, unique in the workspace whatever its casing. Spaces around it are
	// removed. Left out, it stays as it is. At most 200 characters.
	Name *string `json:"name,omitempty"`
	// What the calculation is for, in the words of whoever keeps it. Spaces around it are removed.
	// Null or a blank one removes it. Left out, it stays as it is. At most 500 characters.
	Description Nullable[string] `json:"description,omitzero"`
	// The inputs of the formula, in place of the current ones. The formula has to name every input and
	// no other. They are answered in the order of their letters. Left out, they stay as they are. At
	// most 4.
	Inputs *[]CalculationInputRequest `json:"inputs,omitempty"`
	// The formula, such as `A / (A + B)`. It has to name every input and no other. Left out, it stays
	// as it is. At most 200 characters.
	Formula *string `json:"formula,omitempty"`
	// How the figure is shown: as a `number` or as a `percent`, whose formula gives a part of 1 and
	// whose figure is 75 for a result of 0.75. Left out, it stays as it is.
	Display *CalculationDisplay `json:"display,omitempty"`
	// How many units the figure is for: 1, 100, 1000, 1000000 or 1000000000. A `percent` takes only 1.
	// Left out, it stays as it is.
	Scale *int `json:"scale,omitempty"`
}

// UpdateConnectionRequest is the body [Client.UpdateConnection] sends.
type UpdateConnectionRequest struct {
	// The connection's name. A new name keeps its ID and its cost. Spaces around it are removed. Left
	// out, it stays as it is. At most 255 characters.
	Name *string `json:"name,omitempty"`
	// What the connection is for, in the words of whoever keeps it. Null removes it. Left out, it
	// stays as it is. At most 1000 characters.
	Description Nullable[string] `json:"description,omitzero"`
	// The provider's own ID of the account, such as an Azure tenant ID. Where the credentials prove
	// the account, only the one they prove is accepted. Metronome names no account and takes none.
	// Null removes that of a custom provider, changes nothing where none is known, and is refused
	// where the credentials proved one. Left out, it stays as it is. At most 255 characters.
	AccountID Nullable[string] `json:"accountId,omitzero"`
	// How the connection signs in: `federated`, where your account trusts Costnative and no secret is
	// stored, or `providerDefault`, the provider's own way. A change needs the `Credentials` of the
	// new way in the same request. Left out, it stays as it is.
	AuthenticationMethod *ConnectionAuthenticationMethod `json:"authenticationMethod,omitempty"`
	// What Costnative signs in to the provider with, in place of all it signs in with now. They take
	// the names a create takes for the connection's `AuthenticationMethod`, and any other is refused
	// with 400. They are saved once the provider accepts them, and no answer ever shows them. A custom
	// provider takes none. Left out, they stay as they are.
	Credentials *map[string]string `json:"credentials,omitempty"`
	// What the connection reads and how, in place of all its settings, so send them whole. Null or an
	// empty object removes them all. Left out, they stay as they are. An AWS connection that keeps its
	// `export_bucket` also keeps an `export_prefix` and `export_name` you do not send, and one that
	// names another bucket stores their defaults.
	Settings Nullable[map[string]string] `json:"settings,omitzero"`
	// What the uploads of a custom provider hold and how they are read, in place of all of it, so send
	// it whole. Null returns it to FOCUS CSV files. Left out, it stays as it is. Every other provider
	// takes only null.
	CustomProvider Nullable[CustomProviderSetupRequest] `json:"customProvider,omitzero"`
	// How often the connection is collected on its own, in minutes. Some providers allow no less than
	// several hours. Left out, it stays as it is. From 60 to 10080.
	SyncIntervalMinutes *int `json:"syncIntervalMinutes,omitempty"`
	// Whether Costnative collects the connection on its own. Off, it is collected only on request.
	// Left out, it stays as it is.
	IsAutomaticSyncEnabled *bool `json:"isAutomaticSyncEnabled,omitempty"`
	// Whether to also keep the connection's cost by the UTC hour, for the past 62 days. Turned on,
	// those days are filled from the data already collected. For AWS and Google Cloud only. Left out,
	// it stays as it is.
	CollectHourly *bool `json:"collectHourly,omitempty"`
	// Whether totals and tracked spend leave the connection's cost out unless a read names it, because
	// another connection already brings the same bill. For LiteLLM only. Left out, it stays as it is.
	RepeatsConnectedBill *bool `json:"repeatsConnectedBill,omitempty"`
}

// UpdateCostAdjustmentRequest is the body [Client.UpdateCostAdjustment] sends.
type UpdateCostAdjustmentRequest struct {
	// The cost adjustment's name, by which a cost report names it. Spaces around it are dropped, and
	// it cannot be blank. Left out, it stays as it is. At most 100 characters.
	Name *string `json:"name,omitempty"`
	// What is added to effective cost, in percent of it, such as `-10` for ten percent less. It has at
	// most two decimals and is not 0. Left out, it stays as it is. From -90 to 100.
	Percent *float64 `json:"percent,omitempty"`
	// The first day whose charges are adjusted. Left out, it stays as it is. From 2000-01-01 to
	// 2099-12-31. As YYYY-MM-DD.
	StartDate *string `json:"startDate,omitempty"`
	// The last day whose charges are adjusted, itself included. Null removes it, so the cost
	// adjustment has no end. Left out, it stays as it is. From the start date to 2099-12-31. As
	// YYYY-MM-DD.
	EndDate Nullable[string] `json:"endDate,omitzero"`
	// The provider whose connections are all adjusted, those added later too, in place of the one in
	// `ConnectionID`. Null is taken only beside a `ConnectionID`. Left out, it stays as it is.
	Provider Nullable[ProviderKey] `json:"provider,omitzero"`
	// The one connection that is adjusted, in place of every one of a `Provider`. Null is taken only
	// beside a `Provider`. Left out, it stays as it is.
	ConnectionID Nullable[string] `json:"connectionId,omitzero"`
	// Replaces the only services that are adjusted, by the provider's name for them. Null adjusts
	// every one. Left out, they stay as they are. From 1 to 50, each named once, none blank and each
	// at most 512 characters.
	ServiceNames Nullable[[]string] `json:"serviceNames,omitzero"`
	// Replaces the only accounts that are adjusted, by the provider's own ID of them. Null adjusts
	// every one. Left out, they stay as they are. From 1 to 50, each named once, none blank and each
	// at most 512 characters.
	AccountIDs Nullable[[]string] `json:"accountIds,omitzero"`
	// The cost adjustment's place in the order. A lower one is tried first, and a charge takes the
	// first one that covers it and no other. Of two that are equal, the one given it last goes first.
	// Gaps are allowed, and the others keep theirs. Left out, it stays as it is. From 1 to 1000000.
	Priority *int `json:"priority,omitempty"`
}

// UpdateCostAlertConditionRequest is a part of [UpdateCostAlertRequest].
type UpdateCostAlertConditionRequest struct {
	// How many days the window covers, up to the last one checked. Give this or `PeriodToDate`, not
	// both. Null beside `PeriodToDate`. Left out, it stays as it is. From 1 to 90.
	RollingDays Nullable[int] `json:"rollingDays,omitzero"`
	// The period whose days so far are the window: `week`, `month` or `quarter`. Give this or
	// `RollingDays`, not both. Null beside `RollingDays`. Left out, it stays as it is.
	PeriodToDate Nullable[CostAlertToDate] `json:"periodToDate,omitzero"`
	// The days of the week that count, such as `saturday` and `sunday`. They need a condition on cost
	// and `RollingDays` of at least 7. Null counts every day, and naming all seven is refused. Left
	// out, they stay as they are. From 1 to 6.
	DaysOfWeek Nullable[[]DayOfWeek] `json:"daysOfWeek,omitzero"`
	// What the figure is compared with: `none` to hold it against the threshold as it is, `shiftDays`
	// for the same number of days earlier and `sameDayLastMonth` for as many days up to the same day
	// of the month before, which both need `RollingDays`, `previousPeriod` for the same days of the
	// period before, which needs `PeriodToDate`, or `filter` for the cost of a second filter. Left
	// out, it stays as it is.
	ComparisonMode *CostAlertComparisonMode `json:"comparisonMode,omitempty"`
	// How many days earlier the window compared with lies. Required with `shiftDays`, refused
	// otherwise. Null removes it. Left out, it stays as it is. From 1 to 365.
	ShiftDays Nullable[int] `json:"shiftDays,omitzero"`
	// The second filter, as CQL or as the cost filter document. It has to differ from the alert's own.
	// Required with `filter`, refused otherwise. Null removes it. Left out, it stays as it is.
	ComparisonFilter Nullable[string] `json:"comparisonFilter,omitzero"`
	// Which way the figure has to move: it `increases`, `decreases` or `both`. With `ComparisonMode`
	// `none`, `increases` means at or above the threshold, `decreases` means below it, and `both` is
	// refused. Left out, it stays as it is.
	Direction *ChangeDirection `json:"direction,omitempty"`
	// What is measured: `cost`, `unitCost` or `grossMargin`, which need the alert's `unitCost`,
	// `commitmentCoverage`, which takes only `ComparisonMode` `none`, or `usage`, a quantity of
	// `UsageUnit`. Left out, it stays as it is.
	Measure *CostAlertMeasure `json:"measure,omitempty"`
	// The unit a condition on `usage` counts from now on. Another measure forgets it, whose null is
	// taken. Left out, it stays as it is. From 1 to 50 characters.
	UsageUnit Nullable[string] `json:"usageUnit,omitzero"`
}

// UpdateCostAlertRequest is the body [Client.UpdateCostAlert] sends.
type UpdateCostAlertRequest struct {
	// The cost alert's name. Left out, it stays as it is. At most 255 characters.
	Name *string `json:"name,omitempty"`
	// What the alert watches: `cost`, the figure `Condition` describes, `tagCoverage`, the workspace's
	// tag coverage falling under a percent, or `anomaly`, a day out of a value's usual pattern. A new
	// kind needs `Threshold` with it and drops the settings only the old one takes. Left out, it stays
	// as it is.
	Type *CostAlertType `json:"type,omitempty"`
	// The figure that sets the alert off, as exactly one of `amount`, `percent` and
	// `percentagePoints`, in place of the current one. Which one the alert takes follows from `Type`
	// and `Condition`. Any other is refused. Left out, it stays as it is.
	Threshold *CostAlertThresholdRequest `json:"threshold,omitempty"`
	// The smallest change worth an alert, in the alert's currency, in `usageUnit` for a condition on
	// `usage`, or in percentage points for one on `grossMargin`. Only a condition that compares and
	// has a threshold in percent takes one. Above 0, below 10^20 and with at most 8 decimal places.
	// Null removes it. Left out, it stays as it is.
	MinAmount Nullable[Decimal] `json:"minAmount,omitzero"`
	// The connections whose cost counts, in place of the current ones. Null counts all of the
	// workspace's. Left out, they stay as they are. From 1 to 100.
	ConnectionIDs Nullable[[]string] `json:"connectionIds,omitzero"`
	// Which cost counts, as CQL such as `costs.provider = 'aws'` or as the cost filter document. Null
	// removes it. Left out, it stays as it is.
	Filter Nullable[string] `json:"filter,omitzero"`
	// The notification channels it is sent to, in place of the current ones. An empty list removes
	// them all. Left out, they stay as they are. At most 20.
	ChannelIDs *[]string `json:"channelIds,omitempty"`
	// How many minutes lie between two checks of the alert. Left out, it stays as it is. From 15 to
	// 1440.
	EvaluationIntervalMinutes *int `json:"evaluationIntervalMinutes,omitempty"`
	// What a `cost` alert measures and when it is set off. Only the fields it names change. Refused
	// for every other kind, which has null. Left out, it stays as it is.
	Condition Nullable[UpdateCostAlertConditionRequest] `json:"condition,omitzero"`
	// The dimension whose values are checked one by one, each setting the alert off on its own.
	// Required for `anomaly`, and otherwise only for a condition on cost without `daysOfWeek` or a
	// second filter. An empty list checks one figure, which `anomaly` refuses. Left out, it stays as
	// it is. At most 1.
	GroupBy *[]ReportGroupingRequest `json:"groupBy,omitempty"`
	// How urgent the alert is: `info`, `warning` or `critical`. Its messages and webhooks say so. Left
	// out, it stays as it is.
	Severity *CostAlertSeverity `json:"severity,omitempty"`
	// What the cost is divided by. Only the fields it names change. Required for a condition on
	// `unitCost` or `grossMargin`, refused for every other alert, which has null. Left out, it stays
	// as it is.
	UnitCost Nullable[UpdateCostAlertUnitCostRequest] `json:"unitCost,omitzero"`
	// Whether yesterday and today are checked too, while their cost is still arriving, so a rise is
	// told sooner. Only the cost that has arrived counts. Taken by `anomaly` and by a condition on
	// `cost` whose direction is `increases` and that has no second filter. Left out, it stays as it
	// is.
	IncludeUnsettledDays *bool `json:"includeUnsettledDays,omitempty"`
	// Whether the notification channels are also told when it is over, at most once a day for the
	// alert or for each value of its grouping. Left out, it stays as it is.
	NotifyOnRecovery *bool `json:"notifyOnRecovery,omitempty"`
	// On how many days in a row the threshold has to be crossed before it sets the alert off. An
	// `anomaly` alert takes only `1`. Left out, it stays as it is. From 1 to 6.
	ConsecutiveDays *int `json:"consecutiveDays,omitempty"`
	// The smallest cost worth an alert, in the alert's currency. The larger of the two costs compared
	// has to reach it, for each value of the grouping on its own. Only a condition on `cost` that
	// compares and has a threshold in percent takes one. Above 0, below 10^20 and with at most 8
	// decimal places. Null removes it. Left out, it stays as it is.
	MinSpend Nullable[Decimal] `json:"minSpend,omitzero"`
	// After how many days without cost a value counts as new again, so that an `anomaly` alert tells
	// of it. Every other kind refuses it. Null tells of none. Left out, it stays as it is. From 7 to
	// 90.
	NewValueDays Nullable[int] `json:"newValueDays,omitzero"`
	// Which cost the alert measures: `billed`, `effective`, `list` or `contracted`. Refused for
	// `tagCoverage`, `anomaly` and a condition on `commitmentCoverage` or `usage`, which have null.
	// Null measures `effective` again. Left out, it stays as it is.
	CostBasis Nullable[CostBasis] `json:"costBasis,omitzero"`
	// The breakdowns the message adds after its figures, in order: `topGroups` for the largest groups,
	// and `changes` for what changed most, which only an alert that compares two windows takes. An
	// empty list removes them. Left out, they stay as they are. At most 3.
	Blocks *[]CostAlertMessageBlockRequest `json:"blocks,omitempty"`
	// The saved filter the cost is read through, on top of the alert's own filter. A later change to
	// the saved filter changes what the alert measures. Null removes it. Left out, it stays as it is.
	SavedFilterID Nullable[string] `json:"savedFilterId,omitzero"`
	// A note for the message the alert sends, on one line. Everyone who reads the channel sees it.
	// Spaces around it are dropped, and an empty one is refused. Null removes it. Left out, it stays
	// as it is. At most 300 characters.
	MessageNote Nullable[string] `json:"messageNote,omitzero"`
	// The member the message names, and mentions in Slack when they linked their account. They have to
	// be able to see the workspace. Null names nobody. Left out, it stays as it is.
	NotifyUserID Nullable[string] `json:"notifyUserId,omitzero"`
	// Whether the alert is on. `false` pauses it, so it is not checked until it is resumed or
	// `ResumesAt` passes. Without `ResumesAt` it also removes the end an earlier pause had. `true`
	// resumes a paused alert and leaves any other as it is. Left out, it stays as it is.
	IsEnabled *bool `json:"isEnabled,omitempty"`
	// When the pause ends, after now and at most 7 days ahead. The first check after it resumes the
	// alert. Refused unless the alert is paused already or by `IsEnabled` in the same request. Null
	// keeps a paused alert paused until it is resumed. Left out, it stays as it is.
	ResumesAt Nullable[time.Time] `json:"resumesAt,omitzero"`
	// Whether the alert is archived. An archived alert keeps its firings, is never checked, and a list
	// leaves it out unless asked for. `false` brings it back and resumes it, unless `IsEnabled` is
	// `false` as well. Left out, it stays as it is.
	IsArchived *bool `json:"isArchived,omitempty"`
}

// UpdateCostAlertUnitCostRequest is a part of [UpdateCostAlertRequest].
type UpdateCostAlertUnitCostRequest struct {
	// The business metric. For `unitCost` the cost is divided by it, for `grossMargin` it is the
	// revenue. Left out, it stays as it is.
	BusinessMetricID *string `json:"businessMetricId,omitempty"`
	// Which of the business metric's values count: those whose label is one of the values listed for
	// every key. Spaces around keys and values are dropped. Null counts them all. Left out, it stays
	// as it is. From 1 to 5 keys.
	LabelFilter Nullable[[]UnitCostLabelConditionRequest] `json:"labelFilter,omitzero"`
	// How many units the cost is for: 1, 100, 1000, 1000000 or 1000000000. Left out, it stays as it
	// is.
	Scale *int `json:"scale,omitempty"`
}

// UpdateCostReportRequest is the body [Client.UpdateCostReport] sends.
type UpdateCostReportRequest struct {
	// The cost report's name. Left out, it stays as it is. From 1 to 200 characters.
	Name *string `json:"name,omitempty"`
	// The folder to keep the cost report in. Null takes it out of its folder. Left out, it stays as it
	// is.
	FolderID Nullable[string] `json:"folderId,omitzero"`
	// Which cost counts, as CQL such as `costs.provider = 'aws'` or as the cost filter document. Null
	// removes it. Left out, it stays as it is.
	Filter Nullable[string] `json:"filter,omitzero"`
	// The dimensions the cost is split by, in order. An empty list shows one total. Left out, they
	// stay as they are. At most 4.
	GroupBy *[]ReportGroupingRequest `json:"groupBy,omitempty"`
	// The window as a named range, such as `last30Days`, or `custom` for the days of `StartDate` and
	// `EndDate`. A named range removes those days. Left out, it stays as it is.
	DateRange *DateRange `json:"dateRange,omitempty"`
	// The first day of a custom window. A day is refused while the window is a named range, and null
	// while it is `custom`. Left out, it stays as it is. As YYYY-MM-DD.
	StartDate Nullable[string] `json:"startDate,omitzero"`
	// The last day of a custom window, itself included. A day is refused while the window is a named
	// range, and null while it is `custom`. Not before `StartDate`, and at most 2100-12-31. Left out,
	// it stays as it is. As YYYY-MM-DD.
	EndDate Nullable[string] `json:"endDate,omitzero"`
	// How the report is drawn, such as `line`, `stackedBar` or `table`. `waterfall` needs a
	// comparison. Left out, it stays as it is.
	ChartType *ChartType `json:"chartType,omitempty"`
	// Whether the chart runs along time (`date`) or draws one bar per group (`group`). `group` needs a
	// `bar` or `stackedBar` chart, a grouping and any bin but `cumulative`. Left out, it stays as it
	// is, or becomes `date` where the changed report cannot draw `group`.
	ChartAxis *ChartAxis `json:"chartAxis,omitempty"`
	// What the chart draws: `amount`, or `percentOfTotal` for each group's share of its bin's total. A
	// chart that cannot draw shares draws amounts. Left out, it stays as it is.
	ChartValues *ChartValues `json:"chartValues,omitempty"`
	// How the cost is split over time, such as `day` or `month`. `hour` needs a window of at most 31
	// days within the last 62, and so does the window compared with, and it turns off a forecast the
	// request does not name. Left out, it stays as it is, or `cumulative` becomes `day` where a count,
	// a unit cost, the group axis or a drawn calculation rules out a running total. A formula, a
	// shifted series or a budget series needs a bin other than `cumulative`.
	Granularity *Granularity `json:"granularity,omitempty"`
	// The settings to change. One left out stays as it is.
	Settings *UpdateCostReportSettingsRequest `json:"settings,omitempty"`
	// The saved filter the report is read through, on top of its own filter and its folders'. A later
	// change to the saved filter changes the report too. Null removes it. Left out, it stays as it is.
	SavedFilterID Nullable[string] `json:"savedFilterId,omitzero"`
	// The workspace's calculations the report shows over its own cost, in the order of its headline
	// figures. Each is listed once. At most one is drawn on the chart, and none beside a unit cost, a
	// formula or a series on the right axis, or in a `cumulative` bin. The right axis takes every
	// series but a budget or a `cost` series that measures `cost`, both beside a report that measures
	// `cost`. An empty list removes them all. Left out, they stay as they are. At most 5.
	Calculations *[]CostReportCalculationRequest `json:"calculations,omitempty"`
}

// UpdateCostReportSettingsRequest is a part of [UpdateCostReportRequest].
type UpdateCostReportSettingsRequest struct {
	// Whether the report counts credits, such as promotional credits. Left out, it stays as it is.
	IncludeCredits *bool `json:"includeCredits,omitempty"`
	// Whether the report counts refunds and corrections. Left out, it stays as it is.
	IncludeRefunds *bool `json:"includeRefunds,omitempty"`
	// Whether the report counts tax. Left out, it stays as it is.
	IncludeTax *bool `json:"includeTax,omitempty"`
	// Which cost the report counts: `billed`, `effective`, `list` or `contracted`. `list` and
	// `contracted` count only cost whose source states them, and the report data's
	// `providersWithoutCostBasis` names the rest. Left out, it stays as it is.
	CostBasis *CostBasis `json:"costBasis,omitempty"`
	// Whether the report shows a forecast for the days to come. `false` also turns off
	// `ForecastByGroup`. Left out, it stays as it is.
	ShowForecast *bool `json:"showForecast,omitempty"`
	// What the report measures: `cost`, `usage` (the quantity used, each unit on its own),
	// `normalizedUsage` (AWS EC2 and RDS instance hours weighted by instance size) or `count`
	// (resources, or the distinct values of `CountOf`). `count` has no `cumulative` bin. Left out, it
	// stays as it is.
	Measure *CostMeasure `json:"measure,omitempty"`
	// The dimension whose distinct values a `count` counts in each group, such as `subAccount` for
	// accounts per team. Any dimension but `segment` and `resourceId`, and only with `count`. Null
	// counts resources. Left out, it stays as it is.
	CountOf Nullable[ReportGroupingRequest] `json:"countOf,omitzero"`
	// The business metric the report shows beside its cost, and how. In any bin but `cumulative`, in
	// an `hour` bin only with a metric that has hourly values, and not beside a formula. A field left
	// out stays as it is. Null removes it.
	UnitCost Nullable[UpdateCostReportUnitCostRequest] `json:"unitCost,omitzero"`
	// The other window the report is shown beside. It is replaced whole, since its days belong to its
	// mode. Left out, it stays as it is.
	Comparison *CostReportComparisonRequest `json:"comparison,omitempty"`
	// Whether the report shows, beside the billed cost, an estimate for the days a connection billed
	// by the month has not billed yet. The API's report data holds the estimates only when asked with
	// `includeEstimates=true`. Left out, it stays as it is.
	ShowEstimates *bool `json:"showEstimates,omitempty"`
	// Whether the report marks where its total moved to a new level and stayed there. `false` also
	// turns off `ChangePointsIgnoreWeekends`. Left out, it stays as it is.
	ShowChangePoints *bool `json:"showChangePoints,omitempty"`
	// Whether the change points of a daily report leave out Saturdays and Sundays. Needs
	// `ShowChangePoints`. Left out, it stays as it is.
	ChangePointsIgnoreWeekends *bool `json:"changePointsIgnoreWeekends,omitempty"`
	// Further series beside the report's own, for `Formula` to name. The report's own is `A`. An empty
	// list removes them all. Left out, they stay as they are. At most 5.
	Series *[]CostReportSeriesRequest `json:"series,omitempty"`
	// What the report charts over its series, such as `(A + B) / C`: the letters `A` to `F`, numbers,
	// `+ - * /` and parentheses. Series that are added or subtracted have the same unit. Not in a
	// `cumulative` bin or beside a unit cost metric. Spaces around it are dropped, and a blank one is
	// refused. Null removes it. Left out, it stays as it is. At most 200 characters.
	Formula Nullable[string] `json:"formula,omitzero"`
	// Whether a `line` chart also forecasts each group it draws, from that group's own history. Needs
	// `ShowForecast`. Left out, it stays as it is.
	ForecastByGroup *bool `json:"forecastByGroup,omitempty"`
	// How a report grouped by `segment` shows shared cost: `split` divides each shared segment's cost
	// between the other segments by its own method, and `shownOnItsOwn` leaves it as unallocated cost.
	// `split` is refused without the `segment` grouping. Taking `segment` off the report's grouping
	// sets it to `shownOnItsOwn`. Left out, it stays as it is, and a report this change groups by
	// `segment` takes the workspace's default.
	SharedCostDisplay *SharedCostDisplay `json:"sharedCostDisplay,omitempty"`
}

// UpdateCostReportUnitCostRequest is a part of [UpdateCostReportSettingsRequest].
type UpdateCostReportUnitCostRequest struct {
	// The business metric, one of the report's workspace. Required where the report shows none yet.
	// Left out, it stays as it is.
	BusinessMetricID *string `json:"businessMetricId,omitempty"`
	// Which of the business metric's values count: those whose label is one of the values listed for
	// every key. Null counts them all. Left out, it stays as it is. From 1 to 5 keys.
	LabelFilter Nullable[[]UnitCostLabelConditionRequest] `json:"labelFilter,omitzero"`
	// What the business metric's line shows: `perUnit`, the cost or usage for each unit of the metric,
	// `grossMargin`, the metric as revenue less the cost, in percent of the revenue, or `metricValue`,
	// the metric itself. `perUnit` is refused when the report measures `count`, and `grossMargin` when
	// it measures anything but `cost`. `grossMargin` has no figures unless the metric's unit is the
	// currency of the report's cost. Left out, it stays as it is.
	Method *UnitCostMethod `json:"method,omitempty"`
	// How many of the metric's units a `perUnit` figure is for: 1, 100, 1000, 1000000 or 1000000000.
	// At 1000 it is the cost per thousand requests, for example. Any other calculation takes only 1.
	// Left out, it stays as it is.
	Scale *int `json:"scale,omitempty"`
	// The low end of the target band: a cost or usage per `Scale` units, or a gross margin in percent.
	// 0 or more for `perUnit`, while `grossMargin` can be below 0. `metricValue` takes none. Null
	// leaves this end open. Left out, it stays as it is.
	TargetMin Nullable[Decimal] `json:"targetMin,omitzero"`
	// The high end of the target band, at least `TargetMin`. 0 or more for `perUnit`, while
	// `grossMargin` can be below 0. `metricValue` takes none. Null leaves this end open. Left out, it
	// stays as it is.
	TargetMax Nullable[Decimal] `json:"targetMax,omitzero"`
	// The name the line shows in place of the computed one. Spaces around it are dropped, and a blank
	// one is refused. Null shows the computed one. Left out, it stays as it is. At most 100
	// characters.
	Name Nullable[string] `json:"name,omitzero"`
}

// UpdateCostReportWidgetRequest is a part of [UpdateDashboardWidgetRequest].
type UpdateCostReportWidgetRequest struct {
	// How the widget is drawn: `chart`, `table`, `kpi` or `changes`. Left out, it stays as it is.
	Display *WidgetDisplay `json:"display,omitempty"`
	// The settings to change. One left out stays as it is, down to a single field of one. Null removes
	// them all.
	Options Nullable[UpdateWidgetOptionsRequest] `json:"options,omitzero"`
}

// UpdateDashboardRequest is the body [Client.UpdateDashboard] sends.
type UpdateDashboardRequest struct {
	// The dashboard's name. Left out, it stays as it is. At most 200 characters.
	Name *string `json:"name,omitempty"`
	// The window every report widget is read over, as a named range such as `last30Days`, or `custom`
	// for the days of `StartDate` and `EndDate`. A named range removes those days. Left out, it stays
	// as it is.
	DateRange *DateRange `json:"dateRange,omitempty"`
	// How the cost is split over time, such as `day` or `month`. `hour` needs a window of at most 31
	// days within the last 62. Left out, it stays as it is.
	Granularity *Granularity `json:"granularity,omitempty"`
	// The first day of a custom window. A day is refused while the window is a named range, and null
	// while it is `custom`. Left out, it stays as it is. As YYYY-MM-DD.
	StartDate Nullable[string] `json:"startDate,omitzero"`
	// The last day of a custom window, itself included. A day is refused while the window is a named
	// range, and null while it is `custom`. Left out, it stays as it is. As YYYY-MM-DD.
	EndDate Nullable[string] `json:"endDate,omitzero"`
	// What the dashboard is for, in the words of whoever keeps it. Spaces around it are removed. Null
	// or a blank one removes it. Left out, it stays as it is. At most 500 characters.
	Description Nullable[string] `json:"description,omitzero"`
	// The dashboard's labels, each at most 40 characters, in place of the ones it has. Spaces around
	// one are removed, and labels that differ only in case are kept once, as first spelled. An empty
	// list removes them all. Left out, they stay as they are. At most 10.
	Tags *[]string `json:"tags,omitempty"`
	// The member who looks after the dashboard, one who can view the workspace's dashboards. Null
	// removes the owner. Left out, it stays as it is.
	OwnerUserID Nullable[string] `json:"ownerUserId,omitzero"`
	// What every report widget compares with: `previousPeriod`, the period before, or
	// `samePeriodLastYear`, the same days a year earlier. Null returns each report to its own
	// comparison. Left out, it stays as it is. `none` and `custom` are refused.
	ComparisonMode Nullable[ComparisonMode] `json:"comparisonMode,omitzero"`
	// The dimensions a widget with `useDashboardGrouping` is split by, in order. An empty list returns
	// each report to its own. Left out, they stay as they are. At most 4.
	GroupBy *[]ReportGroupingRequest `json:"groupBy,omitempty"`
	// Which cost every report widget counts: `billed`, `effective`, `list` or `contracted`. Null
	// returns each report to its own. Left out, it stays as it is.
	CostBasis Nullable[CostBasis] `json:"costBasis,omitzero"`
	// Which cost every report widget counts, as CQL such as `costs.provider = 'aws'` or as the cost
	// filter document, on top of its report's own filter. Its conditions are joined with `AND` only,
	// and its JSON document has at most 6,000 characters once URL-encoded. Null removes it. Left out,
	// it stays as it is.
	Filter Nullable[string] `json:"filter,omitzero"`
	// The folder to keep the dashboard in. Null takes it out of its folder. Left out, it stays as it
	// is.
	FolderID Nullable[string] `json:"folderId,omitzero"`
	// The saved filter its cost reports are read through, on top of their own filters and `Filter`.
	// Null removes it. Left out, it stays as it is.
	SavedFilterID Nullable[string] `json:"savedFilterId,omitzero"`
}

// UpdateDashboardWidgetRequest is the body [Client.UpdateDashboardWidget] sends.
type UpdateDashboardWidgetRequest struct {
	// The widget's title. Left out, it stays as it is. Null is taken only for a widget that answers
	// null, and changes nothing. At most 200 characters.
	Title Nullable[string] `json:"title,omitzero"`
	// Where the widget sits on the dashboard's grid. A part left out stays as it is.
	Position *UpdateWidgetPositionRequest `json:"position,omitempty"`
	// What to change of a `CostReport` widget. Every other takes none. Left out or null, it stays as
	// it is.
	CostReport Nullable[UpdateCostReportWidgetRequest] `json:"costReport,omitzero"`
	// What to change of a `Budget` widget. Every other takes none. Left out or null, it stays as it
	// is.
	Budget Nullable[UpdateBudgetWidgetRequest] `json:"budget,omitzero"`
	// What to change of a `SavingsView` widget. Every other takes none. Left out or null, it stays as
	// it is.
	SavingsView Nullable[UpdateSavingsViewWidgetRequest] `json:"savingsView,omitzero"`
	// What to change of a `Text` widget. Every other takes none. Left out or null, it stays as it is.
	Text Nullable[UpdateTextWidgetRequest] `json:"text,omitzero"`
}

// UpdateEmailChannelRequest is a part of [UpdateNotificationChannelRequest].
type UpdateEmailChannelRequest struct {
	// The addresses the channel sends to, one in each entry, from 1 to 25, in place of the ones it
	// has. Spaces around one are removed, and one repeated in any case is stored once. Left out, they
	// stay as they are.
	Recipients *[]string `json:"recipients,omitempty"`
}

// UpdateFolderRequest is the body [Client.UpdateFolder] sends.
type UpdateFolderRequest struct {
	// The folder's name. Left out, it stays as it is. From 1 to 200 characters.
	Name *string `json:"name,omitempty"`
	// The folder to move it into. Null moves it to the top of the workspace. Left out, it stays as it
	// is. The folder itself, one below it, and one that would nest it past 20 deep are refused.
	ParentFolderID Nullable[string] `json:"parentFolderId,omitzero"`
	// The saved filter its cost reports are read through, on top of their own filters. Null removes
	// it. Left out, it stays as it is.
	SavedFilterID Nullable[string] `json:"savedFilterId,omitzero"`
}

// UpdateLookupTableRequest is the body [Client.UpdateLookupTable] sends.
type UpdateLookupTableRequest struct {
	// The lookup table's name. Spaces around it are removed. Left out, it stays as it is. At most 100
	// characters.
	Name *string `json:"name,omitempty"`
	// The field of a cost line the table looks up: `subAccount`, `billingAccount`, `serviceName`,
	// `serviceCategory`, `region`, `resourceGroup`, `cluster`, `namespace` or `tag`. `tag` needs a
	// `KeyTagKey`, and any other field drops the one the table has. Left out, it stays as it is.
	KeyField *LookupTableKeyField `json:"keyField,omitempty"`
	// The tag key the table looks up. A table with the `KeyField` `tag` always names one, so `null` is
	// refused there. A tag key is refused for any other field. Left out, it stays as it is. At most
	// 142 characters.
	KeyTagKey Nullable[string] `json:"keyTagKey,omitzero"`
	// Replaces the table's columns. In another order, entries and patterns keep each value with its
	// column. When a column is added, renamed or removed, send the `Entries` and `Patterns` the table
	// has too, or an empty list to remove them. Left out, the columns stay as they are. From 1 to 5.
	Columns *[]LookupTableColumnRequest `json:"columns,omitempty"`
	// Which cost the table applies to, as CQL such as `costs.provider = 'gcp'` or as the cost filter
	// document. It can read the provider and the fields `KeyField` takes. Null applies the table to
	// all cost. Left out, it stays as it is. At most 5 conditions.
	Filter Nullable[string] `json:"filter,omitzero"`
	// Replaces the table's entries. An empty list removes them all, and null is refused. Left out,
	// they stay as they are. At most 10,000.
	Entries *[]LookupTableEntryRequest `json:"entries,omitempty"`
	// Replaces the table's patterns, in the order they are tried. An empty list removes them all, and
	// null is refused. Left out, they stay as they are. At most 100.
	Patterns *[]LookupTablePatternRequest `json:"patterns,omitempty"`
}

// UpdateNoteRequest is the body [Client.UpdateNote] sends.
type UpdateNoteRequest struct {
	// The day the note is on, on the workspace's calendar, or the first of them when it has an
	// `EndDate`. A day other than that of the `OccurredAt` it has removes that time. Refused beside a
	// new `OccurredAt`. Left out, it stays as it is. As YYYY-MM-DD.
	StartDate *string `json:"startDate,omitempty"`
	// What the note says. Left out, it stays as it is. At most 1,000 characters, not counting
	// surrounding spaces.
	Text *string `json:"text,omitempty"`
	// Replaces the cost reports the note is on, all of the same workspace. Null puts it on the whole
	// workspace, so it shows on every cost report. Left out, it stays where it is. From 1 to 10.
	CostReportIDs Nullable[[]string] `json:"costReportIds,omitzero"`
	// Replaces the words to find the note by, kept in lower case. One named twice, whatever its case,
	// is refused. Each has 1 to 40 letters, digits or `-_.:/`. An empty list removes them all. Left
	// out, they stay as they are. At most 10.
	Tags *[]string `json:"tags,omitempty"`
	// An https link to read more, such as the pipeline run. Costnative never opens it. Null removes
	// it. Left out, it stays as it is. Spaces around it are removed. At most 2,048 characters.
	URL Nullable[string] `json:"url,omitzero"`
	// Replaces the further facts as keys and values, such as a commit or an environment, without
	// spaces around them, each key once whatever its case. An empty list removes them all. Left out,
	// they stay as they are. At most 10.
	Context *[]NoteContextEntry `json:"context,omitempty"`
	// When what the note records happened. The note is then on that day in the workspace's time zone.
	// Null removes the time and leaves the day. Refused beside a new `StartDate`. Left out, it stays
	// as it is unless `StartDate` moves the note to another day.
	OccurredAt Nullable[time.Time] `json:"occurredAt,omitzero"`
	// Which cost a note on the whole workspace is about, as CQL such as `costs.provider = 'aws'` or as
	// the cost filter document. It takes up to 5 conditions, all of which must hold, each naming up to
	// 10 values of the provider, the service, the account, a tag or a virtual tag, by `=` or `IN`.
	// Null makes it about all of the workspace's cost. Left out, it stays as it is, and is removed
	// when `CostReportIDs` names cost reports.
	Filter Nullable[string] `json:"filter,omitzero"`
	// What the note is about: `business`, `technical` or `provider`. Null removes it. Left out, it
	// stays as it is.
	Category Nullable[NoteCategory] `json:"category,omitzero"`
	// The last day it goes on, itself included, from the note's own day to 90 days after it. On the
	// whole workspace it keeps the alerts it covers quiet until then, which takes the right to manage
	// alerts (`manageCostAlerts`) and to see all of that cost. Null makes the note about its one day.
	// Left out, it stays as it is, and a `StartDate` it no longer fits is refused. As YYYY-MM-DD.
	EndDate Nullable[string] `json:"endDate,omitzero"`
	// Whether the note is resolved, which hides it from the list of open ones. It is the only field
	// that can change on a note of a budget or cost alert. Left out, it stays as it is.
	IsResolved *bool `json:"isResolved,omitempty"`
}

// UpdateNotificationChannelRequest is the body [Client.UpdateNotificationChannel] sends.
type UpdateNotificationChannelRequest struct {
	// The notification channel's name. Left out, it stays as it is. At most 200 characters.
	Name *string `json:"name,omitempty"`
	// The settings of an email channel to change. Refused for a channel of another type. Left out or
	// null, they stay as they are.
	Email Nullable[UpdateEmailChannelRequest] `json:"email,omitzero"`
	// The settings of a Slack channel to change. Refused for a channel of another type. Left out or
	// null, they stay as they are.
	Slack Nullable[UpdateSlackChannelRequest] `json:"slack,omitzero"`
	// The settings of a Teams channel to change. Refused for a channel of another type. Left out or
	// null, they stay as they are.
	Teams Nullable[UpdateTeamsChannelRequest] `json:"teams,omitzero"`
	// The settings of a webhook to change. Refused for a channel of another type. Left out or null,
	// they stay as they are.
	Webhook Nullable[UpdateWebhookChannelRequest] `json:"webhook,omitzero"`
}

// UpdateReportScheduleRequest is the body [Client.UpdateReportSchedule] sends.
type UpdateReportScheduleRequest struct {
	// The report schedule's name. Left out, it stays as it is. At most 200 characters.
	Name *string `json:"name,omitempty"`
	// How often it is sent: `daily`, `weekdays` (Monday to Friday), `weekly`, `monthly`, or `onDemand`
	// for only when someone asks. Left out, it stays as it is.
	Frequency *ReportScheduleFrequency `json:"frequency,omitempty"`
	// The hour of the day it is sent at, in `TimeZone`. Left out, it stays as it is. From 0 to 23.
	DeliveryHour *int `json:"deliveryHour,omitempty"`
	// The IANA time zone the schedule runs in, such as `Europe/Berlin`. Left out, it stays as it is.
	TimeZone *string `json:"timeZone,omitempty"`
	// The email, Slack or Teams notification channels it is sent to. Left out, they stay as they are.
	// 1 to 20.
	ChannelIDs *[]string `json:"channelIds,omitempty"`
	// The weekday a `weekly` schedule is sent on, or a `monthly` one together with `WeekOfMonth`. Null
	// is taken only for a schedule that has no weekday. Left out, it stays as it is.
	DayOfWeek Nullable[DayOfWeek] `json:"dayOfWeek,omitzero"`
	// The day of the month a `monthly` schedule is sent on, in place of a week of the month. Null is
	// taken only for a schedule that has no day of the month. Left out, it stays as it is. From 1 to
	// 28.
	DayOfMonth Nullable[int] `json:"dayOfMonth,omitzero"`
	// The week of the month a `monthly` schedule is sent in, on `DayOfWeek`: `first`, `second`,
	// `third`, `fourth` or `last`. It takes the place of a day of the month. Null is taken only for a
	// schedule that has no week of the month. Left out, it stays as it is.
	WeekOfMonth Nullable[WeekOfMonth] `json:"weekOfMonth,omitzero"`
	// The message's sections, in order. An empty list returns to the standard message. Left out, they
	// stay as they are. A dashboard takes none. At most 10, of which at most 3 are `changes`.
	Blocks *[]ReportScheduleBlockRequest `json:"blocks,omitempty"`
	// Whether the report schedule is on. While it is off, no delivery is planned. Left out, it stays
	// as it is.
	IsEnabled *bool `json:"isEnabled,omitempty"`
}

// UpdateSavedFilterRequest is the body [Client.UpdateSavedFilter] sends.
type UpdateSavedFilterRequest struct {
	// The saved filter's name. Left out, it stays as it is. At most 200 characters.
	Name *string `json:"name,omitempty"`
	// Which cost counts, as CQL such as `costs.provider = 'aws'` or as the cost filter document. Left
	// out, it stays as it is.
	Filter *string `json:"filter,omitempty"`
}

// UpdateSavingsFindingRequest is the body [Client.UpdateSavingsFinding] sends.
type UpdateSavingsFindingRequest struct {
	// Who answers for the savings finding, in your own words, such as a person or a team. Not the
	// finding's own `accountId`. Null takes back the owner a member assigned. Left out, it stays as it
	// is. Spaces around it are dropped, and it cannot be blank. At most 200 characters.
	OwnerName Nullable[string] `json:"ownerName,omitzero"`
}

// UpdateSavingsViewRequest is the body [Client.UpdateSavingsView] sends.
type UpdateSavingsViewRequest struct {
	// The savings view's name. Spaces around it are dropped, and it cannot be blank. Left out, it
	// stays as it is. At most 200 characters.
	Name *string `json:"name,omitempty"`
	// The stage of the savings queue the view opens: `toReview` holds the `open` savings findings,
	// `inProgress` the `accepted` and `implemented` ones, `verified` the `verified` ones and `closed`
	// the `declined` and `withdrawn` ones. Left out, it stays as it is.
	Stage *SavingsFindingStage `json:"stage,omitempty"`
	// Where the view's savings findings come from, such as `manual` for the workspace's own or
	// `awsCostOptimizationHub`, each named once. Null counts every source. Left out, they stay as they
	// are.
	Sources Nullable[[]SavingsFindingSource] `json:"sources,omitzero"`
	// What the view's savings findings ask for, such as `rightsizing`, `idle` or `commitmentPurchase`,
	// each named once. Null counts every kind. Left out, they stay as they are.
	Types Nullable[[]SavingsFindingType] `json:"types,omitzero"`
	// The connections whose savings findings the view lists, each named once. One the view does not
	// name yet has to be one the workspace reads. Null counts every connection. Left out, they stay as
	// they are. At most 50.
	ConnectionIDs Nullable[[]string] `json:"connectionIds,omitzero"`
	// The smallest estimated monthly saving the view lists, compared in each savings finding's own
	// currency. Null counts every saving. Left out, it stays as it is. 0 or more, below 10^20 and with
	// at most 8 decimal places.
	MinMonthlySaving Nullable[Decimal] `json:"minMonthlySaving,omitzero"`
	// The accounts, subscriptions, projects or clusters whose savings findings the view lists, as a
	// finding's `accountId` names them, whatever the casing. Null counts every account. Left out, they
	// stay as they are. At most 50.
	AccountIDs Nullable[[]string] `json:"accountIds,omitzero"`
	// The regions whose savings findings the view lists, as a finding's `region` names them, whatever
	// the casing. Null counts every region, and findings without one. Left out, they stay as they are.
	// At most 50, each named once and of 1 to 256 characters.
	Regions Nullable[[]string] `json:"regions,omitzero"`
	// How many days back the view lists savings findings from, by the UTC day each was found, today
	// included. Null counts every finding. Left out, it stays as it is. From 1 to 365.
	FoundWithinDays Nullable[int] `json:"foundWithinDays,omitzero"`
	// The segment whose savings findings the view lists, without those assigned to another owner. It
	// takes the place of `OwnerName` and `WithoutOwner`. Null removes it. Left out, it stays as it is.
	OwnerSegmentID Nullable[string] `json:"ownerSegmentId,omitzero"`
	// The assigned owner whose savings findings the view lists, whatever the casing. It takes the
	// place of `OwnerSegmentID` and `WithoutOwner`. Null removes it. Left out, it stays as it is.
	// Spaces around it are dropped, and it cannot be blank. At most 200 characters.
	OwnerName Nullable[string] `json:"ownerName,omitzero"`
	// Whether the view lists only savings findings that have neither an assigned owner nor a segment.
	// `true` takes the place of `OwnerSegmentID` and `OwnerName`, and `false` leaves them as they are.
	// Left out, it stays as it is.
	WithoutOwner *bool `json:"withoutOwner,omitempty"`
	// The efforts of the savings findings the view lists: `low`, `medium` or `high`, each named once.
	// Null counts every effort. Left out, they stay as they are.
	Efforts Nullable[[]SavingsFindingRating] `json:"efforts,omitzero"`
}

// UpdateSavingsViewWidgetRequest is a part of [UpdateDashboardWidgetRequest].
type UpdateSavingsViewWidgetRequest struct {
	// How the widget is drawn: `table` or `kpi`. `chart` and `changes` are refused. Left out, it stays
	// as it is.
	Display *WidgetDisplay `json:"display,omitempty"`
}

// UpdateSegmentRequest is the body [Client.UpdateSegment] sends.
type UpdateSegmentRequest struct {
	// The team that owns the segment, in place of its `Name`. A direct segment always has one of the
	// two, so null for a segment with a team is taken only beside a `Name`. Left out, it stays as it
	// is. Refused for a shared segment, whose null is taken.
	TeamID Nullable[string] `json:"teamId,omitzero"`
	// The segment's name: a shared segment's own, or the owner of a direct one that is not a team in
	// Costnative, in place of its `TeamID`. No other shared segment of the workspace can have a shared
	// one's name, whatever its case. Spaces around it are removed. Null is taken for a segment without
	// a name, and for another only beside a `TeamID`. Left out, it stays as it is. At most 200
	// characters.
	Name Nullable[string] `json:"name,omitzero"`
	// The product the segment's cost is for. Spaces around it are removed. Left out, it stays as it
	// is. Refused for a shared segment, whose null is taken. At most 200 characters.
	Product Nullable[string] `json:"product,omitzero"`
	// The cost center the segment's cost is booked to. Spaces around it are removed. Left out, it
	// stays as it is. Refused for a shared segment, whose null is taken. At most 200 characters.
	CostCenter Nullable[string] `json:"costCenter,omitzero"`
	// How a shared segment's pool is split across direct segments, for past months too. It is replaced
	// whole, since its fields depend on each other, so send all of it. The method `proportional` is
	// the default split. Left out, it stays as it is. Refused for a direct segment, whose null is
	// taken.
	Split Nullable[SegmentSplitRequest] `json:"split,omitzero"`
	// The notification channels that hear of anomalies in the segment, beside the workspace's own.
	// When it names none, those of its team stand in. An empty list removes them all. Left out, they
	// stay as they are. At most 20.
	AnomalyChannelIDs *[]string `json:"anomalyChannelIds,omitempty"`
}

// UpdateSlackChannelRequest is a part of [UpdateNotificationChannelRequest].
type UpdateSlackChannelRequest struct {
	// The address of an incoming webhook of Slack, on `hooks.slack.com`. It is a credential, so no
	// answer shows it. Left out, it stays as it is.
	WebhookURL *string `json:"webhookUrl,omitempty"`
}

// UpdateTagKeyRequest is the body [Client.UpdateTagKey] sends.
type UpdateTagKeyRequest struct {
	// Where the key stands in the menus to filter and group by: `shown`, `preferred` to list it first,
	// or `hidden` to leave it out. Left out, it stays as it is.
	Visibility *TagKeyVisibility `json:"visibility,omitempty"`
	// Whether only those who may manage tag keys (`manageTagKeys`) can list the key and read cost by
	// it. Left out, it stays as it is.
	IsRestricted *bool `json:"isRestricted,omitempty"`
}

// UpdateTeamMemberRequest is the body [Client.UpdateTeamMember] sends.
type UpdateTeamMemberRequest struct {
	// What the member may do in the team's workspaces: `viewer` or `editor`. It never goes above their
	// role in the organization. Left out, it stays as it is.
	Role *TeamRole `json:"role,omitempty"`
	// Whether the member manages the team: adds and removes its members and edits its settings,
	// without a say in anyone's access to workspaces. Left out, it stays as it is.
	IsTeamManager *bool `json:"isTeamManager,omitempty"`
}

// UpdateTeamReportDefaultsRequest is a part of [UpdateTeamWorkspaceAccessRequest].
type UpdateTeamReportDefaultsRequest struct {
	// The saved filter that new reports of the team's members open with. Members can take it off, so
	// it does not limit what they see. Null removes it. Left out, it stays as it is.
	SavedFilterID Nullable[string] `json:"savedFilterId,omitzero"`
	// Which cost new reports of the team's members count: `billed`, `effective`, `list` or
	// `contracted`. Null takes the workspace's. Left out, it stays as it is.
	CostBasis Nullable[CostBasis] `json:"costBasis,omitzero"`
}

// UpdateTeamRequest is the body [Client.UpdateTeam] sends.
type UpdateTeamRequest struct {
	// The team's name. Left out, it stays as it is. At most 200 characters.
	Name *string `json:"name,omitempty"`
	// What the team is for, in the words of whoever keeps it. Spaces around it are removed. Empty or
	// null, it is removed. Left out, it stays as it is. At most 500 characters.
	Description Nullable[string] `json:"description,omitzero"`
	// Who can see the team: `organization` for every member who may view the organization's members,
	// or `members` for the team's own members and whoever manages teams. Left out, it stays as it is.
	Visibility *TeamVisibility `json:"visibility,omitempty"`
	// The notification channels that hear of anomalies in the team's segments, beside the workspace's
	// own, for a segment that names none itself. An empty list removes them all. Left out, they stay
	// as they are. At most 20.
	AnomalyChannelIDs *[]string `json:"anomalyChannelIds,omitempty"`
}

// UpdateTeamWorkspaceAccessRequest is the body [Client.UpdateTeamWorkspaceAccess] sends.
type UpdateTeamWorkspaceAccessRequest struct {
	// What the team's members may do in the workspace: `noAccess`, `canView` or `canEdit`. Left out,
	// it stays as it is.
	AccessLevel *WorkspaceAccessLevel `json:"accessLevel,omitempty"`
	// The dashboard of the workspace that the team's members open after signing in, unless they chose
	// their own. Null removes it, but one the token may not see stays. Left out, it stays as it is.
	DefaultDashboardID Nullable[string] `json:"defaultDashboardId,omitzero"`
	// What new reports of the team's members open with in the workspace. A part left out stays as it
	// is. Null removes both parts.
	ReportDefaults Nullable[UpdateTeamReportDefaultsRequest] `json:"reportDefaults,omitzero"`
}

// UpdateTeamsChannelRequest is a part of [UpdateNotificationChannelRequest].
type UpdateTeamsChannelRequest struct {
	// The address of a Teams Workflows webhook, on a subdomain of `environment.api.powerplatform.com`.
	// It is a credential, so no answer shows it. Left out, it stays as it is.
	WebhookURL *string `json:"webhookUrl,omitempty"`
}

// UpdateTextWidgetRequest is a part of [UpdateDashboardWidgetRequest].
type UpdateTextWidgetRequest struct {
	// The words, which may use Markdown emphasis. Left out, they stay as they are. At most 10,000
	// characters, and at most 20,000 in all text widgets of the dashboard together.
	Content *string `json:"content,omitempty"`
}

// UpdateVirtualTagRequest is the body [Client.UpdateVirtualTag] sends.
type UpdateVirtualTagRequest struct {
	// The virtual tag's key, which reports show as its name. No other virtual tag of the workspace may
	// have it, and it cannot begin as the `k8s:` and `ai:` keys do. Left out, it stays as it is. At
	// most 128 characters.
	Key *string `json:"key,omitempty"`
	// What the virtual tag is for, in the words of whoever keeps it. Null removes it. Left out, it
	// stays as it is. At most 1000 characters.
	Description Nullable[string] `json:"description,omitzero"`
	// The value of cost that no tag key and no rule gives one. Null removes it, and such cost has
	// none. Left out, it stays as it is. At most 256 characters.
	DefaultValue Nullable[string] `json:"defaultValue,omitzero"`
	// The providers' tag keys to read before the rules, in order, in place of the ones it has. An
	// empty list removes them all, as long as one rule remains. Left out, they stay as they are. At
	// most 10.
	ProviderTagKeys *[]string `json:"providerTagKeys,omitempty"`
	// The rules, in order, in place of the ones it has. The first one that matches gives its value. An
	// empty list removes them all, as long as one tag key remains. Left out, they stay as they are. At
	// most 50.
	Rules *[]VirtualTagRuleRequest `json:"rules,omitempty"`
	// The spellings that read as one value, whether a tag key, a rule or the default gave them, in
	// place of the ones the virtual tag has. An empty list removes them all. Left out, they stay as
	// they are. At most 100.
	ValueMappings *[]VirtualTagValueMappingRequest `json:"valueMappings,omitempty"`
	// The member who answers for the virtual tag, who must be able to view the workspace's virtual
	// tags. Null removes the owner. Left out, it stays as it is.
	OwnerUserID Nullable[string] `json:"ownerUserId,omitzero"`
}

// UpdateWebhookChannelRequest is a part of [UpdateNotificationChannelRequest].
type UpdateWebhookChannelRequest struct {
	// The public `https` address the events are posted to. Its path can hold a credential, so an
	// answer shows its host alone. Left out, it stays as it is.
	URL *string `json:"url,omitempty"`
	// The secret that signs the deliveries, which is `whsec_` followed by the padded base64 of 24 to
	// 64 random bytes. No answer shows it. Null removes it, and the deliveries are then not signed.
	// Left out, it stays as it is.
	SigningSecret Nullable[string] `json:"signingSecret,omitzero"`
	// The event types the webhook is sent without being named for them, in place of the ones it has.
	// Every type but `cost_alert_not_evaluated`, which reaches the channels its cost alert names.
	// `connection_stale` and `credit_runway` reach every webhook, chosen or not. An empty list removes
	// them all. Left out, they stay as they are.
	EventTypes *[]EventType `json:"eventTypes,omitempty"`
}

// UpdateWidgetChangesOptionsRequest is a part of [UpdateWidgetOptionsRequest].
type UpdateWidgetChangesOptionsRequest struct {
	// The dimensions the changes are broken down by, one level each, in order, in place of all the
	// widget's levels. Null takes the widget's own grouping, or the service and the account where it
	// has none. Left out, it stays as it is. From 1 to 4.
	GroupBy Nullable[[]ReportGroupingRequest] `json:"groupBy,omitzero"`
	// How many items the first level lists for rises, and as many for falls. Null takes `10`. Left
	// out, it stays as it is. From 5 to 20.
	Limit Nullable[int] `json:"limit,omitzero"`
	// The smallest change shown, up or down, in the report's currency. Zero or more. Null removes it.
	// Left out, it stays as it is.
	MinAmount Nullable[Decimal] `json:"minAmount,omitzero"`
	// The smallest change shown, up or down, in percent of the cost before. Zero or more. Null removes
	// it. Left out, it stays as it is.
	MinPercent Nullable[float64] `json:"minPercent,omitzero"`
	// Which changes are shown: `both`, `increases` or `decreases`. Null takes `both`. Left out, it
	// stays as it is.
	Direction Nullable[ChangeDirection] `json:"direction,omitzero"`
	// How the changes are laid out: a `tree`, or a `table` of the deepest level with its full path.
	// Null takes `tree`. Left out, it stays as it is.
	Layout Nullable[ChangeLayout] `json:"layout,omitzero"`
}

// UpdateWidgetChartOptionsRequest is a part of [UpdateWidgetOptionsRequest].
type UpdateWidgetChartOptionsRequest struct {
	// Whether the chart shows its legend. Null shows it. Left out, it stays as it is.
	ShowLegend Nullable[bool] `json:"showLegend,omitzero"`
	// How many groups the chart draws, with the others added together as one. Null takes `8`. Left
	// out, it stays as it is. From 1 to 8.
	Limit Nullable[int] `json:"limit,omitzero"`
}

// UpdateWidgetKPIOptionsRequest is a part of [UpdateWidgetOptionsRequest].
type UpdateWidgetKPIOptionsRequest struct {
	// The figure shown: `total`, `average` for each bin, the report's `formula` or `unitCost`, a
	// `calculation`, or `forecast`, where the cost will land at the end of the current month whatever
	// the window. Null takes `total`. Left out, it stays as it is.
	Figure Nullable[KPIFigure] `json:"figure,omitzero"`
	// The workspace's calculation the widget shows. Required while the figure is `calculation` and
	// refused with every other, so send null beside a figure that replaces `calculation`. Left out, it
	// stays as it is.
	CalculationID Nullable[string] `json:"calculationId,omitzero"`
}

// UpdateWidgetOptionsRequest is a part of [UpdateCostReportWidgetRequest].
type UpdateWidgetOptionsRequest struct {
	// The colors the chart draws in: `default`, `muted`, `vivid` or `monochrome`. Null removes it.
	// Left out, it stays as it is.
	Palette Nullable[ChartPalette] `json:"palette,omitzero"`
	// How the table is laid out. A field left out stays as it is. Null removes it.
	Table Nullable[UpdateWidgetTableOptionsRequest] `json:"table,omitzero"`
	// The window, bin and comparison the widget reads in place of the dashboard's. A field left out
	// stays as it is. Null removes it, and the widget follows the dashboard again.
	Range Nullable[UpdateWidgetRangeRequest] `json:"range,omitzero"`
	// Whether the widget is split by the dashboard's `groupBy` in place of its report's, where the
	// dashboard has one. Null removes it. Left out, it stays as it is.
	UseDashboardGrouping Nullable[bool] `json:"useDashboardGrouping,omitzero"`
	// How the chart is drawn. A field left out stays as it is. Null removes it.
	Chart Nullable[UpdateWidgetChartOptionsRequest] `json:"chart,omitzero"`
	// What the widget shows when drawn as `KPI`. A field left out stays as it is. Null removes it.
	KPI Nullable[UpdateWidgetKPIOptionsRequest] `json:"kpi,omitzero"`
	// What the widget shows when drawn as `Changes`. A field left out stays as it is. Null removes it.
	Changes Nullable[UpdateWidgetChangesOptionsRequest] `json:"changes,omitzero"`
}

// UpdateWidgetPositionRequest is a part of [UpdateDashboardWidgetRequest].
type UpdateWidgetPositionRequest struct {
	// The column of the widget's left edge, counted from 0 on a grid of 12 columns. `X` and `Width`
	// together are at most 12, with the one left out counted as it is. Left out, it stays as it is.
	X *int `json:"x,omitempty"`
	// The row of the widget's top edge, counted from 0. Left out, it stays as it is.
	Y *int `json:"y,omitempty"`
	// How many of the grid's 12 columns the widget spans. Left out, it stays as it is. From 1 to 12.
	Width *int `json:"width,omitempty"`
	// How many rows the widget spans. Left out, it stays as it is. At least 1.
	Height *int `json:"height,omitempty"`
}

// UpdateWidgetRangeRequest is a part of [UpdateWidgetOptionsRequest].
type UpdateWidgetRangeRequest struct {
	// The widget's own window as a named range, such as `last30Days`, or `custom` for the days of
	// `StartDate` and `EndDate`. Null takes the dashboard's. Left out, it stays as it is.
	DateRange Nullable[DateRange] `json:"dateRange,omitzero"`
	// The first day of a custom window. A day is refused while the window is not `custom`, and null
	// while it is. Left out, it stays as it is, and a named range drops it. As YYYY-MM-DD.
	StartDate Nullable[string] `json:"startDate,omitzero"`
	// The last day of a custom window, itself included. A day is refused while the window is not
	// `custom`, and null while it is. Left out, it stays as it is, and a named range drops it. As
	// YYYY-MM-DD.
	EndDate Nullable[string] `json:"endDate,omitzero"`
	// How the widget's cost is split over time, such as `day` or `month`. `hour` needs a window of at
	// most 31 days within the last 62. Null takes the dashboard's. Left out, it stays as it is.
	Granularity Nullable[Granularity] `json:"granularity,omitzero"`
	// What the widget compares with: `previousPeriod`, the period before, or `samePeriodLastYear`, the
	// same days a year earlier. Null takes the report's own comparison. Left out, it stays as it is.
	// `none` and `custom` are refused.
	ComparisonMode Nullable[ComparisonMode] `json:"comparisonMode,omitzero"`
}

// UpdateWidgetTableOptionsRequest is a part of [UpdateWidgetOptionsRequest].
type UpdateWidgetTableOptionsRequest struct {
	// The table's layout: `group` lists each group beside the period before, `period` has one column
	// for each bin, and `rows` lists the cost by date. Null takes `group`. Left out, it stays as it
	// is.
	View Nullable[WidgetTableView] `json:"view,omitzero"`
	// What the groups are ordered by: `cost`, `change`, `changePercent` or `name`. Null takes `cost`.
	// Left out, it stays as it is.
	Sort Nullable[WidgetTableSort] `json:"sort,omitzero"`
	// The order: `ascending` or `descending`. Null takes `descending`. Left out, it stays as it is.
	SortDirection Nullable[SortDirection] `json:"sortDirection,omitzero"`
	// Whether groups that cost nothing are left out. Null lists them. Left out, it stays as it is.
	HideEmptyRows Nullable[bool] `json:"hideEmptyRows,omitzero"`
	// How many groups the table lists, with the others added together as one for each currency. Null
	// lists them all. Left out, it stays as it is. From 1 to 100.
	Limit Nullable[int] `json:"limit,omitzero"`
	// How many decimal places an amount shows. Null shows as many as its currency has. Left out, it
	// stays as it is. From 0 to 4.
	Decimals Nullable[int] `json:"decimals,omitzero"`
	// Whether the table shows the cost of the period before. Null hides it. Left out, it stays as it
	// is.
	ShowPreviousCost Nullable[bool] `json:"showPreviousCost,omitzero"`
	// Whether the table shows the change from the period before. Null hides it. Left out, it stays as
	// it is.
	ShowChange Nullable[bool] `json:"showChange,omitzero"`
	// Whether the table shows the change from the period before in percent. Null hides it. Left out,
	// it stays as it is.
	ShowChangePercent Nullable[bool] `json:"showChangePercent,omitzero"`
}

// UpdateWorkspaceConnectionRequest is the body [Client.UpdateWorkspaceConnection] sends.
type UpdateWorkspaceConnectionRequest struct {
	// Whether the workspace reads the connection's cost. Left out, it stays as it is.
	IsEnabled *bool `json:"isEnabled,omitempty"`
	// The accounts the workspace reads, in place of the ones it reads now, by the provider's own IDs,
	// such as AWS account numbers or Azure subscription IDs. Null reads the whole connection, accounts
	// found later included. One not found in the connection yet is refused, a repeated one is kept
	// once, and an empty list is refused. Left out, they stay as they are. At most 1000, each of at
	// most 100 characters.
	AccountIDs Nullable[[]string] `json:"accountIds,omitzero"`
}

// UpdateWorkspaceReportDefaultsRequest is a part of [UpdateWorkspaceRequest].
type UpdateWorkspaceReportDefaultsRequest struct {
	// The window a new report opens with, as a named range such as `last30Days`. Left out, it stays as
	// it is.
	DateRange *SavedDateRange `json:"dateRange,omitempty"`
	// How a new report splits its cost over time, such as `day` or `month`. `hour` is refused with a
	// `DateRange` that can be longer than 31 days, with a comparison of `samePeriodLastYear`, and with
	// any comparison of `lastMonth`, sent or already set. Left out, it stays as it is.
	Granularity *Granularity `json:"granularity,omitempty"`
	// Whether new reports count credits, such as promotional credits. Left out, it stays as it is.
	IncludeCredits *bool `json:"includeCredits,omitempty"`
	// Whether new reports count refunds and corrections. Left out, it stays as it is.
	IncludeRefunds *bool `json:"includeRefunds,omitempty"`
	// Whether new reports count tax. Left out, it stays as it is.
	IncludeTax *bool `json:"includeTax,omitempty"`
	// Which cost new reports count: `billed`, `effective`, `list` or `contracted`. Left out, it stays
	// as it is.
	CostBasis *CostBasis `json:"costBasis,omitempty"`
	// Whether new reports show a forecast for the days to come. Left out, it stays as it is.
	ShowForecast *bool `json:"showForecast,omitempty"`
	// What new reports show beside their window: `previousPeriod`, `samePeriodLastYear` or `none`.
	// Left out, it stays as it is.
	ComparisonMode *WorkspaceComparisonMode `json:"comparisonMode,omitempty"`
	// Whether new reports show, beside the billed cost, an estimate for the days a connection billed
	// by the month has not billed yet, and whether the workspace's forecast (`/v1/costs/forecast`)
	// counts it. Left out, it stays as it is.
	ShowEstimates *bool `json:"showEstimates,omitempty"`
	// How new reports grouped by `segment` show shared cost: `split` divides each shared segment's
	// cost between the other segments, and `shownOnItsOwn` leaves it as unallocated cost. Left out, it
	// stays as it is.
	SharedCostDisplay *SharedCostDisplay `json:"sharedCostDisplay,omitempty"`
	// The saved filter of the workspace that a new report in Costnative opens with, unless the
	// member's team sets another. Members can take it off, so it does not limit what they see, and a
	// report created through the API does not take it. Null removes it. Left out, it stays as it is.
	SavedFilterID Nullable[string] `json:"savedFilterId,omitzero"`
}

// UpdateWorkspaceRequest is the body [Client.UpdateWorkspace] sends.
type UpdateWorkspaceRequest struct {
	// The workspace's name, which no other workspace of the organization has. Left out, it stays as it
	// is. At most 200 characters.
	Name *string `json:"name,omitempty"`
	// The workspace's currency, as an ISO 4217 code such as `EUR`: what every figure is converted into
	// while conversion is on, and what a figure is shown in where none is billed while it is off. One
	// of `EUR`, `USD`, `GBP`, `JPY`, `AUD`, `CAD`, `CHF`, `CNY`, `INR` and `BRL`. A change restates
	// past figures too. Left out, it stays as it is.
	Currency *string `json:"currency,omitempty"`
	// Whether every figure is converted into the workspace's `Currency`. Off, figures keep their
	// billing currency. Left out, it stays as it is.
	IsCurrencyConversionEnabled *bool `json:"isCurrencyConversionEnabled,omitempty"`
	// Which exchange rate converts a charge: `monthlyAverage`, the ECB average over the charge's
	// month, or `transactionDate`, the ECB rate on the charge's day. Left out, it stays as it is.
	ConversionMethod *WorkspaceConversionMethod `json:"conversionMethod,omitempty"`
	// Whether Costnative collects from the workspace's connections on its own schedule. Off, a
	// connection is still collected on request, and on schedule while another workspace syncs it. Left
	// out, it stays as it is.
	IsCollectionEnabled *bool `json:"isCollectionEnabled,omitempty"`
	// Whether the workspace's effective cost figures spread AWS Savings Plan and Reserved Instance
	// discounts evenly across each day's eligible usage. Billed figures, connection totals and
	// commitment coverage stay the same. Left out, it stays as it is.
	SpreadCommitmentDiscounts *bool `json:"spreadCommitmentDiscounts,omitempty"`
	// How the workspace's figures show a Kubernetes cluster's idle capacity: `off` as a line of its
	// own, `byCluster` and `byNode` shared each day among what ran on the cluster or the node, in
	// proportion to its cost. A cluster's total and the Kubernetes efficiency figures stay the same.
	// Left out, it stays as it is.
	IdleCapacitySpread *IdleCapacitySpread `json:"idleCapacitySpread,omitempty"`
	// The IANA time zone the workspace's calendar follows, such as `Europe/Berlin`: its "today", its
	// budget and alert periods and the default of its report schedules. Left out, it stays as it is.
	TimeZone *string `json:"timeZone,omitempty"`
	// What a new cost report in the workspace starts from. A part left out stays as it is.
	ReportDefaults *UpdateWorkspaceReportDefaultsRequest `json:"reportDefaults,omitempty"`
	// The workspace's default dashboard, which Costnative marks and lists ahead of the others. The one
	// a team's members open after signing in is their team's own, on its workspace access. Null leaves
	// the workspace without one, but one the token may not see stays. Left out, it stays as it is.
	DefaultDashboardID Nullable[string] `json:"defaultDashboardId,omitzero"`
	// Whether anomaly detection leaves out marketplace charges. Left out, it stays as it is.
	AnomaliesExcludeMarketplace *bool `json:"anomaliesExcludeMarketplace,omitempty"`
	// Whether anomaly detection leaves out commitment fees: reservation and Savings Plan purchases and
	// their recurring fees. Left out, it stays as it is.
	AnomaliesExcludeCommitmentFees *bool `json:"anomaliesExcludeCommitmentFees,omitempty"`
	// The smallest rise over the usual cost that notifies of an anomaly, for a lasting increase what
	// it adds a month, in the currency the workspace shows its figures in. `0` notifies of every
	// anomaly. 0 or more, below 10^20 and with at most 8 decimal places. Left out, it stays as it is.
	AnomalyNotificationThreshold *Decimal `json:"anomalyNotificationThreshold,omitempty"`
	// Whether anyone is notified of the workspace's anomalies. Off, they are still found and listed.
	// Left out, it stays as it is.
	IsAnomalyNotificationEnabled *bool `json:"isAnomalyNotificationEnabled,omitempty"`
	// The notification channels that hear of the workspace's anomalies. An empty list removes them
	// all, which leaves the notifications in Costnative. Left out, they stay as they are. At most 20.
	AnomalyChannelIDs *[]string `json:"anomalyChannelIds,omitempty"`
	// How many days before its end a commitment counts as expiring and the workspace is notified. Left
	// out, it stays as it is. From 7 to 180.
	CommitmentExpiryNoticeDays *int `json:"commitmentExpiryNoticeDays,omitempty"`
	// The notification channels that hear of the workspace's expiring commitments. An empty list
	// removes them all, which leaves the notifications in Costnative. Left out, they stay as they are.
	// At most 20.
	CommitmentExpiryChannelIDs *[]string `json:"commitmentExpiryChannelIds,omitempty"`
	// The day of the month, in the workspace's calendar, on which each saved cost report keeps a copy
	// of the month before. The live figures go on following the providers' corrections. Left out, it
	// stays as it is. From 1 to 28.
	RecordDay *int `json:"recordDay,omitempty"`
}

// Usage is what [Client.GetUsage] answers.
type Usage struct {
	// The current month, such as `2026-07`.
	Month string `json:"month"`
	// The currency of the amounts, as an ISO 4217 code such as `EUR`.
	Currency string `json:"currency"`
	// Whether tracked spend counts every currency of the month. `false` when some could not be
	// converted.
	IsSpendComplete bool `json:"isSpendComplete"`
	// The currencies no exchange rate converts, whose cost tracked spend leaves out.
	UnconvertedCurrencies []string `json:"unconvertedCurrencies"`
	// How many cost records collected this month count toward the plan's monthly limit. A closed month
	// collected again because its provider changed it does not count.
	CollectedRecordCount int64 `json:"collectedRecordCount"`
	// How much cost data was collected this month, in bytes.
	CollectedBytes int64 `json:"collectedBytes"`
	// How many connections the organization has. Sample data and Kubernetes clusters do not count.
	ConnectionCount int `json:"connectionCount"`
	// How many active members the organization has.
	ActiveUserCount int `json:"activeUserCount"`
	// When the month was last measured. Null before the first time, when every figure is 0.
	ComputedAt *time.Time `json:"computedAt,omitempty"`
	// The average tracked spend a month over the months in `History`. Null when there are none, and
	// unless the token may read costs (`viewCosts`) in every workspace.
	AverageTrackedSpend *Decimal `json:"averageTrackedSpend,omitempty"`
	// The plan that the organization's tracked spend calls for. Null until it was measured.
	SpendPlanCode *PlanCode `json:"spendPlanCode,omitempty"`
	// The completed months before this one that decide which plan fits, up to three.
	History []UsageHistoryEntry `json:"history"`
	// The cost of all the organization's connections this month, in `Currency`. Null unless the token
	// may read costs (`viewCosts`) in every workspace.
	TrackedSpend *Decimal `json:"trackedSpend,omitempty"`
}

// UsageHistoryEntry is a part of [Usage].
type UsageHistoryEntry struct {
	// The month, such as `2026-06`.
	Month string `json:"month"`
	// How many cost records collected in the month counted toward the plan's monthly limit.
	CollectedRecordCount int64 `json:"collectedRecordCount"`
	// How much cost data was collected in the month, in bytes.
	CollectedBytes int64 `json:"collectedBytes"`
	// The cost of all the organization's connections in the month. Null unless the token may read
	// costs (`viewCosts`) in every workspace.
	TrackedSpend *Decimal `json:"trackedSpend,omitempty"`
}

// User is what [Client.GetUser] answers.
type User struct {
	// The member's ID.
	ID string `json:"id"`
	// The member's email address, in lower case.
	Email string `json:"email"`
	// The member's first name.
	FirstName string `json:"firstName"`
	// The member's last name.
	LastName string `json:"lastName"`
	// The member's role in the organization: `viewer`, `editor`, `integrationOwner` or `owner`.
	Role OrganizationRole `json:"role"`
	// Where the user stands in the organization: `invited`, `active`, `suspended` or `removed`.
	Status UserStatus `json:"status"`
	// When the user was added to the organization. For a person who was invited, that is when they
	// were first invited, also after they were removed and invited back.
	CreatedAt time.Time `json:"createdAt"`
	// When the member last signed in. Null when they never have, and in the answer to an invitation
	// when the token may not view users (`viewUsers`).
	LastLoginAt *time.Time `json:"lastLoginAt,omitempty"`
	// When the invitation stops working. Null once the person has joined. A person removed before
	// joining keeps the time of their last invitation.
	InvitationExpiresAt *time.Time `json:"invitationExpiresAt,omitempty"`
	// Whether the invitation's email went out: `sent`, or `failed` when the member was saved but the
	// mail server did not take the email. Inviting the person again is then a conflict; send the
	// invitation again from the console, under Settings, Users. Only the answer to inviting a user
	// says it. It is not kept, so it is null everywhere else.
	InvitationEmailStatus *InvitationEmailStatus `json:"invitationEmailStatus,omitempty"`
}

// VirtualTag is what [Client.GetVirtualTag] answers.
type VirtualTag struct {
	// The virtual tag's ID.
	ID string `json:"id"`
	// The workspace the virtual tag is in.
	WorkspaceID string `json:"workspaceId"`
	// The virtual tag's key, which reports show as its name.
	Key string `json:"key"`
	// What the virtual tag is for, in the words of whoever keeps it. Null when it has none.
	Description *string `json:"description,omitempty"`
	// The value of cost that no tag key and no rule gives one. Null when such cost has none.
	DefaultValue *string `json:"defaultValue,omitempty"`
	// The providers' tag keys read before the rules, in order. The first one that holds a value gives
	// the virtual tag its value.
	ProviderTagKeys []string `json:"providerTagKeys"`
	// The rules, in order, for cost that no tag key gives a value. The first one that matches gives
	// its value.
	Rules []VirtualTagRule `json:"rules"`
	// The spellings that read as one value, whether a tag key, a rule or the default gave them.
	ValueMappings []VirtualTagValueMapping `json:"valueMappings"`
	// The member who answers for the virtual tag. Null when none is named or the account is gone.
	OwnerUserID *string `json:"ownerUserId,omitempty"`
	// When the virtual tag was created.
	CreatedAt time.Time `json:"createdAt"`
	// When the definition last changed. A new owner does not count. Null before the first change.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`

	// ETag is the version this answer holds, for [IfMatch]. Empty on one read from a list.
	ETag string `json:"-"`
}

func (v *VirtualTag) setETag(etag string) { v.ETag = etag }

// VirtualTagPreview is what [Client.PreviewVirtualTag] answers.
type VirtualTagPreview struct {
	// The cost over the window, in `Currency`. Null when the window holds more than one currency and
	// the workspace converts none.
	TotalCost *Decimal `json:"totalCost,omitempty"`
	// The currency of the amounts, as an ISO 4217 code. Null when the window holds more than one
	// currency and the workspace converts none.
	Currency *string `json:"currency,omitempty"`
	// The first day of the window. As YYYY-MM-DD.
	StartDate string `json:"startDate"`
	// The last day of the window, itself included. As YYYY-MM-DD.
	EndDate string `json:"endDate"`
	// The cost of each value the virtual tag would have, the largest first and at most 50. Cost that
	// no tag key and no rule matches has a null `value`, even when the virtual tag has a default.
	Values []VirtualTagPreviewValue `json:"values"`
	// The cost of all values that `Values` leaves out, together. Zero when it leaves out none. Null
	// when the window holds more than one currency and the workspace converts none.
	OtherCost *Decimal `json:"otherCost,omitempty"`
	// The first day the plan lets you read, when the window began before it. Null when the whole
	// window was read. As YYYY-MM-DD.
	HistoryStartDate *string `json:"historyStartDate,omitempty"`
	// How the amounts were converted between currencies.
	CurrencyConversion CurrencyConversionSummary `json:"currencyConversion"`
	// What each rule matches and how much of it the tag keys and rules before it already took, in
	// `RulesCurrency` and in the order of the rules.
	Rules []VirtualTagRuleOverlap `json:"rules"`
	// The currency of the amounts in `Rules`, as an ISO 4217 code. Null when the window holds no cost.
	RulesCurrency *string `json:"rulesCurrency,omitempty"`
}

// VirtualTagPreviewValue is a part of [VirtualTagPreview].
type VirtualTagPreviewValue struct {
	// The value. Null for the cost that no tag key and no rule matches.
	Value *string `json:"value,omitempty"`
	// The billing currency of the cost, as an ISO 4217 code. Null unless the window holds more than
	// one currency and the workspace converts none, which gives each value a row for each currency.
	Currency *string `json:"currency,omitempty"`
	// The cost the value has over the window.
	Cost Decimal `json:"cost"`
}

// VirtualTagRule is a part of [VirtualTag].
type VirtualTagRule struct {
	// The value the rule gives the cost it matches.
	Value string `json:"value"`
	// Which cost the rule matches, as the cost filter document in a JSON string.
	Filter string `json:"filter"`
}

// VirtualTagRuleClaim is a part of [VirtualTagRuleOverlap].
type VirtualTagRuleClaim struct {
	// The place in `rules` of the earlier rule, counted from 0. Null for the tag keys, which are read
	// before any rule.
	RuleIndex *int `json:"ruleIndex,omitempty"`
	// The part of the matched cost that it takes.
	Cost Decimal `json:"cost"`
}

// VirtualTagRuleOverlap is a part of [VirtualTagPreview].
type VirtualTagRuleOverlap struct {
	// The rule's place in `rules`, counted from 0.
	RuleIndex int `json:"ruleIndex"`
	// The cost the rule's filter matches, whether or not the rule gives it its value.
	MatchedCost Decimal `json:"matchedCost"`
	// The part of the matched cost that this rule gives its value.
	ClaimedCost Decimal `json:"claimedCost"`
	// The tag keys and rules before it that give the rest of the matched cost a value.
	EarlierClaims []VirtualTagRuleClaim `json:"earlierClaims"`
}

// VirtualTagRuleRequest is a part of [CreateVirtualTagRequest].
type VirtualTagRuleRequest struct {
	// The value the rule gives the cost it matches. At most 256 characters. Required.
	Value string `json:"value"`
	// Which cost the rule matches, as CQL such as `costs.provider = 'aws' AND costs.region LIKE
	// 'eu-%'` or as the cost filter document in a JSON string. `OR` is refused, so write each
	// alternative as a rule of its own. A segment, a connection, tag compliance and a lookup column
	// are refused too. All rules together hold at most 50 conditions, and the definition's keys,
	// values and filter values together at most 32 KiB. Required.
	Filter string `json:"filter"`
}

// VirtualTagValueMapping is a part of [VirtualTag].
type VirtualTagValueMapping struct {
	// The values that read as one, in lower case.
	Spellings []string `json:"spellings"`
	// The value they read as.
	Value string `json:"value"`
}

// VirtualTagValueMappingRequest is a part of [CreateVirtualTagRequest].
type VirtualTagValueMappingRequest struct {
	// The values that read as one, whatever their case, each of at most 256 characters. They are kept
	// in lower case, each once. No other entry may name the same one. At least 1 and at most 100.
	// Required.
	Spellings []string `json:"spellings"`
	// The value they read as. At most 256 characters. Required.
	Value string `json:"value"`
}

// WebhookChannel is a part of [NotificationChannel].
type WebhookChannel struct {
	// The host of the address the events are posted to, with its port when it names one. The rest of
	// the address can hold a credential and is not shown.
	URLHost string `json:"urlHost"`
	// Whether the deliveries are signed.
	HasSigningSecret bool `json:"hasSigningSecret"`
	// The secret that signs the deliveries, when none was sent and Costnative made one. Only the first
	// answer to the create shows it, never a repeat with the same `Idempotency-Key`, so keep it.
	SigningSecret *string `json:"signingSecret,omitempty"`
	// The event types the webhook is sent without being named for them. `connection_stale` and
	// `credit_runway` reach every webhook, listed here or not.
	EventTypes []EventType `json:"eventTypes"`
}

// WebhookChannelRequest is a part of [CreateNotificationChannelRequest].
type WebhookChannelRequest struct {
	// The public `https` address the events are posted to. Its path can hold a credential, so an
	// answer shows its host alone. Required.
	URL string `json:"url"`
	// The secret that signs the deliveries, which is `whsec_` followed by the padded base64 of 24 to
	// 64 random bytes. Left out, Costnative makes one and answers it once. Null is refused, because it
	// reads as no secret at all. No read shows it.
	SigningSecret *string `json:"signingSecret,omitempty"`
	// The event types the webhook is sent without being named for them, such as
	// `savings_finding_status`. Every type but `cost_alert_not_evaluated`, which reaches the channels
	// its cost alert names. `connection_stale` and `credit_runway` reach every webhook, chosen or not.
	// Left out, none is chosen.
	EventTypes *[]EventType `json:"eventTypes,omitempty"`
}

// WidgetChangesOptions is a part of [WidgetOptions].
type WidgetChangesOptions struct {
	// The dimensions the changes are broken down by, one level each, in order. Null when they are the
	// widget's own grouping, or the service and the account where it has none.
	GroupBy []ReportGrouping `json:"groupBy,omitzero"`
	// How many items the first level lists for rises, and as many for falls. Null reads as `10`.
	Limit *int `json:"limit,omitempty"`
	// The smallest change shown, up or down, in the report's currency. Null when every change is.
	MinAmount *Decimal `json:"minAmount,omitempty"`
	// The smallest change shown, up or down, in percent of the cost before. Null when every change is.
	MinPercent *float64 `json:"minPercent,omitempty"`
	// Which changes are shown: `both`, `increases` or `decreases`. Null reads as `both`.
	Direction *ChangeDirection `json:"direction,omitempty"`
	// How the changes are laid out: a `tree`, or a `table` of the deepest level with its full path.
	// Null reads as `tree`.
	Layout *ChangeLayout `json:"layout,omitempty"`
}

// WidgetChangesOptionsRequest is a part of [WidgetOptionsRequest].
type WidgetChangesOptionsRequest struct {
	// The dimensions the changes are broken down by, one level each, in order. Left out, they are the
	// widget's own grouping, or the service and the account where it has none. From 1 to 4.
	GroupBy *[]ReportGroupingRequest `json:"groupBy,omitempty"`
	// How many items the first level lists for rises, and as many for falls. Left out, it is `10`.
	// From 5 to 20.
	Limit *int `json:"limit,omitempty"`
	// The smallest change shown, up or down, in the report's currency. Zero or more.
	MinAmount *Decimal `json:"minAmount,omitempty"`
	// The smallest change shown, up or down, in percent of the cost before. Zero or more.
	MinPercent *float64 `json:"minPercent,omitempty"`
	// Which changes are shown: `both`, `increases` or `decreases`. Left out, it is `both`.
	Direction *ChangeDirection `json:"direction,omitempty"`
	// How the changes are laid out: a `tree`, or a `table` of the deepest level with its full path.
	// Left out, it is `tree`.
	Layout *ChangeLayout `json:"layout,omitempty"`
}

// WidgetChartOptions is a part of [WidgetOptions].
type WidgetChartOptions struct {
	// Whether the chart shows its legend. Null reads as `true`.
	ShowLegend *bool `json:"showLegend,omitempty"`
	// How many groups the chart draws, with the others added together as one. Null reads as `8`.
	Limit *int `json:"limit,omitempty"`
}

// WidgetChartOptionsRequest is a part of [WidgetOptionsRequest].
type WidgetChartOptionsRequest struct {
	// Whether the chart shows its legend. Left out, it does.
	ShowLegend *bool `json:"showLegend,omitempty"`
	// How many groups the chart draws, with the others added together as one. Left out, it is `8`.
	// From 1 to 8.
	Limit *int `json:"limit,omitempty"`
}

// WidgetKPIOptions is a part of [WidgetOptions].
type WidgetKPIOptions struct {
	// The figure shown: `total`, `average` for each bin, the report's `formula` or `unitCost`, a
	// `calculation`, or `forecast`, where the cost will land at the end of the current month whatever
	// the window. Null reads as `total`.
	Figure *KPIFigure `json:"figure,omitempty"`
	// The workspace's calculation the widget shows. Null for every figure but `calculation`.
	CalculationID *string `json:"calculationId,omitempty"`
}

// WidgetKPIOptionsRequest is a part of [WidgetOptionsRequest].
type WidgetKPIOptionsRequest struct {
	// The figure shown: `total`, `average` for each bin, the report's `formula` or `unitCost`, a
	// `calculation`, or `forecast`, where the cost will land at the end of the current month whatever
	// the window. Left out, it is `total`.
	Figure *KPIFigure `json:"figure,omitempty"`
	// The workspace's calculation the widget shows. Required with `calculation` and refused with every
	// other figure.
	CalculationID *string `json:"calculationId,omitempty"`
}

// WidgetOptions is a part of [CostReportWidget].
type WidgetOptions struct {
	// The colors the chart draws in: `default`, `muted`, `vivid` or `monochrome`. Null reads as
	// `default`.
	Palette *ChartPalette `json:"palette,omitempty"`
	// How the table is laid out. Null when nothing of it was chosen.
	Table *WidgetTableOptions `json:"table,omitempty"`
	// The window, bin and comparison the widget reads in place of the dashboard's. Null when it
	// follows the dashboard.
	Range *WidgetRange `json:"range,omitempty"`
	// Whether the widget is split by the dashboard's `groupBy` in place of its report's, where the
	// dashboard has one. Null reads as `false`.
	UseDashboardGrouping *bool `json:"useDashboardGrouping,omitempty"`
	// How the chart is drawn. Null when nothing of it was chosen.
	Chart *WidgetChartOptions `json:"chart,omitempty"`
	// What the widget shows when drawn as `KPI`. Null when nothing of it was chosen.
	KPI *WidgetKPIOptions `json:"kpi,omitempty"`
	// What the widget shows when drawn as `Changes`. Null when nothing of it was chosen.
	Changes *WidgetChangesOptions `json:"changes,omitempty"`
}

// WidgetOptionsRequest is a part of [CostReportWidgetRequest].
type WidgetOptionsRequest struct {
	// The colors the chart draws in: `default`, `muted`, `vivid` or `monochrome`.
	Palette *ChartPalette `json:"palette,omitempty"`
	// How the table is laid out.
	Table *WidgetTableOptionsRequest `json:"table,omitempty"`
	// The window, bin and comparison the widget reads in place of the dashboard's.
	Range *WidgetRangeRequest `json:"range,omitempty"`
	// Whether the widget is split by the dashboard's `groupBy` in place of its report's, where the
	// dashboard has one.
	UseDashboardGrouping *bool `json:"useDashboardGrouping,omitempty"`
	// How the chart is drawn.
	Chart *WidgetChartOptionsRequest `json:"chart,omitempty"`
	// What the widget shows when drawn as `KPI`.
	KPI *WidgetKPIOptionsRequest `json:"kpi,omitempty"`
	// What the widget shows when drawn as `Changes`.
	Changes *WidgetChangesOptionsRequest `json:"changes,omitempty"`
}

// WidgetPosition is a part of [DashboardWidget].
type WidgetPosition struct {
	// The column of the widget's left edge, counted from 0 on a grid of 12 columns.
	X int `json:"x"`
	// The row of the widget's top edge, counted from 0.
	Y int `json:"y"`
	// How many of the grid's 12 columns the widget spans.
	Width int `json:"width"`
	// How many rows the widget spans.
	Height int `json:"height"`
}

// WidgetPositionRequest is a part of [CreateDashboardWidgetRequest].
type WidgetPositionRequest struct {
	// The column of the widget's left edge, counted from 0 on a grid of 12 columns. `X` and `Width`
	// together are at most 12. Left out, it is `0`.
	X *int `json:"x,omitempty"`
	// The row of the widget's top edge, counted from 0. Left out, it is `0`.
	Y *int `json:"y,omitempty"`
	// How many of the grid's 12 columns the widget spans. From 1 to 12. Required.
	Width int `json:"width"`
	// How many rows the widget spans. At least 1. Required.
	Height int `json:"height"`
}

// WidgetRange is a part of [WidgetOptions].
type WidgetRange struct {
	// The widget's own window as a named range, such as `last30Days`, or `custom` for the days of
	// `StartDate` and `EndDate`. Null when it is the dashboard's.
	DateRange *DateRange `json:"dateRange,omitempty"`
	// The first day of a custom window. Null for a named range. As YYYY-MM-DD.
	StartDate *string `json:"startDate,omitempty"`
	// The last day of a custom window, itself included. Null for a named range. As YYYY-MM-DD.
	EndDate *string `json:"endDate,omitempty"`
	// How the widget's cost is split over time, such as `day` or `month`. Null when it is the
	// dashboard's.
	Granularity *Granularity `json:"granularity,omitempty"`
	// What the widget compares with: `previousPeriod`, the period before, or `samePeriodLastYear`, the
	// same days a year earlier. Null when the report's own comparison holds.
	ComparisonMode *ComparisonMode `json:"comparisonMode,omitempty"`
}

// WidgetRangeRequest is a part of [WidgetOptionsRequest].
type WidgetRangeRequest struct {
	// The widget's own window as a named range, such as `last30Days`, or `custom` for the days of
	// `StartDate` and `EndDate`. Left out, it is the dashboard's.
	DateRange *DateRange `json:"dateRange,omitempty"`
	// The first day of a custom window. Required with `custom`, refused otherwise. As YYYY-MM-DD.
	StartDate *string `json:"startDate,omitempty"`
	// The last day of a custom window, itself included. Required with `custom`, refused otherwise. As
	// YYYY-MM-DD.
	EndDate *string `json:"endDate,omitempty"`
	// How the widget's cost is split over time, such as `day` or `month`. `hour` needs a window of at
	// most 31 days within the last 62. Left out, it is the dashboard's.
	Granularity *Granularity `json:"granularity,omitempty"`
	// What the widget compares with: `previousPeriod`, the period before, or `samePeriodLastYear`, the
	// same days a year earlier. Left out, the report's own comparison holds. `none` and `custom` are
	// refused.
	ComparisonMode *ComparisonMode `json:"comparisonMode,omitempty"`
}

// WidgetTableOptions is a part of [WidgetOptions].
type WidgetTableOptions struct {
	// The table's layout: `group` lists each group beside the period before, `period` has one column
	// for each bin, and `rows` lists the cost by date. Null reads as `group`.
	View *WidgetTableView `json:"view,omitempty"`
	// What the groups are ordered by: `cost`, `change`, `changePercent` or `name`. Null reads as
	// `cost`.
	Sort *WidgetTableSort `json:"sort,omitempty"`
	// The order: `ascending` or `descending`. Null reads as `descending`.
	SortDirection *SortDirection `json:"sortDirection,omitempty"`
	// Whether groups that cost nothing are left out. Null reads as `false`.
	HideEmptyRows *bool `json:"hideEmptyRows,omitempty"`
	// How many groups the table lists, with the others added together as one for each currency. Null
	// when it lists them all.
	Limit *int `json:"limit,omitempty"`
	// How many decimal places an amount shows. Null when it shows as many as its currency has.
	Decimals *int `json:"decimals,omitempty"`
	// Whether the table shows the cost of the period before. Null reads as `false`.
	ShowPreviousCost *bool `json:"showPreviousCost,omitempty"`
	// Whether the table shows the change from the period before. Null reads as `false`.
	ShowChange *bool `json:"showChange,omitempty"`
	// Whether the table shows the change from the period before in percent. Null reads as `false`.
	ShowChangePercent *bool `json:"showChangePercent,omitempty"`
}

// WidgetTableOptionsRequest is a part of [WidgetOptionsRequest].
type WidgetTableOptionsRequest struct {
	// The table's layout: `group` lists each group beside the period before, `period` has one column
	// for each bin, and `rows` lists the cost by date. Left out, it is `group`.
	View *WidgetTableView `json:"view,omitempty"`
	// What the groups are ordered by: `cost`, `change`, `changePercent` or `name`. Left out, it is
	// `cost`.
	Sort *WidgetTableSort `json:"sort,omitempty"`
	// The order: `ascending` or `descending`. Left out, it is `descending`.
	SortDirection *SortDirection `json:"sortDirection,omitempty"`
	// Whether groups that cost nothing are left out.
	HideEmptyRows *bool `json:"hideEmptyRows,omitempty"`
	// How many groups the table lists, with the others added together as one for each currency. Left
	// out, it lists them all. From 1 to 100.
	Limit *int `json:"limit,omitempty"`
	// How many decimal places an amount shows. Left out, as many as its currency has. From 0 to 4.
	Decimals *int `json:"decimals,omitempty"`
	// Whether the table shows the cost of the period before.
	ShowPreviousCost *bool `json:"showPreviousCost,omitempty"`
	// Whether the table shows the change from the period before.
	ShowChange *bool `json:"showChange,omitempty"`
	// Whether the table shows the change from the period before in percent.
	ShowChangePercent *bool `json:"showChangePercent,omitempty"`
}

// Workspace is what [Client.GetWorkspace] answers.
type Workspace struct {
	// The workspace's ID.
	ID string `json:"id"`
	// The workspace's name.
	Name string `json:"name"`
	// The workspace's currency, as an ISO 4217 code such as `EUR`: what every figure is converted into
	// while conversion is on, and what a figure is shown in where none is billed while it is off.
	Currency string `json:"currency"`
	// Whether every figure is converted into the workspace's `Currency`. Off, figures keep their
	// billing currency.
	IsCurrencyConversionEnabled bool `json:"isCurrencyConversionEnabled"`
	// Which exchange rate converts a charge while conversion is on: `monthlyAverage`, the ECB average
	// over the charge's month, or `transactionDate`, the ECB rate on the charge's day. An exchange
	// rate policy agreed with Costnative decides in its place: `GET
	// /v1/workspaces/{workspaceId}/exchange-rate-policy` answers the one that counts.
	ConversionMethod ExchangeRateMethod `json:"conversionMethod"`
	// Whether Costnative collects from the workspace's connections on its own schedule. Off, a
	// connection is still collected on request, and on schedule while another workspace syncs it.
	IsCollectionEnabled bool `json:"isCollectionEnabled"`
	// Whether the workspace's effective cost figures spread AWS Savings Plan and Reserved Instance
	// discounts evenly across each day's eligible usage. Billed figures, connection totals and
	// commitment coverage stay the same.
	SpreadCommitmentDiscounts bool `json:"spreadCommitmentDiscounts"`
	// How the workspace's figures show a Kubernetes cluster's idle capacity: `off` as a line of its
	// own, `byCluster` and `byNode` shared each day among what ran on the cluster or the node, in
	// proportion to its cost. A cluster's total and the Kubernetes efficiency figures stay the same.
	IdleCapacitySpread IdleCapacitySpread `json:"idleCapacitySpread"`
	// The IANA time zone the workspace's calendar follows, such as `Europe/Berlin`: its "today", its
	// budget and alert periods and the default of its report schedules.
	TimeZone string `json:"timeZone"`
	// What a new cost report in the workspace starts from for every part its request leaves out: what
	// it counts, its window and how it splits the cost over time.
	ReportDefaults WorkspaceReportDefaults `json:"reportDefaults"`
	// The workspace's default dashboard, which Costnative marks and lists ahead of the others. The one
	// a team's members open after signing in is their team's own, on its workspace access. Null when
	// there is none, or when the token may not see it.
	DefaultDashboardID *string `json:"defaultDashboardId,omitempty"`
	// Whether anomaly detection leaves out marketplace charges.
	AnomaliesExcludeMarketplace bool `json:"anomaliesExcludeMarketplace"`
	// Whether anomaly detection leaves out commitment fees: reservation and Savings Plan purchases and
	// their recurring fees.
	AnomaliesExcludeCommitmentFees bool `json:"anomaliesExcludeCommitmentFees"`
	// The smallest rise over the usual cost that notifies of an anomaly, for a lasting increase what
	// it adds a month, in the currency the workspace shows its figures in. `0` notifies of every
	// anomaly.
	AnomalyNotificationThreshold Decimal `json:"anomalyNotificationThreshold"`
	// Whether anyone is notified of the workspace's anomalies. Off, they are still found and listed.
	IsAnomalyNotificationEnabled bool `json:"isAnomalyNotificationEnabled"`
	// The notification channels that hear of the workspace's anomalies. Empty when they are notified
	// in Costnative alone.
	AnomalyChannelIDs []string `json:"anomalyChannelIds"`
	// How many days before its end a commitment counts as expiring and the workspace is notified. From
	// 7 to 180.
	CommitmentExpiryNoticeDays int `json:"commitmentExpiryNoticeDays"`
	// The notification channels that hear of the workspace's expiring commitments. Empty when they are
	// notified in Costnative alone.
	CommitmentExpiryChannelIDs []string `json:"commitmentExpiryChannelIds"`
	// The day of the month, in the workspace's calendar, on which each saved cost report keeps a copy
	// of the month before. The live figures go on following the providers' corrections. From 1 to 28.
	RecordDay int `json:"recordDay"`
	// What the workspace's words mean, such as which tag is the team, as an Owner wrote it in
	// Costnative for every AI assistant connected to the workspace. No request changes it. Null when
	// there is none, and always null in a list of workspaces.
	AssistantTerms *string `json:"assistantTerms,omitempty"`
	// How many connections the workspace has, those switched off in it included.
	ConnectionCount int `json:"connectionCount"`
	// When the workspace was created.
	CreatedAt time.Time `json:"createdAt"`
	// When the workspace last changed. Null before the first change.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`

	// ETag is the version this answer holds, for [IfMatch]. Empty on one read from a list.
	ETag string `json:"-"`
}

func (v *Workspace) setETag(etag string) { v.ETag = etag }

// WorkspaceConnection is what [Client.GetWorkspaceConnection] answers.
type WorkspaceConnection struct {
	// The ID of the connection's place in this workspace, which the workspace connection requests
	// take. Not the connection's own ID.
	ID string `json:"id"`
	// The workspace the connection is added to.
	WorkspaceID string `json:"workspaceId"`
	// The connection's ID.
	ConnectionID string `json:"connectionId"`
	// The connection's name.
	ConnectionName string `json:"connectionName"`
	// The provider's key, such as `aws`.
	Provider ProviderKey `json:"provider"`
	// Whether the workspace reads the connection's cost. Off, none of it counts in the workspace.
	IsEnabled bool `json:"isEnabled"`
	// The accounts the workspace reads, by the provider's own IDs. In the order of the IDs. Null when
	// it reads the whole connection, and never empty.
	AccountIDs []string `json:"accountIds,omitzero"`
	// When the connection was added to the workspace.
	CreatedAt time.Time `json:"createdAt"`
}

// WorkspaceReportDefaults is a part of [Workspace].
type WorkspaceReportDefaults struct {
	// The window a new report opens with, as a named range such as `last30Days`. Never `custom`.
	DateRange DateRange `json:"dateRange"`
	// How a new report splits its cost over time, such as `day`, `month` or `cumulative`, a running
	// total.
	Granularity Granularity `json:"granularity"`
	// Whether new reports count credits, such as promotional credits.
	IncludeCredits bool `json:"includeCredits"`
	// Whether new reports count refunds and corrections.
	IncludeRefunds bool `json:"includeRefunds"`
	// Whether new reports count tax.
	IncludeTax bool `json:"includeTax"`
	// Which cost new reports count: `billed`, `effective`, `list` or `contracted`.
	CostBasis CostBasis `json:"costBasis"`
	// Whether new reports show a forecast for the days to come.
	ShowForecast bool `json:"showForecast"`
	// What new reports show beside their window: `previousPeriod`, `samePeriodLastYear` or `none`.
	ComparisonMode ComparisonMode `json:"comparisonMode"`
	// Whether new reports show, beside the billed cost, an estimate for the days a connection billed
	// by the month has not billed yet, and whether the workspace's forecast (`/v1/costs/forecast`)
	// counts it.
	ShowEstimates bool `json:"showEstimates"`
	// How new reports grouped by `segment` show shared cost: `split` between the segments, or
	// `shownOnItsOwn` as unallocated cost.
	SharedCostDisplay SharedCostDisplay `json:"sharedCostDisplay"`
	// The saved filter of the workspace that a new report in Costnative opens with, unless the
	// member's team sets another. Members can take it off, so it does not limit what they see, and a
	// report created through the API does not take it. Null when there is none.
	SavedFilterID *string `json:"savedFilterId,omitempty"`
}

// WorkspaceReportDefaultsRequest is a part of [CreateWorkspaceRequest].
type WorkspaceReportDefaultsRequest struct {
	// The window a new report opens with, as a named range such as `last30Days`. A new workspace
	// starts with `throughMonthEnd`.
	DateRange *SavedDateRange `json:"dateRange,omitempty"`
	// How a new report splits its cost over time, such as `day` or `month`. A new workspace starts
	// with `cumulative`, a running total. `hour` is refused with a `DateRange` that can be longer than
	// 31 days, with a comparison of `samePeriodLastYear`, and with any comparison of `lastMonth`.
	Granularity *Granularity `json:"granularity,omitempty"`
	// Whether new reports count credits, such as promotional credits. A new workspace starts with
	// `false`.
	IncludeCredits *bool `json:"includeCredits,omitempty"`
	// Whether new reports count refunds and corrections. A new workspace starts with `false`.
	IncludeRefunds *bool `json:"includeRefunds,omitempty"`
	// Whether new reports count tax. A new workspace starts with `true`.
	IncludeTax *bool `json:"includeTax,omitempty"`
	// Which cost new reports count: `billed`, `effective`, `list` or `contracted`. A new workspace
	// starts with `effective`.
	CostBasis *CostBasis `json:"costBasis,omitempty"`
	// Whether new reports show a forecast for the days to come. A new workspace starts with `true`.
	ShowForecast *bool `json:"showForecast,omitempty"`
	// What new reports show beside their window: `previousPeriod`, `samePeriodLastYear` or `none`. A
	// new workspace starts with `previousPeriod`.
	ComparisonMode *WorkspaceComparisonMode `json:"comparisonMode,omitempty"`
	// Whether new reports show, beside the billed cost, an estimate for the days a connection billed
	// by the month has not billed yet, and whether the workspace's forecast (`/v1/costs/forecast`)
	// counts it. A new workspace starts with `true`.
	ShowEstimates *bool `json:"showEstimates,omitempty"`
	// How new reports grouped by `segment` show shared cost: `split` divides each shared segment's
	// cost between the other segments, and `shownOnItsOwn` leaves it as unallocated cost. A new
	// workspace starts with `split`.
	SharedCostDisplay *SharedCostDisplay `json:"sharedCostDisplay,omitempty"`
}

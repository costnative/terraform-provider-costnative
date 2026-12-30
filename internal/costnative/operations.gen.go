// Code generated from the Public API document. DO NOT EDIT.

package costnative

import (
	"context"
	"iter"
	"net/http"
	"net/url"
	"time"
)

// Account

var opGetMe = operation{name: "GetMe", method: http.MethodGet, path: "/v1/me"}

// GetMe returns the organization, the workspace and the capabilities of the token that sends the
// request, and the workspace to use when none is named.
//
// Needs any valid token.
//
// It sends `GET /v1/me`.
func (c *Client) GetMe(ctx context.Context, opts ...RequestOption) (*Me, error) {
	return send[Me](ctx, c, opGetMe, call{}, opts)
}

// AI usage

var opSendAIUsage = operation{name: "SendAIUsage", method: http.MethodPost, path: "/v1/ai-usage"}

// SendAIUsage adds the tokens your own application used to the token's workspace, by day, feature,
// team, customer and environment. The cost is yours when you send one, and otherwise the tokens at the
// maker's list price. A model without a known price has no cost. Both are estimates and never part of
// a bill, report or budget. A request sent twice counts once, so give each call its own time. A label
// longer than 256 characters or holding an @ is stored empty. It takes a workspace token: an
// organization token is refused with 403.
//
// Needs a token with `sendAiUsage` on the workspace.
//
// It sends `POST /v1/ai-usage`.
func (c *Client) SendAIUsage(ctx context.Context, body SendAIUsageRequest, opts ...RequestOption) (*AIUsageReceipt, error) {
	return send[AIUsageReceipt](ctx, c, opSendAIUsage, call{body: body}, opts)
}

var opSendAIUsageMetrics = operation{name: "SendAIUsageMetrics", method: http.MethodPost, path: "/v1/ai-usage/otlp/v1/metrics"}

// SendAIUsageMetrics accepts an OpenTelemetry metrics export (OTLP over HTTP, protobuf or JSON,
// optionally gzip-compressed) from Claude Code or Codex and adds its tokens and estimated cost to the
// token's workspace, by day. Point the tool's metrics exporter at this URL. It counts
// `claude_code.token.usage`, `claude_code.cost.usage` and `codex.turn.token_usage`, and ignores every
// other metric. Codex sends no cost, so its tokens are estimated at the model's list price, and have
// no estimate where a price is missing. It keeps only the model and the team, and from Claude Code
// alone also the query source, agent, skill, repository name and reasoning effort. A request sent
// twice counts once. Data points it refuses, such as cumulative ones or ones older than seven days,
// are named in `PartialSuccess`. Codex's `total` and `reasoning_output` repeat its other token types
// and are skipped without being named. The answer comes in the format of the request, protobuf or
// JSON. It takes a workspace token: an organization token is refused with 403.
//
// Needs a token with `sendAiUsage` on the workspace.
//
// It sends `POST /v1/ai-usage/otlp/v1/metrics`.
func (c *Client) SendAIUsageMetrics(ctx context.Context, body AIUsageMetricsExport, opts ...RequestOption) (*AIUsageMetrics, error) {
	return send[AIUsageMetrics](ctx, c, opSendAIUsageMetrics, call{body: body}, opts)
}

// Allocation

var opCreateAllocationRule = operation{name: "CreateAllocationRule", method: http.MethodPost, path: "/v1/allocation-rules", idempotencyKey: true}

// CreateAllocationRule: Create an allocation rule.
//
// Needs a token with `manageCostAllocation` on the workspace.
//
// It sends `POST /v1/allocation-rules` and takes [IdempotencyKey].
func (c *Client) CreateAllocationRule(ctx context.Context, body CreateAllocationRuleRequest, opts ...RequestOption) (*AllocationRule, error) {
	workspaceID, err := c.requireWorkspace(body.WorkspaceID)
	if err != nil {
		return nil, err
	}
	body.WorkspaceID = workspaceID
	return send[AllocationRule](ctx, c, opCreateAllocationRule, call{body: body}, opts)
}

var opCreateLookupTable = operation{name: "CreateLookupTable", method: http.MethodPost, path: "/v1/lookup-tables", idempotencyKey: true}

// CreateLookupTable: Create a lookup table.
//
// Needs a token with `manageCostAllocation` on the workspace.
//
// It sends `POST /v1/lookup-tables` and takes [IdempotencyKey].
func (c *Client) CreateLookupTable(ctx context.Context, body CreateLookupTableRequest, opts ...RequestOption) (*LookupTable, error) {
	workspaceID, err := c.requireWorkspace(body.WorkspaceID)
	if err != nil {
		return nil, err
	}
	body.WorkspaceID = workspaceID
	return send[LookupTable](ctx, c, opCreateLookupTable, call{body: body}, opts)
}

var opCreateSegment = operation{name: "CreateSegment", method: http.MethodPost, path: "/v1/segments", idempotencyKey: true}

// CreateSegment creates a direct segment, which a team in Costnative or a name owns, or a shared one,
// whose cost is split across direct segments. The body names exactly one of `Name` and `TeamID`.
// Refused with 409 conflict when the workspace has a segment with the same owner, product and cost
// center, or a shared one with the same name.
//
// Needs a token with `manageCostAllocation` on the workspace.
//
// It sends `POST /v1/segments` and takes [IdempotencyKey].
func (c *Client) CreateSegment(ctx context.Context, body CreateSegmentRequest, opts ...RequestOption) (*Segment, error) {
	workspaceID, err := c.requireWorkspace(body.WorkspaceID)
	if err != nil {
		return nil, err
	}
	body.WorkspaceID = workspaceID
	return send[Segment](ctx, c, opCreateSegment, call{body: body}, opts)
}

var opDeleteAllocationRule = operation{name: "DeleteAllocationRule", method: http.MethodDelete, path: "/v1/allocation-rules/{allocationRuleId}", ifMatch: true}

// DeleteAllocationRule: Allocation is evaluated at query time, so removing a rule restates every past
// month immediately.
//
// Needs a token with `manageCostAllocation` on the workspace.
//
// It sends `DELETE /v1/allocation-rules/{allocationRuleId}` and takes [IfMatch].
func (c *Client) DeleteAllocationRule(ctx context.Context, allocationRuleID string, opts ...RequestOption) error {
	return exec(ctx, c, opDeleteAllocationRule, call{ids: []string{allocationRuleID}}, opts)
}

var opDeleteLookupTable = operation{name: "DeleteLookupTable", method: http.MethodDelete, path: "/v1/lookup-tables/{lookupTableId}", ifMatch: true}

// DeleteLookupTable removes the table with its entries and patterns. Refused with 409 in_use while an
// allocation rule, cost report, dashboard, budget, cost alert, report schedule or saved filter reads
// one of its columns.
//
// Needs a token with `manageCostAllocation` on the workspace.
//
// It sends `DELETE /v1/lookup-tables/{lookupTableId}` and takes [IfMatch].
func (c *Client) DeleteLookupTable(ctx context.Context, lookupTableID string, opts ...RequestOption) error {
	return exec(ctx, c, opDeleteLookupTable, call{ids: []string{lookupTableID}}, opts)
}

var opDeleteSegment = operation{name: "DeleteSegment", method: http.MethodDelete, path: "/v1/segments/{segmentId}", ifMatch: true}

// DeleteSegment: Refused with 409 in_use while any rule still assigns cost to it, any budget measures
// it, a shared segment's split names it, or an allocation rule, cost report, dashboard, budget, cost
// alert, report schedule, saved filter or calculation filters to it.
//
// Needs a token with `manageCostAllocation` on the workspace.
//
// It sends `DELETE /v1/segments/{segmentId}` and takes [IfMatch].
func (c *Client) DeleteSegment(ctx context.Context, segmentID string, opts ...RequestOption) error {
	return exec(ctx, c, opDeleteSegment, call{ids: []string{segmentID}}, opts)
}

var opGetAllocationCoverage = operation{name: "GetAllocationCoverage", method: http.MethodGet, path: "/v1/allocation/coverage", defaultWorkspace: true, needsWorkspace: true}

// GetAllocationCoverageParams is the query of [Client.GetAllocationCoverage]. A field left at its zero
// value is not sent.
type GetAllocationCoverageParams struct {
	// The workspace whose cost is allocated. Empty, it is the client's default workspace
	// ([WithWorkspaceID]). Required.
	WorkspaceID string
	// The days read, by name, such as `lastMonth`, or `custom` for `StartDate` and `EndDate`. A named
	// range ends on the day the workspace's time zone shows now, and the answer holds the dates it
	// stands for. Without it and without dates, the read covers `last30Days`. A window covers at most
	// 366 days.
	DateRange DateRange
	// The first day read. Both dates are sent together, alone or with `dateRange=custom`, and refused
	// with any other `DateRange`. A window covers at most 366 days. As YYYY-MM-DD.
	StartDate string
	// The last day read, itself included, not before `StartDate`. Both dates are sent together, alone
	// or with `dateRange=custom`, and refused with any other `DateRange`. A window covers at most 366
	// days. As YYYY-MM-DD.
	EndDate string
	// Which cost is allocated: `billed`, or `effective`, which spreads a commitment's price over the
	// usage it covers. `list` and `contracted` are refused, since cost is not allocated on them. Left
	// out, it is the workspace's report default, or effective cost where that default is one of those
	// two.
	CostBasis CostBasis
}

func (p GetAllocationCoverageParams) query() url.Values {
	q := url.Values{}
	setText(q, "workspaceId", p.WorkspaceID)
	setText(q, "dateRange", p.DateRange)
	setText(q, "startDate", p.StartDate)
	setText(q, "endDate", p.EndDate)
	setText(q, "costBasis", p.CostBasis)
	return q
}

// GetAllocationCoverage answers the cost the saved rules allocate in the window, per currency and
// segment, on billed or effective cost, whichever `CostBasis` names or the workspace's reports default
// to.
//
// Needs a token with `viewCostAllocation` on the workspace.
//
// It sends `GET /v1/allocation/coverage`.
func (c *Client) GetAllocationCoverage(ctx context.Context, params GetAllocationCoverageParams, opts ...RequestOption) (*AllocationCoverage, error) {
	return send[AllocationCoverage](ctx, c, opGetAllocationCoverage, call{query: params.query()}, opts)
}

var opGetAllocationRule = operation{name: "GetAllocationRule", method: http.MethodGet, path: "/v1/allocation-rules/{allocationRuleId}"}

// GetAllocationRule returns one allocation rule as the list of rules answers it.
//
// Needs a token with `viewCostAllocation` on the workspace.
//
// It sends `GET /v1/allocation-rules/{allocationRuleId}`.
func (c *Client) GetAllocationRule(ctx context.Context, allocationRuleID string, opts ...RequestOption) (*AllocationRule, error) {
	return send[AllocationRule](ctx, c, opGetAllocationRule, call{ids: []string{allocationRuleID}}, opts)
}

var opGetLookupTable = operation{name: "GetLookupTable", method: http.MethodGet, path: "/v1/lookup-tables/{lookupTableId}"}

// GetLookupTable: Get a lookup table with its entries and patterns.
//
// Needs a token with `viewCostAllocation` on the workspace.
//
// It sends `GET /v1/lookup-tables/{lookupTableId}`.
func (c *Client) GetLookupTable(ctx context.Context, lookupTableID string, opts ...RequestOption) (*LookupTable, error) {
	return send[LookupTable](ctx, c, opGetLookupTable, call{ids: []string{lookupTableID}}, opts)
}

var opGetSegment = operation{name: "GetSegment", method: http.MethodGet, path: "/v1/segments/{segmentId}"}

// GetSegment returns one segment, a shared one with its split, as the list of segments answers it.
//
// Needs a token with `viewCostAllocation` on the workspace.
//
// It sends `GET /v1/segments/{segmentId}`.
func (c *Client) GetSegment(ctx context.Context, segmentID string, opts ...RequestOption) (*Segment, error) {
	return send[Segment](ctx, c, opGetSegment, call{ids: []string{segmentID}}, opts)
}

var opListAllocationRules = operation{name: "ListAllocationRules", method: http.MethodGet, path: "/v1/allocation-rules", defaultWorkspace: true, needsWorkspace: true, largestPage: 100}

// ListAllocationRulesParams is the query of [Client.ListAllocationRules]. A field left at its zero
// value is not sent.
type ListAllocationRulesParams struct {
	// The workspace whose rules are listed. Empty, it is the client's default workspace
	// ([WithWorkspaceID]). Required.
	WorkspaceID string
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListAllocationRulesParams) query() url.Values {
	q := url.Values{}
	setText(q, "workspaceId", p.WorkspaceID)
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListAllocationRules returns the workspace's rules in compiled precedence order, paged. The order is
// the meaning of the set, so reading every page in turn is also the export.
//
// Needs a token with `viewCostAllocation` on the workspace.
//
// It sends `GET /v1/allocation-rules`.
func (c *Client) ListAllocationRules(ctx context.Context, params ListAllocationRulesParams, opts ...RequestOption) (*Page[AllocationRule], error) {
	return send[Page[AllocationRule]](ctx, c, opListAllocationRules, call{query: params.query()}, opts)
}

// AllAllocationRules walks every page of [Client.ListAllocationRules] and yields its items one by one.
// An error ends it.
func (c *Client) AllAllocationRules(ctx context.Context, params ListAllocationRulesParams, opts ...RequestOption) iter.Seq2[AllocationRule, error] {
	return walk[AllocationRule](ctx, c, opListAllocationRules, call{query: params.query()}, opts)
}

var opListLookupTables = operation{name: "ListLookupTables", method: http.MethodGet, path: "/v1/lookup-tables", defaultWorkspace: true, needsWorkspace: true, largestPage: 100}

// ListLookupTablesParams is the query of [Client.ListLookupTables]. A field left at its zero value is
// not sent.
type ListLookupTablesParams struct {
	// The workspace whose lookup tables are listed. Empty, it is the client's default workspace
	// ([WithWorkspaceID]). Required.
	WorkspaceID string
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListLookupTablesParams) query() url.Values {
	q := url.Values{}
	setText(q, "workspaceId", p.WorkspaceID)
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListLookupTables returns the workspace's lookup tables by name, paged, each without its entries.
//
// Needs a token with `viewCostAllocation` on the workspace.
//
// It sends `GET /v1/lookup-tables`.
func (c *Client) ListLookupTables(ctx context.Context, params ListLookupTablesParams, opts ...RequestOption) (*Page[LookupTable], error) {
	return send[Page[LookupTable]](ctx, c, opListLookupTables, call{query: params.query()}, opts)
}

// AllLookupTables walks every page of [Client.ListLookupTables] and yields its items one by one. An
// error ends it.
func (c *Client) AllLookupTables(ctx context.Context, params ListLookupTablesParams, opts ...RequestOption) iter.Seq2[LookupTable, error] {
	return walk[LookupTable](ctx, c, opListLookupTables, call{query: params.query()}, opts)
}

var opListSegments = operation{name: "ListSegments", method: http.MethodGet, path: "/v1/segments", defaultWorkspace: true, needsWorkspace: true, largestPage: 100}

// ListSegmentsParams is the query of [Client.ListSegments]. A field left at its zero value is not
// sent.
type ListSegmentsParams struct {
	// The workspace whose segments are listed. Empty, it is the client's default workspace
	// ([WithWorkspaceID]). Required.
	WorkspaceID string
	// Lists only the items whose name, team, product and cost center holds every word of the search,
	// in any order, case ignored. A blank search lists every item; one longer than 200 characters is
	// refused.
	Search string
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListSegmentsParams) query() url.Values {
	q := url.Values{}
	setText(q, "workspaceId", p.WorkspaceID)
	setText(q, "search", p.Search)
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListSegments returns the segments cost can be assigned to in a workspace, paged: the direct ones by
// product and cost center, then the shared ones.
//
// Needs a token with `viewCostAllocation` on the workspace.
//
// It sends `GET /v1/segments`.
func (c *Client) ListSegments(ctx context.Context, params ListSegmentsParams, opts ...RequestOption) (*Page[Segment], error) {
	return send[Page[Segment]](ctx, c, opListSegments, call{query: params.query()}, opts)
}

// AllSegments walks every page of [Client.ListSegments] and yields its items one by one. An error ends
// it.
func (c *Client) AllSegments(ctx context.Context, params ListSegmentsParams, opts ...RequestOption) iter.Seq2[Segment, error] {
	return walk[Segment](ctx, c, opListSegments, call{query: params.query()}, opts)
}

var opPreviewAllocationRule = operation{name: "PreviewAllocationRule", method: http.MethodPost, path: "/v1/allocation-rules/preview"}

// PreviewAllocationRule computes what the rule would move without creating it, on billed cost, so
// compare its percentages with the allocation coverage of `CostBasis` `billed`. Allocation is
// evaluated at query time, so enabling a rule restates history immediately. With `AllocationRuleID` it
// previews an edit of that rule, which answers 404 when the workspace has no such rule. It reads the
// workspace's committed cost, so it needs `viewCosts` as a cost read does.
//
// Needs a token with `viewCosts` and `viewCostAllocation` on the workspace.
//
// It sends `POST /v1/allocation-rules/preview`.
func (c *Client) PreviewAllocationRule(ctx context.Context, body PreviewAllocationRuleRequest, opts ...RequestOption) (*AllocationRulePreview, error) {
	workspaceID, err := c.requireWorkspace(body.WorkspaceID)
	if err != nil {
		return nil, err
	}
	body.WorkspaceID = workspaceID
	return send[AllocationRulePreview](ctx, c, opPreviewAllocationRule, call{body: body}, opts)
}

var opTraceCostLine = operation{name: "TraceCostLine", method: http.MethodPost, path: "/v1/allocation/trace"}

// TraceCostLine: What the workspace's virtual tags and allocation rules make of one cost line you
// type: each virtual tag's value and the tag key, rule or default that gave it, the rule and segment
// that claim the line, and each lookup table column's value with the tag, entry, pattern or default
// that gave it, and, for a pool split by a business metric, the line's group and each segment's share
// of it or why it stays undistributed. With `DraftVirtualTagID` it also traces the draft of that tag
// the console saved, which needs `manageTags`; with `CandidateRule` it says whether an unsaved rule
// would claim the line at its priority, which needs what the rule preview needs of its filter. It
// reads no cost but the quantity a split by measured usage needs, and writes nothing. 409 when
// `DraftVirtualTagID` names a tag without a draft.
//
// Needs a token with `viewCostAllocation` on the workspace for every line, `manageTags` too to trace a
// tag's draft (draftVirtualTagId), and `viewCosts` too to try an unsaved rule (candidateRule).
//
// It sends `POST /v1/allocation/trace`.
func (c *Client) TraceCostLine(ctx context.Context, body TraceCostLineRequest, opts ...RequestOption) (*CostLineTrace, error) {
	workspaceID, err := c.requireWorkspace(body.WorkspaceID)
	if err != nil {
		return nil, err
	}
	body.WorkspaceID = workspaceID
	return send[CostLineTrace](ctx, c, opTraceCostLine, call{body: body}, opts)
}

var opUpdateAllocationRule = operation{name: "UpdateAllocationRule", method: http.MethodPatch, path: "/v1/allocation-rules/{allocationRuleId}", ifMatch: true}

// UpdateAllocationRule changes the fields the body names, and a field left out keeps its value. A rule
// always has each of them, so null is refused. isEnabled turns the rule on or off in one write with
// the other fields. Rules are read at query time, so a change restates every past month at once.
//
// Needs a token with `manageCostAllocation` on the workspace.
//
// It sends `PATCH /v1/allocation-rules/{allocationRuleId}` and takes [IfMatch].
func (c *Client) UpdateAllocationRule(ctx context.Context, allocationRuleID string, body UpdateAllocationRuleRequest, opts ...RequestOption) (*AllocationRule, error) {
	return send[AllocationRule](ctx, c, opUpdateAllocationRule, call{ids: []string{allocationRuleID}, body: body}, opts)
}

var opUpdateLookupTable = operation{name: "UpdateLookupTable", method: http.MethodPatch, path: "/v1/lookup-tables/{lookupTableId}", ifMatch: true}

// UpdateLookupTable changes the fields the body names, and a field left out keeps its value. Columns,
// entries and patterns are each replaced whole. Columns in another order keep each entry's values, and
// a change that adds, renames or removes a column needs the entries and patterns the table has, with a
// value for every column. A null filter applies the table to every row, and an empty list of entries
// or patterns removes them all. Lookups are read at query time, so a change restates every past month
// that reads the table. Refused with 409 in_use when it removes or renames a column an allocation
// rule, cost report, dashboard, budget, cost alert, report schedule or saved filter reads.
//
// Needs a token with `manageCostAllocation` on the workspace.
//
// It sends `PATCH /v1/lookup-tables/{lookupTableId}` and takes [IfMatch].
func (c *Client) UpdateLookupTable(ctx context.Context, lookupTableID string, body UpdateLookupTableRequest, opts ...RequestOption) (*LookupTable, error) {
	return send[LookupTable](ctx, c, opUpdateLookupTable, call{ids: []string{lookupTableID}, body: body}, opts)
}

var opUpdateSegment = operation{name: "UpdateSegment", method: http.MethodPatch, path: "/v1/segments/{segmentId}", ifMatch: true}

// UpdateSegment changes the fields the body names, and a field left out keeps its value. Either kind
// of segment takes a name and anomaly channels, a direct one a team, a product and a cost center, and
// a shared one a split, which is replaced whole. A team takes the place of a direct segment's name and
// a name that of its team, so send one of them. Null is taken for a field the segment has no value in,
// which changes nothing, and for a team or a name beside the other.
//
// Needs a token with `manageCostAllocation` on the workspace.
//
// It sends `PATCH /v1/segments/{segmentId}` and takes [IfMatch].
func (c *Client) UpdateSegment(ctx context.Context, segmentID string, body UpdateSegmentRequest, opts ...RequestOption) (*Segment, error) {
	return send[Segment](ctx, c, opUpdateSegment, call{ids: []string{segmentID}, body: body}, opts)
}

// Anomalies

var opGetAnomaly = operation{name: "GetAnomaly", method: http.MethodGet, path: "/v1/anomalies/{anomalyId}"}

// GetAnomaly returns one detected cost anomaly as the list of anomalies answers it. An anomaly the
// token may not read answers 404, as one that does not exist does.
//
// Needs a token with `viewAnomalies`; a workspace token reads one of its own workspace only.
//
// It sends `GET /v1/anomalies/{anomalyId}`.
func (c *Client) GetAnomaly(ctx context.Context, anomalyID string, opts ...RequestOption) (*Anomaly, error) {
	return send[Anomaly](ctx, c, opGetAnomaly, call{ids: []string{anomalyID}}, opts)
}

var opListAnomalies = operation{name: "ListAnomalies", method: http.MethodGet, path: "/v1/anomalies", defaultWorkspace: true, largestPage: 100}

// ListAnomaliesParams is the query of [Client.ListAnomalies]. A field left at its zero value is not
// sent.
type ListAnomaliesParams struct {
	// Only the anomalies of this workspace. Empty, it is the client's default workspace
	// ([WithWorkspaceID]), and without one those of every workspace the token can view.
	WorkspaceID string
	// Only the anomalies in the cost of these connections. Repeat the parameter for several. Left out,
	// those in the cost of every connection. At most 100. At most 100 values.
	ConnectionIDs []string
	// Only the anomalies of one of these severities: `low`, `medium`, `high` or `critical`. Repeat the
	// parameter for several. Left out, those of every severity. At most 4 values.
	Severities []AnomalySeverity
	// Only the anomalies in one of these statuses: `open`, `acknowledged`, `archived` or `ignored`.
	// Repeat the parameter for several. Left out, those in every status. At most 4 values.
	Statuses []AnomalyStatus
	// Only the anomalies whose `anomalyDate` is this day or later. As YYYY-MM-DD.
	StartDate string
	// Only the anomalies whose `anomalyDate` is this day or earlier. Not before `StartDate`. As
	// YYYY-MM-DD.
	EndDate string
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListAnomaliesParams) query() url.Values {
	q := url.Values{}
	setText(q, "workspaceId", p.WorkspaceID)
	setTexts(q, "connectionIds", p.ConnectionIDs)
	setTexts(q, "severities", p.Severities)
	setTexts(q, "statuses", p.Statuses)
	setText(q, "startDate", p.StartDate)
	setText(q, "endDate", p.EndDate)
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListAnomalies returns detected cost anomalies, newest charge date first. With workspaceId, only that
// workspace's; an unknown workspaceId, or one of connectionIds not linked to it, answers 404, and a
// workspace the token may not view anomalies in answers 403. An unknown ID in connectionIds answers
// 404.
//
// Needs a token with `viewAnomalies`; a workspace token lists its own workspace only.
//
// It sends `GET /v1/anomalies`.
func (c *Client) ListAnomalies(ctx context.Context, params ListAnomaliesParams, opts ...RequestOption) (*Page[Anomaly], error) {
	return send[Page[Anomaly]](ctx, c, opListAnomalies, call{query: params.query()}, opts)
}

// AllAnomalies walks every page of [Client.ListAnomalies] and yields its items one by one. An error
// ends it.
func (c *Client) AllAnomalies(ctx context.Context, params ListAnomaliesParams, opts ...RequestOption) iter.Seq2[Anomaly, error] {
	return walk[Anomaly](ctx, c, opListAnomalies, call{query: params.query()}, opts)
}

var opUpdateAnomaly = operation{name: "UpdateAnomaly", method: http.MethodPatch, path: "/v1/anomalies/{anomalyId}", ifMatch: true}

// UpdateAnomaly sets the status of an anomaly, whatever it is now: acknowledges, archives, ignores or
// reopens it, and answers it as it is then. Setting a status clears the `StatusReason` of an anomaly
// Costnative archived, and acknowledging an acknowledged one sets a new `AcknowledgedAt`. Detection no
// longer changes the status afterwards. A body without a status changes nothing.
//
// Needs a token with `acknowledgeAnomaly` on the workspace.
//
// It sends `PATCH /v1/anomalies/{anomalyId}` and takes [IfMatch].
func (c *Client) UpdateAnomaly(ctx context.Context, anomalyID string, body UpdateAnomalyRequest, opts ...RequestOption) (*Anomaly, error) {
	return send[Anomaly](ctx, c, opUpdateAnomaly, call{ids: []string{anomalyID}, body: body}, opts)
}

// Audit log

var opListAuditLogs = operation{name: "ListAuditLogs", method: http.MethodGet, path: "/v1/audit-logs", largestPage: 100}

// ListAuditLogsParams is the query of [Client.ListAuditLogs]. A field left at its zero value is not
// sent.
type ListAuditLogsParams struct {
	// Only the entries of these events, such as `budget.updated`. Repeat the parameter for several.
	// Left out, those of every event. At most 277 values.
	EventNames []AuditLogEventName
	// Only the entries about these kinds of object, such as `budget`. Repeat the parameter for
	// several. Left out, those about every kind. At most 39 values.
	ObjectTypes []AuditLogObjectType
	// Only what was done to this object, by its ID, such as a budget's; one that is not the
	// organization's matches nothing.
	ObjectID string
	// Only what this member did; a user who is not a member matches nothing.
	ActorUserID string
	// Only what these kinds of actor did. Repeat the parameter for several. An entry recorded before
	// its actor's kind was stored matches none but partner, when a partner's manager acted.
	ActorTypes []AuditLogActorType
	// Only what was done to this member.
	TargetUserID string
	// The first instant listed, included, as RFC 3339.
	From *time.Time
	// The first instant not listed, as RFC 3339: an event at exactly this instant is left out, so one
	// interval's to can be the next one's from without listing an event twice.
	To *time.Time
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListAuditLogsParams) query() url.Values {
	q := url.Values{}
	setTexts(q, "eventNames", p.EventNames)
	setTexts(q, "objectTypes", p.ObjectTypes)
	setText(q, "objectId", p.ObjectID)
	setText(q, "actorUserId", p.ActorUserID)
	setTexts(q, "actorTypes", p.ActorTypes)
	setText(q, "targetUserId", p.TargetUserID)
	setValue(q, "from", p.From)
	setValue(q, "to", p.To)
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListAuditLogs returns the organization's audit log, newest first: what members, API tokens and the
// system changed.
//
// Needs an organization token with `viewAuditLog`.
//
// It sends `GET /v1/audit-logs`.
func (c *Client) ListAuditLogs(ctx context.Context, params ListAuditLogsParams, opts ...RequestOption) (*Page[AuditLogEntry], error) {
	return send[Page[AuditLogEntry]](ctx, c, opListAuditLogs, call{query: params.query()}, opts)
}

// AllAuditLogs walks every page of [Client.ListAuditLogs] and yields its items one by one. An error
// ends it.
func (c *Client) AllAuditLogs(ctx context.Context, params ListAuditLogsParams, opts ...RequestOption) iter.Seq2[AuditLogEntry, error] {
	return walk[AuditLogEntry](ctx, c, opListAuditLogs, call{query: params.query()}, opts)
}

// BigQuery

var opGetBigQueryJob = operation{name: "GetBigQueryJob", method: http.MethodGet, path: "/v1/bigquery/jobs/{jobId}", defaultWorkspace: true, needsWorkspace: true}

// GetBigQueryJobParams is the query of [Client.GetBigQueryJob]. A field left at its zero value is not
// sent.
type GetBigQueryJobParams struct {
	// The workspace that reads the job's project. Empty, it is the client's default workspace
	// ([WithWorkspaceID]). Required.
	WorkspaceID string
	// The project the job ran in. A job id is unique only within a project and location. Required.
	ProjectID string
	// The location the job ran in, as the list names it, such as `US`. Required.
	Location string
}

func (p GetBigQueryJobParams) query() url.Values {
	q := url.Values{}
	setText(q, "workspaceId", p.WorkspaceID)
	setText(q, "projectId", p.ProjectID)
	setText(q, "location", p.Location)
	return q
}

// GetBigQueryJob returns one finished query job with what it cost and, only where its connection
// turned statements on, its statement, the tables it read and its stages, read from Google for this
// request and neither stored nor logged. A job not kept for a project the workspace reads answers 404.
//
// Needs a token with `viewCosts` on the workspace.
//
// It sends `GET /v1/bigquery/jobs/{jobId}`.
func (c *Client) GetBigQueryJob(ctx context.Context, jobID string, params GetBigQueryJobParams, opts ...RequestOption) (*BigQueryJobDetail, error) {
	return send[BigQueryJobDetail](ctx, c, opGetBigQueryJob, call{ids: []string{jobID}, query: params.query()}, opts)
}

var opListBigQueryJobs = operation{name: "ListBigQueryJobs", method: http.MethodGet, path: "/v1/bigquery/jobs", defaultWorkspace: true, needsWorkspace: true, largestPage: 100}

// ListBigQueryJobsParams is the query of [Client.ListBigQueryJobs]. A field left at its zero value is
// not sent.
type ListBigQueryJobsParams struct {
	// The workspace whose projects' jobs are listed. Empty, it is the client's default workspace
	// ([WithWorkspaceID]). Required.
	WorkspaceID string
	// The days read, by name, such as `lastMonth`, or `custom` for `StartDate` and `EndDate`. A named
	// range ends on the day the workspace's time zone shows now, and the answer holds the dates it
	// stands for. Without it and without dates, the read covers `last30Days`. The days are the UTC
	// days the jobs were created on. Jobs are kept 35 days, so a window holds at most that many.
	DateRange DateRange
	// The first day read. Both dates are sent together, alone or with `dateRange=custom`, and refused
	// with any other `DateRange`. The days are the UTC days the jobs were created on. Jobs are kept 35
	// days, so a window holds at most that many. As YYYY-MM-DD.
	StartDate string
	// The last day read, itself included, not before `StartDate`. Both dates are sent together, alone
	// or with `dateRange=custom`, and refused with any other `DateRange`. The days are the UTC days
	// the jobs were created on. Jobs are kept 35 days, so a window holds at most that many. As
	// YYYY-MM-DD.
	EndDate string
	// Groups the jobs by the value of a label, one row per value: label:<key>, with a label key of at
	// most 142 characters, such as `label:node_id` for dbt's. Left out, each row is one job.
	GroupBy string
	// What the rows are ordered by, highest first: their cost, or the slot-hours they used per
	// tebibyte billed.
	Sort BigQueryJobSort
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListBigQueryJobsParams) query() url.Values {
	q := url.Values{}
	setText(q, "workspaceId", p.WorkspaceID)
	setText(q, "dateRange", p.DateRange)
	setText(q, "startDate", p.StartDate)
	setText(q, "endDate", p.EndDate)
	setText(q, "groupBy", p.GroupBy)
	setText(q, "sort", p.Sort)
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListBigQueryJobs returns the finished query jobs of the Google Cloud projects the workspace's
// connections name for their BigQuery jobs, with each job's share of the day's billed query cost and
// the slot-hours it used per tebibyte billed, job by job or grouped by a label. The rows are ordered
// by sort, highest first, and jobs that tie are newest first. It lists at most 500 rows over its
// pages, and meta totals every job, the failed or stopped ones, and the query cost no job explains.
//
// Needs a token with `viewCosts` on the workspace.
//
// It sends `GET /v1/bigquery/jobs`.
func (c *Client) ListBigQueryJobs(ctx context.Context, params ListBigQueryJobsParams, opts ...RequestOption) (*BigQueryJobPage, error) {
	return send[BigQueryJobPage](ctx, c, opListBigQueryJobs, call{query: params.query()}, opts)
}

// AllBigQueryJobs walks every page of [Client.ListBigQueryJobs] and yields its items one by one. An
// error ends it.
func (c *Client) AllBigQueryJobs(ctx context.Context, params ListBigQueryJobsParams, opts ...RequestOption) iter.Seq2[BigQueryJobRow, error] {
	return walk[BigQueryJobRow](ctx, c, opListBigQueryJobs, call{query: params.query()}, opts)
}

// Billing

var opGetPlan = operation{name: "GetPlan", method: http.MethodGet, path: "/v1/plan"}

// GetPlan returns the organization's plan, every limit it has, the limits agreed for the organization
// alone, and the published plans to compare with, so you can see what the next one allows.
//
// Needs an organization token with `viewOrganization`.
//
// It sends `GET /v1/plan`.
func (c *Client) GetPlan(ctx context.Context, opts ...RequestOption) (*OrganizationPlan, error) {
	return send[OrganizationPlan](ctx, c, opGetPlan, call{}, opts)
}

var opGetUsage = operation{name: "GetUsage", method: http.MethodGet, path: "/v1/usage"}

// GetUsage returns what the organization used this month, by the numbers its limits are held against,
// so a script can see how much is left before a request is refused. `TrackedSpend`,
// `AverageTrackedSpend` and each history month's `TrackedSpend` are null unless the token reads costs
// across the whole organization: an organization token issued `viewCosts` by a current Owner, or one
// the organization owns. The counts, the currency and `SpendPlanCode` stay readable to every token. A
// null `AverageTrackedSpend` beside a non-null `TrackedSpend` means the average is not measured yet.
//
// Needs an organization token with `viewOrganization`.
//
// It sends `GET /v1/usage`.
func (c *Client) GetUsage(ctx context.Context, opts ...RequestOption) (*Usage, error) {
	return send[Usage](ctx, c, opGetUsage, call{}, opts)
}

// Budgets

var opActivateBudgetVersion = operation{name: "ActivateBudgetVersion", method: http.MethodPost, path: "/v1/budgets/{budgetId}/versions/{versionId}/activate", ifMatch: true}

// ActivateBudgetVersion copies a saved version's amounts into the budget and makes it the active
// version, so later amount edits rewrite it. A budget stores at most 6,000 line amounts, its lines
// times its periods, and a version that would store more is refused with 400. A fired threshold the
// new amounts no longer reach is armed again, as an amount edit does. The budget's spend needs
// viewCosts on the workspace, as reading it does.
//
// Needs a token with `updateBudget` on the workspace.
//
// It sends `POST /v1/budgets/{budgetId}/versions/{versionId}/activate` and takes [IfMatch].
func (c *Client) ActivateBudgetVersion(ctx context.Context, budgetID string, versionID string, opts ...RequestOption) (*Budget, error) {
	return send[Budget](ctx, c, opActivateBudgetVersion, call{ids: []string{budgetID, versionID}}, opts)
}

var opCreateBudget = operation{name: "CreateBudget", method: http.MethodPost, path: "/v1/budgets", idempotencyKey: true}

// CreateBudget creates a budget over a workspace, a segment or a saved cost report: a start date, a
// cadence of N days, weeks, months or years, and one amount for every period or an amount per period,
// with optional alert thresholds on the spend so far or on the forecast for the period's end, and
// notification channels. A usage budget (measure usage) counts one usage unit on a saved cost report's
// rows instead of money, and takes no forecast threshold; a report holds at most one cost and one
// usage budget. A cost budget can split by one cost dimension into up to 50 lines, each one value of
// it with its own amounts, owning team and channels; everything else is each period's amount minus its
// lines. With isOpenEnded false the budget ends after its last stored period. A workspace or segment
// cost budget counts the costBasis chosen, effective when left out. Its spend, status and whether a
// threshold fired need viewCosts on the workspace: without it spendAvailability is restricted.
//
// Needs a token with `createBudget` on the workspace.
//
// It sends `POST /v1/budgets` and takes [IdempotencyKey].
func (c *Client) CreateBudget(ctx context.Context, body CreateBudgetRequest, opts ...RequestOption) (*Budget, error) {
	workspaceID, err := c.requireWorkspace(body.WorkspaceID)
	if err != nil {
		return nil, err
	}
	body.WorkspaceID = workspaceID
	return send[Budget](ctx, c, opCreateBudget, call{body: body}, opts)
}

var opCreateBudgetVersion = operation{name: "CreateBudgetVersion", method: http.MethodPost, path: "/v1/budgets/{budgetId}/versions", ifMatch: true, idempotencyKey: true}

// CreateBudgetVersion saves the budget's amounts as they stand, its periods and its lines', as a named
// version, and returns that version. It keeps its amounts until it is activated; the active version,
// if any, stays active. A budget holds at most 12 versions, which List budget versions answers.
//
// Needs a token with `updateBudget` on the workspace.
//
// It sends `POST /v1/budgets/{budgetId}/versions` and takes [IfMatch] and [IdempotencyKey].
func (c *Client) CreateBudgetVersion(ctx context.Context, budgetID string, body CreateBudgetVersionRequest, opts ...RequestOption) (*BudgetVersionDetail, error) {
	return send[BudgetVersionDetail](ctx, c, opCreateBudgetVersion, call{ids: []string{budgetID}, body: body}, opts)
}

var opDeleteBudget = operation{name: "DeleteBudget", method: http.MethodDelete, path: "/v1/budgets/{budgetId}", ifMatch: true}

// DeleteBudget deletes a budget and its alert configuration.
//
// Needs a token with `deleteBudget` on the workspace.
//
// It sends `DELETE /v1/budgets/{budgetId}` and takes [IfMatch].
func (c *Client) DeleteBudget(ctx context.Context, budgetID string, opts ...RequestOption) error {
	return exec(ctx, c, opDeleteBudget, call{ids: []string{budgetID}}, opts)
}

var opDeleteBudgetVersion = operation{name: "DeleteBudgetVersion", method: http.MethodDelete, path: "/v1/budgets/{budgetId}/versions/{versionId}", ifMatch: true}

// DeleteBudgetVersion deletes a saved version; the budget's amounts stay as they are, even when the
// version was the active one.
//
// Needs a token with `updateBudget` on the workspace.
//
// It sends `DELETE /v1/budgets/{budgetId}/versions/{versionId}` and takes [IfMatch].
func (c *Client) DeleteBudgetVersion(ctx context.Context, budgetID string, versionID string, opts ...RequestOption) error {
	return exec(ctx, c, opDeleteBudgetVersion, call{ids: []string{budgetID, versionID}}, opts)
}

var opGetBudget = operation{name: "GetBudget", method: http.MethodGet, path: "/v1/budgets/{budgetId}"}

// GetBudget returns a specific budget with current spend. Its spend, status and whether a threshold
// fired need viewCosts on the workspace: without it spendAvailability is restricted.
//
// Needs a token with `viewBudgets` on the workspace.
//
// It sends `GET /v1/budgets/{budgetId}`.
func (c *Client) GetBudget(ctx context.Context, budgetID string, opts ...RequestOption) (*Budget, error) {
	return send[Budget](ctx, c, opGetBudget, call{ids: []string{budgetID}}, opts)
}

var opGetBudgetGrid = operation{name: "GetBudgetGrid", method: http.MethodGet, path: "/v1/budgets/{budgetId}/grid"}

// GetBudgetGridParams is the query of [Client.GetBudgetGrid]. A field left at its zero value is not
// sent.
type GetBudgetGridParams struct {
	// A day in the first period shown; omitted starts six periods before the current one. As
	// YYYY-MM-DD.
	StartDate string
	// How many periods to show, 1 to 12.
	PeriodCount *int
	// A saved version whose amounts the budget column shows; omitted shows the live ones.
	BudgetVersionID string
}

func (p GetBudgetGridParams) query() url.Values {
	q := url.Values{}
	setText(q, "startDate", p.StartDate)
	setValue(q, "periodCount", p.PeriodCount)
	setText(q, "budgetVersionId", p.BudgetVersionID)
	return q
}

// GetBudgetGrid returns a cost budget's budget, actual spend through today, forecast and variance for
// its total, each line and everything else, for up to 12 periods, in the live amounts or a saved
// version's. The forecast is the total's alone, for the current period and later ones ending within
// six months, and its two bounds hold about four of five outcomes; more than three months ahead they
// are a rough guide. The actual cost, forecast and variance need viewCosts on the workspace: without
// it they are null and spendAvailability is restricted. A usage budget has no grid and is refused with
// 400. Without startDate it shows the latest periods, none of a budget that ended more than six
// periods ago.
//
// Needs a token with `viewBudgets` on the workspace.
//
// It sends `GET /v1/budgets/{budgetId}/grid`.
func (c *Client) GetBudgetGrid(ctx context.Context, budgetID string, params GetBudgetGridParams, opts ...RequestOption) (*BudgetGrid, error) {
	return send[BudgetGrid](ctx, c, opGetBudgetGrid, call{ids: []string{budgetID}, query: params.query()}, opts)
}

var opGetBudgetVersion = operation{name: "GetBudgetVersion", method: http.MethodGet, path: "/v1/budgets/{budgetId}/versions/{versionId}"}

// GetBudgetVersion returns a saved version with the amounts it keeps, its periods and its lines',
// which activating it copies into the budget.
//
// Needs a token with `viewBudgets` on the workspace.
//
// It sends `GET /v1/budgets/{budgetId}/versions/{versionId}`.
func (c *Client) GetBudgetVersion(ctx context.Context, budgetID string, versionID string, opts ...RequestOption) (*BudgetVersionDetail, error) {
	return send[BudgetVersionDetail](ctx, c, opGetBudgetVersion, call{ids: []string{budgetID, versionID}}, opts)
}

var opListBudgetVersions = operation{name: "ListBudgetVersions", method: http.MethodGet, path: "/v1/budgets/{budgetId}/versions", largestPage: 100}

// ListBudgetVersionsParams is the query of [Client.ListBudgetVersions]. A field left at its zero value
// is not sent.
type ListBudgetVersionsParams struct {
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListBudgetVersionsParams) query() url.Values {
	q := url.Values{}
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListBudgetVersions returns the saved versions of the budget's amounts, oldest first. Get budget
// version answers the amounts of one.
//
// Needs a token with `viewBudgets` on the workspace.
//
// It sends `GET /v1/budgets/{budgetId}/versions`.
func (c *Client) ListBudgetVersions(ctx context.Context, budgetID string, params ListBudgetVersionsParams, opts ...RequestOption) (*Page[BudgetVersion], error) {
	return send[Page[BudgetVersion]](ctx, c, opListBudgetVersions, call{ids: []string{budgetID}, query: params.query()}, opts)
}

// AllBudgetVersions walks every page of [Client.ListBudgetVersions] and yields its items one by one.
// An error ends it.
func (c *Client) AllBudgetVersions(ctx context.Context, budgetID string, params ListBudgetVersionsParams, opts ...RequestOption) iter.Seq2[BudgetVersion, error] {
	return walk[BudgetVersion](ctx, c, opListBudgetVersions, call{ids: []string{budgetID}, query: params.query()}, opts)
}

var opListBudgets = operation{name: "ListBudgets", method: http.MethodGet, path: "/v1/budgets", defaultWorkspace: true, largestPage: 100}

// ListBudgetsParams is the query of [Client.ListBudgets]. A field left at its zero value is not sent.
type ListBudgetsParams struct {
	// Only the budgets of this workspace. Empty, it is the client's default workspace
	// ([WithWorkspaceID]), and without one those of every workspace the token can view.
	WorkspaceID string
	// Lists only the items whose name holds every word of the search, in any order, case ignored. A
	// blank search lists every item; one longer than 200 characters is refused.
	Search string
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListBudgetsParams) query() url.Values {
	q := url.Values{}
	setText(q, "workspaceId", p.WorkspaceID)
	setText(q, "search", p.Search)
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListBudgets returns all budgets, newest first, optionally filtered by workspace. A budget's spend,
// status and whether a threshold fired need viewCosts on its workspace: without it spendAvailability
// is restricted.
//
// Needs a token with `viewBudgets`; a workspace token lists its own workspace only.
//
// It sends `GET /v1/budgets`.
func (c *Client) ListBudgets(ctx context.Context, params ListBudgetsParams, opts ...RequestOption) (*Page[Budget], error) {
	return send[Page[Budget]](ctx, c, opListBudgets, call{query: params.query()}, opts)
}

// AllBudgets walks every page of [Client.ListBudgets] and yields its items one by one. An error ends
// it.
func (c *Client) AllBudgets(ctx context.Context, params ListBudgetsParams, opts ...RequestOption) iter.Seq2[Budget, error] {
	return walk[Budget](ctx, c, opListBudgets, call{query: params.query()}, opts)
}

var opUpdateBudget = operation{name: "UpdateBudget", method: http.MethodPatch, path: "/v1/budgets/{budgetId}", ifMatch: true}

// UpdateBudget changes the fields the body names, in place. A field left out keeps its value. A null
// segmentId or costReportId returns the budget to the whole workspace, a null splitBy removes the
// split with every line, empty lines remove them all, and a null messageNote or notifyUserId removes
// it. The workspace, currency, start date, cadence and measure are fixed once created, and a usage
// budget keeps a cost report. Alerts replace the thresholds: one kept at the same percent and basis
// keeps whether it fired this period. Lines replace the lines by value: a kept value keeps whether it
// fired this period and its amounts in saved versions. Its spend, status and whether a threshold fired
// need viewCosts on the workspace: without it spendAvailability is restricted.
//
// Needs a token with `updateBudget` on the workspace.
//
// It sends `PATCH /v1/budgets/{budgetId}` and takes [IfMatch].
func (c *Client) UpdateBudget(ctx context.Context, budgetID string, body UpdateBudgetRequest, opts ...RequestOption) (*Budget, error) {
	return send[Budget](ctx, c, opUpdateBudget, call{ids: []string{budgetID}, body: body}, opts)
}

// Business metrics

var opCreateBusinessMetric = operation{name: "CreateBusinessMetric", method: http.MethodPost, path: "/v1/business-metrics", idempotencyKey: true}

// CreateBusinessMetric creates a business metric whose values, by the day or by the UTC hour, a cost
// report divides cost by. A workspace holds a bounded number of metrics: past it, the request is
// refused with 422 limit_exceeded.
//
// Needs a token with `manageBusinessMetrics` on the workspace.
//
// It sends `POST /v1/business-metrics` and takes [IdempotencyKey].
func (c *Client) CreateBusinessMetric(ctx context.Context, body CreateBusinessMetricRequest, opts ...RequestOption) (*BusinessMetric, error) {
	workspaceID, err := c.requireWorkspace(body.WorkspaceID)
	if err != nil {
		return nil, err
	}
	body.WorkspaceID = workspaceID
	return send[BusinessMetric](ctx, c, opCreateBusinessMetric, call{body: body}, opts)
}

var opDeleteBusinessMetric = operation{name: "DeleteBusinessMetric", method: http.MethodDelete, path: "/v1/business-metrics/{businessMetricId}", ifMatch: true}

// DeleteBusinessMetric deletes a business metric and its values. A report charting its unit cost goes
// back to cost alone. Refused with 409 while a shared segment splits its cost by the metric.
//
// Needs a token with `manageBusinessMetrics` on the workspace.
//
// It sends `DELETE /v1/business-metrics/{businessMetricId}` and takes [IfMatch].
func (c *Client) DeleteBusinessMetric(ctx context.Context, businessMetricID string, opts ...RequestOption) error {
	return exec(ctx, c, opDeleteBusinessMetric, call{ids: []string{businessMetricID}}, opts)
}

var opDeleteBusinessMetricValues = operation{name: "DeleteBusinessMetricValues", method: http.MethodDelete, path: "/v1/business-metrics/{businessMetricId}/values"}

// DeleteBusinessMetricValuesParams is the query of [Client.DeleteBusinessMetricValues]. A field left
// at its zero value is not sent.
type DeleteBusinessMetricValuesParams struct {
	// The first day deleted, included. Required, so a left-out bound never deletes everything. As
	// YYYY-MM-DD. Required.
	StartDate string
	// The last day deleted, included. Required, so a left-out bound never deletes everything. As
	// YYYY-MM-DD. Required.
	EndDate string
}

func (p DeleteBusinessMetricValuesParams) query() url.Values {
	q := url.Values{}
	setText(q, "startDate", p.StartDate)
	setText(q, "endDate", p.EndDate)
	return q
}

// DeleteBusinessMetricValues deletes every value of a business metric from startDate through endDate,
// both included and both required, and answers how many daily values went. A metric by the hour loses
// the UTC hours of those days with them. Deleted values are gone: a report reads those days as the
// metric's gap fill says. A metric that a source fills, a connection or the workspace's AI usage,
// keeps its values: 409.
//
// Needs a token with `manageBusinessMetrics` on the workspace.
//
// It sends `DELETE /v1/business-metrics/{businessMetricId}/values`.
func (c *Client) DeleteBusinessMetricValues(ctx context.Context, businessMetricID string, params DeleteBusinessMetricValuesParams, opts ...RequestOption) (*BusinessMetricValuesDeleted, error) {
	return send[BusinessMetricValuesDeleted](ctx, c, opDeleteBusinessMetricValues, call{ids: []string{businessMetricID}, query: params.query()}, opts)
}

var opGetBusinessMetric = operation{name: "GetBusinessMetric", method: http.MethodGet, path: "/v1/business-metrics/{businessMetricId}"}

// GetBusinessMetric returns one business metric.
//
// Needs a token with `viewCostReports` on the workspace.
//
// It sends `GET /v1/business-metrics/{businessMetricId}`.
func (c *Client) GetBusinessMetric(ctx context.Context, businessMetricID string, opts ...RequestOption) (*BusinessMetric, error) {
	return send[BusinessMetric](ctx, c, opGetBusinessMetric, call{ids: []string{businessMetricID}}, opts)
}

var opImportBusinessMetricValues = operation{name: "ImportBusinessMetricValues", method: http.MethodPost, path: "/v1/business-metrics/{businessMetricId}/values"}

// ImportBusinessMetricValues stores dated values, each replacing the amount the metric holds for its
// day and labels, so a repeated request changes nothing. A metric by the hour takes the UTC hour of
// each value and rolls each day up from its hours; it keeps the days for good and the hours for 62
// days, so an hour of a day whose hours are gone is refused whole with 422 business_rule_violation. An
// organization stores a bounded number of values across all its metrics: a request that would add past
// it is refused whole with 422 limit_exceeded, and one that only replaces stored values always passes.
// A metric that a source fills, a connection or the workspace's AI usage, takes no import: 409.
//
// Needs a token with `manageBusinessMetrics` on the workspace.
//
// It sends `POST /v1/business-metrics/{businessMetricId}/values`.
func (c *Client) ImportBusinessMetricValues(ctx context.Context, businessMetricID string, body ImportBusinessMetricValuesRequest, opts ...RequestOption) (*BusinessMetricImport, error) {
	return send[BusinessMetricImport](ctx, c, opImportBusinessMetricValues, call{ids: []string{businessMetricID}, body: body}, opts)
}

var opListBusinessMetricValues = operation{name: "ListBusinessMetricValues", method: http.MethodGet, path: "/v1/business-metrics/{businessMetricId}/values", largestPage: 1000}

// ListBusinessMetricValuesParams is the query of [Client.ListBusinessMetricValues]. A field left at
// its zero value is not sent.
type ListBusinessMetricValuesParams struct {
	// The first day listed, included. Omitted, the listing starts at the earliest value. As
	// YYYY-MM-DD.
	StartDate string
	// The last day listed, included. Omitted, the listing ends at the latest value. As YYYY-MM-DD.
	EndDate string
	// `hour` lists an hourly metric's UTC hours on those days, by hour; `day`, the default, lists its
	// days.
	Granularity MetricGranularity
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 1000. A value outside that range is refused.
	Limit int
}

func (p ListBusinessMetricValuesParams) query() url.Values {
	q := url.Values{}
	setText(q, "startDate", p.StartDate)
	setText(q, "endDate", p.EndDate)
	setText(q, "granularity", p.Granularity)
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListBusinessMetricValues returns a business metric's values between two days, both included, by day,
// or by hour for a metric kept by the hour, earliest first and then by labels. `hour` is refused with
// 400 for a metric by the day.
//
// Needs a token with `viewCostReports` on the workspace.
//
// It sends `GET /v1/business-metrics/{businessMetricId}/values`.
func (c *Client) ListBusinessMetricValues(ctx context.Context, businessMetricID string, params ListBusinessMetricValuesParams, opts ...RequestOption) (*Page[BusinessMetricValue], error) {
	return send[Page[BusinessMetricValue]](ctx, c, opListBusinessMetricValues, call{ids: []string{businessMetricID}, query: params.query()}, opts)
}

// AllBusinessMetricValues walks every page of [Client.ListBusinessMetricValues] and yields its items
// one by one. An error ends it.
func (c *Client) AllBusinessMetricValues(ctx context.Context, businessMetricID string, params ListBusinessMetricValuesParams, opts ...RequestOption) iter.Seq2[BusinessMetricValue, error] {
	return walk[BusinessMetricValue](ctx, c, opListBusinessMetricValues, call{ids: []string{businessMetricID}, query: params.query()}, opts)
}

var opListBusinessMetrics = operation{name: "ListBusinessMetrics", method: http.MethodGet, path: "/v1/business-metrics", defaultWorkspace: true, needsWorkspace: true, largestPage: 100}

// ListBusinessMetricsParams is the query of [Client.ListBusinessMetrics]. A field left at its zero
// value is not sent.
type ListBusinessMetricsParams struct {
	// The workspace whose business metrics are listed. Empty, it is the client's default workspace
	// ([WithWorkspaceID]). Required.
	WorkspaceID string
	// Lists only the items whose name holds every word of the search, in any order, case ignored. A
	// blank search lists every item; one longer than 200 characters is refused.
	Search string
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListBusinessMetricsParams) query() url.Values {
	q := url.Values{}
	setText(q, "workspaceId", p.WorkspaceID)
	setText(q, "search", p.Search)
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListBusinessMetrics returns a workspace's business metrics, by name.
//
// Needs a token with `viewCostReports` on the workspace.
//
// It sends `GET /v1/business-metrics`.
func (c *Client) ListBusinessMetrics(ctx context.Context, params ListBusinessMetricsParams, opts ...RequestOption) (*Page[BusinessMetric], error) {
	return send[Page[BusinessMetric]](ctx, c, opListBusinessMetrics, call{query: params.query()}, opts)
}

// AllBusinessMetrics walks every page of [Client.ListBusinessMetrics] and yields its items one by one.
// An error ends it.
func (c *Client) AllBusinessMetrics(ctx context.Context, params ListBusinessMetricsParams, opts ...RequestOption) iter.Seq2[BusinessMetric, error] {
	return walk[BusinessMetric](ctx, c, opListBusinessMetrics, call{query: params.query()}, opts)
}

var opRemoveBusinessMetricSource = operation{name: "RemoveBusinessMetricSource", method: http.MethodDelete, path: "/v1/business-metrics/{businessMetricId}/source"}

// RemoveBusinessMetricSource stops filling a business metric from its connection or the workspace's AI
// usage. Its values stay, and imports are accepted again. A metric with no source answers 204 too.
//
// Needs a token with `manageBusinessMetrics` on the workspace. It also needs an organization token
// with `manageConnections` to remove a source that reads a connection.
//
// It sends `DELETE /v1/business-metrics/{businessMetricId}/source`.
func (c *Client) RemoveBusinessMetricSource(ctx context.Context, businessMetricID string, opts ...RequestOption) error {
	return exec(ctx, c, opRemoveBusinessMetricSource, call{ids: []string{businessMetricID}}, opts)
}

var opSetBusinessMetricSource = operation{name: "SetBusinessMetricSource", method: http.MethodPut, path: "/v1/business-metrics/{businessMetricId}/source"}

// SetBusinessMetricSource fills a business metric every day, in place of any source it has: from one
// of the organization's connections or from the AI usage the workspace's own tools report, as type
// says. Before anything is saved, the source's last seven closed days are read to check the query,
// which can take up to 90 seconds for a connection; nothing is stored by the check. A provider that
// does not answer it in that time is answered 503, and nothing is saved. A saved source reads the
// metric's history from the start and then every day, and the metric takes no import while it stands.
// Sending the query the metric already reads answers the stored source and reads nothing. Each check
// of a connection is one of the 30 connection checks an organization runs an hour, which credential
// tests share, so a client that repeats a request answered 503 spends one more. 201 when the metric
// had no source, 200 when it had one.
//
// Needs a token with `manageBusinessMetrics` on the workspace to set a source, and `viewCosts` too
// where it is the workspace's AI usage. It also needs an organization token with `manageConnections`
// to read a connection, or to replace a source that reads one.
//
// It sends `PUT /v1/business-metrics/{businessMetricId}/source`.
func (c *Client) SetBusinessMetricSource(ctx context.Context, businessMetricID string, body SetBusinessMetricSourceRequest, opts ...RequestOption) (*BusinessMetricSource, error) {
	return send[BusinessMetricSource](ctx, c, opSetBusinessMetricSource, call{ids: []string{businessMetricID}, body: body}, opts)
}

var opUpdateBusinessMetric = operation{name: "UpdateBusinessMetric", method: http.MethodPatch, path: "/v1/business-metrics/{businessMetricId}", ifMatch: true}

// UpdateBusinessMetric changes the fields the body names, and a field left out keeps its value. A
// metric always has each of them, so null is refused. Its label columns and its granularity stay as
// they were created. The unit stays too while a shared segment measures its cost in it: 409.
//
// Needs a token with `manageBusinessMetrics` on the workspace.
//
// It sends `PATCH /v1/business-metrics/{businessMetricId}` and takes [IfMatch].
func (c *Client) UpdateBusinessMetric(ctx context.Context, businessMetricID string, body UpdateBusinessMetricRequest, opts ...RequestOption) (*BusinessMetric, error) {
	return send[BusinessMetric](ctx, c, opUpdateBusinessMetric, call{ids: []string{businessMetricID}, body: body}, opts)
}

// Calculations

var opCreateCalculation = operation{name: "CreateCalculation", method: http.MethodPost, path: "/v1/calculations", idempotencyKey: true}

// CreateCalculation creates a calculation, a figure such as a cache hit rate that any cost report of
// the workspace reads over its own rows. A workspace holds a bounded number of calculations: past it,
// the request is refused with 422 limit_exceeded.
//
// Needs a token with `manageBusinessMetrics` on the workspace.
//
// It sends `POST /v1/calculations` and takes [IdempotencyKey].
func (c *Client) CreateCalculation(ctx context.Context, body CreateCalculationRequest, opts ...RequestOption) (*Calculation, error) {
	workspaceID, err := c.requireWorkspace(body.WorkspaceID)
	if err != nil {
		return nil, err
	}
	body.WorkspaceID = workspaceID
	return send[Calculation](ctx, c, opCreateCalculation, call{body: body}, opts)
}

var opDeleteCalculation = operation{name: "DeleteCalculation", method: http.MethodDelete, path: "/v1/calculations/{calculationId}", ifMatch: true}

// DeleteCalculation deletes a calculation. Refused with 409 in_use, naming them, while cost reports or
// dashboards read it.
//
// Needs a token with `manageBusinessMetrics` on the workspace.
//
// It sends `DELETE /v1/calculations/{calculationId}` and takes [IfMatch].
func (c *Client) DeleteCalculation(ctx context.Context, calculationID string, opts ...RequestOption) error {
	return exec(ctx, c, opDeleteCalculation, call{ids: []string{calculationID}}, opts)
}

var opGetCalculation = operation{name: "GetCalculation", method: http.MethodGet, path: "/v1/calculations/{calculationId}"}

// GetCalculation returns a calculation's definition.
//
// Needs a token with `viewCostReports` on the workspace.
//
// It sends `GET /v1/calculations/{calculationId}`.
func (c *Client) GetCalculation(ctx context.Context, calculationID string, opts ...RequestOption) (*Calculation, error) {
	return send[Calculation](ctx, c, opGetCalculation, call{ids: []string{calculationID}}, opts)
}

var opGetCalculationData = operation{name: "GetCalculationData", method: http.MethodGet, path: "/v1/cost-reports/{costReportId}/calculations/{calculationId}/data"}

// GetCalculationData returns one calculation over a cost report's own rows, in the report's window and
// bin, whether or not the report shows it: each input sums the rows the report reads narrowed by its
// filter. When this token may not read an input, `ErrorMessage` says so and there is no figure. The
// read itself does not fail.
//
// Needs a token with `viewCosts` and `viewCostReports` on the workspace.
//
// It sends `GET /v1/cost-reports/{costReportId}/calculations/{calculationId}/data`.
func (c *Client) GetCalculationData(ctx context.Context, costReportID string, calculationID string, opts ...RequestOption) (*CalculationData, error) {
	return send[CalculationData](ctx, c, opGetCalculationData, call{ids: []string{costReportID, calculationID}}, opts)
}

var opListCalculations = operation{name: "ListCalculations", method: http.MethodGet, path: "/v1/calculations", defaultWorkspace: true, needsWorkspace: true, largestPage: 100}

// ListCalculationsParams is the query of [Client.ListCalculations]. A field left at its zero value is
// not sent.
type ListCalculationsParams struct {
	// The workspace whose calculations are listed. Empty, it is the client's default workspace
	// ([WithWorkspaceID]). Required.
	WorkspaceID string
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListCalculationsParams) query() url.Values {
	q := url.Values{}
	setText(q, "workspaceId", p.WorkspaceID)
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListCalculations returns a workspace's calculations by name.
//
// Needs a token with `viewCostReports` on the workspace.
//
// It sends `GET /v1/calculations`.
func (c *Client) ListCalculations(ctx context.Context, params ListCalculationsParams, opts ...RequestOption) (*Page[Calculation], error) {
	return send[Page[Calculation]](ctx, c, opListCalculations, call{query: params.query()}, opts)
}

// AllCalculations walks every page of [Client.ListCalculations] and yields its items one by one. An
// error ends it.
func (c *Client) AllCalculations(ctx context.Context, params ListCalculationsParams, opts ...RequestOption) iter.Seq2[Calculation, error] {
	return walk[Calculation](ctx, c, opListCalculations, call{query: params.query()}, opts)
}

var opUpdateCalculation = operation{name: "UpdateCalculation", method: http.MethodPatch, path: "/v1/calculations/{calculationId}", ifMatch: true}

// UpdateCalculation changes the fields the body names. A field left out keeps its value and a null
// description clears it. The inputs are replaced whole, and the result is checked as one definition. A
// share link shows its report's calculations as they are saved, so changing the figure of one a live
// link shows reads cost.
//
// Needs a token with `manageBusinessMetrics` on the workspace. It also needs `viewCosts` to change
// what a live share link shows.
//
// It sends `PATCH /v1/calculations/{calculationId}` and takes [IfMatch].
func (c *Client) UpdateCalculation(ctx context.Context, calculationID string, body UpdateCalculationRequest, opts ...RequestOption) (*Calculation, error) {
	return send[Calculation](ctx, c, opUpdateCalculation, call{ids: []string{calculationID}, body: body}, opts)
}

// Commitments

var opGetCommitmentCoverage = operation{name: "GetCommitmentCoverage", method: http.MethodGet, path: "/v1/commitments/coverage", defaultWorkspace: true, needsWorkspace: true}

// GetCommitmentCoverageParams is the query of [Client.GetCommitmentCoverage]. A field left at its zero
// value is not sent.
type GetCommitmentCoverageParams struct {
	// The workspace whose commitments are read. Empty, it is the client's default workspace
	// ([WithWorkspaceID]). Required.
	WorkspaceID string
	// The days read, by name, such as `lastMonth`, or `custom` for `StartDate` and `EndDate`. A named
	// range ends on the day the workspace's time zone shows now, and the answer holds the dates it
	// stands for. Without it and without dates, the read covers `last30Days`.
	DateRange DateRange
	// The first day read. Both dates are sent together, alone or with `dateRange=custom`, and refused
	// with any other `DateRange`. As YYYY-MM-DD.
	StartDate string
	// The last day read, itself included, not before `StartDate`. Both dates are sent together, alone
	// or with `dateRange=custom`, and refused with any other `DateRange`. As YYYY-MM-DD.
	EndDate string
	// The bin each entry of `Series` covers. Coverage has no running total and is not read by the
	// hour, so `cumulative` and `hour` are refused.
	Granularity Granularity
	// The cost filter, as its JSON document or as CQL text such as `costs.provider = 'aws' AND
	// costs.region LIKE 'eu-%'`; the language is described in the documentation's guide Filter with
	// CQL. Omitted means no filter. Unused commitment belongs to no filtered part of the cost, so with
	// a filter `unusedCost` and `utilizationPercent` are null.
	Filter string
	// A saved filter of the workspace to read through, for a filter too long for an address. Refused
	// beside `Filter`. The token also needs `viewCostReports` on the workspace.
	SavedFilterID string
	// What each entry is for beside its provider: `provider` alone, or as `GET /v1/costs` names a
	// dimension, one `subAccount`, `serviceName`, `region`, `commitmentType` or `commitmentId`, the
	// 100 with the largest eligible on-demand value. Unused commitment belongs to no account, service
	// or region, so those groupings state none.
	GroupBy CommitmentGrouping
	// Which usage without a commitment counts as on demand: `eligible`, the usage of the services a
	// commitment covered in the window, or `all`, every usage but Spot and marketplace purchases.
	OnDemandScope OnDemandScope
}

func (p GetCommitmentCoverageParams) query() url.Values {
	q := url.Values{}
	setText(q, "workspaceId", p.WorkspaceID)
	setText(q, "dateRange", p.DateRange)
	setText(q, "startDate", p.StartDate)
	setText(q, "endDate", p.EndDate)
	setText(q, "granularity", p.Granularity)
	setText(q, "filter", p.Filter)
	setText(q, "savedFilterId", p.SavedFilterID)
	setText(q, "groupBy", p.GroupBy)
	setText(q, "onDemandScope", p.OnDemandScope)
	return q
}

// GetCommitmentCoverage returns how much of the workspace's eligible usage commitments covered, the
// effective savings rate and the commitment left unused over a window, per bin, provider and group and
// in total, at amortized cost in the workspace's target currency.
//
// Needs a token with `viewCosts` on the workspace. It also needs `viewCostReports` to read cost
// through a saved filter.
//
// It sends `GET /v1/commitments/coverage`.
func (c *Client) GetCommitmentCoverage(ctx context.Context, params GetCommitmentCoverageParams, opts ...RequestOption) (*CommitmentCoverage, error) {
	return send[CommitmentCoverage](ctx, c, opGetCommitmentCoverage, call{query: params.query()}, opts)
}

var opListCommitments = operation{name: "ListCommitments", method: http.MethodGet, path: "/v1/commitments", defaultWorkspace: true, needsWorkspace: true, largestPage: 100}

// ListCommitmentsParams is the query of [Client.ListCommitments]. A field left at its zero value is
// not sent.
type ListCommitmentsParams struct {
	// The workspace whose commitments are listed. Empty, it is the client's default workspace
	// ([WithWorkspaceID]). Required.
	WorkspaceID string
	// Only the commitments read through a connection of one of these providers. Repeat the parameter
	// for several. Left out, every provider counts. At most 109 values.
	Providers []ProviderKey
	// How close the commitment is to its end: `active`, `expiring` within the workspace's notice
	// period, `expired` or `unknown`. Repeat the parameter for several. Left out, every status counts.
	// At most 4 values.
	Statuses []CommitmentExpiryStatus
	// What the commitment is: `reservation`, `savingsPlan`, `committedUseDiscount` or
	// `consumptionCommitment`. Repeat the parameter for several. Left out, every type counts. At most
	// 4 values.
	Types []CommitmentType
	// The services a commitment is for, as its `serviceName` names them, repeated for several and
	// compared ignoring case. A commitment that names no service, such as a consumption commitment,
	// matches none. At most 50 values. Each value is 1 to 256 characters.
	ServiceNames []string
	// The provider accounts, subscriptions or projects that hold a commitment, as its `accountId`
	// names them, repeated for several and compared ignoring case. At most 50 values. Each value is 1
	// to 256 characters.
	AccountIDs []string
	// The regions a commitment names, as its `region` does, repeated for several and compared ignoring
	// case. A commitment that names no region matches none. At most 50 values. Each value is 1 to 256
	// characters.
	Regions []string
	// How many years the commitment runs: 1, 3 or 5.
	TermYears *int
	// How the commitment is paid: `allUpfront`, `partialUpfront` or `noUpfront`. Repeat the parameter
	// for several. Left out, every way counts, and so does a commitment that states none. At most 3
	// values.
	PaymentOptions []CommitmentPaymentOption
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListCommitmentsParams) query() url.Values {
	q := url.Values{}
	setText(q, "workspaceId", p.WorkspaceID)
	setTexts(q, "providers", p.Providers)
	setTexts(q, "statuses", p.Statuses)
	setTexts(q, "types", p.Types)
	setTexts(q, "serviceNames", p.ServiceNames)
	setTexts(q, "accountIds", p.AccountIDs)
	setTexts(q, "regions", p.Regions)
	setValue(q, "termYears", p.TermYears)
	setTexts(q, "paymentOptions", p.PaymentOptions)
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListCommitments returns the reservations, savings plans and committed use discounts held through the
// workspace's connections, narrowed to the accounts the workspace reads of each, by end date, earliest
// first and those without an end last. It holds at most 5,000: those still running, soonest end first,
// before those that have ended. `meta.unreadConnections` names the Azure connections whose provider
// refused to list theirs, with what to grant.
//
// Needs a token with `viewCosts` on the workspace.
//
// It sends `GET /v1/commitments`.
func (c *Client) ListCommitments(ctx context.Context, params ListCommitmentsParams, opts ...RequestOption) (*CommitmentPage, error) {
	return send[CommitmentPage](ctx, c, opListCommitments, call{query: params.query()}, opts)
}

// AllCommitments walks every page of [Client.ListCommitments] and yields its items one by one. An
// error ends it.
func (c *Client) AllCommitments(ctx context.Context, params ListCommitmentsParams, opts ...RequestOption) iter.Seq2[Commitment, error] {
	return walk[Commitment](ctx, c, opListCommitments, call{query: params.query()}, opts)
}

// Connections

var opCreateConnection = operation{name: "CreateConnection", method: http.MethodPost, path: "/v1/connections", idempotencyKey: true}

// CreateConnection connects a new cloud provider, platform or custom source for cost monitoring.
//
// Needs an organization token with `manageConnections`.
//
// It sends `POST /v1/connections` and takes [IdempotencyKey].
func (c *Client) CreateConnection(ctx context.Context, body CreateConnectionRequest, opts ...RequestOption) (*Connection, error) {
	return send[Connection](ctx, c, opCreateConnection, call{body: body}, opts)
}

var opDeleteConnection = operation{name: "DeleteConnection", method: http.MethodDelete, path: "/v1/connections/{connectionId}", ifMatch: true}

// DeleteConnection removes a connection: its stored credentials are deleted, every workspace stops
// counting it at once, and the cost data it imported is then erased. Reports, budgets and alerts stay.
// This cannot be undone. Refused with 409 concurrency_conflict when another write to the connection
// overtook the delete.
//
// Needs an organization token with `manageConnections`.
//
// It sends `DELETE /v1/connections/{connectionId}` and takes [IfMatch].
func (c *Client) DeleteConnection(ctx context.Context, connectionID string, opts ...RequestOption) error {
	return exec(ctx, c, opDeleteConnection, call{ids: []string{connectionID}}, opts)
}

var opGetConnection = operation{name: "GetConnection", method: http.MethodGet, path: "/v1/connections/{connectionId}"}

// GetConnection returns one connection as the list of connections answers it. A connection the token
// may not read answers 404, as one that does not exist does. A workspace token gets no `ETag`, because
// it cannot change a connection.
//
// Needs a token with `viewConnections`; a workspace token reads one of its own workspace only.
//
// It sends `GET /v1/connections/{connectionId}`.
func (c *Client) GetConnection(ctx context.Context, connectionID string, opts ...RequestOption) (*Connection, error) {
	return send[Connection](ctx, c, opGetConnection, call{ids: []string{connectionID}}, opts)
}

var opGetConnectionCollectionStatus = operation{name: "GetConnectionCollectionStatus", method: http.MethodGet, path: "/v1/connections/{connectionId}/collection-status"}

// GetConnectionCollectionStatus returns one connection's status with its months, newest first, back to
// the plan's history horizon: each month's rows, billed amount per currency, the latest restatement
// and the comparison with the provider's own total, and the days (or months) no committed collection
// covered. Missing means nothing was collected, not that the provider had no cost. Amounts are null,
// with amountsWithheldReason set, unless the token manages connections or reads the whole connection's
// cost; a connection without a provider total says so in providerTotal.status rather than showing 0. A
// connection without a collection status, as a Kubernetes cluster and a metric source have none,
// answers 404.
//
// Needs an organization token with `viewConnections`.
//
// It sends `GET /v1/connections/{connectionId}/collection-status`.
func (c *Client) GetConnectionCollectionStatus(ctx context.Context, connectionID string, opts ...RequestOption) (*CollectionStatus, error) {
	return send[CollectionStatus](ctx, c, opGetConnectionCollectionStatus, call{ids: []string{connectionID}}, opts)
}

var opListCollectionStatus = operation{name: "ListCollectionStatus", method: http.MethodGet, path: "/v1/connections/collection-status", largestPage: 100}

// ListCollectionStatusParams is the query of [Client.ListCollectionStatus]. A field left at its zero
// value is not sent.
type ListCollectionStatusParams struct {
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListCollectionStatusParams) query() url.Values {
	q := url.Values{}
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListCollectionStatus returns every connection of the organization that brings in cost, by name, with
// how its cost arrives (cadence), when it last imported, the day its data covers through, when its
// next delivery is due and whether it is late. Once it is late, Costnative sends the notice
// "Connection out of date". One fed by uploads has no next delivery until its uploads have a rhythm,
// and one that is not collecting has none. Kubernetes clusters are not listed.
//
// Needs an organization token with `viewConnections`.
//
// It sends `GET /v1/connections/collection-status`.
func (c *Client) ListCollectionStatus(ctx context.Context, params ListCollectionStatusParams, opts ...RequestOption) (*Page[CollectionStatusSummary], error) {
	return send[Page[CollectionStatusSummary]](ctx, c, opListCollectionStatus, call{query: params.query()}, opts)
}

// AllCollectionStatus walks every page of [Client.ListCollectionStatus] and yields its items one by
// one. An error ends it.
func (c *Client) AllCollectionStatus(ctx context.Context, params ListCollectionStatusParams, opts ...RequestOption) iter.Seq2[CollectionStatusSummary, error] {
	return walk[CollectionStatusSummary](ctx, c, opListCollectionStatus, call{query: params.query()}, opts)
}

var opListConnectionSyncs = operation{name: "ListConnectionSyncs", method: http.MethodGet, path: "/v1/connections/{connectionId}/syncs", largestPage: 100}

// ListConnectionSyncsParams is the query of [Client.ListConnectionSyncs]. A field left at its zero
// value is not sent.
type ListConnectionSyncsParams struct {
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListConnectionSyncsParams) query() url.Values {
	q := url.Values{}
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListConnectionSyncs returns the connection's newest 100 syncs that have ended, newest first, paged.
// A sync with status partiallyCompleted published incomplete data: rejectedRowCount rows could not be
// imported.
//
// Needs an organization token with `viewConnections`.
//
// It sends `GET /v1/connections/{connectionId}/syncs`.
func (c *Client) ListConnectionSyncs(ctx context.Context, connectionID string, params ListConnectionSyncsParams, opts ...RequestOption) (*Page[ConnectionSync], error) {
	return send[Page[ConnectionSync]](ctx, c, opListConnectionSyncs, call{ids: []string{connectionID}, query: params.query()}, opts)
}

// AllConnectionSyncs walks every page of [Client.ListConnectionSyncs] and yields its items one by one.
// An error ends it.
func (c *Client) AllConnectionSyncs(ctx context.Context, connectionID string, params ListConnectionSyncsParams, opts ...RequestOption) iter.Seq2[ConnectionSync, error] {
	return walk[ConnectionSync](ctx, c, opListConnectionSyncs, call{ids: []string{connectionID}, query: params.query()}, opts)
}

var opListConnections = operation{name: "ListConnections", method: http.MethodGet, path: "/v1/connections", largestPage: 100}

// ListConnectionsParams is the query of [Client.ListConnections]. A field left at its zero value is
// not sent.
type ListConnectionsParams struct {
	// Only the connections of these kinds of provider: `cloud`, `platform`, `saas` or `custom`. Repeat
	// the parameter for several. Left out, those of every kind. At most 4 values.
	Categories []ProviderCategory
	// Lists only the items whose name holds every word of the search, in any order, case ignored. A
	// blank search lists every item; one longer than 200 characters is refused.
	Search string
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListConnectionsParams) query() url.Values {
	q := url.Values{}
	setTexts(q, "categories", p.Categories)
	setText(q, "search", p.Search)
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListConnections returns the organization's connections, by name.
//
// Needs a token with `viewConnections`; a workspace token lists its own workspace only.
//
// It sends `GET /v1/connections`.
func (c *Client) ListConnections(ctx context.Context, params ListConnectionsParams, opts ...RequestOption) (*Page[Connection], error) {
	return send[Page[Connection]](ctx, c, opListConnections, call{query: params.query()}, opts)
}

// AllConnections walks every page of [Client.ListConnections] and yields its items one by one. An
// error ends it.
func (c *Client) AllConnections(ctx context.Context, params ListConnectionsParams, opts ...RequestOption) iter.Seq2[Connection, error] {
	return walk[Connection](ctx, c, opListConnections, call{query: params.query()}, opts)
}

var opSyncConnection = operation{name: "SyncConnection", method: http.MethodPost, path: "/v1/connections/{connectionId}/syncs"}

// SyncConnection starts a collection of the connection's cost. With isFullSync it collects all the
// history your plan reaches back to. The answer is the sync as it was asked for: its `Status` is
// `pending`, and it has no ID until it ends. The connection's `Status` is `syncing` until then, and
// the ended sync is the first of its syncs.
//
// Needs an organization token with `syncConnections`.
//
// It sends `POST /v1/connections/{connectionId}/syncs`.
func (c *Client) SyncConnection(ctx context.Context, connectionID string, body SyncConnectionRequest, opts ...RequestOption) (*ConnectionSync, error) {
	return send[ConnectionSync](ctx, c, opSyncConnection, call{ids: []string{connectionID}, body: body}, opts)
}

var opTestConnection = operation{name: "TestConnection", method: http.MethodPost, path: "/v1/connections/{connectionId}/test"}

// TestConnection validates credentials and connectivity to the provider. A test whose provider's
// credentials or settings changed while it ran answers 409 concurrency_conflict and records nothing. A
// connection is tested at most once a minute with the same credentials and settings; a test sooner
// answers 429 rate_limit_exceeded with Retry-After and asks the provider nothing.
//
// Needs an organization token with `manageConnections`.
//
// It sends `POST /v1/connections/{connectionId}/test`.
func (c *Client) TestConnection(ctx context.Context, connectionID string, opts ...RequestOption) (*ConnectionTest, error) {
	return send[ConnectionTest](ctx, c, opTestConnection, call{ids: []string{connectionID}}, opts)
}

var opUpdateConnection = operation{name: "UpdateConnection", method: http.MethodPatch, path: "/v1/connections/{connectionId}", ifMatch: true}

// UpdateConnection changes the fields the body names, in place. A field left out keeps its value, a
// null description, accountId or settings removes it, and settings, credentials or customProvider
// replace what is stored whole. A change that another write to the connection overtook, or whose
// credentials or settings changed while the new credentials or export location were verified, answers
// 409 concurrency_conflict and changes nothing. No answer shows a connection's credentials.
//
// Needs an organization token with `manageConnections`.
//
// It sends `PATCH /v1/connections/{connectionId}` and takes [IfMatch].
func (c *Client) UpdateConnection(ctx context.Context, connectionID string, body UpdateConnectionRequest, opts ...RequestOption) (*Connection, error) {
	return send[Connection](ctx, c, opUpdateConnection, call{ids: []string{connectionID}, body: body}, opts)
}

// Cost adjustments

var opCreateCostAdjustment = operation{name: "CreateCostAdjustment", method: http.MethodPost, path: "/v1/cost-adjustments", idempotencyKey: true}

// CreateCostAdjustment states a discount or markup the provider's bill leaves out, in percent of
// effective cost over one provider or one connection. Every read of effective cost counts it at once,
// past months included, and billed, list and contracted cost never move. priority gives its place in
// the order they are tried in, the lowest first, and without one it is tried after those already
// there. The others keep their priority, so several can be created at once in any order, each with its
// own. An organization holds at most 20.
//
// Needs an organization token with `manageConnections`.
//
// It sends `POST /v1/cost-adjustments` and takes [IdempotencyKey].
func (c *Client) CreateCostAdjustment(ctx context.Context, body CreateCostAdjustmentRequest, opts ...RequestOption) (*CostAdjustment, error) {
	return send[CostAdjustment](ctx, c, opCreateCostAdjustment, call{body: body}, opts)
}

var opDeleteCostAdjustment = operation{name: "DeleteCostAdjustment", method: http.MethodDelete, path: "/v1/cost-adjustments/{costAdjustmentId}", ifMatch: true}

// DeleteCostAdjustment deletes an adjustment, so the effective cost it changed reads as the provider's
// again at once, past months included.
//
// Needs an organization token with `manageConnections`.
//
// It sends `DELETE /v1/cost-adjustments/{costAdjustmentId}` and takes [IfMatch].
func (c *Client) DeleteCostAdjustment(ctx context.Context, costAdjustmentID string, opts ...RequestOption) error {
	return exec(ctx, c, opDeleteCostAdjustment, call{ids: []string{costAdjustmentID}}, opts)
}

var opGetCostAdjustment = operation{name: "GetCostAdjustment", method: http.MethodGet, path: "/v1/cost-adjustments/{costAdjustmentId}"}

// GetCostAdjustment returns one of the organization's cost adjustments.
//
// Needs an organization token with `viewConnections`.
//
// It sends `GET /v1/cost-adjustments/{costAdjustmentId}`.
func (c *Client) GetCostAdjustment(ctx context.Context, costAdjustmentID string, opts ...RequestOption) (*CostAdjustment, error) {
	return send[CostAdjustment](ctx, c, opGetCostAdjustment, call{ids: []string{costAdjustmentID}}, opts)
}

var opListCostAdjustments = operation{name: "ListCostAdjustments", method: http.MethodGet, path: "/v1/cost-adjustments", largestPage: 100}

// ListCostAdjustmentsParams is the query of [Client.ListCostAdjustments]. A field left at its zero
// value is not sent.
type ListCostAdjustmentsParams struct {
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListCostAdjustmentsParams) query() url.Values {
	q := url.Values{}
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListCostAdjustments returns the organization's own discounts and markups on effective cost, in the
// order they are tried in: a cost line takes the first that matches it and no second.
//
// Needs an organization token with `viewConnections`.
//
// It sends `GET /v1/cost-adjustments`.
func (c *Client) ListCostAdjustments(ctx context.Context, params ListCostAdjustmentsParams, opts ...RequestOption) (*Page[CostAdjustment], error) {
	return send[Page[CostAdjustment]](ctx, c, opListCostAdjustments, call{query: params.query()}, opts)
}

// AllCostAdjustments walks every page of [Client.ListCostAdjustments] and yields its items one by one.
// An error ends it.
func (c *Client) AllCostAdjustments(ctx context.Context, params ListCostAdjustmentsParams, opts ...RequestOption) iter.Seq2[CostAdjustment, error] {
	return walk[CostAdjustment](ctx, c, opListCostAdjustments, call{query: params.query()}, opts)
}

var opUpdateCostAdjustment = operation{name: "UpdateCostAdjustment", method: http.MethodPatch, path: "/v1/cost-adjustments/{costAdjustmentId}", ifMatch: true}

// UpdateCostAdjustment changes the terms the body names, and a term left out keeps its value.
// serviceNames and accountIds are each replaced whole, and null covers every one. A connection takes
// the place of the provider the adjustment covers and a provider that of the connection, so null for
// one is taken only beside the other. priority moves it in the order they are tried in, the lowest
// first, and the others keep theirs. Every read of effective cost counts the new terms at once, past
// months included.
//
// Needs an organization token with `manageConnections`.
//
// It sends `PATCH /v1/cost-adjustments/{costAdjustmentId}` and takes [IfMatch].
func (c *Client) UpdateCostAdjustment(ctx context.Context, costAdjustmentID string, body UpdateCostAdjustmentRequest, opts ...RequestOption) (*CostAdjustment, error) {
	return send[CostAdjustment](ctx, c, opUpdateCostAdjustment, call{ids: []string{costAdjustmentID}, body: body}, opts)
}

// Cost alerts

var opBulkUpdateCostAlerts = operation{name: "BulkUpdateCostAlerts", method: http.MethodPost, path: "/v1/cost-alerts/bulk"}

// BulkUpdateCostAlerts changes the fields the body names on up to 100 cost alerts of a workspace, all
// or none, each as an update of that alert alone changes it. It names at least one field.
//
// Needs a token with `manageCostAlerts` on the workspace.
//
// It sends `POST /v1/cost-alerts/bulk`.
func (c *Client) BulkUpdateCostAlerts(ctx context.Context, body BulkUpdateCostAlertsRequest, opts ...RequestOption) (*CostAlertsBulkUpdated, error) {
	workspaceID, err := c.requireWorkspace(body.WorkspaceID)
	if err != nil {
		return nil, err
	}
	body.WorkspaceID = workspaceID
	return send[CostAlertsBulkUpdated](ctx, c, opBulkUpdateCostAlerts, call{body: body}, opts)
}

var opCreateCostAlert = operation{name: "CreateCostAlert", method: http.MethodPost, path: "/v1/cost-alerts", idempotencyKey: true}

// CreateCostAlert creates a new cost alert and returns it as stored. Without viewCosts on the
// workspace the status reads withheld and notEvaluatedReason and updatedAt null. `Type` says what the
// alert watches. A `cost` alert measures what its `Condition` says and takes `threshold.amount`, or
// `threshold.percent` where the condition compares. A condition on `grossMargin` takes
// `threshold.percent`, and where it compares also `threshold.percentagePoints`. One on
// `commitmentCoverage` takes `threshold.percent`. One on `usage` counts `condition.usageUnit`, and its
// `threshold.amount` is a quantity of that unit. A `tagCoverage` alert is set off once the workspace's
// tag coverage falls below `threshold.percent`. An `anomaly` alert scores each value of `GroupBy`,
// which it requires, on the last settled day against its own daily pattern as anomaly detection scores
// spend, and is set off once the cost is above the usual daily cost by at least `threshold.amount`,
// where 0 tells every value that stands out.
//
// Needs a token with `manageCostAlerts` on the workspace.
//
// It sends `POST /v1/cost-alerts` and takes [IdempotencyKey].
func (c *Client) CreateCostAlert(ctx context.Context, body CreateCostAlertRequest, opts ...RequestOption) (*CostAlert, error) {
	workspaceID, err := c.requireWorkspace(body.WorkspaceID)
	if err != nil {
		return nil, err
	}
	body.WorkspaceID = workspaceID
	return send[CostAlert](ctx, c, opCreateCostAlert, call{body: body}, opts)
}

var opDeleteCostAlert = operation{name: "DeleteCostAlert", method: http.MethodDelete, path: "/v1/cost-alerts/{costAlertId}", ifMatch: true}

// DeleteCostAlert deletes a cost alert.
//
// Needs a token with `manageCostAlerts` on the workspace.
//
// It sends `DELETE /v1/cost-alerts/{costAlertId}` and takes [IfMatch].
func (c *Client) DeleteCostAlert(ctx context.Context, costAlertID string, opts ...RequestOption) error {
	return exec(ctx, c, opDeleteCostAlert, call{ids: []string{costAlertID}}, opts)
}

var opDuplicateCostAlert = operation{name: "DuplicateCostAlert", method: http.MethodPost, path: "/v1/cost-alerts/{costAlertId}/duplicate", idempotencyKey: true}

// DuplicateCostAlert creates a paused copy of a cost alert named "Copy of" it, with its threshold,
// scope, condition, grouping, severity and channels and none of its history, and returns the copy.
// Without viewCosts on the workspace its notEvaluatedReason and updatedAt read null.
//
// Needs a token with `manageCostAlerts` on the workspace.
//
// It sends `POST /v1/cost-alerts/{costAlertId}/duplicate` and takes [IdempotencyKey].
func (c *Client) DuplicateCostAlert(ctx context.Context, costAlertID string, opts ...RequestOption) (*CostAlert, error) {
	return send[CostAlert](ctx, c, opDuplicateCostAlert, call{ids: []string{costAlertID}}, opts)
}

var opGetCostAlert = operation{name: "GetCostAlert", method: http.MethodGet, path: "/v1/cost-alerts/{costAlertId}"}

// GetCostAlert returns a specific cost alert.
//
// Needs a token with `viewCosts` on the workspace.
//
// It sends `GET /v1/cost-alerts/{costAlertId}`.
func (c *Client) GetCostAlert(ctx context.Context, costAlertID string, opts ...RequestOption) (*CostAlert, error) {
	return send[CostAlert](ctx, c, opGetCostAlert, call{ids: []string{costAlertID}}, opts)
}

var opGetCostAlertAccess = operation{name: "GetCostAlertAccess", method: http.MethodGet, path: "/v1/cost-alerts/{costAlertId}/access"}

// GetCostAlertAccess returns whether the cost alert is restricted and who its grants name. A
// restricted cost alert is reached only by the members, teams or organization a grant names, at Can
// view, Can edit or Can manage, and by the organization's Owners and service tokens; workspace access
// still bounds every grant. Needs Can manage on the cost alert.
//
// Needs a token with `manageCostAlerts` on the workspace.
//
// It sends `GET /v1/cost-alerts/{costAlertId}/access`.
func (c *Client) GetCostAlertAccess(ctx context.Context, costAlertID string, opts ...RequestOption) (*ObjectAccess, error) {
	return send[ObjectAccess](ctx, c, opGetCostAlertAccess, call{ids: []string{costAlertID}}, opts)
}

var opListCostAlertFirings = operation{name: "ListCostAlertFirings", method: http.MethodGet, path: "/v1/cost-alerts/{costAlertId}/firings", largestPage: 100}

// ListCostAlertFiringsParams is the query of [Client.ListCostAlertFirings]. A field left at its zero
// value is not sent.
type ListCostAlertFiringsParams struct {
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListCostAlertFiringsParams) query() url.Values {
	q := url.Values{}
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListCostAlertFirings lists the times a cost alert was set off, newest first.
//
// Needs a token with `viewCosts` on the workspace.
//
// It sends `GET /v1/cost-alerts/{costAlertId}/firings`.
func (c *Client) ListCostAlertFirings(ctx context.Context, costAlertID string, params ListCostAlertFiringsParams, opts ...RequestOption) (*Page[CostAlertFiring], error) {
	return send[Page[CostAlertFiring]](ctx, c, opListCostAlertFirings, call{ids: []string{costAlertID}, query: params.query()}, opts)
}

// AllCostAlertFirings walks every page of [Client.ListCostAlertFirings] and yields its items one by
// one. An error ends it.
func (c *Client) AllCostAlertFirings(ctx context.Context, costAlertID string, params ListCostAlertFiringsParams, opts ...RequestOption) iter.Seq2[CostAlertFiring, error] {
	return walk[CostAlertFiring](ctx, c, opListCostAlertFirings, call{ids: []string{costAlertID}, query: params.query()}, opts)
}

var opListCostAlerts = operation{name: "ListCostAlerts", method: http.MethodGet, path: "/v1/cost-alerts", defaultWorkspace: true, needsWorkspace: true, largestPage: 100}

// ListCostAlertsParams is the query of [Client.ListCostAlerts]. A field left at its zero value is not
// sent.
type ListCostAlertsParams struct {
	// The workspace whose cost alerts are listed. Empty, it is the client's default workspace
	// ([WithWorkspaceID]). Required.
	WorkspaceID string
	// Lists archived alerts too; they are left out by default.
	IncludeArchived *bool
	// Lists only the items whose name holds every word of the search, in any order, case ignored. A
	// blank search lists every item; one longer than 200 characters is refused.
	Search string
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListCostAlertsParams) query() url.Values {
	q := url.Values{}
	setText(q, "workspaceId", p.WorkspaceID)
	setValue(q, "includeArchived", p.IncludeArchived)
	setText(q, "search", p.Search)
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListCostAlerts returns the cost alerts of a workspace, newest first.
//
// Needs a token with `viewCosts` on the workspace.
//
// It sends `GET /v1/cost-alerts`.
func (c *Client) ListCostAlerts(ctx context.Context, params ListCostAlertsParams, opts ...RequestOption) (*Page[CostAlert], error) {
	return send[Page[CostAlert]](ctx, c, opListCostAlerts, call{query: params.query()}, opts)
}

// AllCostAlerts walks every page of [Client.ListCostAlerts] and yields its items one by one. An error
// ends it.
func (c *Client) AllCostAlerts(ctx context.Context, params ListCostAlertsParams, opts ...RequestOption) iter.Seq2[CostAlert, error] {
	return walk[CostAlert](ctx, c, opListCostAlerts, call{query: params.query()}, opts)
}

var opMarkCostAlertFiringExpected = operation{name: "MarkCostAlertFiringExpected", method: http.MethodPost, path: "/v1/cost-alerts/{costAlertId}/firings/{costAlertFiringId}/mark-expected", ifMatch: true}

// MarkCostAlertFiringExpected acknowledges a firing of a cost alert and leaves a note saying it was
// expected, dated the last settled day the firing measured, on the reports that chart the alert's
// filter, at most ten; an alert no report charts, such as a tag coverage alert, is marked with no
// note. The alert itself is left as it is. With expectedUntilDate the note is left on the whole
// workspace instead and keeps the alert quiet through that day. Refused with 409 conflict when the
// firing was acknowledged before, unless expectedUntilDate gives a new day once the last one has
// passed. If-Match takes the alert's ETag, since a firing has none of its own.
//
// Needs a token with `manageCostAlerts` and `updateCostReport` on the workspace.
//
// It sends `POST /v1/cost-alerts/{costAlertId}/firings/{costAlertFiringId}/mark-expected` and takes
// [IfMatch].
func (c *Client) MarkCostAlertFiringExpected(ctx context.Context, costAlertID string, costAlertFiringID string, body MarkCostAlertFiringExpectedRequest, opts ...RequestOption) (*CostAlertFiringMarkedExpected, error) {
	return send[CostAlertFiringMarkedExpected](ctx, c, opMarkCostAlertFiringExpected, call{ids: []string{costAlertID, costAlertFiringID}, body: body}, opts)
}

var opPreviewCostAlert = operation{name: "PreviewCostAlert", method: http.MethodPost, path: "/v1/cost-alerts/preview"}

// PreviewCostAlert replays an unsaved alert over the last settled days, 45 unless `DayCount` says
// otherwise and at most 90, and returns the days it would have fired, the days it stayed silent while
// already firing, and the notifications it would have sent, one per crossing. It reads today's cost,
// so cost that arrives late can change a past day, and a day it cannot state in the workspace's
// currency is unmeasured, never zero. Nothing is saved. A `tagCoverage` alert is refused, and so is a
// condition on `grossMargin` or `commitmentCoverage` and one that compares two costs per unit. A
// grouped condition is replayed per group over its eight largest groups, listed in `Groups`;
// `HasGroupsLeftOut` says whether more groups exist, which a created alert evaluates too. `Message` is
// the message the latest notifying day, or `MessageDate`, would have sent through the channel kind
// `ChannelType` names (email unless set), in English, from that day's figures; null when no day
// notifies. `Type` says what the alert watches. A `cost` alert measures what its `Condition` says and
// takes `threshold.amount`, or `threshold.percent` where the condition compares. A condition on
// `grossMargin` takes `threshold.percent`, and where it compares also `threshold.percentagePoints`.
// One on `commitmentCoverage` takes `threshold.percent`. One on `usage` counts `condition.usageUnit`,
// and its `threshold.amount` is a quantity of that unit. A `tagCoverage` alert is set off once the
// workspace's tag coverage falls below `threshold.percent`. An `anomaly` alert scores each value of
// `GroupBy`, which it requires, on the last settled day against its own daily pattern as anomaly
// detection scores spend, and is set off once the cost is above the usual daily cost by at least
// `threshold.amount`, where 0 tells every value that stands out.
//
// Needs a token with `viewCosts` on the workspace. It also needs `viewCostReports` to read cost
// through a saved filter.
//
// It sends `POST /v1/cost-alerts/preview`.
func (c *Client) PreviewCostAlert(ctx context.Context, body PreviewCostAlertRequest, opts ...RequestOption) (*CostAlertPreview, error) {
	workspaceID, err := c.requireWorkspace(body.WorkspaceID)
	if err != nil {
		return nil, err
	}
	body.WorkspaceID = workspaceID
	return send[CostAlertPreview](ctx, c, opPreviewCostAlert, call{body: body}, opts)
}

var opSendCostAlertTest = operation{name: "SendCostAlertTest", method: http.MethodPost, path: "/v1/cost-alerts/{costAlertId}/test"}

// SendCostAlertTest queues the alert's message for its channels now, marked a test, with its current
// figures. The test of a `tagCoverage` or `anomaly` alert states its threshold alone. Nothing is
// recorded, neither an event nor a state, so the next crossing sets the alert off as before. 409 when
// the alert has no channel. An organization may send 5 tests an hour; the next is 429.
//
// Needs a token with `manageCostAlerts` on the workspace.
//
// It sends `POST /v1/cost-alerts/{costAlertId}/test`.
func (c *Client) SendCostAlertTest(ctx context.Context, costAlertID string, opts ...RequestOption) error {
	return exec(ctx, c, opSendCostAlertTest, call{ids: []string{costAlertID}}, opts)
}

var opSetCostAlertAccess = operation{name: "SetCostAlertAccess", method: http.MethodPut, path: "/v1/cost-alerts/{costAlertId}/access"}

// SetCostAlertAccess restricts the cost alert to the grants sent, replacing every grant it held, or
// lifts its restriction when `IsRestricted` is false, which takes no grants. The grants of a member's
// token name that member at `canManage`; without that grant the answer is 400 validation_failed, whose
// errors[0] is object_access_own_grant_missing with the member's ID in `userId`, and nothing is
// changed. Each member and team named must be an active member or a team of the organization. Needs
// Can manage on the cost alert.
//
// Needs a token with `manageCostAlerts` on the workspace.
//
// It sends `PUT /v1/cost-alerts/{costAlertId}/access`.
func (c *Client) SetCostAlertAccess(ctx context.Context, costAlertID string, body SetObjectAccessRequest, opts ...RequestOption) (*ObjectAccess, error) {
	return send[ObjectAccess](ctx, c, opSetCostAlertAccess, call{ids: []string{costAlertID}, body: body}, opts)
}

var opUpdateCostAlert = operation{name: "UpdateCostAlert", method: http.MethodPatch, path: "/v1/cost-alerts/{costAlertId}", ifMatch: true}

// UpdateCostAlert changes the fields the body names and returns the alert as stored. A field left out
// keeps its value, those of `Condition` and `unitCost` too, while `Threshold` is replaced whole, and
// null empties one an alert need not have. isEnabled pauses or resumes the alert, resumesAt ends the
// pause by itself and isArchived archives or restores it, in one write with the other fields. The
// status reads withheld, unless it is paused, and notEvaluatedReason and updatedAt null, without
// viewCosts on the workspace. `Type` says what the alert watches. A `cost` alert measures what its
// `Condition` says and takes `threshold.amount`, or `threshold.percent` where the condition compares.
// A condition on `grossMargin` takes `threshold.percent`, and where it compares also
// `threshold.percentagePoints`. One on `commitmentCoverage` takes `threshold.percent`. One on `usage`
// counts `condition.usageUnit`, and its `threshold.amount` is a quantity of that unit. A `tagCoverage`
// alert is set off once the workspace's tag coverage falls below `threshold.percent`. An `anomaly`
// alert scores each value of `GroupBy`, which it requires, on the last settled day against its own
// daily pattern as anomaly detection scores spend, and is set off once the cost is above the usual
// daily cost by at least `threshold.amount`, where 0 tells every value that stands out.
//
// Needs a token with `manageCostAlerts` on the workspace.
//
// It sends `PATCH /v1/cost-alerts/{costAlertId}` and takes [IfMatch].
func (c *Client) UpdateCostAlert(ctx context.Context, costAlertID string, body UpdateCostAlertRequest, opts ...RequestOption) (*CostAlert, error) {
	return send[CostAlert](ctx, c, opUpdateCostAlert, call{ids: []string{costAlertID}, body: body}, opts)
}

// Cost data

var opGetCostChange = operation{name: "GetCostChange", method: http.MethodGet, path: "/v1/costs/change", defaultWorkspace: true, needsWorkspace: true}

// GetCostChangeParams is the query of [Client.GetCostChange]. A field left at its zero value is not
// sent.
type GetCostChangeParams struct {
	// The workspace whose cost is compared. Empty, it is the client's default workspace
	// ([WithWorkspaceID]). Required.
	WorkspaceID string
	// The UTC calendar month to explain, as YYYY-MM. Any other form is refused with 400. Required.
	Month string
	// What the change is broken down by, as `GET /v1/costs` names a dimension: `serviceName`,
	// `resourceName`, `subAccount` or `segment`.
	GroupBy CostChangeDimension
	// How many of the largest changes to return. The rest are added together in `otherChange`. From 0
	// to 100.
	Limit *int
	// Which cost both periods add up: `billed`, or `effective`, which spreads a commitment's price
	// over the usage it covers. Effective cost here is as the provider states it, before the
	// organization's cost adjustments and without spreading commitment discounts. `list` and
	// `contracted` are refused, since a change is not split on them. Left out, it is the workspace's
	// report default, or effective cost where that default is one of those two.
	CostBasis CostBasis
}

func (p GetCostChangeParams) query() url.Values {
	q := url.Values{}
	setText(q, "workspaceId", p.WorkspaceID)
	setText(q, "month", p.Month)
	setText(q, "groupBy", p.GroupBy)
	setValue(q, "limit", p.Limit)
	setText(q, "costBasis", p.CostBasis)
	return q
}

// GetCostChange explains one calendar month's cost against the same-length period before it, by
// service, resource, account or segment. For each billing currency it gives the totals, the largest
// changes with their type (`added`, `removed`, `increased` or `decreased`) and `otherChange`, all the
// rest added together. The changes add up to the total change. Each change also carries its split:
// more or less use, a different price per unit, a different mix and the part that could not be split,
// which add up to that change but for the rounding of each to eight decimal places. usageChange,
// rateChange and mixChange are null together where nothing could be split, such as cost whose source
// states no SKU or no quantity, and unsplitChange then holds the whole change. rateChange follows what
// was paid per unit, so discounts, commitments and free tiers move it as much as a list price does.
// Amounts are in their billing currency, on billed or effective cost, whichever `CostBasis` names or
// the workspace's reports default to, with tax and without credits and refunds. A month whose last
// days are still arriving, the running month always, is compared only through its last settled day,
// normally two days ago, against as many days before it; `EndDate` says where. Part of change
// investigation: a plan without it is refused with 403 plan_upgrade_required.
//
// Needs a token with `viewCosts` on the workspace.
//
// It sends `GET /v1/costs/change`.
func (c *Client) GetCostChange(ctx context.Context, params GetCostChangeParams, opts ...RequestOption) (*CostChange, error) {
	return send[CostChange](ctx, c, opGetCostChange, call{query: params.query()}, opts)
}

var opGetCostChangeTree = operation{name: "GetCostChangeTree", method: http.MethodGet, path: "/v1/costs/change-tree", defaultWorkspace: true, needsWorkspace: true}

// GetCostChangeTreeParams is the query of [Client.GetCostChangeTree]. A field left at its zero value
// is not sent.
type GetCostChangeTreeParams struct {
	// The workspace whose cost is compared. Empty, it is the client's default workspace
	// ([WithWorkspaceID]). Required.
	WorkspaceID string
	// A saved report of the workspace, read with its own filter, window, comparison and money
	// settings.
	CostReportID string
	// The days read, by name, such as `lastMonth`, or `custom` for `StartDate` and `EndDate`. A named
	// range ends on the day the workspace's time zone shows now, and the answer holds the dates it
	// stands for. Without it and without dates, the read covers `last30Days`. Refused with
	// `CostReportID`, which reads the report as saved.
	DateRange DateRange
	// The first day read. Both dates are sent together, alone or with `dateRange=custom`, and refused
	// with any other `DateRange`. Refused with `CostReportID`, which reads the report as saved. As
	// YYYY-MM-DD.
	StartDate string
	// The last day read, itself included, not before `StartDate`. Both dates are sent together, alone
	// or with `dateRange=custom`, and refused with any other `DateRange`. Refused with `CostReportID`,
	// which reads the report as saved. As YYYY-MM-DD.
	EndDate string
	// What the window is compared with: `previousPeriod`, the same number of days before it (the
	// default), `samePeriodLastYear`, or `custom` for the days of `ComparisonStartDate` and
	// `ComparisonEndDate`. A tree always compares, so `none` is refused.
	ComparisonMode ComparisonMode
	// The first day of a custom comparison. Required with `custom`, refused with any other
	// `ComparisonMode`. As YYYY-MM-DD.
	ComparisonStartDate string
	// The last day of a custom comparison, itself included. Required with `custom`, refused with any
	// other `ComparisonMode`. As YYYY-MM-DD.
	ComparisonEndDate string
	// The cost filter, as its JSON document or as CQL text. Omitted means no filter.
	Filter string
	// A saved filter of the workspace to read through, for a filter too long for an address. Refused
	// beside `Filter`. The token also needs `viewCostReports` on the workspace. Refused with
	// `CostReportID`, which reads the report as saved.
	SavedFilterID string
	// The tree's levels, one to four grouping slots repeated in order. A slot is one of `provider`,
	// `providerName`, `subAccount`, `serviceName`, `region`, `resourceName`, `chargeCategory`,
	// `segment`, `cluster`, `namespace`, `billingAccount`, `serviceCategory`, `serviceSubcategory`,
	// `usageUnit`, `chargeClass`, `tagged`, `resourceId`, `commitmentStatus`, `commitmentType`,
	// `pricingCategory`, `sku`, `commitmentId`, `operation`, `chargeDescription`, `resourceType`,
	// `productFamily`, `skuId`, `invoiceId`, `invoiceIssuer`, `billingPeriod`, `resourceGroup`,
	// `availabilityZone`, `chargeFrequency`, `marketplace`, `regionCountry`, `workload`, `nodePool`,
	// `machineType`, `machineFamily`, `purchaseOption`, `connection`, or `tag:<key>` for a tag key,
	// `virtualTag:<id>` for a virtual tag's id and `lookupColumn:<lookupTableId>.<column>` for a
	// column of a lookup table. Names match in any case. Required.
	GroupBy []string
	// Level-one nodes per direction, or rows per direction in the table layout. From 5 to 50.
	Limit *int
	// The smallest absolute change a node shows, in the presented currency, 0 or more.
	MinAmount Decimal
	// The smallest absolute change a node shows, in percent of its previous cost, 0 or more; a value
	// new in the window passes it.
	MinPercent *float64
	// Which changes are listed: `both`, `increases` or `decreases`.
	Direction ChangeDirection
	// `tree`: nested levels; `table`: the deepest level's rows by their full path.
	Layout ChangeLayout
	// Whether credits count. Left out, it is the workspace's report default. The answer says what
	// counted. Refused with `CostReportID`, which reads the report as saved.
	IncludeCredits *bool
	// Whether refunds and corrections count. Left out, it is the workspace's report default. The
	// answer says what counted. Refused with `CostReportID`, which reads the report as saved.
	IncludeRefunds *bool
	// Whether tax counts. Left out, it is the workspace's report default. The answer says what
	// counted. Refused with `CostReportID`, which reads the report as saved.
	IncludeTax *bool
	// Which cost counts: `billed`, `effective`, `list` or `contracted`. List and contracted cost count
	// the rows whose source states them. Left out, it is the workspace's report default. The answer
	// says what counted. Refused with `CostReportID`, which reads the report as saved.
	CostBasis CostBasis
}

func (p GetCostChangeTreeParams) query() url.Values {
	q := url.Values{}
	setText(q, "workspaceId", p.WorkspaceID)
	setText(q, "costReportId", p.CostReportID)
	setText(q, "dateRange", p.DateRange)
	setText(q, "startDate", p.StartDate)
	setText(q, "endDate", p.EndDate)
	setText(q, "comparisonMode", p.ComparisonMode)
	setText(q, "comparisonStartDate", p.ComparisonStartDate)
	setText(q, "comparisonEndDate", p.ComparisonEndDate)
	setText(q, "filter", p.Filter)
	setText(q, "savedFilterId", p.SavedFilterID)
	setTexts(q, "groupBy", p.GroupBy)
	setValue(q, "limit", p.Limit)
	setText(q, "minAmount", p.MinAmount)
	setValue(q, "minPercent", p.MinPercent)
	setText(q, "direction", p.Direction)
	setText(q, "layout", p.Layout)
	setValue(q, "includeCredits", p.IncludeCredits)
	setValue(q, "includeRefunds", p.IncludeRefunds)
	setValue(q, "includeTax", p.IncludeTax)
	setText(q, "costBasis", p.CostBasis)
	return q
}

// GetCostChangeTree: A report's change as risers and fallers over one to four grouping slots, any a
// report takes (tags, virtual tags and segments included): the window against its comparison window,
// through the settled day as the report's change compares them, so level one sums to the report's
// change. Per direction, the `Limit` largest level-one nodes past both thresholds and the three
// largest children of each that moved the same way; or, as a table, the `Limit` largest rows of the
// deepest level. Name a saved report with `CostReportID`, or give a `DateRange`, or `StartDate` and
// `EndDate`; with neither the window is the last 30 days. A saved report is read with its own
// settings. Without one, `CostBasis`, `IncludeCredits`, `IncludeRefunds` and `IncludeTax` take the
// workspace's report defaults where they are left out. The answer says what counted. Part of change
// investigation: a plan without it is refused with 403 plan_upgrade_required.
//
// Needs a token with `viewCosts` on the workspace for every read, and `viewCostReports` too for a
// saved report named by costReportId or a saved filter named by savedFilterId.
//
// It sends `GET /v1/costs/change-tree`.
func (c *Client) GetCostChangeTree(ctx context.Context, params GetCostChangeTreeParams, opts ...RequestOption) (*CostChangeTree, error) {
	return send[CostChangeTree](ctx, c, opGetCostChangeTree, call{query: params.query()}, opts)
}

var opGetCostForecast = operation{name: "GetCostForecast", method: http.MethodGet, path: "/v1/costs/forecast", defaultWorkspace: true, needsWorkspace: true}

// GetCostForecastParams is the query of [Client.GetCostForecast]. A field left at its zero value is
// not sent.
type GetCostForecastParams struct {
	// The workspace whose cost is forecast. Empty, it is the client's default workspace
	// ([WithWorkspaceID]). Required.
	WorkspaceID string
	// How many months to answer, the current one first. From 1 to 12.
	MonthCount *int
	// Also answer `Accuracy`: how close the forecast of up to six past months came to what they cost.
	IncludeAccuracy *bool
	// Which cost is forecast: `billed`, `effective`, `list` or `contracted`. List and contracted count
	// the rows whose source states them, and `ProvidersWithoutCostBasis` names the rest. Left out, it
	// is the workspace's report default. The answer says which was forecast.
	CostBasis CostBasis
}

func (p GetCostForecastParams) query() url.Values {
	q := url.Values{}
	setText(q, "workspaceId", p.WorkspaceID)
	setValue(q, "monthCount", p.MonthCount)
	setValue(q, "includeAccuracy", p.IncludeAccuracy)
	setText(q, "costBasis", p.CostBasis)
	return q
}

// GetCostForecast returns the cost forecast of the current month and the months after it. Credits,
// refunds and tax count as the workspace's report defaults say, which the answer names. `lowerBound`
// and `upperBound` hold about four of five outcomes, measured on what earlier forecasts of the same
// cost missed. More than three months ahead they are a rough guide.
//
// Needs a token with `viewCosts` on the workspace.
//
// It sends `GET /v1/costs/forecast`.
func (c *Client) GetCostForecast(ctx context.Context, params GetCostForecastParams, opts ...RequestOption) (*CostForecast, error) {
	return send[CostForecast](ctx, c, opGetCostForecast, call{query: params.query()}, opts)
}

var opGetCostSummary = operation{name: "GetCostSummary", method: http.MethodGet, path: "/v1/costs/summary", defaultWorkspace: true}

// GetCostSummaryParams is the query of [Client.GetCostSummary]. A field left at its zero value is not
// sent.
type GetCostSummaryParams struct {
	// The days read, by name, such as `lastMonth`, or `custom` for `StartDate` and `EndDate`. A named
	// range ends on the day the workspace's time zone shows now, or UTC's when no workspace is named,
	// and the answer holds the dates it stands for. Without it and without dates, the read covers
	// `last30Days`.
	DateRange DateRange
	// The first day read. Both dates are sent together, alone or with `dateRange=custom`, and refused
	// with any other `DateRange`. As YYYY-MM-DD.
	StartDate string
	// The last day read, itself included, not before `StartDate`. Both dates are sent together, alone
	// or with `dateRange=custom`, and refused with any other `DateRange`. As YYYY-MM-DD.
	EndDate string
	// The workspace whose currency settings present the totals. Without one, every total stays in its
	// billing currency, and a window that mixes currencies returns no combined total and one per
	// currency in `currencyConversion.totalsByCurrency`. Empty, it is the client's default workspace
	// ([WithWorkspaceID]).
	WorkspaceID string
	// Only the cost of these connections, by ID, the parameter repeated for each. Omitted means every
	// connection the token reads. A Kubernetes cluster's rows, whose nodes a cloud connection already
	// bills, then count only when a filter names Kubernetes. At most 100 values.
	ConnectionIDs []string
	// The cost filter, as its JSON document or as CQL text such as `costs.provider = 'aws' AND
	// costs.region LIKE 'eu-%'`; the language is described in the documentation's guide Filter with
	// CQL. Omitted means no filter.
	Filter string
	// A saved filter of the workspace to read through, for a filter too long for an address. Refused
	// beside `Filter` and without `WorkspaceID`. The token also needs `viewCostReports` on the
	// workspace.
	SavedFilterID string
	// Whether credits count. Left out, it is the workspace's report default, and `false` when no
	// workspace is named. The answer says what counted.
	IncludeCredits *bool
	// Whether refunds and corrections count. Left out, it is the workspace's report default, and
	// `false` when no workspace is named. The answer says what counted.
	IncludeRefunds *bool
	// Whether tax counts. Left out, it is the workspace's report default, and `true` when no workspace
	// is named. The answer says what counted.
	IncludeTax *bool
	// Which cost counts: `billed`, `effective`, `list` or `contracted`. List and contracted cost count
	// the rows whose source states them. Left out, it is the workspace's report default, and effective
	// cost when no workspace is named. The answer says what counted.
	CostBasis CostBasis
	// Adds `TotalEstimatedCost`, the unbilled-day estimates of each source billed by the month: its
	// last billed month's cost per day, carried onto each later day up to yesterday until the next
	// bill replaces them. Every other figure stays billed. These are not the cost-of-change estimates
	// of `/v1/cost-estimates`. Omitted or false, the response does not carry the field.
	IncludeEstimates *bool
}

func (p GetCostSummaryParams) query() url.Values {
	q := url.Values{}
	setText(q, "dateRange", p.DateRange)
	setText(q, "startDate", p.StartDate)
	setText(q, "endDate", p.EndDate)
	setText(q, "workspaceId", p.WorkspaceID)
	setTexts(q, "connectionIds", p.ConnectionIDs)
	setText(q, "filter", p.Filter)
	setText(q, "savedFilterId", p.SavedFilterID)
	setValue(q, "includeCredits", p.IncludeCredits)
	setValue(q, "includeRefunds", p.IncludeRefunds)
	setValue(q, "includeTax", p.IncludeTax)
	setText(q, "costBasis", p.CostBasis)
	setValue(q, "includeEstimates", p.IncludeEstimates)
	return q
}

// GetCostSummary returns aggregated cost summary with comparisons. A service's `percent` is its share
// of the window's total cost; with conversion off over several currencies, of the total in its own
// currency. The window is `StartDate` and `EndDate`, or a `DateRange` such as `lastMonth`, or the last
// 30 days when none is sent; `StartDate`, `EndDate`, `DateRange` and `TimeZone` answer it. A named
// range ends on the day the workspace's time zone shows now, UTC's when no workspace is named, so its
// last days can run past `SettledThroughDate`, whose cost is still arriving and can still change. A
// read that names a workspace, or is made with a workspace token, takes that workspace's report
// defaults for `CostBasis`, `IncludeCredits`, `IncludeRefunds` and `IncludeTax` where they are left
// out, so its total is the console's. The answer says what counted.
//
// Needs a token with `viewCosts`; a workspace token lists its own workspace only. It also needs
// `viewCostReports` to read cost through a saved filter.
//
// It sends `GET /v1/costs/summary`.
func (c *Client) GetCostSummary(ctx context.Context, params GetCostSummaryParams, opts ...RequestOption) (*CostSummary, error) {
	return send[CostSummary](ctx, c, opGetCostSummary, call{query: params.query()}, opts)
}

var opListBilledResources = operation{name: "ListBilledResources", method: http.MethodGet, path: "/v1/billed-resources", defaultWorkspace: true, needsWorkspace: true, largestPage: 100}

// ListBilledResourcesParams is the query of [Client.ListBilledResources]. A field left at its zero
// value is not sent.
type ListBilledResourcesParams struct {
	// The workspace whose bills name the resources. Empty, it is the client's default workspace
	// ([WithWorkspaceID]). Required.
	WorkspaceID string
	// The cost filter, as its JSON document or as CQL text such as `costs.provider = 'aws' AND
	// costs.region LIKE 'eu-%'`; the language is described in the documentation's guide Filter with
	// CQL. Each resource's cost counts only what matches. Omitted means no filter.
	Filter string
	// Only resources whose id or name holds this text, in any case. At most 512 characters.
	Search string
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListBilledResourcesParams) query() url.Values {
	q := url.Values{}
	setText(q, "workspaceId", p.WorkspaceID)
	setText(q, "filter", p.Filter)
	setText(q, "search", p.Search)
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListBilledResources returns the resources the workspace's bills charged over its last 30 days, today
// included, the largest cost first, each with its cost, its first and last billed day, its owner,
// whether it meets the workspace's tag policy and its open savings findings. Resources that cost
// nothing to run are not on a bill, and neither is the resource of a charge that names none, such as
// tax or support. The cost is effective cost with tax and without credits and refunds, whatever the
// workspace's report default is. `Meta` names the days and the cost read. A resource billed in two
// accounts, or in two currencies that are not converted, is one item for each. `savingsFindings` is
// null for a token that may not view findings.
//
// Needs a token with `viewCosts` on the workspace.
//
// It sends `GET /v1/billed-resources`.
func (c *Client) ListBilledResources(ctx context.Context, params ListBilledResourcesParams, opts ...RequestOption) (*BilledResourcePage, error) {
	return send[BilledResourcePage](ctx, c, opListBilledResources, call{query: params.query()}, opts)
}

// AllBilledResources walks every page of [Client.ListBilledResources] and yields its items one by one.
// An error ends it.
func (c *Client) AllBilledResources(ctx context.Context, params ListBilledResourcesParams, opts ...RequestOption) iter.Seq2[BilledResource, error] {
	return walk[BilledResource](ctx, c, opListBilledResources, call{query: params.query()}, opts)
}

var opListDimensionValues = operation{name: "ListDimensionValues", method: http.MethodGet, path: "/v1/costs/dimension-values", defaultWorkspace: true, needsWorkspace: true, largestPage: 100}

// ListDimensionValuesParams is the query of [Client.ListDimensionValues]. A field left at its zero
// value is not sent.
type ListDimensionValuesParams struct {
	// The workspace whose cost the values are read from. Empty, it is the client's default workspace
	// ([WithWorkspaceID]). Required.
	WorkspaceID string
	// The one slot whose values are listed, written as `groupBy` on `GET /v1/costs` writes it. A slot
	// is one of `provider`, `providerName`, `subAccount`, `serviceName`, `region`, `resourceName`,
	// `chargeCategory`, `segment`, `cluster`, `namespace`, `billingAccount`, `serviceCategory`,
	// `serviceSubcategory`, `usageUnit`, `chargeClass`, `tagged`, `resourceId`, `commitmentStatus`,
	// `commitmentType`, `pricingCategory`, `sku`, `commitmentId`, `operation`, `chargeDescription`,
	// `resourceType`, `productFamily`, `skuId`, `invoiceId`, `invoiceIssuer`, `billingPeriod`,
	// `resourceGroup`, `availabilityZone`, `chargeFrequency`, `marketplace`, `regionCountry`,
	// `workload`, `nodePool`, `machineType`, `machineFamily`, `purchaseOption`, `connection`, or
	// `tag:<key>` for a tag key, `virtualTag:<id>` for a virtual tag's id and
	// `lookupColumn:<lookupTableId>.<column>` for a column of a lookup table. Names match in any case.
	// `virtualTag` and `segment` have no value list. Required.
	Dimension string
	// The days read, by name, such as `lastMonth`, or `custom` for `StartDate` and `EndDate`. A named
	// range ends on the day the workspace's time zone shows now, and the answer holds the dates it
	// stands for. Without it and without dates, the read covers `last30Days`.
	DateRange DateRange
	// The first day read. Both dates are sent together, alone or with `dateRange=custom`, and refused
	// with any other `DateRange`. As YYYY-MM-DD.
	StartDate string
	// The last day read, itself included, not before `StartDate`. Both dates are sent together, alone
	// or with `dateRange=custom`, and refused with any other `DateRange`. As YYYY-MM-DD.
	EndDate string
	// The cost filter, as its JSON document or as CQL text such as `costs.provider = 'aws' AND
	// costs.region LIKE 'eu-%'`; the language is described in the documentation's guide Filter with
	// CQL. Omitted means no filter.
	Filter string
	// Only values holding this text, in any case. An account's name on the bill may hold it instead,
	// and for `connection` only the connection's name is searched, not its ID. At most 200 characters.
	Search string
	// A saved filter of the workspace to read through, for a filter too long for an address. Refused
	// beside `Filter`. The token also needs `viewCostReports` on the workspace.
	SavedFilterID string
	// Whether credits count. Left out, it is the workspace's report default. The answer says what
	// counted.
	IncludeCredits *bool
	// Whether refunds and corrections count. Left out, it is the workspace's report default. The
	// answer says what counted.
	IncludeRefunds *bool
	// Whether tax counts. Left out, it is the workspace's report default. The answer says what
	// counted.
	IncludeTax *bool
	// Which cost counts: `billed`, `effective`, `list` or `contracted`. List and contracted cost count
	// the rows whose source states them. Left out, it is the workspace's report default. The answer
	// says what counted.
	CostBasis CostBasis
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListDimensionValuesParams) query() url.Values {
	q := url.Values{}
	setText(q, "workspaceId", p.WorkspaceID)
	setText(q, "dimension", p.Dimension)
	setText(q, "dateRange", p.DateRange)
	setText(q, "startDate", p.StartDate)
	setText(q, "endDate", p.EndDate)
	setText(q, "filter", p.Filter)
	setText(q, "search", p.Search)
	setText(q, "savedFilterId", p.SavedFilterID)
	setValue(q, "includeCredits", p.IncludeCredits)
	setValue(q, "includeRefunds", p.IncludeRefunds)
	setValue(q, "includeTax", p.IncludeTax)
	setText(q, "costBasis", p.CostBasis)
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListDimensionValues lists the values of one dimension, such as the services or a tag key's values,
// ranked by what each cost over the window and filter, largest first, each with its cost in the
// workspace's currency and, for an account, its name. Without dates and without `DateRange` the window
// is the workspace's last 30 days. A read that names a workspace, or is made with a workspace token,
// takes that workspace's report defaults for `CostBasis`, `IncludeCredits`, `IncludeRefunds` and
// `IncludeTax` where they are left out, so its total is the console's. The answer says what counted.
// With conversion off over several currencies, no cost is added, so the values come by name with no
// cost and no currency.
//
// Needs a token with `viewCosts` on the workspace. It also needs `viewCostReports` to read cost
// through a saved filter.
//
// It sends `GET /v1/costs/dimension-values`.
func (c *Client) ListDimensionValues(ctx context.Context, params ListDimensionValuesParams, opts ...RequestOption) (*CostDimensionValuePage, error) {
	return send[CostDimensionValuePage](ctx, c, opListDimensionValues, call{query: params.query()}, opts)
}

// AllDimensionValues walks every page of [Client.ListDimensionValues] and yields its items one by one.
// An error ends it.
func (c *Client) AllDimensionValues(ctx context.Context, params ListDimensionValuesParams, opts ...RequestOption) iter.Seq2[CostDimensionValue, error] {
	return walk[CostDimensionValue](ctx, c, opListDimensionValues, call{query: params.query()}, opts)
}

var opQueryCosts = operation{name: "QueryCosts", method: http.MethodGet, path: "/v1/costs", defaultWorkspace: true, largestPage: 5000}

// QueryCostsParams is the query of [Client.QueryCosts]. A field left at its zero value is not sent.
type QueryCostsParams struct {
	// The days read, by name, such as `lastMonth`, or `custom` for `StartDate` and `EndDate`. A named
	// range ends on the day the workspace's time zone shows now, or UTC's when no workspace is named,
	// and the answer holds the dates it stands for. Without it and without dates, the read covers
	// `last30Days`.
	DateRange DateRange
	// The first day read. Both dates are sent together, alone or with `dateRange=custom`, and refused
	// with any other `DateRange`. As YYYY-MM-DD.
	StartDate string
	// The last day read, itself included, not before `StartDate`. Both dates are sent together, alone
	// or with `dateRange=custom`, and refused with any other `DateRange`. As YYYY-MM-DD.
	EndDate string
	// The workspace whose currency settings present the figures. Without one, every figure stays in
	// its billing currency, and a window that mixes currencies returns totals per currency and no
	// combined total. Empty, it is the client's default workspace ([WithWorkspaceID]).
	WorkspaceID string
	// The bin each row covers; `cumulative` is daily points that each carry the window's running
	// total. `hour` reads UTC hours, each row carrying its `hour`, from the connections with hourly
	// cost on, over at most 31 days within the last 62; the connections without hours are named in
	// `meta.connectionsWithoutHours`. Left out, it is `day`.
	Granularity Granularity
	// Up to four grouping slots, repeated in order: `groupBy=serviceName&groupBy=tag:team`. A slot is
	// one of `provider`, `providerName`, `subAccount`, `serviceName`, `region`, `resourceName`,
	// `chargeCategory`, `segment`, `cluster`, `namespace`, `billingAccount`, `serviceCategory`,
	// `serviceSubcategory`, `usageUnit`, `chargeClass`, `tagged`, `resourceId`, `commitmentStatus`,
	// `commitmentType`, `pricingCategory`, `sku`, `commitmentId`, `operation`, `chargeDescription`,
	// `resourceType`, `productFamily`, `skuId`, `invoiceId`, `invoiceIssuer`, `billingPeriod`,
	// `resourceGroup`, `availabilityZone`, `chargeFrequency`, `marketplace`, `regionCountry`,
	// `workload`, `nodePool`, `machineType`, `machineFamily`, `purchaseOption`, `connection`, or
	// `tag:<key>` for a tag key, `virtualTag:<id>` for a virtual tag's id and
	// `lookupColumn:<lookupTableId>.<column>` for a column of a lookup table. Names match in any case.
	// A `segment`, `virtualTag` or `lookupColumn` slot needs `WorkspaceID`. A `segment` slot never
	// splits shared cost: it stays under `Unallocated`, and a cost report's data divides it. The
	// operation's description says how each row's `dimensions` is keyed.
	GroupBy []string
	// Only the cost of these connections, by ID, the parameter repeated for each. Omitted means every
	// connection the token reads. A Kubernetes cluster's rows, whose nodes a cloud connection already
	// bills, then count only when a filter or a grouping names Kubernetes. At most 100 values.
	ConnectionIDs []string
	// The cost filter, as its JSON document or as CQL text such as `costs.provider = 'aws' AND
	// costs.region LIKE 'eu-%'`; the language is described in the documentation's guide Filter with
	// CQL. Omitted means no filter.
	Filter string
	// A saved filter of the workspace to read through, for a filter too long for an address. Refused
	// beside `Filter` and without `WorkspaceID`. The token also needs `viewCostReports` on the
	// workspace.
	SavedFilterID string
	// Whether credits count. Left out, it is the workspace's report default, and `false` when no
	// workspace is named. The answer says what counted.
	IncludeCredits *bool
	// Whether refunds and corrections count. Left out, it is the workspace's report default, and
	// `false` when no workspace is named. The answer says what counted.
	IncludeRefunds *bool
	// Whether tax counts. Left out, it is the workspace's report default, and `true` when no workspace
	// is named. The answer says what counted.
	IncludeTax *bool
	// Which cost counts: `billed`, `effective`, `list` or `contracted`. List and contracted cost count
	// the rows whose source states them. Left out, it is the workspace's report default, and effective
	// cost when no workspace is named. The answer says what counted.
	CostBasis CostBasis
	// What each row's `quantity` holds beside its cost: `usage`, the consumed quantity, with each row
	// keyed by its `unit`, so no row adds two units; `normalizedUsage`, AWS EC2 and RDS instance hours
	// times their size's normalization factor, in `normalized units`, other rows left out; `count`,
	// the distinct resources, or the distinct values of `CountOf`. With `cost`, or when omitted, a
	// row's `quantity` and `unit` are null. Usage reads the rows that carry a unit and count the rows
	// that carry a resource; the cost columns are those rows' cost.
	Measure CostMeasure
	// What `measure=count` counts in each row, written as one `GroupBy` slot is: `countOf=subAccount`
	// for accounts, `countOf=tag:team` for the values of a tag key, `countOf=virtualTag:<id>` for a
	// virtual tag's; never `segment`. Omitted, or `resourceId`, counts resources. Only with
	// `measure=count`.
	CountOf string
	// The `meta.dataVersion` of an earlier page of the same read. With it, a page is refused with 409
	// when a sync changed the data the read covers since that page, rather than read from the changed
	// data, whose rows can repeat or skip ones already read; read the window again from page 1. With
	// `includeEstimates=true` a UTC midnight since that page changes the version too, since the new
	// day takes an estimate. The `Links` of a request that sends it carry it. Omitted, each page is
	// read from whatever is committed when it is requested.
	DataVersion string
	// Adds the unbilled-day estimates of each source billed by the month beside the billed cost: its
	// last billed month's cost per day, carried onto each later day up to yesterday until the next
	// bill replaces them. They are read apart, as `totalEstimatedCost` and each row's `estimatedCost`,
	// and every other figure stays billed. These are not the cost-of-change estimates of
	// `/v1/cost-estimates`. Omitted or false, the response carries neither field. A row of estimates
	// alone, a day such a source has no bill for yet, reads `cost`, `listCost` and `effectiveCost` 0
	// and its estimate in `estimatedCost`; a row with nothing estimated reads `estimatedCost` 0, as
	// every row of a `measure=usage`, `measure=count` or `granularity=hour` read does, which carry no
	// estimate.
	IncludeEstimates *bool
	// The page to return, counted from 1. Paging reaches 100,000 rows (page × limit); a page past that
	// is refused, and a longer read splits its date window instead.
	Page int
	// Rows per page, from 1 to 5,000. A value outside that range is refused.
	Limit int
}

func (p QueryCostsParams) query() url.Values {
	q := url.Values{}
	setText(q, "dateRange", p.DateRange)
	setText(q, "startDate", p.StartDate)
	setText(q, "endDate", p.EndDate)
	setText(q, "workspaceId", p.WorkspaceID)
	setText(q, "granularity", p.Granularity)
	setTexts(q, "groupBy", p.GroupBy)
	setTexts(q, "connectionIds", p.ConnectionIDs)
	setText(q, "filter", p.Filter)
	setText(q, "savedFilterId", p.SavedFilterID)
	setValue(q, "includeCredits", p.IncludeCredits)
	setValue(q, "includeRefunds", p.IncludeRefunds)
	setValue(q, "includeTax", p.IncludeTax)
	setText(q, "costBasis", p.CostBasis)
	setText(q, "measure", p.Measure)
	setText(q, "countOf", p.CountOf)
	setText(q, "dataVersion", p.DataVersion)
	setValue(q, "includeEstimates", p.IncludeEstimates)
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// QueryCosts returns cost data grouped by up to four ordered dimensions, filtered by the supplied cost
// filter. The latest date comes first, and the rows of one date are by their grouping values. A page
// holds up to 5,000 rows, and paging reaches 100,000 rows (page × limit): a larger read splits its
// date window into shorter ranges. Each row's `dimensions` object holds one value per `GroupBy` slot,
// keyed by the slot as `GroupBy` writes it: `serviceName`, or with a colon and the key for a tag or
// virtual tag (`tag:team`, `virtualTag:vtag_...`). An ungrouped read has an empty `dimensions`. The
// window is `StartDate` and `EndDate`, or a `DateRange` such as `lastMonth`, or the last 30 days when
// none is sent; `meta.startDate`, `meta.endDate`, `meta.dateRange` and `meta.timeZone` answer it. A
// named range ends on the day the workspace's time zone shows now, UTC's when no workspace is named,
// so its last days can run past `meta.settledThroughDate`, whose cost is still arriving and can still
// change. A read that names a workspace, or is made with a workspace token, takes that workspace's
// report defaults for `CostBasis`, `IncludeCredits`, `IncludeRefunds` and `IncludeTax` where they are
// left out, so its total is the console's. The answer says what counted. A named range's `Links` send
// the dates it resolved to in place of `DateRange`, so every page reads the first page's window.
//
// Needs a token with `viewCosts`; a workspace token lists its own workspace only. It also needs
// `viewCostReports` to read cost through a saved filter.
//
// It sends `GET /v1/costs`.
func (c *Client) QueryCosts(ctx context.Context, params QueryCostsParams, opts ...RequestOption) (*CostData, error) {
	return send[CostData](ctx, c, opQueryCosts, call{query: params.query()}, opts)
}

// AllCosts walks every page of [Client.QueryCosts] and yields its items one by one. An error ends it.
func (c *Client) AllCosts(ctx context.Context, params QueryCostsParams, opts ...RequestOption) iter.Seq2[CostDataPoint, error] {
	return walk[CostDataPoint](ctx, c, opQueryCosts, call{query: params.query()}, opts)
}

// Cost estimates

var opApplyCostEstimate = operation{name: "ApplyCostEstimate", method: http.MethodPost, path: "/v1/cost-estimates/apply"}

// ApplyCostEstimate records that the change an estimate was posted for was applied, today in the
// workspace's time zone, naming the estimate by the reference it was posted under, so CI needs no read
// access. Each created or replaced resource names the one to three ids it got; an address the estimate
// does not name as created or replaced is ignored. An estimate posted with a tag is measured by the
// tag, so every resource ID sent for it is ignored. The same apply again answers the estimate
// unchanged. The 30 days before the apply date and the 30 from it are measured once cost data covers
// them. The answer is the estimate, whose outcome, actual and resources read null without viewCosts on
// the workspace. A reference no estimate was posted for answers 404. The body is at most 5 MiB.
//
// Needs a token with `submitCostEstimates` on the workspace.
//
// It sends `POST /v1/cost-estimates/apply`.
func (c *Client) ApplyCostEstimate(ctx context.Context, body ApplyCostEstimateRequest, opts ...RequestOption) (*CostEstimate, error) {
	workspaceID, err := c.requireWorkspace(body.WorkspaceID)
	if err != nil {
		return nil, err
	}
	body.WorkspaceID = workspaceID
	return send[CostEstimate](ctx, c, opApplyCostEstimate, call{body: body}, opts)
}

var opGetCostEstimate = operation{name: "GetCostEstimate", method: http.MethodGet, path: "/v1/cost-estimates/{costEstimateId}"}

// GetCostEstimate returns one estimate with each resource's planned and, once reconciled, measured
// monthly cost and whether the reconciliation found it.
//
// Needs a token with `viewCosts` on the workspace.
//
// It sends `GET /v1/cost-estimates/{costEstimateId}`.
func (c *Client) GetCostEstimate(ctx context.Context, costEstimateID string, opts ...RequestOption) (*CostEstimate, error) {
	return send[CostEstimate](ctx, c, opGetCostEstimate, call{ids: []string{costEstimateID}}, opts)
}

var opListCostEstimates = operation{name: "ListCostEstimates", method: http.MethodGet, path: "/v1/cost-estimates", defaultWorkspace: true, needsWorkspace: true, largestPage: 100}

// ListCostEstimatesParams is the query of [Client.ListCostEstimates]. A field left at its zero value
// is not sent.
type ListCostEstimatesParams struct {
	// The workspace whose cost estimates are listed. Empty, it is the client's default workspace
	// ([WithWorkspaceID]). Required.
	WorkspaceID string
	// Only the estimates with one of these statuses. Repeat the parameter for several. Left out, those
	// with every status. At most 5 values.
	Statuses []CostEstimateStatus
	// Only the estimates posted for this repository.
	Repository string
	// Only the estimates posted for this pull request number.
	PullRequest *int
	// Only the estimate posted for this named plan.
	Plan string
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListCostEstimatesParams) query() url.Values {
	q := url.Values{}
	setText(q, "workspaceId", p.WorkspaceID)
	setTexts(q, "statuses", p.Statuses)
	setText(q, "repository", p.Repository)
	setValue(q, "pullRequest", p.PullRequest)
	setText(q, "plan", p.Plan)
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListCostEstimates returns the workspace's estimates newest first, each with its planned and measured
// totals and without its resources.
//
// Needs a token with `viewCosts` on the workspace.
//
// It sends `GET /v1/cost-estimates`.
func (c *Client) ListCostEstimates(ctx context.Context, params ListCostEstimatesParams, opts ...RequestOption) (*Page[CostEstimate], error) {
	return send[Page[CostEstimate]](ctx, c, opListCostEstimates, call{query: params.query()}, opts)
}

// AllCostEstimates walks every page of [Client.ListCostEstimates] and yields its items one by one. An
// error ends it.
func (c *Client) AllCostEstimates(ctx context.Context, params ListCostEstimatesParams, opts ...RequestOption) iter.Seq2[CostEstimate, error] {
	return walk[CostEstimate](ctx, c, opListCostEstimates, call{query: params.query()}, opts)
}

var opSubmitCostEstimate = operation{name: "SubmitCostEstimate", method: http.MethodPost, path: "/v1/cost-estimates", idempotencyKey: true}

// SubmitCostEstimate posts a planned change's monthly cost estimate for a pull request of a
// repository, or a named plan, as CI does on every push. The first post for a reference creates the
// estimate (201); a later one replaces it whole (200) until the change is applied, after which a post
// answers 409. An estimate that is neither posted again nor applied for 90 days expires, and a later
// post opens it again. Costnative stores the figures as posted and prices nothing itself; a null
// monthly cost is one the estimator could not price, never zero. The answer is the estimate. The token
// CI posts with may hold submitCostEstimates alone and read no cost: without viewCosts on the
// workspace outcome, actual and resources read null. A workspace holds at most 1,000 proposed or
// applied estimates. The body is at most 5 MiB.
//
// Needs a token with `submitCostEstimates` on the workspace.
//
// It sends `POST /v1/cost-estimates` and takes [IdempotencyKey].
func (c *Client) SubmitCostEstimate(ctx context.Context, body SubmitCostEstimateRequest, opts ...RequestOption) (*CostEstimate, error) {
	workspaceID, err := c.requireWorkspace(body.WorkspaceID)
	if err != nil {
		return nil, err
	}
	body.WorkspaceID = workspaceID
	return send[CostEstimate](ctx, c, opSubmitCostEstimate, call{body: body}, opts)
}

// Cost filters

var opTranslateCostFilter = operation{name: "TranslateCostFilter", method: http.MethodPost, path: "/v1/cost-filters/translate"}

// TranslateCostFilter reads a cost filter written as its JSON document or as CQL text, such as
// costs.provider = 'aws' AND costs.region LIKE 'eu-%', and returns both canonical spellings without
// saving anything. A filter that does not parse returns 400 with the position of the error. Every
// filter parameter and field of this API accepts either spelling; CQL is described in the
// documentation's guide Filter with CQL.
//
// Needs a token with `viewCosts`.
//
// It sends `POST /v1/cost-filters/translate`.
func (c *Client) TranslateCostFilter(ctx context.Context, body TranslateCostFilterRequest, opts ...RequestOption) (*CostFilterTranslation, error) {
	return send[CostFilterTranslation](ctx, c, opTranslateCostFilter, call{body: body}, opts)
}

// Cost reports

var opCreateCostReport = operation{name: "CreateCostReport", method: http.MethodPost, path: "/v1/cost-reports", idempotencyKey: true}

// CreateCostReport creates a new cost report configuration.
//
// Needs a token with `createCostReport` on the workspace.
//
// It sends `POST /v1/cost-reports` and takes [IdempotencyKey].
func (c *Client) CreateCostReport(ctx context.Context, body CreateCostReportRequest, opts ...RequestOption) (*CostReport, error) {
	workspaceID, err := c.requireWorkspace(body.WorkspaceID)
	if err != nil {
		return nil, err
	}
	body.WorkspaceID = workspaceID
	return send[CostReport](ctx, c, opCreateCostReport, call{body: body}, opts)
}

var opDeleteCostReport = operation{name: "DeleteCostReport", method: http.MethodDelete, path: "/v1/cost-reports/{costReportId}", ifMatch: true}

// DeleteCostReport deletes a cost report, removes the dashboard widgets that show it and turns off its
// report schedules. Refused with 409 in_use, naming the budgets, while a budget measures it, and with
// 422 for the workspace's default report.
//
// Needs a token with `deleteCostReport` on the workspace.
//
// It sends `DELETE /v1/cost-reports/{costReportId}` and takes [IfMatch].
func (c *Client) DeleteCostReport(ctx context.Context, costReportID string, opts ...RequestOption) error {
	return exec(ctx, c, opDeleteCostReport, call{ids: []string{costReportID}}, opts)
}

var opGetCostReport = operation{name: "GetCostReport", method: http.MethodGet, path: "/v1/cost-reports/{costReportId}"}

// GetCostReport returns a specific cost report configuration.
//
// Needs a token with `viewCostReports` on the workspace.
//
// It sends `GET /v1/cost-reports/{costReportId}`.
func (c *Client) GetCostReport(ctx context.Context, costReportID string, opts ...RequestOption) (*CostReport, error) {
	return send[CostReport](ctx, c, opGetCostReport, call{ids: []string{costReportID}}, opts)
}

var opGetCostReportAccess = operation{name: "GetCostReportAccess", method: http.MethodGet, path: "/v1/cost-reports/{costReportId}/access"}

// GetCostReportAccess returns whether the cost report is restricted and who its grants name. A
// restricted cost report is reached only by the members, teams or organization a grant names, at Can
// view, Can edit or Can manage, and by the organization's Owners and service tokens; workspace access
// still bounds every grant. Needs Can manage on the cost report.
//
// Needs a token with `updateCostReport` on the workspace.
//
// It sends `GET /v1/cost-reports/{costReportId}/access`.
func (c *Client) GetCostReportAccess(ctx context.Context, costReportID string, opts ...RequestOption) (*ObjectAccess, error) {
	return send[ObjectAccess](ctx, c, opGetCostReportAccess, call{ids: []string{costReportID}}, opts)
}

var opGetCostReportData = operation{name: "GetCostReportData", method: http.MethodGet, path: "/v1/cost-reports/{costReportId}/data"}

// GetCostReportDataParams is the query of [Client.GetCostReportData]. A field left at its zero value
// is not sent.
type GetCostReportDataParams struct {
	// Adds the unbilled-day estimates of each source billed by the month beside the billed cost: its
	// last billed month's cost per day, carried onto each later day up to yesterday until the next
	// bill replaces them. They are read apart, as each series group's and breakdown row's
	// `estimatedCost` and the summary's `totalEstimatedCost`, and every other figure stays billed.
	// With it, the combinations rank by billed and estimated cost together, so a slice of estimates
	// alone can take a top series or row and fold a billed one into `isOther`, and the forecast counts
	// the estimates as cost so far. The report's `settings.showEstimates`, which the console follows,
	// does not decide it. These are not the cost-of-change estimates of `/v1/cost-estimates`. Omitted
	// or false, the read is billed alone and the response carries neither field.
	IncludeEstimates *bool
}

func (p GetCostReportDataParams) query() url.Values {
	q := url.Values{}
	setValue(q, "includeEstimates", p.IncludeEstimates)
	return q
}

// GetCostReportData returns the computed cost data for a saved report, with the calculations it reads:
// the read for a report's figures as they are now. A breakdown row's `percent` is its share of the
// window's total cost; with conversion off over several currencies, of the total in its own currency.
// With `includeEstimates=true`, each series group and breakdown row also carries `estimatedCost`, its
// unbilled-day estimates: each source billed by the month carries its last billed month's cost per day
// onto each later day up to yesterday until the next bill replaces them, and the summary carries their
// sum as `totalEstimatedCost`. They are read apart: `cost`, `percent`, `totalCost` and every
// comparison figure stay billed, a slice of estimates alone reads `cost` 0, and a slice with nothing
// estimated reads `estimatedCost` 0. With it, the combinations rank by billed and estimated cost
// together and the forecast counts the estimates as cost so far, so both can differ from the read
// without it. Omitted or false, the read is billed alone whatever `settings.showEstimates` says, and
// the response leaves both fields out. With it, `estimatedCost` is left out too when no source in the
// window has a day to estimate, as under `measure` `usage` or `count`, and `totalEstimatedCost` when
// `totalCost` is null or when, with the workspace's conversion off, an estimate is in a currency other
// than `totalCost`'s.
//
// Needs a token with `viewCosts` on the workspace for every report, `viewCostReports` too for a report
// that charts a business metric, and to read its calculations, which are left out without it, and
// `viewBudgets` too for a report that charts a budget.
//
// It sends `GET /v1/cost-reports/{costReportId}/data`.
func (c *Client) GetCostReportData(ctx context.Context, costReportID string, params GetCostReportDataParams, opts ...RequestOption) (*CostReportData, error) {
	return send[CostReportData](ctx, c, opGetCostReportData, call{ids: []string{costReportID}, query: params.query()}, opts)
}

var opGetCostReportRecordedMonth = operation{name: "GetCostReportRecordedMonth", method: http.MethodGet, path: "/v1/cost-reports/{costReportId}/recorded-months/{month}"}

// GetCostReportRecordedMonth returns one month (YYYY-MM) the saved report recorded: what it measured,
// its total, currency, conversion notes and breakdown as the report read it on the record day, the
// cost the total leaves out because no exchange rate converted it (unconverted), the connections whose
// bill Costnative still re-reads for the month (connectionsReadAgain, each with the last day it does),
// and what has changed since (laterChanges): connections whose provider restated it after the record,
// allocation rules, segments and virtual tags created, changed or deleted after it, cost adjustments
// that changed its effective cost since (none in a report of billed cost), and whether the report's
// own definition changed. The live total is the report's own read of the month. 404 when the month was
// not recorded or lies before the plan's history.
//
// Needs a token with `viewCosts` and `viewCostReports` on the workspace.
//
// It sends `GET /v1/cost-reports/{costReportId}/recorded-months/{month}`.
func (c *Client) GetCostReportRecordedMonth(ctx context.Context, costReportID string, month string, opts ...RequestOption) (*CostReportRecordedMonth, error) {
	return send[CostReportRecordedMonth](ctx, c, opGetCostReportRecordedMonth, call{ids: []string{costReportID, month}}, opts)
}

var opGetCostReportSQL = operation{name: "GetCostReportSQL", method: http.MethodGet, path: "/v1/cost-reports/{costReportId}/sql"}

// GetCostReportSQLParams is the query of [Client.GetCostReportSQL]. A field left at its zero value is
// not sent.
type GetCostReportSQLParams struct {
	// The warehouse whose syntax the SQL is written in. Required.
	Dialect SQLDialect
}

func (p GetCostReportSQLParams) query() url.Values {
	q := url.Values{}
	setText(q, "dialect", p.Dialect)
	return q
}

// GetCostReportSQL returns the SQL behind a report, to rebuild its figures in your own warehouse, over
// the bucket export's FOCUS columns in one warehouse's syntax, reading `FROM focus_costs`, the table
// to replace with your own, for the window the report's data read resolves today. Amounts are summed
// per billing currency, and a virtual tag is read from the export's `x_VirtualTags` column. A report
// using a setting the export cannot express, such as a segment, or charting further series or a
// formula, gets no SQL and names each such setting in `Unsupported`. The SQL is the report's own cost:
// its comparison, forecast, change points and calculations are not part of it.
//
// Needs a token with `viewCosts` on the workspace for every report, and `viewCostReports` too for a
// report that charts a business metric.
//
// It sends `GET /v1/cost-reports/{costReportId}/sql`.
func (c *Client) GetCostReportSQL(ctx context.Context, costReportID string, params GetCostReportSQLParams, opts ...RequestOption) (*CostReportSQL, error) {
	return send[CostReportSQL](ctx, c, opGetCostReportSQL, call{ids: []string{costReportID}, query: params.query()}, opts)
}

var opListCostReportRecordedMonths = operation{name: "ListCostReportRecordedMonths", method: http.MethodGet, path: "/v1/cost-reports/{costReportId}/recorded-months", largestPage: 100}

// ListCostReportRecordedMonthsParams is the query of [Client.ListCostReportRecordedMonths]. A field
// left at its zero value is not sent.
type ListCostReportRecordedMonthsParams struct {
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListCostReportRecordedMonthsParams) query() url.Values {
	q := url.Values{}
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListCostReportRecordedMonths returns the months the saved report recorded, to compare a closed month
// with what it reads now, newest first, within the plan's history: on its workspace's record day
// (`recordDay`, the 16th unless an Owner sets another) each saved report keeps a copy of the previous
// month, its total and breakdown as the report read it then: `totalCost` where the report measured
// cost, `totalQuantity` where it measured usage or a count. The live figures keep following the
// providers' corrections; the record never changes. It is a copy to read the report against, not a
// period lock.
//
// Needs a token with `viewCosts` and `viewCostReports` on the workspace.
//
// It sends `GET /v1/cost-reports/{costReportId}/recorded-months`.
func (c *Client) ListCostReportRecordedMonths(ctx context.Context, costReportID string, params ListCostReportRecordedMonthsParams, opts ...RequestOption) (*Page[CostReportRecordedMonthSummary], error) {
	return send[Page[CostReportRecordedMonthSummary]](ctx, c, opListCostReportRecordedMonths, call{ids: []string{costReportID}, query: params.query()}, opts)
}

// AllCostReportRecordedMonths walks every page of [Client.ListCostReportRecordedMonths] and yields its
// items one by one. An error ends it.
func (c *Client) AllCostReportRecordedMonths(ctx context.Context, costReportID string, params ListCostReportRecordedMonthsParams, opts ...RequestOption) iter.Seq2[CostReportRecordedMonthSummary, error] {
	return walk[CostReportRecordedMonthSummary](ctx, c, opListCostReportRecordedMonths, call{ids: []string{costReportID}, query: params.query()}, opts)
}

var opListCostReports = operation{name: "ListCostReports", method: http.MethodGet, path: "/v1/cost-reports", defaultWorkspace: true, needsWorkspace: true, largestPage: 100}

// ListCostReportsParams is the query of [Client.ListCostReports]. A field left at its zero value is
// not sent.
type ListCostReportsParams struct {
	// The workspace whose cost reports are listed. Empty, it is the client's default workspace
	// ([WithWorkspaceID]). Required.
	WorkspaceID string
	// Lists only the cost reports filed directly in this folder.
	FolderID string
	// Lists only the items whose name holds every word of the search, in any order, case ignored. A
	// blank search lists every item; one longer than 200 characters is refused.
	Search string
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListCostReportsParams) query() url.Values {
	q := url.Values{}
	setText(q, "workspaceId", p.WorkspaceID)
	setText(q, "folderId", p.FolderID)
	setText(q, "search", p.Search)
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListCostReports returns a workspace's cost reports, or those of one folder. The workspace's default
// report comes first, then the newest. A restricted report this token may not open is left out.
//
// Needs a token with `viewCostReports` on the workspace.
//
// It sends `GET /v1/cost-reports`.
func (c *Client) ListCostReports(ctx context.Context, params ListCostReportsParams, opts ...RequestOption) (*Page[CostReport], error) {
	return send[Page[CostReport]](ctx, c, opListCostReports, call{query: params.query()}, opts)
}

// AllCostReports walks every page of [Client.ListCostReports] and yields its items one by one. An
// error ends it.
func (c *Client) AllCostReports(ctx context.Context, params ListCostReportsParams, opts ...RequestOption) iter.Seq2[CostReport, error] {
	return walk[CostReport](ctx, c, opListCostReports, call{query: params.query()}, opts)
}

var opPreviewCostReport = operation{name: "PreviewCostReport", method: http.MethodPost, path: "/v1/cost-reports/preview"}

// PreviewCostReportParams is the query of [Client.PreviewCostReport]. A field left at its zero value
// is not sent.
type PreviewCostReportParams struct {
	// Adds the unbilled-day estimates of each source billed by the month beside the billed cost: its
	// last billed month's cost per day, carried onto each later day up to yesterday until the next
	// bill replaces them. They are read apart, as each series group's and breakdown row's
	// `estimatedCost` and the summary's `totalEstimatedCost`, and every other figure stays billed.
	// With it, the combinations rank by billed and estimated cost together, so a slice of estimates
	// alone can take a top series or row and fold a billed one into `isOther`, and the forecast counts
	// the estimates as cost so far. The report's `settings.showEstimates`, which the console follows,
	// does not decide it. These are not the cost-of-change estimates of `/v1/cost-estimates`. Omitted
	// or false, the read is billed alone and the response carries neither field.
	IncludeEstimates *bool
}

func (p PreviewCostReportParams) query() url.Values {
	q := url.Values{}
	setValue(q, "includeEstimates", p.IncludeEstimates)
	return q
}

// PreviewCostReport returns the data a cost report with this definition would read, without saving it,
// to check a definition or to read figures no saved report has: the same answer as Get cost report
// data on the report Create cost report saves from the same fields. It takes every field of Create
// cost report but `name` and `folderId`, which only a saved report has. A definition create refuses is
// refused the same way, but for one it reads: a `waterfall` without a comparison, which is read as if
// no chart type were named. Calculations differ twice: a token without `viewCostReports` is refused a
// definition that names one, which create saves and the saved report's data leaves out, and one with
// an input this token may not read answers its `errorMessage` in place of a figure, where create
// refuses it. With `includeEstimates=true`, each series group and breakdown row also carries
// `estimatedCost`, its unbilled-day estimates: each source billed by the month carries its last billed
// month's cost per day onto each later day up to yesterday until the next bill replaces them, and the
// summary carries their sum as `totalEstimatedCost`. They are read apart: `cost`, `percent`,
// `totalCost` and every comparison figure stay billed, a slice of estimates alone reads `cost` 0, and
// a slice with nothing estimated reads `estimatedCost` 0. With it, the combinations rank by billed and
// estimated cost together and the forecast counts the estimates as cost so far, so both can differ
// from the read without it. Omitted or false, the read is billed alone whatever
// `settings.showEstimates` says, and the response leaves both fields out. With it, `estimatedCost` is
// left out too when no source in the window has a day to estimate, as under `measure` `usage` or
// `count`, and `totalEstimatedCost` when `totalCost` is null or when, with the workspace's conversion
// off, an estimate is in a currency other than `totalCost`'s.
//
// Needs a token with `viewCosts` on the workspace for every definition, `viewCostReports` too for a
// definition that charts a business metric, names a calculation or is read through a saved filter, and
// `viewBudgets` too for a definition that charts a budget.
//
// It sends `POST /v1/cost-reports/preview`.
func (c *Client) PreviewCostReport(ctx context.Context, params PreviewCostReportParams, body PreviewCostReportRequest, opts ...RequestOption) (*CostReportData, error) {
	workspaceID, err := c.requireWorkspace(body.WorkspaceID)
	if err != nil {
		return nil, err
	}
	body.WorkspaceID = workspaceID
	return send[CostReportData](ctx, c, opPreviewCostReport, call{query: params.query(), body: body}, opts)
}

var opSetCostReportAccess = operation{name: "SetCostReportAccess", method: http.MethodPut, path: "/v1/cost-reports/{costReportId}/access"}

// SetCostReportAccess restricts the cost report to the grants sent, replacing every grant it held, or
// lifts its restriction when `IsRestricted` is false, which takes no grants. The grants of a member's
// token name that member at `canManage`; without that grant the answer is 400 validation_failed, whose
// errors[0] is object_access_own_grant_missing with the member's ID in `userId`, and nothing is
// changed. Each member and team named must be an active member or a team of the organization. Needs
// Can manage on the cost report. A dashboard's share link leaves a restricted report out, so lifting
// the restriction of one on a dashboard with a live link reads cost.
//
// Needs a token with `updateCostReport` on the workspace. It also needs `viewCosts` to change what a
// live share link shows.
//
// It sends `PUT /v1/cost-reports/{costReportId}/access`.
func (c *Client) SetCostReportAccess(ctx context.Context, costReportID string, body SetObjectAccessRequest, opts ...RequestOption) (*ObjectAccess, error) {
	return send[ObjectAccess](ctx, c, opSetCostReportAccess, call{ids: []string{costReportID}, body: body}, opts)
}

var opUpdateCostReport = operation{name: "UpdateCostReport", method: http.MethodPatch, path: "/v1/cost-reports/{costReportId}", ifMatch: true}

// UpdateCostReport changes the fields the body names. A field left out keeps its value, one left out
// of settings included, and null empties the fields that can be empty. groupBy, calculations,
// settings.comparison and the lists inside settings are replaced whole. An empty list empties groupBy,
// calculations and settings.series, for which null is refused. The workspace's default report, All
// costs, keeps its name, filter and folder: a new name, filter, folder or saved filter for it is
// refused with 422, while its range, grouping, chart and settings save. A share link shows the report
// as it is saved, so changing what a live one shows reads cost.
//
// Needs a token with `updateCostReport` on the workspace. It also needs `viewCosts` to change what a
// live share link shows.
//
// It sends `PATCH /v1/cost-reports/{costReportId}` and takes [IfMatch].
func (c *Client) UpdateCostReport(ctx context.Context, costReportID string, body UpdateCostReportRequest, opts ...RequestOption) (*CostReport, error) {
	return send[CostReport](ctx, c, opUpdateCostReport, call{ids: []string{costReportID}, body: body}, opts)
}

// Custom costs

var opDeleteCustomCostUpload = operation{name: "DeleteCustomCostUpload", method: http.MethodDelete, path: "/v1/connections/{connectionId}/custom-cost-uploads/{customCostUploadId}"}

// DeleteCustomCostUpload deletes an upload and removes the cost it still contributes. Days a later
// upload replaced keep that upload's cost.
//
// Needs an organization token with `manageConnections`.
//
// It sends `DELETE /v1/connections/{connectionId}/custom-cost-uploads/{customCostUploadId}`.
func (c *Client) DeleteCustomCostUpload(ctx context.Context, connectionID string, customCostUploadID string, opts ...RequestOption) error {
	return exec(ctx, c, opDeleteCustomCostUpload, call{ids: []string{connectionID, customCostUploadID}}, opts)
}

var opGetCustomCostUpload = operation{name: "GetCustomCostUpload", method: http.MethodGet, path: "/v1/connections/{connectionId}/custom-cost-uploads/{customCostUploadId}"}

// GetCustomCostUpload returns one upload with its status and, when rows were refused or left out, the
// first errors of its report. billedTotals and invoice are null unless the token has
// manageConnections, or viewCosts in workspaces that together read the whole connection.
// amountsWithheldReason is then partOfConnection.
//
// Needs an organization token with `viewConnections`.
//
// It sends `GET /v1/connections/{connectionId}/custom-cost-uploads/{customCostUploadId}`.
func (c *Client) GetCustomCostUpload(ctx context.Context, connectionID string, customCostUploadID string, opts ...RequestOption) (*CustomCostUpload, error) {
	return send[CustomCostUpload](ctx, c, opGetCustomCostUpload, call{ids: []string{connectionID, customCostUploadID}}, opts)
}

var opListCustomCostUploads = operation{name: "ListCustomCostUploads", method: http.MethodGet, path: "/v1/connections/{connectionId}/custom-cost-uploads", largestPage: 100}

// ListCustomCostUploadsParams is the query of [Client.ListCustomCostUploads]. A field left at its zero
// value is not sent.
type ListCustomCostUploadsParams struct {
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListCustomCostUploadsParams) query() url.Values {
	q := url.Values{}
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListCustomCostUploads returns a custom provider's uploads, newest first, each with the days it
// covers and what it billed. billedTotals and invoice are null unless the token has manageConnections,
// or viewCosts in workspaces that together read the whole connection. amountsWithheldReason is then
// partOfConnection.
//
// Needs an organization token with `viewConnections`.
//
// It sends `GET /v1/connections/{connectionId}/custom-cost-uploads`.
func (c *Client) ListCustomCostUploads(ctx context.Context, connectionID string, params ListCustomCostUploadsParams, opts ...RequestOption) (*Page[CustomCostUpload], error) {
	return send[Page[CustomCostUpload]](ctx, c, opListCustomCostUploads, call{ids: []string{connectionID}, query: params.query()}, opts)
}

// AllCustomCostUploads walks every page of [Client.ListCustomCostUploads] and yields its items one by
// one. An error ends it.
func (c *Client) AllCustomCostUploads(ctx context.Context, connectionID string, params ListCustomCostUploadsParams, opts ...RequestOption) iter.Seq2[CustomCostUpload, error] {
	return walk[CustomCostUpload](ctx, c, opListCustomCostUploads, call{ids: []string{connectionID}, query: params.query()}, opts)
}

var opSubmitCustomCosts = operation{name: "SubmitCustomCosts", method: http.MethodPost, path: "/v1/connections/{connectionId}/custom-costs", idempotencyKey: true}

// SubmitCustomCosts submits a batch of cost records to a custom provider. A batch that another
// submission or upload for the same custom provider overtook while it ran answers 409
// concurrency_conflict and commits nothing; send it again. Submitted costs count toward the
// organization's monthly volume, one row for each day a cost is spread over, and the batch is checked
// whole: one that would pass a monthly volume limit set for the organization commits nothing. Each
// entry becomes one daily record per day of its charge period; a request may become at most 7,500
// records and, counting a spread entry once per day, 10,000,000 bytes of entries, and is refused with
// 400 otherwise.
//
// Needs an organization token with `syncConnections` for every request, and `manageConnections` as
// well when it replaces lines (replaceLines: true), which removes their earlier days.
//
// It sends `POST /v1/connections/{connectionId}/custom-costs` and takes [IdempotencyKey].
func (c *Client) SubmitCustomCosts(ctx context.Context, connectionID string, body SubmitCustomCostsRequest, opts ...RequestOption) (*CustomCostSubmission, error) {
	return send[CustomCostSubmission](ctx, c, opSubmitCustomCosts, call{ids: []string{connectionID}, body: body}, opts)
}

// The method that sends opUploadCustomCosts is written by hand.
var opUploadCustomCosts = operation{name: "UploadCustomCosts", method: http.MethodPost, path: "/v1/connections/{connectionId}/custom-cost-uploads"}

// Dashboards

var opCreateDashboard = operation{name: "CreateDashboard", method: http.MethodPost, path: "/v1/dashboards", idempotencyKey: true}

// CreateDashboard creates a dashboard without widgets. A workspace holds at most 100 dashboards.
//
// Needs a token with `createDashboard` on the workspace. It also needs `updateDashboard` to attach a
// saved filter.
//
// It sends `POST /v1/dashboards` and takes [IdempotencyKey].
func (c *Client) CreateDashboard(ctx context.Context, body CreateDashboardRequest, opts ...RequestOption) (*Dashboard, error) {
	workspaceID, err := c.requireWorkspace(body.WorkspaceID)
	if err != nil {
		return nil, err
	}
	body.WorkspaceID = workspaceID
	return send[Dashboard](ctx, c, opCreateDashboard, call{body: body}, opts)
}

var opCreateDashboardWidget = operation{name: "CreateDashboardWidget", method: http.MethodPost, path: "/v1/dashboards/{dashboardId}/widgets", idempotencyKey: true}

// CreateDashboardWidget adds a widget to a dashboard: a saved cost report drawn as a chart, a table, a
// KPI or its changes, a budget's spend against its amount, a saved savings view drawn as a table or a
// KPI, or words, rendered as markdown emphasis without HTML. The body names exactly one of
// `costReport`, `budget`, `savingsView` and `text`, which is the type of the widget for good. At most
// 50 per dashboard. A share link shows the dashboard as it is saved, so adding a report to one a live
// link shows reads cost.
//
// Needs a token with `viewCostReports` on the workspace for every widget, `updateDashboard` to change
// the dashboard, `viewBudgets` too for a budget widget, and `viewSavingsFindings` too for a savings
// view widget. It also needs `viewCosts` to change what a live share link shows.
//
// It sends `POST /v1/dashboards/{dashboardId}/widgets` and takes [IdempotencyKey].
func (c *Client) CreateDashboardWidget(ctx context.Context, dashboardID string, body CreateDashboardWidgetRequest, opts ...RequestOption) (*DashboardWidget, error) {
	return send[DashboardWidget](ctx, c, opCreateDashboardWidget, call{ids: []string{dashboardID}, body: body}, opts)
}

var opDeleteDashboard = operation{name: "DeleteDashboard", method: http.MethodDelete, path: "/v1/dashboards/{dashboardId}", ifMatch: true}

// DeleteDashboard deletes a dashboard and all its widgets.
//
// Needs a token with `deleteDashboard` on the workspace.
//
// It sends `DELETE /v1/dashboards/{dashboardId}` and takes [IfMatch].
func (c *Client) DeleteDashboard(ctx context.Context, dashboardID string, opts ...RequestOption) error {
	return exec(ctx, c, opDeleteDashboard, call{ids: []string{dashboardID}}, opts)
}

var opDeleteDashboardWidget = operation{name: "DeleteDashboardWidget", method: http.MethodDelete, path: "/v1/dashboards/{dashboardId}/widgets/{widgetId}", ifMatch: true}

// DeleteDashboardWidget removes one widget from a dashboard; the report it rendered is untouched. A
// delete that another request's change or delete of the widget overtook answers 409
// concurrency_conflict and removes nothing.
//
// Needs a token with `updateDashboard` on the workspace.
//
// It sends `DELETE /v1/dashboards/{dashboardId}/widgets/{widgetId}` and takes [IfMatch].
func (c *Client) DeleteDashboardWidget(ctx context.Context, dashboardID string, widgetID string, opts ...RequestOption) error {
	return exec(ctx, c, opDeleteDashboardWidget, call{ids: []string{dashboardID, widgetID}}, opts)
}

var opGetDashboard = operation{name: "GetDashboard", method: http.MethodGet, path: "/v1/dashboards/{dashboardId}"}

// GetDashboard returns a specific dashboard with widgets.
//
// Needs a token with `viewDashboards` on the workspace.
//
// It sends `GET /v1/dashboards/{dashboardId}`.
func (c *Client) GetDashboard(ctx context.Context, dashboardID string, opts ...RequestOption) (*Dashboard, error) {
	return send[Dashboard](ctx, c, opGetDashboard, call{ids: []string{dashboardID}}, opts)
}

var opGetDashboardAccess = operation{name: "GetDashboardAccess", method: http.MethodGet, path: "/v1/dashboards/{dashboardId}/access"}

// GetDashboardAccess returns whether the dashboard is restricted and who its grants name. A restricted
// dashboard is reached only by the members, teams or organization a grant names, at Can view, Can edit
// or Can manage, and by the organization's Owners and service tokens; workspace access still bounds
// every grant. Needs Can manage on the dashboard.
//
// Needs a token with `updateDashboard` on the workspace.
//
// It sends `GET /v1/dashboards/{dashboardId}/access`.
func (c *Client) GetDashboardAccess(ctx context.Context, dashboardID string, opts ...RequestOption) (*ObjectAccess, error) {
	return send[ObjectAccess](ctx, c, opGetDashboardAccess, call{ids: []string{dashboardID}}, opts)
}

var opGetDashboardWidget = operation{name: "GetDashboardWidget", method: http.MethodGet, path: "/v1/dashboards/{dashboardId}/widgets/{widgetId}"}

// GetDashboardWidget returns one widget of a dashboard.
//
// Needs a token with `viewDashboards` on the workspace.
//
// It sends `GET /v1/dashboards/{dashboardId}/widgets/{widgetId}`.
func (c *Client) GetDashboardWidget(ctx context.Context, dashboardID string, widgetID string, opts ...RequestOption) (*DashboardWidget, error) {
	return send[DashboardWidget](ctx, c, opGetDashboardWidget, call{ids: []string{dashboardID, widgetID}}, opts)
}

var opGetDashboardWidgetData = operation{name: "GetDashboardWidgetData", method: http.MethodGet, path: "/v1/dashboards/{dashboardId}/widgets/{widgetId}/data"}

// GetDashboardWidgetData returns a report widget's computed cost data as its dashboard shows it: the
// widget's report read through the dashboard's saved filter and over the dashboard's date range,
// unless the widget sets its own. A widget of another type has no cost data and is refused, and one
// whose cost report was deleted answers 404. A chart carries the calculation its report draws, in
// `Calculations`, and a KPI showing a calculation carries it in `KPICalculation`. A KPI showing the
// month-end forecast reads the current month and carries it in `forecast.total`; `Forecast` is null on
// the month's last day or with too little history. A widget drawn as its changes carries the tree in
// `Changes`, or the reason it has none in `ChangesUnavailableReason`. A dashboard or widget read by
// the hour leaves out a comparison whose hours are no longer kept.
//
// Needs a token with `viewDashboards` on the workspace to read the dashboard, `viewCosts` to read the
// widget's cost, `viewCostReports` too for a widget whose report charts a business metric, and to read
// its calculations, which are left out without it, and `viewBudgets` too for a widget whose report
// charts a budget.
//
// It sends `GET /v1/dashboards/{dashboardId}/widgets/{widgetId}/data`.
func (c *Client) GetDashboardWidgetData(ctx context.Context, dashboardID string, widgetID string, opts ...RequestOption) (*CostReportData, error) {
	return send[CostReportData](ctx, c, opGetDashboardWidgetData, call{ids: []string{dashboardID, widgetID}}, opts)
}

var opListDashboardVersions = operation{name: "ListDashboardVersions", method: http.MethodGet, path: "/v1/dashboards/{dashboardId}/versions", largestPage: 100}

// ListDashboardVersionsParams is the query of [Client.ListDashboardVersions]. A field left at its zero
// value is not sent.
type ListDashboardVersionsParams struct {
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListDashboardVersionsParams) query() url.Values {
	q := url.Values{}
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListDashboardVersions returns the dashboard's saved states, newest first. Every change to the
// dashboard or its widgets records one; one author's changes within ten minutes of the version's first
// are one version, and a dashboard keeps its newest 50.
//
// Needs a token with `viewDashboards` on the workspace.
//
// It sends `GET /v1/dashboards/{dashboardId}/versions`.
func (c *Client) ListDashboardVersions(ctx context.Context, dashboardID string, params ListDashboardVersionsParams, opts ...RequestOption) (*Page[DashboardVersion], error) {
	return send[Page[DashboardVersion]](ctx, c, opListDashboardVersions, call{ids: []string{dashboardID}, query: params.query()}, opts)
}

// AllDashboardVersions walks every page of [Client.ListDashboardVersions] and yields its items one by
// one. An error ends it.
func (c *Client) AllDashboardVersions(ctx context.Context, dashboardID string, params ListDashboardVersionsParams, opts ...RequestOption) iter.Seq2[DashboardVersion, error] {
	return walk[DashboardVersion](ctx, c, opListDashboardVersions, call{ids: []string{dashboardID}, query: params.query()}, opts)
}

var opListDashboards = operation{name: "ListDashboards", method: http.MethodGet, path: "/v1/dashboards", defaultWorkspace: true, needsWorkspace: true, largestPage: 100}

// ListDashboardsParams is the query of [Client.ListDashboards]. A field left at its zero value is not
// sent.
type ListDashboardsParams struct {
	// The workspace whose dashboards are listed. Empty, it is the client's default workspace
	// ([WithWorkspaceID]). Required.
	WorkspaceID string
	// Lists only the dashboards filed directly in this folder.
	FolderID string
	// Lists only the items whose name holds every word of the search, in any order, case ignored. A
	// blank search lists every item; one longer than 200 characters is refused.
	Search string
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListDashboardsParams) query() url.Values {
	q := url.Values{}
	setText(q, "workspaceId", p.WorkspaceID)
	setText(q, "folderId", p.FolderID)
	setText(q, "search", p.Search)
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListDashboards returns all dashboards for a workspace, oldest first, optionally filtered by folder.
//
// Needs a token with `viewDashboards` on the workspace.
//
// It sends `GET /v1/dashboards`.
func (c *Client) ListDashboards(ctx context.Context, params ListDashboardsParams, opts ...RequestOption) (*Page[Dashboard], error) {
	return send[Page[Dashboard]](ctx, c, opListDashboards, call{query: params.query()}, opts)
}

// AllDashboards walks every page of [Client.ListDashboards] and yields its items one by one. An error
// ends it.
func (c *Client) AllDashboards(ctx context.Context, params ListDashboardsParams, opts ...RequestOption) iter.Seq2[Dashboard, error] {
	return walk[Dashboard](ctx, c, opListDashboards, call{query: params.query()}, opts)
}

var opRestoreDashboardVersion = operation{name: "RestoreDashboardVersion", method: http.MethodPost, path: "/v1/dashboards/{dashboardId}/versions/{versionId}/restore"}

// RestoreDashboardVersion puts the dashboard back as the version holds it: its name, date range, saved
// filter, filter, comparison, grouping, cost basis and widgets. Its description, tags, owner and
// folder stay as they are. A saved filter deleted since is left out, and savedFilterId is then null. A
// version whose filter or grouping names a virtual tag or segment deleted since is not restored, and
// the 404 names what is gone. A widget still on the dashboard keeps its id; one removed since is added
// again with a new id; one added since is removed. A widget whose report, budget or savings view was
// deleted is left out and listed in skippedWidgets, one of a savings view without its title for a
// token without viewSavingsFindings. The restore is recorded as the newest version. A share link shows
// the dashboard as it is saved, so a restore that changes what a live one shows reads cost.
//
// Needs a token with `updateDashboard` on the workspace for every request, `viewSavingsFindings` too
// when the restore adds a savings view widget back, and `viewBudgets` too when it draws a budget as a
// table again. It also needs `viewCosts` to change what a live share link shows.
//
// It sends `POST /v1/dashboards/{dashboardId}/versions/{versionId}/restore`.
func (c *Client) RestoreDashboardVersion(ctx context.Context, dashboardID string, versionID string, opts ...RequestOption) (*DashboardRestored, error) {
	return send[DashboardRestored](ctx, c, opRestoreDashboardVersion, call{ids: []string{dashboardID, versionID}}, opts)
}

var opSetDashboardAccess = operation{name: "SetDashboardAccess", method: http.MethodPut, path: "/v1/dashboards/{dashboardId}/access"}

// SetDashboardAccess restricts the dashboard to the grants sent, replacing every grant it held, or
// lifts its restriction when `IsRestricted` is false, which takes no grants. The grants of a member's
// token name that member at `canManage`; without that grant the answer is 400 validation_failed, whose
// errors[0] is object_access_own_grant_missing with the member's ID in `userId`, and nothing is
// changed. Each member and team named must be an active member or a team of the organization. Needs
// Can manage on the dashboard.
//
// Needs a token with `updateDashboard` on the workspace.
//
// It sends `PUT /v1/dashboards/{dashboardId}/access`.
func (c *Client) SetDashboardAccess(ctx context.Context, dashboardID string, body SetObjectAccessRequest, opts ...RequestOption) (*ObjectAccess, error) {
	return send[ObjectAccess](ctx, c, opSetDashboardAccess, call{ids: []string{dashboardID}, body: body}, opts)
}

var opUpdateDashboard = operation{name: "UpdateDashboard", method: http.MethodPatch, path: "/v1/dashboards/{dashboardId}", ifMatch: true}

// UpdateDashboard changes the fields the body names. A field left out keeps its value, and null
// empties a field that can be empty. A share link shows the dashboard as it is saved, so changing the
// range, filter, saved filter, comparison, grouping or cost basis a live one shows reads cost.
//
// Needs a token with `updateDashboard` on the workspace. It also needs `viewCosts` to change what a
// live share link shows.
//
// It sends `PATCH /v1/dashboards/{dashboardId}` and takes [IfMatch].
func (c *Client) UpdateDashboard(ctx context.Context, dashboardID string, body UpdateDashboardRequest, opts ...RequestOption) (*Dashboard, error) {
	return send[Dashboard](ctx, c, opUpdateDashboard, call{ids: []string{dashboardID}, body: body}, opts)
}

var opUpdateDashboardWidget = operation{name: "UpdateDashboardWidget", method: http.MethodPatch, path: "/v1/dashboards/{dashboardId}/widgets/{widgetId}", ifMatch: true}

// UpdateDashboardWidget changes the fields the body names. A field left out keeps its value, down to
// one side of the position and one field of an option, null removes a field of an option or the
// option, and null options remove them all. Null is taken in the title only where the widget answers
// null, and changes nothing. Fields that need each other, such as a custom range and its two days, are
// checked as the change leaves them. The body names what to change under the widget's own type; the
// type and what the widget shows stay, so a different report is a new widget. A change that another
// request's change or delete of the widget overtook answers 409 concurrency_conflict and changes
// nothing. A share link shows the dashboard as it is saved, so changing what a live one reads for a
// report widget reads cost.
//
// Needs a token with `updateDashboard` on the workspace to change the dashboard, and `viewBudgets` too
// to turn a budget widget into a table. It also needs `viewCosts` to change what a live share link
// shows.
//
// It sends `PATCH /v1/dashboards/{dashboardId}/widgets/{widgetId}` and takes [IfMatch].
func (c *Client) UpdateDashboardWidget(ctx context.Context, dashboardID string, widgetID string, body UpdateDashboardWidgetRequest, opts ...RequestOption) (*DashboardWidget, error) {
	return send[DashboardWidget](ctx, c, opUpdateDashboardWidget, call{ids: []string{dashboardID, widgetID}, body: body}, opts)
}

// Data processing agreement

var opGetDataProcessingAgreement = operation{name: "GetDataProcessingAgreement", method: http.MethodGet, path: "/v1/data-processing-agreement"}

// GetDataProcessingAgreement returns whether the organization's plan comes with a signed data
// processing agreement, and whether one is in force. A missing agreement does not pause cost
// collection. Read-only: the agreement is signed outside the product and recorded by Costnative.
//
// Needs an organization token with `viewOrganization`.
//
// It sends `GET /v1/data-processing-agreement`.
func (c *Client) GetDataProcessingAgreement(ctx context.Context, opts ...RequestOption) (*DataProcessingAgreementStatus, error) {
	return send[DataProcessingAgreementStatus](ctx, c, opGetDataProcessingAgreement, call{}, opts)
}

// Events

var opGetEvent = operation{name: "GetEvent", method: http.MethodGet, path: "/v1/events/{eventId}"}

// GetEvent returns one event of the last 30 days with the data its webhook deliveries carry. An event
// the token may not read answers 404, as one that does not exist does.
//
// Needs a token with `viewWorkspace`; a workspace token reads one of its own workspace only.
//
// It sends `GET /v1/events/{eventId}`.
func (c *Client) GetEvent(ctx context.Context, eventID string, opts ...RequestOption) (*Event, error) {
	return send[Event](ctx, c, opGetEvent, call{ids: []string{eventID}}, opts)
}

var opListEvents = operation{name: "ListEvents", method: http.MethodGet, path: "/v1/events", defaultWorkspace: true, largestPage: 100}

// ListEventsParams is the query of [Client.ListEvents]. A field left at its zero value is not sent.
type ListEventsParams struct {
	// Only events of one of these types, such as `budget_alert`. Repeat the parameter for several.
	// Left out, events of every type. At most 14 values.
	Types []EventType
	// Only events that happened in this workspace. Empty, it is the client's default workspace
	// ([WithWorkspaceID]).
	WorkspaceID string
	// The first instant listed, included, as RFC 3339.
	From *time.Time
	// The first instant not listed, as RFC 3339: an event at exactly this instant is left out, so one
	// interval's to can be the next one's from without listing an event twice.
	To *time.Time
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListEventsParams) query() url.Values {
	q := url.Values{}
	setTexts(q, "types", p.Types)
	setText(q, "workspaceId", p.WorkspaceID)
	setValue(q, "from", p.From)
	setValue(q, "to", p.To)
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListEvents returns the events of the last 30 days the token may read, newest first, each with the
// data its webhook deliveries carry, including events no webhook received. Each event is read as the
// object it reports: a workspace's events need its workspace, a connection's need the connections,
// billing events billing and audit events the audit log. A workspaceId that names no workspace of the
// organization answers 404.
//
// Needs a token with `viewWorkspace`; a workspace token lists its own workspace only.
//
// It sends `GET /v1/events`.
func (c *Client) ListEvents(ctx context.Context, params ListEventsParams, opts ...RequestOption) (*Page[Event], error) {
	return send[Page[Event]](ctx, c, opListEvents, call{query: params.query()}, opts)
}

// AllEvents walks every page of [Client.ListEvents] and yields its items one by one. An error ends it.
func (c *Client) AllEvents(ctx context.Context, params ListEventsParams, opts ...RequestOption) iter.Seq2[Event, error] {
	return walk[Event](ctx, c, opListEvents, call{query: params.query()}, opts)
}

// Exchange rates

var opGetExchangeRate = operation{name: "GetExchangeRate", method: http.MethodGet, path: "/v1/exchange-rates/rate"}

// GetExchangeRateParams is the query of [Client.GetExchangeRate]. A field left at its zero value is
// not sent.
type GetExchangeRateParams struct {
	// The currency to convert from, as an ISO 4217 code such as `USD`. Required.
	BaseCurrency string
	// The currency to convert to, as an ISO 4217 code such as `EUR`. Required.
	TargetCurrency string
	// The day to price. Takes the last publication on or before it, named in `EffectiveDate`; defaults
	// to the latest publication day. Not before 1999-01-04. As YYYY-MM-DD.
	Date string
}

func (p GetExchangeRateParams) query() url.Values {
	q := url.Values{}
	setText(q, "baseCurrency", p.BaseCurrency)
	setText(q, "targetCurrency", p.TargetCurrency)
	setText(q, "date", p.Date)
	return q
}

// GetExchangeRate returns the rate for a currency pair from the last ECB publication on or before
// date, named in effectiveDate; the latest publication when date is omitted or later. Every pair
// derives through the euro, so inverse and cross pairs are computed from the euro rates. A pair with
// no rate published on that day answers 404.
//
// Needs any valid token.
//
// It sends `GET /v1/exchange-rates/rate`.
func (c *Client) GetExchangeRate(ctx context.Context, params GetExchangeRateParams, opts ...RequestOption) (*ExchangeRate, error) {
	return send[ExchangeRate](ctx, c, opGetExchangeRate, call{query: params.query()}, opts)
}

var opGetExchangeRatePolicy = operation{name: "GetExchangeRatePolicy", method: http.MethodGet, path: "/v1/workspaces/{workspaceId}/exchange-rate-policy"}

// GetExchangeRatePolicy: The conversion method, the named rate source, and the period the policy
// applies to. Read-only: the policy is an accounting decision recorded with the account, not a
// setting.
//
// Needs a token with `viewCosts` on the workspace.
//
// It sends `GET /v1/workspaces/{workspaceId}/exchange-rate-policy`.
func (c *Client) GetExchangeRatePolicy(ctx context.Context, workspaceID string, opts ...RequestOption) (*ExchangeRatePolicyStatus, error) {
	return send[ExchangeRatePolicyStatus](ctx, c, opGetExchangeRatePolicy, call{ids: []string{workspaceID}}, opts)
}

var opListCurrencies = operation{name: "ListCurrencies", method: http.MethodGet, path: "/v1/currencies", largestPage: 100}

// ListCurrenciesParams is the query of [Client.ListCurrencies]. A field left at its zero value is not
// sent.
type ListCurrenciesParams struct {
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListCurrenciesParams) query() url.Values {
	q := url.Values{}
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListCurrencies returns the currencies exchange rates are published for, by code.
//
// Needs any valid token.
//
// It sends `GET /v1/currencies`.
func (c *Client) ListCurrencies(ctx context.Context, params ListCurrenciesParams, opts ...RequestOption) (*Page[Currency], error) {
	return send[Page[Currency]](ctx, c, opListCurrencies, call{query: params.query()}, opts)
}

// AllCurrencies walks every page of [Client.ListCurrencies] and yields its items one by one. An error
// ends it.
func (c *Client) AllCurrencies(ctx context.Context, params ListCurrenciesParams, opts ...RequestOption) iter.Seq2[Currency, error] {
	return walk[Currency](ctx, c, opListCurrencies, call{query: params.query()}, opts)
}

var opListExchangeRates = operation{name: "ListExchangeRates", method: http.MethodGet, path: "/v1/exchange-rates", largestPage: 100}

// ListExchangeRatesParams is the query of [Client.ListExchangeRates]. A field left at its zero value
// is not sent.
type ListExchangeRatesParams struct {
	// The first publication day listed, included. Defaults to the latest publication day, or to
	// endDate when that is earlier. As YYYY-MM-DD.
	StartDate string
	// The last publication day listed, included. Defaults to the latest publication day. As
	// YYYY-MM-DD.
	EndDate string
	// Only the rates to this currency, as an ISO 4217 code such as `USD`.
	TargetCurrency string
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListExchangeRatesParams) query() url.Values {
	q := url.Values{}
	setText(q, "startDate", p.StartDate)
	setText(q, "endDate", p.EndDate)
	setText(q, "targetCurrency", p.TargetCurrency)
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListExchangeRates returns the published exchange rates over a window of publication days, paged; the
// window defaults to the latest publication day. The earliest day comes first, and the rates of a day
// are by targetCurrency. Every listed rate is from the euro. For any other pair read GET
// /v1/exchange-rates/rate.
//
// Needs any valid token.
//
// It sends `GET /v1/exchange-rates`.
func (c *Client) ListExchangeRates(ctx context.Context, params ListExchangeRatesParams, opts ...RequestOption) (*Page[ExchangeRate], error) {
	return send[Page[ExchangeRate]](ctx, c, opListExchangeRates, call{query: params.query()}, opts)
}

// AllExchangeRates walks every page of [Client.ListExchangeRates] and yields its items one by one. An
// error ends it.
func (c *Client) AllExchangeRates(ctx context.Context, params ListExchangeRatesParams, opts ...RequestOption) iter.Seq2[ExchangeRate, error] {
	return walk[ExchangeRate](ctx, c, opListExchangeRates, call{query: params.query()}, opts)
}

// Folders

var opCreateFolder = operation{name: "CreateFolder", method: http.MethodPost, path: "/v1/folders", idempotencyKey: true}

// CreateFolder creates a new folder for organizing reports.
//
// Needs a token with `createFolder` on the workspace. It also needs `updateFolder` to attach a saved
// filter.
//
// It sends `POST /v1/folders` and takes [IdempotencyKey].
func (c *Client) CreateFolder(ctx context.Context, body CreateFolderRequest, opts ...RequestOption) (*Folder, error) {
	workspaceID, err := c.requireWorkspace(body.WorkspaceID)
	if err != nil {
		return nil, err
	}
	body.WorkspaceID = workspaceID
	return send[Folder](ctx, c, opCreateFolder, call{body: body}, opts)
}

var opDeleteFolder = operation{name: "DeleteFolder", method: http.MethodDelete, path: "/v1/folders/{folderId}", ifMatch: true}

// DeleteFolder deletes a folder. Its reports, dashboards and subfolders move to its parent folder, or
// to the top level when it has none, out from under its saved filter, so deleting a folder a live
// share link reads through reads cost. A restricted folder has to be empty first.
//
// Needs a token with `deleteFolder` on the workspace. It also needs `viewCosts` to change what a live
// share link shows.
//
// It sends `DELETE /v1/folders/{folderId}` and takes [IfMatch].
func (c *Client) DeleteFolder(ctx context.Context, folderID string, opts ...RequestOption) error {
	return exec(ctx, c, opDeleteFolder, call{ids: []string{folderID}}, opts)
}

var opGetFolder = operation{name: "GetFolder", method: http.MethodGet, path: "/v1/folders/{folderId}"}

// GetFolder returns a folder. The folders in it are listed with parentFolderId.
//
// Needs a token with `viewCostReports` on the workspace.
//
// It sends `GET /v1/folders/{folderId}`.
func (c *Client) GetFolder(ctx context.Context, folderID string, opts ...RequestOption) (*Folder, error) {
	return send[Folder](ctx, c, opGetFolder, call{ids: []string{folderID}}, opts)
}

var opGetFolderAccess = operation{name: "GetFolderAccess", method: http.MethodGet, path: "/v1/folders/{folderId}/access"}

// GetFolderAccess returns whether the folder is restricted and who its grants name. A restricted
// folder, and every report, dashboard and subfolder below it, is reached only by the members, teams or
// organization a grant names, at Can view, Can edit or Can manage, and by the organization's Owners
// and service tokens; an item below it also passes its own restriction, at the lowest right along the
// path. Needs Can manage on the folder.
//
// Needs a token with `updateFolder` on the workspace.
//
// It sends `GET /v1/folders/{folderId}/access`.
func (c *Client) GetFolderAccess(ctx context.Context, folderID string, opts ...RequestOption) (*ObjectAccess, error) {
	return send[ObjectAccess](ctx, c, opGetFolderAccess, call{ids: []string{folderID}}, opts)
}

var opListFolders = operation{name: "ListFolders", method: http.MethodGet, path: "/v1/folders", defaultWorkspace: true, needsWorkspace: true, largestPage: 100}

// ListFoldersParams is the query of [Client.ListFolders]. A field left at its zero value is not sent.
type ListFoldersParams struct {
	// The workspace whose folders are listed. Empty, it is the client's default workspace
	// ([WithWorkspaceID]). Required.
	WorkspaceID string
	// Lists only the folders directly in this folder.
	ParentFolderID string
	// Lists only the folders at the top of the workspace, which have no parent. Not sent with
	// `ParentFolderID`.
	WithoutParentFolder *bool
	// Lists only the items whose name holds every word of the search, in any order, case ignored. A
	// blank search lists every item; one longer than 200 characters is refused.
	Search string
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListFoldersParams) query() url.Values {
	q := url.Values{}
	setText(q, "workspaceId", p.WorkspaceID)
	setText(q, "parentFolderId", p.ParentFolderID)
	setValue(q, "withoutParentFolder", p.WithoutParentFolder)
	setText(q, "search", p.Search)
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListFolders returns every folder of a workspace at any depth, one entry each, oldest first.
// parentFolderId says where each one sits, so a client builds the tree from it. A folder the token
// cannot open is left out with the folders in it.
//
// Needs a token with `viewCostReports` on the workspace.
//
// It sends `GET /v1/folders`.
func (c *Client) ListFolders(ctx context.Context, params ListFoldersParams, opts ...RequestOption) (*Page[Folder], error) {
	return send[Page[Folder]](ctx, c, opListFolders, call{query: params.query()}, opts)
}

// AllFolders walks every page of [Client.ListFolders] and yields its items one by one. An error ends
// it.
func (c *Client) AllFolders(ctx context.Context, params ListFoldersParams, opts ...RequestOption) iter.Seq2[Folder, error] {
	return walk[Folder](ctx, c, opListFolders, call{query: params.query()}, opts)
}

var opSetFolderAccess = operation{name: "SetFolderAccess", method: http.MethodPut, path: "/v1/folders/{folderId}/access"}

// SetFolderAccess restricts the folder, and with it every report, dashboard and subfolder below it, to
// the grants sent, replacing every grant it held, or lifts its restriction when `IsRestricted` is
// `false`, which takes no grants. The grants of a member's token name that member at `canManage`;
// without that grant the answer is 400 validation_failed, whose errors[0] is
// object_access_own_grant_missing with the member's ID in `userId`, and nothing is changed. Each
// member and team named must be an active member or a team of the organization. Needs Can manage on
// the folder. A dashboard's share link leaves a report in a restricted folder out, so lifting the
// restriction of one holding a report such a dashboard shows reads cost.
//
// Needs a token with `updateFolder` on the workspace. It also needs `viewCosts` to change what a live
// share link shows.
//
// It sends `PUT /v1/folders/{folderId}/access`.
func (c *Client) SetFolderAccess(ctx context.Context, folderID string, body SetObjectAccessRequest, opts ...RequestOption) (*ObjectAccess, error) {
	return send[ObjectAccess](ctx, c, opSetFolderAccess, call{ids: []string{folderID}, body: body}, opts)
}

var opUpdateFolder = operation{name: "UpdateFolder", method: http.MethodPatch, path: "/v1/folders/{folderId}", ifMatch: true}

// UpdateFolder changes the fields the body names. A field left out keeps its value, a null
// parentFolderId moves the folder to the top of the tree and a null savedFilterId detaches its saved
// filter. A report is read through its folders' saved filters, so moving a folder a live share link
// reads through, or changing its filter, reads cost.
//
// Needs a token with `updateFolder` on the workspace. It also needs `viewCosts` to change what a live
// share link shows.
//
// It sends `PATCH /v1/folders/{folderId}` and takes [IfMatch].
func (c *Client) UpdateFolder(ctx context.Context, folderID string, body UpdateFolderRequest, opts ...RequestOption) (*Folder, error) {
	return send[Folder](ctx, c, opUpdateFolder, call{ids: []string{folderID}, body: body}, opts)
}

// Kubernetes

var opGetKubernetesEfficiency = operation{name: "GetKubernetesEfficiency", method: http.MethodGet, path: "/v1/kubernetes/efficiency", defaultWorkspace: true, needsWorkspace: true}

// GetKubernetesEfficiencyParams is the query of [Client.GetKubernetesEfficiency]. A field left at its
// zero value is not sent.
type GetKubernetesEfficiencyParams struct {
	// The workspace whose clusters are read. Empty, it is the client's default workspace
	// ([WithWorkspaceID]). Required.
	WorkspaceID string
	// The days read, by name, such as `lastMonth`, or `custom` for `StartDate` and `EndDate`. A named
	// range ends on the day the workspace's time zone shows now, and the answer holds the dates it
	// stands for. Without it and without dates, the read covers `last30Days`.
	DateRange DateRange
	// The first day read. Both dates are sent together, alone or with `dateRange=custom`, and refused
	// with any other `DateRange`. As YYYY-MM-DD.
	StartDate string
	// The last day read, itself included, not before `StartDate`. Both dates are sent together, alone
	// or with `dateRange=custom`, and refused with any other `DateRange`. As YYYY-MM-DD.
	EndDate string
	// What each row is, written as `GroupBy` on `GET /v1/costs` writes a slot: cluster, namespace,
	// workload, region, nodePool or label:<key>, with the key of a pod label (k8s:label:<name>) or a
	// node label (k8s:node_label:<name>). A workload is a controller, or a pod without one, and a node
	// pool is of one cluster. A region or a label's value goes across clusters. Required.
	GroupBy string
	// The cost filter, as its JSON document or as CQL text such as `costs.provider = 'aws' AND
	// costs.region LIKE 'eu-%'`; the language is described in the documentation's guide Filter with
	// CQL. Omitted means no filter.
	Filter string
	// A saved filter of the workspace to read through, for a filter too long for an address. Refused
	// beside `Filter`. The token also needs `viewCostReports` on the workspace.
	SavedFilterID string
}

func (p GetKubernetesEfficiencyParams) query() url.Values {
	q := url.Values{}
	setText(q, "workspaceId", p.WorkspaceID)
	setText(q, "dateRange", p.DateRange)
	setText(q, "startDate", p.StartDate)
	setText(q, "endDate", p.EndDate)
	setText(q, "groupBy", p.GroupBy)
	setText(q, "filter", p.Filter)
	setText(q, "savedFilterId", p.SavedFilterID)
	return q
}

// GetKubernetesEfficiency: Returns, without the cost of volumes, the cost, idle cost, unused request
// cost and CPU and memory used and peak over requested of the workspace's Kubernetes clusters over a
// window, per cluster, namespace, workload, node pool, region or value of a pod or node label, largest
// cost first. It reads the clusters' own rows, never the cloud connection's, and returns at most 500
// rows; total adds up every row, those left out included.
//
// Needs a token with `viewCosts` on the workspace. It also needs `viewCostReports` to read cost
// through a saved filter.
//
// It sends `GET /v1/kubernetes/efficiency`.
func (c *Client) GetKubernetesEfficiency(ctx context.Context, params GetKubernetesEfficiencyParams, opts ...RequestOption) (*KubernetesEfficiency, error) {
	return send[KubernetesEfficiency](ctx, c, opGetKubernetesEfficiency, call{query: params.query()}, opts)
}

var opGetKubernetesEfficiencyHistory = operation{name: "GetKubernetesEfficiencyHistory", method: http.MethodGet, path: "/v1/kubernetes/efficiency/history", defaultWorkspace: true, needsWorkspace: true}

// GetKubernetesEfficiencyHistoryParams is the query of [Client.GetKubernetesEfficiencyHistory]. A
// field left at its zero value is not sent.
type GetKubernetesEfficiencyHistoryParams struct {
	// The workspace whose clusters are read. Empty, it is the client's default workspace
	// ([WithWorkspaceID]). Required.
	WorkspaceID string
	// The days read, by name, such as `lastMonth`, or `custom` for `StartDate` and `EndDate`. A named
	// range ends on the day the workspace's time zone shows now, and the answer holds the dates it
	// stands for. Without it and without dates, the read covers `last30Days`.
	DateRange DateRange
	// The first day read. Both dates are sent together, alone or with `dateRange=custom`, and refused
	// with any other `DateRange`. As YYYY-MM-DD.
	StartDate string
	// The last day read, itself included, not before `StartDate`. Both dates are sent together, alone
	// or with `dateRange=custom`, and refused with any other `DateRange`. As YYYY-MM-DD.
	EndDate string
	// The bin each point covers: `day`, `week` (from Monday), `month` or `quarter`. The agent reports
	// by the day, so `hour` and `cumulative` are refused.
	Granularity Granularity
	// The cost filter, as its JSON document or as CQL text such as `costs.provider = 'aws' AND
	// costs.region LIKE 'eu-%'`; the language is described in the documentation's guide Filter with
	// CQL. Omitted means no filter.
	Filter string
	// A saved filter of the workspace to read through, for a filter too long for an address. Refused
	// beside `Filter`. The token also needs `viewCostReports` on the workspace.
	SavedFilterID string
}

func (p GetKubernetesEfficiencyHistoryParams) query() url.Values {
	q := url.Values{}
	setText(q, "workspaceId", p.WorkspaceID)
	setText(q, "dateRange", p.DateRange)
	setText(q, "startDate", p.StartDate)
	setText(q, "endDate", p.EndDate)
	setText(q, "granularity", p.Granularity)
	setText(q, "filter", p.Filter)
	setText(q, "savedFilterId", p.SavedFilterID)
	return q
}

// GetKubernetesEfficiencyHistory: Returns, without the cost of volumes, the cost, idle cost, unused
// request cost and CPU and memory used and peak over requested of the workspace's Kubernetes clusters
// together, one point per day, week, month or quarter, oldest first. A bin without a report from any
// cluster has no point. The points of a window add up to the total of GET /v1/kubernetes/efficiency
// over the same window and filter.
//
// Needs a token with `viewCosts` on the workspace. It also needs `viewCostReports` to read cost
// through a saved filter.
//
// It sends `GET /v1/kubernetes/efficiency/history`.
func (c *Client) GetKubernetesEfficiencyHistory(ctx context.Context, params GetKubernetesEfficiencyHistoryParams, opts ...RequestOption) (*KubernetesEfficiencyHistory, error) {
	return send[KubernetesEfficiencyHistory](ctx, c, opGetKubernetesEfficiencyHistory, call{query: params.query()}, opts)
}

// Notes

var opCreateNote = operation{name: "CreateNote", method: http.MethodPost, path: "/v1/notes", idempotencyKey: true}

// CreateNote pins a dated note to one to ten of the workspace's cost reports, or without costReportIds
// to every report of the workspace, as a deploy pipeline or an incident tool does. The body names
// exactly one of startDate and occurredAt, which dates the note in the workspace's time zone. On the
// whole workspace, endDate keeps the alerts the note covers quiet through that day, which takes the
// right to manage alerts and sight of all the cost it covers. A cost report that is not one of the
// workspace's answers 404 naming it.
//
// Needs a token with `updateCostReport` on the workspace for every request, and `manageCostAlerts` too
// for an end day on a note without costReportIds, which keeps alerts quiet.
//
// It sends `POST /v1/notes` and takes [IdempotencyKey].
func (c *Client) CreateNote(ctx context.Context, body CreateNoteRequest, opts ...RequestOption) (*Note, error) {
	workspaceID, err := c.requireWorkspace(body.WorkspaceID)
	if err != nil {
		return nil, err
	}
	body.WorkspaceID = workspaceID
	return send[Note](ctx, c, opCreateNote, call{body: body}, opts)
}

var opDeleteNote = operation{name: "DeleteNote", method: http.MethodDelete, path: "/v1/notes/{noteId}", ifMatch: true}

// DeleteNote deletes a note, a budget's or cost alert's included; the cost reports it stood on stay.
//
// Needs a token with `updateCostReport` on the workspace.
//
// It sends `DELETE /v1/notes/{noteId}` and takes [IfMatch].
func (c *Client) DeleteNote(ctx context.Context, noteID string, opts ...RequestOption) error {
	return exec(ctx, c, opDeleteNote, call{ids: []string{noteID}}, opts)
}

var opGetNote = operation{name: "GetNote", method: http.MethodGet, path: "/v1/notes/{noteId}"}

// GetNote returns a note of the workspace. One whose every cost report is deleted answers 404.
//
// Needs a token with `viewCostReports` on the workspace.
//
// It sends `GET /v1/notes/{noteId}`.
func (c *Client) GetNote(ctx context.Context, noteID string, opts ...RequestOption) (*Note, error) {
	return send[Note](ctx, c, opGetNote, call{ids: []string{noteID}}, opts)
}

var opListChangeEvents = operation{name: "ListChangeEvents", method: http.MethodGet, path: "/v1/change-events", defaultWorkspace: true, needsWorkspace: true, largestPage: 100}

// ListChangeEventsParams is the query of [Client.ListChangeEvents]. A field left at its zero value is
// not sent.
type ListChangeEventsParams struct {
	// The workspace whose change events are listed. Empty, it is the client's default workspace
	// ([WithWorkspaceID]). Required.
	WorkspaceID string
	// The first UTC day listed, inclusive. As YYYY-MM-DD. Required.
	StartDate string
	// The last UTC day listed, inclusive. As YYYY-MM-DD. Required.
	EndDate string
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListChangeEventsParams) query() url.Values {
	q := url.Values{}
	setText(q, "workspaceId", p.WorkspaceID)
	setText(q, "startDate", p.StartDate)
	setText(q, "endDate", p.EndDate)
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListChangeEvents returns the changes the workspace's connections reported whose UTC day falls in the
// range, newest first: production deployments and merged pull requests from GitHub, and commitments
// starting or ending on the bill. A commitment's events list only where the workspace reads its whole
// connection, because a commitment discounts accounts beyond the one holding it. The pages hold at
// most the range's 2,000 newest events; a shorter range reaches older ones.
//
// Needs a token with `viewCostReports` on the workspace.
//
// It sends `GET /v1/change-events`.
func (c *Client) ListChangeEvents(ctx context.Context, params ListChangeEventsParams, opts ...RequestOption) (*Page[ChangeEvent], error) {
	return send[Page[ChangeEvent]](ctx, c, opListChangeEvents, call{query: params.query()}, opts)
}

// AllChangeEvents walks every page of [Client.ListChangeEvents] and yields its items one by one. An
// error ends it.
func (c *Client) AllChangeEvents(ctx context.Context, params ListChangeEventsParams, opts ...RequestOption) iter.Seq2[ChangeEvent, error] {
	return walk[ChangeEvent](ctx, c, opListChangeEvents, call{query: params.query()}, opts)
}

var opListNotes = operation{name: "ListNotes", method: http.MethodGet, path: "/v1/notes", defaultWorkspace: true, needsWorkspace: true, largestPage: 100}

// ListNotesParams is the query of [Client.ListNotes]. A field left at its zero value is not sent.
type ListNotesParams struct {
	// The workspace whose notes are listed. Empty, it is the client's default workspace
	// ([WithWorkspaceID]). Required.
	WorkspaceID string
	// Only the notes on this cost report and those on the whole workspace.
	CostReportID string
	// The first day listed, inclusive; a note still running on it is listed too. As YYYY-MM-DD.
	StartDate string
	// The last day listed, inclusive. As YYYY-MM-DD.
	EndDate string
	// Lists resolved notes too; they are left out by default.
	IncludeResolved *bool
	// Matches a note's text or a budget's or cost alert's name, ignoring case; at most 200 characters.
	Search string
	// Only notes of these sources; repeat the parameter for several. At most 3 values.
	Sources []NoteSource
	// Only notes of these categories; repeat the parameter for several. At most 3 values.
	Categories []NoteCategory
	// Only notes carrying any of these tags; repeat the parameter for several. At most 10 values.
	Tags []string
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListNotesParams) query() url.Values {
	q := url.Values{}
	setText(q, "workspaceId", p.WorkspaceID)
	setText(q, "costReportId", p.CostReportID)
	setText(q, "startDate", p.StartDate)
	setText(q, "endDate", p.EndDate)
	setValue(q, "includeResolved", p.IncludeResolved)
	setText(q, "search", p.Search)
	setTexts(q, "sources", p.Sources)
	setTexts(q, "categories", p.Categories)
	setTexts(q, "tags", p.Tags)
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListNotes returns the workspace's notes by startDate, earliest first, open ones unless
// includeResolved is set. With costReportId, those on that report and the whole workspace's. search,
// sources, categories and tags narrow the list; each list keeps a note holding any of its values. An
// unknown costReportId answers 404.
//
// Needs a token with `viewCostReports` on the workspace.
//
// It sends `GET /v1/notes`.
func (c *Client) ListNotes(ctx context.Context, params ListNotesParams, opts ...RequestOption) (*Page[Note], error) {
	return send[Page[Note]](ctx, c, opListNotes, call{query: params.query()}, opts)
}

// AllNotes walks every page of [Client.ListNotes] and yields its items one by one. An error ends it.
func (c *Client) AllNotes(ctx context.Context, params ListNotesParams, opts ...RequestOption) iter.Seq2[Note, error] {
	return walk[Note](ctx, c, opListNotes, call{query: params.query()}, opts)
}

var opUpdateNote = operation{name: "UpdateNote", method: http.MethodPatch, path: "/v1/notes/{noteId}", ifMatch: true}

// UpdateNote changes the fields the body names. A field left out keeps its value, and null removes the
// url, occurredAt, filter, category or endDate and puts the note on the whole workspace for
// costReportIds. isResolved resolves the note or reopens it. A budget's or cost alert's note records
// what fired and takes isResolved alone. A note left on the whole workspace with an end day keeps
// alerts quiet, which takes the right to manage alerts and sight of all the cost it covers.
//
// Needs a token with `updateCostReport` on the workspace for every request, and `manageCostAlerts` too
// where the note then stands on the whole workspace with an end day, which keeps alerts quiet.
//
// It sends `PATCH /v1/notes/{noteId}` and takes [IfMatch].
func (c *Client) UpdateNote(ctx context.Context, noteID string, body UpdateNoteRequest, opts ...RequestOption) (*Note, error) {
	return send[Note](ctx, c, opUpdateNote, call{ids: []string{noteID}, body: body}, opts)
}

// Notification channels

var opCreateNotificationChannel = operation{name: "CreateNotificationChannel", method: http.MethodPost, path: "/v1/notification-channels", idempotencyKey: true}

// CreateNotificationChannel creates a notification channel that budgets, cost alerts, anomalies,
// expiring commitments, credit notices and stale connections deliver to as they are routed. Scheduled
// reports reach email, Slack and Teams channels only, never a webhook. A webhook also receives the
// state changes its `eventTypes` subscribe to. The body names exactly one of `email`, `slack`, `teams`
// and `webhook`, which is the type of the channel for good. A webhook created without a
// `signingSecret` is given one, which this answer returns once in `webhook.signingSecret`. A type of
// channel the organization's plan does not include is refused with 403 `plan_upgrade_required`.
//
// Needs an organization token with `createNotificationChannel`.
//
// It sends `POST /v1/notification-channels` and takes [IdempotencyKey].
func (c *Client) CreateNotificationChannel(ctx context.Context, body CreateNotificationChannelRequest, opts ...RequestOption) (*NotificationChannel, error) {
	return send[NotificationChannel](ctx, c, opCreateNotificationChannel, call{body: body}, opts)
}

var opDeleteNotificationChannel = operation{name: "DeleteNotificationChannel", method: http.MethodDelete, path: "/v1/notification-channels/{notificationChannelId}", ifMatch: true}

// DeleteNotificationChannel deletes a notification channel and skips its pending deliveries. The
// channel is taken out of every cost alert, budget, workspace anomaly routing and report schedule that
// used it, and one left with no channel sends nothing until it is given another.
//
// Needs an organization token with `deleteNotificationChannel`.
//
// It sends `DELETE /v1/notification-channels/{notificationChannelId}` and takes [IfMatch].
func (c *Client) DeleteNotificationChannel(ctx context.Context, notificationChannelID string, opts ...RequestOption) error {
	return exec(ctx, c, opDeleteNotificationChannel, call{ids: []string{notificationChannelID}}, opts)
}

var opGetNotificationChannel = operation{name: "GetNotificationChannel", method: http.MethodGet, path: "/v1/notification-channels/{notificationChannelId}"}

// GetNotificationChannel returns a notification channel. The address of a Slack, Teams or webhook
// channel is shown as its host alone, and a signing secret not at all. A channel added with Add to
// Slack has no address: it is shown with its Slack workspace and channel.
//
// Needs an organization token with `viewUsers`.
//
// It sends `GET /v1/notification-channels/{notificationChannelId}`.
func (c *Client) GetNotificationChannel(ctx context.Context, notificationChannelID string, opts ...RequestOption) (*NotificationChannel, error) {
	return send[NotificationChannel](ctx, c, opGetNotificationChannel, call{ids: []string{notificationChannelID}}, opts)
}

var opListNotificationChannels = operation{name: "ListNotificationChannels", method: http.MethodGet, path: "/v1/notification-channels", largestPage: 100}

// ListNotificationChannelsParams is the query of [Client.ListNotificationChannels]. A field left at
// its zero value is not sent.
type ListNotificationChannelsParams struct {
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListNotificationChannelsParams) query() url.Values {
	q := url.Values{}
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListNotificationChannels returns the organization's notification channels, by name: email, Slack,
// Teams and webhooks. A Slack channel added with Add to Slack in the console is listed too and can
// only be read here.
//
// Needs an organization token with `viewUsers`.
//
// It sends `GET /v1/notification-channels`.
func (c *Client) ListNotificationChannels(ctx context.Context, params ListNotificationChannelsParams, opts ...RequestOption) (*Page[NotificationChannel], error) {
	return send[Page[NotificationChannel]](ctx, c, opListNotificationChannels, call{query: params.query()}, opts)
}

// AllNotificationChannels walks every page of [Client.ListNotificationChannels] and yields its items
// one by one. An error ends it.
func (c *Client) AllNotificationChannels(ctx context.Context, params ListNotificationChannelsParams, opts ...RequestOption) iter.Seq2[NotificationChannel, error] {
	return walk[NotificationChannel](ctx, c, opListNotificationChannels, call{query: params.query()}, opts)
}

var opUpdateNotificationChannel = operation{name: "UpdateNotificationChannel", method: http.MethodPatch, path: "/v1/notification-channels/{notificationChannelId}", ifMatch: true}

// UpdateNotificationChannel changes the fields the body names and returns the notification channel. A
// field left out keeps its value, and null is refused unless the field says otherwise. The settings
// are merged the same way: `email`, `slack`, `teams` or `webhook` changes only what it names. The type
// of a channel cannot change, so the settings of another type are refused with 400.
//
// Needs an organization token with `updateNotificationChannel`.
//
// It sends `PATCH /v1/notification-channels/{notificationChannelId}` and takes [IfMatch].
func (c *Client) UpdateNotificationChannel(ctx context.Context, notificationChannelID string, body UpdateNotificationChannelRequest, opts ...RequestOption) (*NotificationChannel, error) {
	return send[NotificationChannel](ctx, c, opUpdateNotificationChannel, call{ids: []string{notificationChannelID}, body: body}, opts)
}

// Providers

var opGetProviderTrustIdentity = operation{name: "GetProviderTrustIdentity", method: http.MethodGet, path: "/v1/providers/{provider}/trust-identity"}

// GetProviderTrustIdentity returns whom your account at the provider trusts, or shares its data with,
// before it is connected. AWS: the principal and the external ID your IAM role names, for accounts of
// the commercial partition (aws). A provider that takes a federated credential: the issuer, subject
// and audience. A Google source: the service account to share it with. Until the identity was created,
// the answer is 404 not_found, whose errors[0] is not_provisioned, and PUT creates it. AWS needs no
// PUT. A provider without one answers 404 not_found, whose errors[0] is no_trust_identity.
//
// Needs an organization token with `manageConnections`.
//
// It sends `GET /v1/providers/{provider}/trust-identity`.
func (c *Client) GetProviderTrustIdentity(ctx context.Context, provider string, opts ...RequestOption) (*ProviderTrustIdentity, error) {
	return send[ProviderTrustIdentity](ctx, c, opGetProviderTrustIdentity, call{ids: []string{provider}}, opts)
}

var opListProviders = operation{name: "ListProviders", method: http.MethodGet, path: "/v1/providers", largestPage: 100}

// ListProvidersParams is the query of [Client.ListProviders]. A field left at its zero value is not
// sent.
type ListProvidersParams struct {
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListProvidersParams) query() url.Values {
	q := url.Values{}
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListProviders lists the providers Costnative knows, with the ways each signs in and the credentials
// and settings a connection takes: which are needed and when, which are secret, and the values one is
// limited to. The type of each says whether it can be connected. One not yet offered to your
// organization is left out. The order is the same for every organization and has no meaning.
//
// Needs any valid token.
//
// It sends `GET /v1/providers`.
func (c *Client) ListProviders(ctx context.Context, params ListProvidersParams, opts ...RequestOption) (*Page[Provider], error) {
	return send[Page[Provider]](ctx, c, opListProviders, call{query: params.query()}, opts)
}

// AllProviders walks every page of [Client.ListProviders] and yields its items one by one. An error
// ends it.
func (c *Client) AllProviders(ctx context.Context, params ListProvidersParams, opts ...RequestOption) iter.Seq2[Provider, error] {
	return walk[Provider](ctx, c, opListProviders, call{query: params.query()}, opts)
}

var opProvisionProviderTrustIdentity = operation{name: "ProvisionProviderTrustIdentity", method: http.MethodPut, path: "/v1/providers/{provider}/trust-identity"}

// ProvisionProviderTrustIdentity creates the identity your account at the provider trusts, or shares
// its data with, when your organization has none, and returns it: 201 when it was created, 200 when
// your organization had it. One identity serves every provider but AWS, so a second provider answers
// 200. The same request again returns the same identity. Enter its values at the provider, then create
// the connection: one with `authenticationMethod` set to `federated` stores no secret. AWS has nothing
// to create, so the answer is what GET returns, with 200. A provider without a trust identity answers
// 404 not_found, whose errors[0] is no_trust_identity. An organization may send 10 of these requests a
// minute, and setting up a connection in the console counts toward them; the next is 429.
//
// Needs an organization token with `manageConnections`.
//
// It sends `PUT /v1/providers/{provider}/trust-identity`.
func (c *Client) ProvisionProviderTrustIdentity(ctx context.Context, provider string, opts ...RequestOption) (*ProviderTrustIdentity, error) {
	return send[ProviderTrustIdentity](ctx, c, opProvisionProviderTrustIdentity, call{ids: []string{provider}}, opts)
}

// Report schedules

var opBulkUpdateReportSchedules = operation{name: "BulkUpdateReportSchedules", method: http.MethodPost, path: "/v1/report-schedules/bulk"}

// BulkUpdateReportSchedules changes the fields the body names on up to 100 report schedules of a
// workspace, all or none, each as an update of that report schedule alone changes it. It names at
// least one field.
//
// Needs a token with `manageReportSchedules` on the workspace for every request, and
// `viewSavingsFindings` too to change the channels of a schedule with a savings block or whose
// dashboard shows a savings view.
//
// It sends `POST /v1/report-schedules/bulk`.
func (c *Client) BulkUpdateReportSchedules(ctx context.Context, body BulkUpdateReportSchedulesRequest, opts ...RequestOption) (*ReportSchedulesBulkUpdated, error) {
	workspaceID, err := c.requireWorkspace(body.WorkspaceID)
	if err != nil {
		return nil, err
	}
	body.WorkspaceID = workspaceID
	return send[ReportSchedulesBulkUpdated](ctx, c, opBulkUpdateReportSchedules, call{body: body}, opts)
}

var opCreateReportSchedule = operation{name: "CreateReportSchedule", method: http.MethodPost, path: "/v1/report-schedules", idempotencyKey: true}

// CreateReportSchedule schedules a delivery of a cost report or of a dashboard, whichever one of
// costReportId and dashboardId the body names, to email, Slack or Teams channels. A cost report takes
// blocks. A dashboard goes as each widget's figure and a link to the dashboard, and blocks for it are
// refused with 400. A restricted cost report or dashboard needs Can manage, else it is refused with
// 403 object_not_shared.
//
// Needs a token with `manageReportSchedules` on the workspace for every request, and
// `viewSavingsFindings` too for a savings block, over the view its savingsViewId names, and when the
// dashboard shows a savings view.
//
// It sends `POST /v1/report-schedules` and takes [IdempotencyKey].
func (c *Client) CreateReportSchedule(ctx context.Context, body CreateReportScheduleRequest, opts ...RequestOption) (*ReportSchedule, error) {
	workspaceID, err := c.requireWorkspace(body.WorkspaceID)
	if err != nil {
		return nil, err
	}
	body.WorkspaceID = workspaceID
	return send[ReportSchedule](ctx, c, opCreateReportSchedule, call{body: body}, opts)
}

var opDeleteReportSchedule = operation{name: "DeleteReportSchedule", method: http.MethodDelete, path: "/v1/report-schedules/{reportScheduleId}", ifMatch: true}

// DeleteReportSchedule deletes a report schedule.
//
// Needs a token with `manageReportSchedules` on the workspace.
//
// It sends `DELETE /v1/report-schedules/{reportScheduleId}` and takes [IfMatch].
func (c *Client) DeleteReportSchedule(ctx context.Context, reportScheduleID string, opts ...RequestOption) error {
	return exec(ctx, c, opDeleteReportSchedule, call{ids: []string{reportScheduleID}}, opts)
}

var opDuplicateReportSchedule = operation{name: "DuplicateReportSchedule", method: http.MethodPost, path: "/v1/report-schedules/{reportScheduleId}/duplicate", idempotencyKey: true}

// DuplicateReportSchedule copies a report schedule with what it delivers, its times, channels and
// blocks, named "Copy of" and its name. The copy is paused and has never been sent, so it can be tried
// with a send now before it is turned on with isEnabled.
//
// Needs a token with `manageReportSchedules` on the workspace for every request, and
// `viewSavingsFindings` too when the original has a savings block or its dashboard shows a savings
// view.
//
// It sends `POST /v1/report-schedules/{reportScheduleId}/duplicate` and takes [IdempotencyKey].
func (c *Client) DuplicateReportSchedule(ctx context.Context, reportScheduleID string, opts ...RequestOption) (*ReportSchedule, error) {
	return send[ReportSchedule](ctx, c, opDuplicateReportSchedule, call{ids: []string{reportScheduleID}}, opts)
}

var opGetReportSchedule = operation{name: "GetReportSchedule", method: http.MethodGet, path: "/v1/report-schedules/{reportScheduleId}"}

// GetReportSchedule returns a specific report schedule.
//
// Needs a token with `viewReportSchedules` on the workspace.
//
// It sends `GET /v1/report-schedules/{reportScheduleId}`.
func (c *Client) GetReportSchedule(ctx context.Context, reportScheduleID string, opts ...RequestOption) (*ReportSchedule, error) {
	return send[ReportSchedule](ctx, c, opGetReportSchedule, call{ids: []string{reportScheduleID}}, opts)
}

var opGetReportScheduleRunMessage = operation{name: "GetReportScheduleRunMessage", method: http.MethodGet, path: "/v1/report-schedules/{reportScheduleId}/runs/{runId}/message"}

// GetReportScheduleRunMessageParams is the query of [Client.GetReportScheduleRunMessage]. A field left
// at its zero value is not sent.
type GetReportScheduleRunMessageParams struct {
	// The channel type to show the run as; when omitted, email if the run reached an email channel,
	// else its first channel's type.
	ChannelType NotificationChannelType
	// The language an email reads in. Left out, it is `en`. Slack and Teams messages are always in
	// English.
	Language MessageLanguage
}

func (p GetReportScheduleRunMessageParams) query() url.Values {
	q := url.Values{}
	setText(q, "channelType", p.ChannelType)
	setText(q, "language", p.Language)
	return q
}

// GetReportScheduleRunMessage: What one run of the last 30 days sent, as the blocks the channel type
// `ChannelType` shows, with the figures the run carried, never today's. `Figures` holds what a summary
// block states. When the run sent the report's link alone, `IsLinkOnly` is true and `Blocks` is empty.
// A run no longer kept is not found, and one read through a restricted tag key is refused with 403
// tag_key_restricted to a token without manageTagKeys.
//
// Needs a token with `viewReportSchedules` and `viewCosts` on the workspace.
//
// It sends `GET /v1/report-schedules/{reportScheduleId}/runs/{runId}/message`.
func (c *Client) GetReportScheduleRunMessage(ctx context.Context, reportScheduleID string, runID string, params GetReportScheduleRunMessageParams, opts ...RequestOption) (*ReportSchedulePreview, error) {
	return send[ReportSchedulePreview](ctx, c, opGetReportScheduleRunMessage, call{ids: []string{reportScheduleID, runID}, query: params.query()}, opts)
}

var opListReportScheduleRuns = operation{name: "ListReportScheduleRuns", method: http.MethodGet, path: "/v1/report-schedules/{reportScheduleId}/runs", largestPage: 100}

// ListReportScheduleRunsParams is the query of [Client.ListReportScheduleRuns]. A field left at its
// zero value is not sent.
type ListReportScheduleRunsParams struct {
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListReportScheduleRunsParams) query() url.Values {
	q := url.Values{}
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListReportScheduleRuns: The schedule's runs of the last 30 days, newest first, at most 100 in all:
// each scheduled or requested send, with what happened at every channel it went to.
//
// Needs a token with `viewReportSchedules` on the workspace.
//
// It sends `GET /v1/report-schedules/{reportScheduleId}/runs`.
func (c *Client) ListReportScheduleRuns(ctx context.Context, reportScheduleID string, params ListReportScheduleRunsParams, opts ...RequestOption) (*Page[ReportScheduleRun], error) {
	return send[Page[ReportScheduleRun]](ctx, c, opListReportScheduleRuns, call{ids: []string{reportScheduleID}, query: params.query()}, opts)
}

// AllReportScheduleRuns walks every page of [Client.ListReportScheduleRuns] and yields its items one
// by one. An error ends it.
func (c *Client) AllReportScheduleRuns(ctx context.Context, reportScheduleID string, params ListReportScheduleRunsParams, opts ...RequestOption) iter.Seq2[ReportScheduleRun, error] {
	return walk[ReportScheduleRun](ctx, c, opListReportScheduleRuns, call{ids: []string{reportScheduleID}, query: params.query()}, opts)
}

var opListReportSchedules = operation{name: "ListReportSchedules", method: http.MethodGet, path: "/v1/report-schedules", defaultWorkspace: true, needsWorkspace: true, largestPage: 100}

// ListReportSchedulesParams is the query of [Client.ListReportSchedules]. A field left at its zero
// value is not sent.
type ListReportSchedulesParams struct {
	// The workspace whose report schedules are listed. Empty, it is the client's default workspace
	// ([WithWorkspaceID]). Required.
	WorkspaceID string
	// Only the schedules of this cost report. Give this or `DashboardID`, not both.
	CostReportID string
	// Only the schedules of this dashboard. Give this or `CostReportID`, not both.
	DashboardID string
	// Lists only the items whose name holds every word of the search, in any order, case ignored. A
	// blank search lists every item; one longer than 200 characters is refused.
	Search string
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListReportSchedulesParams) query() url.Values {
	q := url.Values{}
	setText(q, "workspaceId", p.WorkspaceID)
	setText(q, "costReportId", p.CostReportID)
	setText(q, "dashboardId", p.DashboardID)
	setText(q, "search", p.Search)
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListReportSchedules returns a workspace's report schedules, newest first, of cost reports and
// dashboards alike, or those of the one costReportId or dashboardId names. A schedule of a report or
// dashboard the token may not open is left out.
//
// Needs a token with `viewReportSchedules` on the workspace.
//
// It sends `GET /v1/report-schedules`.
func (c *Client) ListReportSchedules(ctx context.Context, params ListReportSchedulesParams, opts ...RequestOption) (*Page[ReportSchedule], error) {
	return send[Page[ReportSchedule]](ctx, c, opListReportSchedules, call{query: params.query()}, opts)
}

// AllReportSchedules walks every page of [Client.ListReportSchedules] and yields its items one by one.
// An error ends it.
func (c *Client) AllReportSchedules(ctx context.Context, params ListReportSchedulesParams, opts ...RequestOption) iter.Seq2[ReportSchedule, error] {
	return walk[ReportSchedule](ctx, c, opListReportSchedules, call{query: params.query()}, opts)
}

var opPreviewReportSchedule = operation{name: "PreviewReportSchedule", method: http.MethodPost, path: "/v1/report-schedules/preview"}

// PreviewReportSchedule reads the message a report schedule of a cost report with these options would
// send now, its first send, and returns it as the blocks the channel type `ChannelType` shows, in
// order: each block's title and text, or for a schedule without blocks the summary, the report's
// largest groups and the alerts that fired. `Figures` holds what a summary block states. Slack blocks
// are cut to the 3,000 characters a section takes. An email is written in `Language`, Slack and Teams
// in English. When the report does not read, `IsLinkOnly` is true, as the delivery would carry the
// report's link alone. Nothing is saved or sent.
//
// Needs a token with `viewReportSchedules` on the workspace for every preview, `viewCosts` for every
// preview, `viewCostReports` for every preview, and `viewSavingsFindings` too for a savings block,
// over the view its savingsViewId names.
//
// It sends `POST /v1/report-schedules/preview`.
func (c *Client) PreviewReportSchedule(ctx context.Context, body PreviewReportScheduleRequest, opts ...RequestOption) (*ReportSchedulePreview, error) {
	return send[ReportSchedulePreview](ctx, c, opPreviewReportSchedule, call{body: body}, opts)
}

var opResendReportScheduleRun = operation{name: "ResendReportScheduleRun", method: http.MethodPost, path: "/v1/report-schedules/{reportScheduleId}/runs/{runId}/resend"}

// ResendReportScheduleRun sends a run again. Without channelIds, every failed delivery of the run is
// sent again under the key its receiver deduplicates by. With channelIds, only those channels: each
// one's failed delivery, and the run's own figures to a channel the run never reached. A channel named
// that is switched off or deleted answers 404. 409 when nothing in the run failed or is missing from
// the channels named. Resends and sends now share a budget of 10 an hour per organization; the next is
// 429.
//
// Needs a token with `manageReportSchedules` on the workspace for every request, and
// `viewSavingsFindings` too when the run listed savings findings.
//
// It sends `POST /v1/report-schedules/{reportScheduleId}/runs/{runId}/resend`.
func (c *Client) ResendReportScheduleRun(ctx context.Context, reportScheduleID string, runID string, body ResendReportScheduleRunRequest, opts ...RequestOption) (*ReportScheduleRunResent, error) {
	return send[ReportScheduleRunResent](ctx, c, opResendReportScheduleRun, call{ids: []string{reportScheduleID, runID}, body: body}, opts)
}

var opSendReportSchedule = operation{name: "SendReportSchedule", method: http.MethodPost, path: "/v1/report-schedules/{reportScheduleId}/send"}

// SendReportSchedule asks for one delivery outside the schedule, sent within five minutes as a run of
// its own to every channel the schedule names. Its times and the last scheduled send stay as they are,
// and a paused or `onDemand` schedule can be sent too. 409 while an earlier send now is still waiting,
// or when the schedule names no channel. Sends now and resends share a budget of 10 an hour per
// organization; the next is 429.
//
// Needs a token with `manageReportSchedules` on the workspace for every request, and
// `viewSavingsFindings` too when the schedule has a savings block or its dashboard shows a savings
// view.
//
// It sends `POST /v1/report-schedules/{reportScheduleId}/send`.
func (c *Client) SendReportSchedule(ctx context.Context, reportScheduleID string, opts ...RequestOption) (*ReportSchedule, error) {
	return send[ReportSchedule](ctx, c, opSendReportSchedule, call{ids: []string{reportScheduleID}}, opts)
}

var opUpdateReportSchedule = operation{name: "UpdateReportSchedule", method: http.MethodPatch, path: "/v1/report-schedules/{reportScheduleId}", ifMatch: true}

// UpdateReportSchedule changes the fields the body names and returns the schedule as stored. A field
// left out keeps its value, an empty blocks returns to the standard message, null is taken for a day
// the schedule does not have, and it is refused for every other field. isEnabled pauses or resumes it,
// in one write with the other fields. What it delivers cannot change, and a dashboard's schedule
// refuses blocks with 400.
//
// Needs a token with `manageReportSchedules` on the workspace for every request, and
// `viewSavingsFindings` too for a savings block, over the view its savingsViewId names, and to change
// the channels of a schedule that has one or whose dashboard shows a savings view.
//
// It sends `PATCH /v1/report-schedules/{reportScheduleId}` and takes [IfMatch].
func (c *Client) UpdateReportSchedule(ctx context.Context, reportScheduleID string, body UpdateReportScheduleRequest, opts ...RequestOption) (*ReportSchedule, error) {
	return send[ReportSchedule](ctx, c, opUpdateReportSchedule, call{ids: []string{reportScheduleID}, body: body}, opts)
}

// Saved filters

var opCreateSavedFilter = operation{name: "CreateSavedFilter", method: http.MethodPost, path: "/v1/saved-filters", idempotencyKey: true}

// CreateSavedFilter creates a reusable filter configuration.
//
// Needs a token with `createSavedFilter` on the workspace.
//
// It sends `POST /v1/saved-filters` and takes [IdempotencyKey].
func (c *Client) CreateSavedFilter(ctx context.Context, body CreateSavedFilterRequest, opts ...RequestOption) (*SavedFilter, error) {
	workspaceID, err := c.requireWorkspace(body.WorkspaceID)
	if err != nil {
		return nil, err
	}
	body.WorkspaceID = workspaceID
	return send[SavedFilter](ctx, c, opCreateSavedFilter, call{body: body}, opts)
}

var opDeleteSavedFilter = operation{name: "DeleteSavedFilter", method: http.MethodDelete, path: "/v1/saved-filters/{savedFilterId}", ifMatch: true}

// DeleteSavedFilter deletes a saved filter. Refused with 409 in_use, naming them, while cost reports,
// cost alerts, dashboards, folders or teams use it.
//
// Needs a token with `deleteSavedFilter` on the workspace.
//
// It sends `DELETE /v1/saved-filters/{savedFilterId}` and takes [IfMatch].
func (c *Client) DeleteSavedFilter(ctx context.Context, savedFilterID string, opts ...RequestOption) error {
	return exec(ctx, c, opDeleteSavedFilter, call{ids: []string{savedFilterID}}, opts)
}

var opGetSavedFilter = operation{name: "GetSavedFilter", method: http.MethodGet, path: "/v1/saved-filters/{savedFilterId}"}

// GetSavedFilter returns a specific saved filter.
//
// Needs a token with `viewCostReports` on the workspace.
//
// It sends `GET /v1/saved-filters/{savedFilterId}`.
func (c *Client) GetSavedFilter(ctx context.Context, savedFilterID string, opts ...RequestOption) (*SavedFilter, error) {
	return send[SavedFilter](ctx, c, opGetSavedFilter, call{ids: []string{savedFilterID}}, opts)
}

var opListSavedFilters = operation{name: "ListSavedFilters", method: http.MethodGet, path: "/v1/saved-filters", defaultWorkspace: true, needsWorkspace: true, largestPage: 100}

// ListSavedFiltersParams is the query of [Client.ListSavedFilters]. A field left at its zero value is
// not sent.
type ListSavedFiltersParams struct {
	// The workspace whose saved filters are listed. Empty, it is the client's default workspace
	// ([WithWorkspaceID]). Required.
	WorkspaceID string
	// Lists only the items whose name holds every word of the search, in any order, case ignored. A
	// blank search lists every item; one longer than 200 characters is refused.
	Search string
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListSavedFiltersParams) query() url.Values {
	q := url.Values{}
	setText(q, "workspaceId", p.WorkspaceID)
	setText(q, "search", p.Search)
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListSavedFilters returns all saved filters for a workspace, by name.
//
// Needs a token with `viewCostReports` on the workspace.
//
// It sends `GET /v1/saved-filters`.
func (c *Client) ListSavedFilters(ctx context.Context, params ListSavedFiltersParams, opts ...RequestOption) (*Page[SavedFilter], error) {
	return send[Page[SavedFilter]](ctx, c, opListSavedFilters, call{query: params.query()}, opts)
}

// AllSavedFilters walks every page of [Client.ListSavedFilters] and yields its items one by one. An
// error ends it.
func (c *Client) AllSavedFilters(ctx context.Context, params ListSavedFiltersParams, opts ...RequestOption) iter.Seq2[SavedFilter, error] {
	return walk[SavedFilter](ctx, c, opListSavedFilters, call{query: params.query()}, opts)
}

var opUpdateSavedFilter = operation{name: "UpdateSavedFilter", method: http.MethodPatch, path: "/v1/saved-filters/{savedFilterId}", ifMatch: true}

// UpdateSavedFilter changes the fields the body names. A field left out keeps its value, and null is
// refused on each. A share link shows its report or dashboard through the filters saved on it, so
// changing one a live link reads through reads cost.
//
// Needs a token with `updateSavedFilter` on the workspace. It also needs `viewCosts` to change what a
// live share link shows.
//
// It sends `PATCH /v1/saved-filters/{savedFilterId}` and takes [IfMatch].
func (c *Client) UpdateSavedFilter(ctx context.Context, savedFilterID string, body UpdateSavedFilterRequest, opts ...RequestOption) (*SavedFilter, error) {
	return send[SavedFilter](ctx, c, opUpdateSavedFilter, call{ids: []string{savedFilterID}, body: body}, opts)
}

// Savings

var opAcceptSavingsFinding = operation{name: "AcceptSavingsFinding", method: http.MethodPost, path: "/v1/savings-findings/{savingsFindingId}/accept"}

// AcceptSavingsFinding records that the workspace will act on an open savings finding, which moves it
// to accepted. Changes nothing in the cloud.
//
// Needs a token with `respondToSavingsFinding` on the workspace.
//
// It sends `POST /v1/savings-findings/{savingsFindingId}/accept`.
func (c *Client) AcceptSavingsFinding(ctx context.Context, savingsFindingID string, opts ...RequestOption) (*SavingsFinding, error) {
	return send[SavingsFinding](ctx, c, opAcceptSavingsFinding, call{ids: []string{savingsFindingID}}, opts)
}

var opCreateSavingsDeclineRule = operation{name: "CreateSavingsDeclineRule", method: http.MethodPost, path: "/v1/savings-decline-rules", idempotencyKey: true}

// CreateSavingsDeclineRule declines every savings finding of one source and recommendation type, in
// one provider account or in all of them: the open ones at once, and each new one before anything is
// sent about it. A finding a person decided stays as it is. It takes sight of all the workspace's
// cost. A rule is never changed: delete it and create another. An ended rule for the same findings is
// deleted when its successor is created. Changes nothing in the cloud.
//
// Needs a token with `respondToSavingsFinding` on the workspace.
//
// It sends `POST /v1/savings-decline-rules` and takes [IdempotencyKey].
func (c *Client) CreateSavingsDeclineRule(ctx context.Context, body CreateSavingsDeclineRuleRequest, opts ...RequestOption) (*SavingsDeclineRule, error) {
	workspaceID, err := c.requireWorkspace(body.WorkspaceID)
	if err != nil {
		return nil, err
	}
	body.WorkspaceID = workspaceID
	return send[SavingsDeclineRule](ctx, c, opCreateSavingsDeclineRule, call{body: body}, opts)
}

var opCreateSavingsView = operation{name: "CreateSavingsView", method: http.MethodPost, path: "/v1/savings-views", idempotencyKey: true}

// CreateSavingsView saves a set of savings queue filters as a named view of the workspace.
//
// Needs a token with `manageSavingsFindings` on the workspace.
//
// It sends `POST /v1/savings-views` and takes [IdempotencyKey].
func (c *Client) CreateSavingsView(ctx context.Context, body CreateSavingsViewRequest, opts ...RequestOption) (*SavingsView, error) {
	workspaceID, err := c.requireWorkspace(body.WorkspaceID)
	if err != nil {
		return nil, err
	}
	body.WorkspaceID = workspaceID
	return send[SavingsView](ctx, c, opCreateSavingsView, call{body: body}, opts)
}

var opDeclineSavingsFinding = operation{name: "DeclineSavingsFinding", method: http.MethodPost, path: "/v1/savings-findings/{savingsFindingId}/decline"}

// DeclineSavingsFinding declines an open or accepted savings finding with the reason the workspace
// gives, which moves it to declined. Changes nothing in the cloud.
//
// Needs a token with `respondToSavingsFinding` on the workspace.
//
// It sends `POST /v1/savings-findings/{savingsFindingId}/decline`.
func (c *Client) DeclineSavingsFinding(ctx context.Context, savingsFindingID string, body DeclineSavingsFindingRequest, opts ...RequestOption) (*SavingsFinding, error) {
	return send[SavingsFinding](ctx, c, opDeclineSavingsFinding, call{ids: []string{savingsFindingID}, body: body}, opts)
}

var opDeleteSavingsDeclineRule = operation{name: "DeleteSavingsDeclineRule", method: http.MethodDelete, path: "/v1/savings-decline-rules/{savingsDeclineRuleId}"}

// DeleteSavingsDeclineRule deletes the rule and opens the savings findings it declined again, but for
// those another rule declines. It takes sight of all the workspace's cost.
//
// Needs a token with `respondToSavingsFinding` on the workspace.
//
// It sends `DELETE /v1/savings-decline-rules/{savingsDeclineRuleId}`.
func (c *Client) DeleteSavingsDeclineRule(ctx context.Context, savingsDeclineRuleID string, opts ...RequestOption) error {
	return exec(ctx, c, opDeleteSavingsDeclineRule, call{ids: []string{savingsDeclineRuleID}}, opts)
}

var opDeleteSavingsView = operation{name: "DeleteSavingsView", method: http.MethodDelete, path: "/v1/savings-views/{savingsViewId}", ifMatch: true}

// DeleteSavingsView deletes a savings view of the savings queue. The dashboard widgets that show it
// are deleted too. The savings findings it listed stay.
//
// Needs a token with `manageSavingsFindings` on the workspace.
//
// It sends `DELETE /v1/savings-views/{savingsViewId}` and takes [IfMatch].
func (c *Client) DeleteSavingsView(ctx context.Context, savingsViewID string, opts ...RequestOption) error {
	return exec(ctx, c, opDeleteSavingsView, call{ids: []string{savingsViewID}}, opts)
}

var opGetSavingsDeclineRule = operation{name: "GetSavingsDeclineRule", method: http.MethodGet, path: "/v1/savings-decline-rules/{savingsDeclineRuleId}"}

// GetSavingsDeclineRule returns a rule that declines the workspace's savings findings. A reader whom
// an access policy narrows sees a rule for one account only while it declines findings they may see,
// and any other answers 404.
//
// Needs a token with `viewSavingsFindings` on the workspace.
//
// It sends `GET /v1/savings-decline-rules/{savingsDeclineRuleId}`.
func (c *Client) GetSavingsDeclineRule(ctx context.Context, savingsDeclineRuleID string, opts ...RequestOption) (*SavingsDeclineRule, error) {
	return send[SavingsDeclineRule](ctx, c, opGetSavingsDeclineRule, call{ids: []string{savingsDeclineRuleID}}, opts)
}

var opGetSavingsFinding = operation{name: "GetSavingsFinding", method: http.MethodGet, path: "/v1/savings-findings/{savingsFindingId}"}

// GetSavingsFinding returns one savings finding of the workspace's savings queue with its evidence and
// its latest measurement. A curated finding is found only on a plan that includes curated savings.
//
// Needs a token with `viewSavingsFindings` on the workspace.
//
// It sends `GET /v1/savings-findings/{savingsFindingId}`.
func (c *Client) GetSavingsFinding(ctx context.Context, savingsFindingID string, opts ...RequestOption) (*SavingsFinding, error) {
	return send[SavingsFinding](ctx, c, opGetSavingsFinding, call{ids: []string{savingsFindingID}}, opts)
}

var opGetSavingsFindingRemediation = operation{name: "GetSavingsFindingRemediation", method: http.MethodGet, path: "/v1/savings-findings/{savingsFindingId}/remediation"}

// GetSavingsFindingRemediation returns the steps that apply one savings finding, as the console shows
// them under How to apply, and for a Kubernetes container's requests the change as data. Costnative
// runs none of it.
//
// Needs a token with `viewSavingsFindings` on the workspace.
//
// It sends `GET /v1/savings-findings/{savingsFindingId}/remediation`.
func (c *Client) GetSavingsFindingRemediation(ctx context.Context, savingsFindingID string, opts ...RequestOption) (*SavingsFindingRemediation, error) {
	return send[SavingsFindingRemediation](ctx, c, opGetSavingsFindingRemediation, call{ids: []string{savingsFindingID}}, opts)
}

var opGetSavingsView = operation{name: "GetSavingsView", method: http.MethodGet, path: "/v1/savings-views/{savingsViewId}"}

// GetSavingsView returns a savings view of the workspace's savings queue.
//
// Needs a token with `viewSavingsFindings` on the workspace.
//
// It sends `GET /v1/savings-views/{savingsViewId}`.
func (c *Client) GetSavingsView(ctx context.Context, savingsViewID string, opts ...RequestOption) (*SavingsView, error) {
	return send[SavingsView](ctx, c, opGetSavingsView, call{ids: []string{savingsViewID}}, opts)
}

var opImplementSavingsFinding = operation{name: "ImplementSavingsFinding", method: http.MethodPost, path: "/v1/savings-findings/{savingsFindingId}/implement"}

// ImplementSavingsFinding records that the change an accepted savings finding recommends was made,
// which moves it to implemented. Later measurements start from the day of the change, which is today
// in the workspace's time zone unless `ImplementedDate` names an earlier one. Changes nothing in the
// cloud.
//
// Needs a token with `respondToSavingsFinding` on the workspace.
//
// It sends `POST /v1/savings-findings/{savingsFindingId}/implement`.
func (c *Client) ImplementSavingsFinding(ctx context.Context, savingsFindingID string, body ImplementSavingsFindingRequest, opts ...RequestOption) (*SavingsFinding, error) {
	return send[SavingsFinding](ctx, c, opImplementSavingsFinding, call{ids: []string{savingsFindingID}, body: body}, opts)
}

var opListSavingsDeclineRules = operation{name: "ListSavingsDeclineRules", method: http.MethodGet, path: "/v1/savings-decline-rules", defaultWorkspace: true, needsWorkspace: true, largestPage: 100}

// ListSavingsDeclineRulesParams is the query of [Client.ListSavingsDeclineRules]. A field left at its
// zero value is not sent.
type ListSavingsDeclineRulesParams struct {
	// The workspace whose decline rules are listed. Empty, it is the client's default workspace
	// ([WithWorkspaceID]). Required.
	WorkspaceID string
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListSavingsDeclineRulesParams) query() url.Values {
	q := url.Values{}
	setText(q, "workspaceId", p.WorkspaceID)
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListSavingsDeclineRules returns the rules that decline the workspace's savings findings, newest
// first, ended ones included until they are deleted. A reader whom an access policy narrows sees a
// rule for one account only while it declines findings they may see.
//
// Needs a token with `viewSavingsFindings` on the workspace.
//
// It sends `GET /v1/savings-decline-rules`.
func (c *Client) ListSavingsDeclineRules(ctx context.Context, params ListSavingsDeclineRulesParams, opts ...RequestOption) (*Page[SavingsDeclineRule], error) {
	return send[Page[SavingsDeclineRule]](ctx, c, opListSavingsDeclineRules, call{query: params.query()}, opts)
}

// AllSavingsDeclineRules walks every page of [Client.ListSavingsDeclineRules] and yields its items one
// by one. An error ends it.
func (c *Client) AllSavingsDeclineRules(ctx context.Context, params ListSavingsDeclineRulesParams, opts ...RequestOption) iter.Seq2[SavingsDeclineRule, error] {
	return walk[SavingsDeclineRule](ctx, c, opListSavingsDeclineRules, call{query: params.query()}, opts)
}

var opListSavingsFindings = operation{name: "ListSavingsFindings", method: http.MethodGet, path: "/v1/savings-findings", defaultWorkspace: true, needsWorkspace: true, largestPage: 100}

// ListSavingsFindingsParams is the query of [Client.ListSavingsFindings]. A field left at its zero
// value is not sent.
type ListSavingsFindingsParams struct {
	// The workspace whose savings queue is listed. Empty, it is the client's default workspace
	// ([WithWorkspaceID]). Required.
	WorkspaceID string
	// The stages of the queue: `toReview` lists the savings findings whose `status` is `open`,
	// `inProgress` the `accepted` and `implemented` ones, `verified` the `verified` ones and `closed`
	// the `declined` and `withdrawn` ones, repeated for several. Left out, every status counts. At
	// most 4 values.
	Stages []SavingsFindingStage
	// Who reported the savings findings: a person, Costnative's own analysis or one of a provider's
	// recommendation engines, repeated for several. Left out, every source counts. At most 13 values.
	Sources []SavingsFindingSource
	// What the savings findings recommend, such as a smaller size or a commitment purchase, repeated
	// for several. Left out, every finding counts, those that have no kind included. At most 9 values.
	Types []SavingsFindingType
	// The connections whose provider generated the savings findings, each one the workspace reads,
	// repeated for several. At most 50 values.
	ConnectionIDs []string
	// The cost estimate whose resources the savings findings are on: a finding is listed when its
	// resource equals, ignoring case, one of the ids on the estimate's resources.
	CostEstimateID string
	// The smallest estimated monthly saving listed, 0 or more, compared in each savings finding's own
	// currency.
	MinMonthlySaving Decimal
	// The provider accounts, subscriptions, projects or clusters a savings finding's resource is in,
	// as its `accountId` names them, repeated for several and compared ignoring case. Not the
	// connections, which `ConnectionIDs` names. At most 50 values. Each value is 1 to 256 characters.
	AccountIDs []string
	// The regions a savings finding names, as its `region` does, repeated for several and compared
	// ignoring case. A finding that names no region, such as an authored one, matches none. At most 50
	// values. Each value is 1 to 256 characters.
	Regions []string
	// The first UTC day a savings finding was found on, inclusive. As YYYY-MM-DD.
	StartDate string
	// The last UTC day a savings finding was found on, inclusive. As YYYY-MM-DD.
	EndDate string
	// The savings findings found in the last this many UTC days, today included. Not with `StartDate`
	// or `EndDate`. From 1 to 365.
	FoundWithinDays *int
	// The segment that owns the savings findings, as their `OwnerSegmentID` names it, without those a
	// member assigned to someone else.
	OwnerSegmentID string
	// The owner a member assigned, compared ignoring case. At most one of the three owner filters. It
	// cannot be blank. At most 200 characters.
	OwnerName string
	// The savings findings with neither an assigned owner nor a segment.
	WithoutOwner *bool
	// The effort the change takes, repeated for several. Left out, every effort counts. At most 3
	// values.
	Efforts []SavingsFindingRating
	// The order: the most recently found first, or the largest estimated monthly saving first,
	// compared in each savings finding's own currency.
	Sort SavingsFindingSort
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListSavingsFindingsParams) query() url.Values {
	q := url.Values{}
	setText(q, "workspaceId", p.WorkspaceID)
	setTexts(q, "stages", p.Stages)
	setTexts(q, "sources", p.Sources)
	setTexts(q, "types", p.Types)
	setTexts(q, "connectionIds", p.ConnectionIDs)
	setText(q, "costEstimateId", p.CostEstimateID)
	setText(q, "minMonthlySaving", p.MinMonthlySaving)
	setTexts(q, "accountIds", p.AccountIDs)
	setTexts(q, "regions", p.Regions)
	setText(q, "startDate", p.StartDate)
	setText(q, "endDate", p.EndDate)
	setValue(q, "foundWithinDays", p.FoundWithinDays)
	setText(q, "ownerSegmentId", p.OwnerSegmentID)
	setText(q, "ownerName", p.OwnerName)
	setValue(q, "withoutOwner", p.WithoutOwner)
	setTexts(q, "efforts", p.Efforts)
	setText(q, "sort", p.Sort)
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListSavingsFindings returns the workspace's savings queue: the savings findings of the stages named,
// or of every status without one, narrowed by sources, types, the connections that generated them, the
// resources of a cost estimate, a minimum monthly saving, the provider accounts and regions a finding
// names, the UTC days it was found on, its owner and its efforts. sort orders them newest first, which
// is the default, or largest saving first. Values of one list are alternatives and the filters all
// apply. Costnative's curated findings are listed only on a plan that includes them. costEstimateId
// lists the findings whose resource equals, ignoring case, an id on one of that estimate's resources.
// One of connectionIds, a costEstimateId or ownerSegmentId the workspace does not have answers 404.
//
// Needs a token with `viewSavingsFindings` on the workspace.
//
// It sends `GET /v1/savings-findings`.
func (c *Client) ListSavingsFindings(ctx context.Context, params ListSavingsFindingsParams, opts ...RequestOption) (*Page[SavingsFinding], error) {
	return send[Page[SavingsFinding]](ctx, c, opListSavingsFindings, call{query: params.query()}, opts)
}

// AllSavingsFindings walks every page of [Client.ListSavingsFindings] and yields its items one by one.
// An error ends it.
func (c *Client) AllSavingsFindings(ctx context.Context, params ListSavingsFindingsParams, opts ...RequestOption) iter.Seq2[SavingsFinding, error] {
	return walk[SavingsFinding](ctx, c, opListSavingsFindings, call{query: params.query()}, opts)
}

var opListSavingsViews = operation{name: "ListSavingsViews", method: http.MethodGet, path: "/v1/savings-views", defaultWorkspace: true, needsWorkspace: true, largestPage: 100}

// ListSavingsViewsParams is the query of [Client.ListSavingsViews]. A field left at its zero value is
// not sent.
type ListSavingsViewsParams struct {
	// The workspace whose savings views are listed. Empty, it is the client's default workspace
	// ([WithWorkspaceID]). Required.
	WorkspaceID string
	// Lists only the items whose name holds every word of the search, in any order, case ignored. A
	// blank search lists every item; one longer than 200 characters is refused.
	Search string
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListSavingsViewsParams) query() url.Values {
	q := url.Values{}
	setText(q, "workspaceId", p.WorkspaceID)
	setText(q, "search", p.Search)
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListSavingsViews returns the workspace's savings views of the savings queue, by name.
//
// Needs a token with `viewSavingsFindings` on the workspace.
//
// It sends `GET /v1/savings-views`.
func (c *Client) ListSavingsViews(ctx context.Context, params ListSavingsViewsParams, opts ...RequestOption) (*Page[SavingsView], error) {
	return send[Page[SavingsView]](ctx, c, opListSavingsViews, call{query: params.query()}, opts)
}

// AllSavingsViews walks every page of [Client.ListSavingsViews] and yields its items one by one. An
// error ends it.
func (c *Client) AllSavingsViews(ctx context.Context, params ListSavingsViewsParams, opts ...RequestOption) iter.Seq2[SavingsView, error] {
	return walk[SavingsView](ctx, c, opListSavingsViews, call{query: params.query()}, opts)
}

var opUpdateSavingsFinding = operation{name: "UpdateSavingsFinding", method: http.MethodPatch, path: "/v1/savings-findings/{savingsFindingId}"}

// UpdateSavingsFinding changes the fields the body names. A field left out keeps its value. Any
// savings finding not declined or withdrawn takes an owner, a provider's or a curated one included,
// and a provider's daily refresh keeps it. An `OwnerName` of null takes back the owner a member
// assigned, and leaves a finding nobody assigned an owner as it is. Changes nothing in the cloud.
//
// Needs a token with `manageSavingsFindings` on the workspace.
//
// It sends `PATCH /v1/savings-findings/{savingsFindingId}`.
func (c *Client) UpdateSavingsFinding(ctx context.Context, savingsFindingID string, body UpdateSavingsFindingRequest, opts ...RequestOption) (*SavingsFinding, error) {
	return send[SavingsFinding](ctx, c, opUpdateSavingsFinding, call{ids: []string{savingsFindingID}, body: body}, opts)
}

var opUpdateSavingsView = operation{name: "UpdateSavingsView", method: http.MethodPatch, path: "/v1/savings-views/{savingsViewId}", ifMatch: true}

// UpdateSavingsView changes the fields the body names. A field left out keeps its value and null
// clears a filter. Each list is replaced whole and cannot be empty. The three owner filters are
// alternatives, so one with a value takes the place of the one the view has.
//
// Needs a token with `manageSavingsFindings` on the workspace.
//
// It sends `PATCH /v1/savings-views/{savingsViewId}` and takes [IfMatch].
func (c *Client) UpdateSavingsView(ctx context.Context, savingsViewID string, body UpdateSavingsViewRequest, opts ...RequestOption) (*SavingsView, error) {
	return send[SavingsView](ctx, c, opUpdateSavingsView, call{ids: []string{savingsViewID}, body: body}, opts)
}

// Tags

var opDeleteTagKey = operation{name: "DeleteTagKey", method: http.MethodDelete, path: "/v1/tag-keys/{tagKeyId}"}

// DeleteTagKey takes a tag key out of the list, with its visibility. No cost changes, and the next
// import that carries the key lists it again as shown. A restricted key is refused with 422 until its
// restriction is lifted, since every reader would see its cost once it is gone.
//
// Needs an organization token with `manageTagKeys`.
//
// It sends `DELETE /v1/tag-keys/{tagKeyId}`.
func (c *Client) DeleteTagKey(ctx context.Context, tagKeyID string, opts ...RequestOption) error {
	return exec(ctx, c, opDeleteTagKey, call{ids: []string{tagKeyID}}, opts)
}

var opGetTagKey = operation{name: "GetTagKey", method: http.MethodGet, path: "/v1/tag-keys/{tagKeyId}"}

// GetTagKey returns one tag key. A restricted one is 404 to a token without manageTagKeys.
//
// Needs an organization token with `viewOrganization`.
//
// It sends `GET /v1/tag-keys/{tagKeyId}`.
func (c *Client) GetTagKey(ctx context.Context, tagKeyID string, opts ...RequestOption) (*TagKey, error) {
	return send[TagKey](ctx, c, opGetTagKey, call{ids: []string{tagKeyID}}, opts)
}

var opGetTagPolicy = operation{name: "GetTagPolicy", method: http.MethodGet, path: "/v1/workspaces/{workspaceId}/tag-policy"}

// GetTagPolicy: The tag keys every cost row must carry, per provider and account, with the values a
// key takes where the policy lists them, in the order written, and the cost report that lists
// non-compliant cost by account. A workspace that never saved a policy answers no rules.
//
// Needs a token with `viewTags` on the workspace.
//
// It sends `GET /v1/workspaces/{workspaceId}/tag-policy`.
func (c *Client) GetTagPolicy(ctx context.Context, workspaceID string, opts ...RequestOption) (*TagPolicy, error) {
	return send[TagPolicy](ctx, c, opGetTagPolicy, call{ids: []string{workspaceID}}, opts)
}

var opListTagKeys = operation{name: "ListTagKeys", method: http.MethodGet, path: "/v1/tag-keys", largestPage: 100}

// ListTagKeysParams is the query of [Client.ListTagKeys]. A field left at its zero value is not sent.
type ListTagKeysParams struct {
	// Only the tag keys the cost of one of these providers carries, by the provider's key such as
	// `aws`. Repeat the parameter for several. Left out, those of every provider. At most 109 values.
	Providers []ProviderKey
	// Lists only the items whose key holds every word of the search, in any order, case ignored. A
	// blank search lists every item; one longer than 200 characters is refused.
	Search string
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListTagKeysParams) query() url.Values {
	q := url.Values{}
	setTexts(q, "providers", p.Providers)
	setText(q, "search", p.Search)
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListTagKeys lists the tag keys the organization's cost carries, the preferred ones first and then by
// key. Hidden ones are listed. Restricted ones are left out for a token without manageTagKeys.
//
// Needs an organization token with `viewOrganization`.
//
// It sends `GET /v1/tag-keys`.
func (c *Client) ListTagKeys(ctx context.Context, params ListTagKeysParams, opts ...RequestOption) (*Page[TagKey], error) {
	return send[Page[TagKey]](ctx, c, opListTagKeys, call{query: params.query()}, opts)
}

// AllTagKeys walks every page of [Client.ListTagKeys] and yields its items one by one. An error ends
// it.
func (c *Client) AllTagKeys(ctx context.Context, params ListTagKeysParams, opts ...RequestOption) iter.Seq2[TagKey, error] {
	return walk[TagKey](ctx, c, opListTagKeys, call{query: params.query()}, opts)
}

var opSetTagPolicy = operation{name: "SetTagPolicy", method: http.MethodPut, path: "/v1/workspaces/{workspaceId}/tag-policy"}

// SetTagPolicy replaces the policy whole with the rules sent, in order, and returns it as stored. An
// empty rule list clears it, and every cost row then reads as compliant. Saving the first rules also
// creates the cost report that lists non-compliant cost by account, named by costReportId. A required
// key sent without allowedTagValues takes any value, so a client that does not know the field clears
// them. Costnative measures the policy and changes nothing in the cloud.
//
// Needs a token with `manageTags` on the workspace.
//
// It sends `PUT /v1/workspaces/{workspaceId}/tag-policy`.
func (c *Client) SetTagPolicy(ctx context.Context, workspaceID string, body SetTagPolicyRequest, opts ...RequestOption) (*TagPolicy, error) {
	return send[TagPolicy](ctx, c, opSetTagPolicy, call{ids: []string{workspaceID}, body: body}, opts)
}

var opUpdateTagKey = operation{name: "UpdateTagKey", method: http.MethodPatch, path: "/v1/tag-keys/{tagKeyId}"}

// UpdateTagKey changes where a tag key stands in the console's menus and whether it is restricted, and
// returns it as stored. A field left out keeps its value, and null is refused. A restricted key is
// grouped by, filtered on and listed only for readers holding manageTagKeys; every other reader's cost
// read through it is refused with 403 tag_key_restricted.
//
// Needs an organization token with `manageTagKeys`.
//
// It sends `PATCH /v1/tag-keys/{tagKeyId}`.
func (c *Client) UpdateTagKey(ctx context.Context, tagKeyID string, body UpdateTagKeyRequest, opts ...RequestOption) (*TagKey, error) {
	return send[TagKey](ctx, c, opUpdateTagKey, call{ids: []string{tagKeyID}, body: body}, opts)
}

// Teams

var opCreateTeam = operation{name: "CreateTeam", method: http.MethodPost, path: "/v1/teams", idempotencyKey: true}

// CreateTeam creates a team with no members and no workspace access, and optionally a description and
// a visibility. Team names are unique in the organization.
//
// Needs an organization token with `createTeam`.
//
// It sends `POST /v1/teams` and takes [IdempotencyKey].
func (c *Client) CreateTeam(ctx context.Context, body CreateTeamRequest, opts ...RequestOption) (*Team, error) {
	return send[Team](ctx, c, opCreateTeam, call{body: body}, opts)
}

var opDeleteTeam = operation{name: "DeleteTeam", method: http.MethodDelete, path: "/v1/teams/{teamId}", ifMatch: true}

// DeleteTeam deletes a team, its memberships and its workspace access. The Everyone team cannot be
// deleted.
//
// Needs an organization token with `deleteTeam`.
//
// It sends `DELETE /v1/teams/{teamId}` and takes [IfMatch].
func (c *Client) DeleteTeam(ctx context.Context, teamID string, opts ...RequestOption) error {
	return exec(ctx, c, opDeleteTeam, call{ids: []string{teamID}}, opts)
}

var opGetTeam = operation{name: "GetTeam", method: http.MethodGet, path: "/v1/teams/{teamId}"}

// GetTeam returns a team. Its members and its workspace access are lists of their own.
//
// Needs an organization token with `viewUsers`.
//
// It sends `GET /v1/teams/{teamId}`.
func (c *Client) GetTeam(ctx context.Context, teamID string, opts ...RequestOption) (*Team, error) {
	return send[Team](ctx, c, opGetTeam, call{ids: []string{teamID}}, opts)
}

var opGetTeamMember = operation{name: "GetTeamMember", method: http.MethodGet, path: "/v1/teams/{teamId}/members/{userId}"}

// GetTeamMember returns one member of a team. Someone who is not on the team answers 404.
//
// Needs an organization token with `viewUsers`.
//
// It sends `GET /v1/teams/{teamId}/members/{userId}`.
func (c *Client) GetTeamMember(ctx context.Context, teamID string, userID string, opts ...RequestOption) (*TeamMember, error) {
	return send[TeamMember](ctx, c, opGetTeamMember, call{ids: []string{teamID, userID}}, opts)
}

var opGetTeamWorkspaceAccess = operation{name: "GetTeamWorkspaceAccess", method: http.MethodGet, path: "/v1/teams/{teamId}/workspaces/{workspaceId}"}

// GetTeamWorkspaceAccess returns the access a team has to one workspace. A workspace the team has no
// access level on, or one the token cannot view, answers 404.
//
// Needs an organization token with `viewUsers` and `viewWorkspace`.
//
// It sends `GET /v1/teams/{teamId}/workspaces/{workspaceId}`.
func (c *Client) GetTeamWorkspaceAccess(ctx context.Context, teamID string, workspaceID string, opts ...RequestOption) (*TeamWorkspaceAccess, error) {
	return send[TeamWorkspaceAccess](ctx, c, opGetTeamWorkspaceAccess, call{ids: []string{teamID, workspaceID}}, opts)
}

var opListTeamMembers = operation{name: "ListTeamMembers", method: http.MethodGet, path: "/v1/teams/{teamId}/members", largestPage: 100}

// ListTeamMembersParams is the query of [Client.ListTeamMembers]. A field left at its zero value is
// not sent.
type ListTeamMembersParams struct {
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListTeamMembersParams) query() url.Values {
	q := url.Values{}
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListTeamMembers returns the members of a team, by email address. The Everyone team holds every
// member of the organization.
//
// Needs an organization token with `viewUsers`.
//
// It sends `GET /v1/teams/{teamId}/members`.
func (c *Client) ListTeamMembers(ctx context.Context, teamID string, params ListTeamMembersParams, opts ...RequestOption) (*Page[TeamMember], error) {
	return send[Page[TeamMember]](ctx, c, opListTeamMembers, call{ids: []string{teamID}, query: params.query()}, opts)
}

// AllTeamMembers walks every page of [Client.ListTeamMembers] and yields its items one by one. An
// error ends it.
func (c *Client) AllTeamMembers(ctx context.Context, teamID string, params ListTeamMembersParams, opts ...RequestOption) iter.Seq2[TeamMember, error] {
	return walk[TeamMember](ctx, c, opListTeamMembers, call{ids: []string{teamID}, query: params.query()}, opts)
}

var opListTeamWorkspaceAccess = operation{name: "ListTeamWorkspaceAccess", method: http.MethodGet, path: "/v1/teams/{teamId}/workspaces", largestPage: 100}

// ListTeamWorkspaceAccessParams is the query of [Client.ListTeamWorkspaceAccess]. A field left at its
// zero value is not sent.
type ListTeamWorkspaceAccessParams struct {
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListTeamWorkspaceAccessParams) query() url.Values {
	q := url.Values{}
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListTeamWorkspaceAccess returns the workspaces a team has an access level on, of those the token can
// view, the oldest workspace first.
//
// Needs an organization token with `viewUsers` and `viewWorkspace`.
//
// It sends `GET /v1/teams/{teamId}/workspaces`.
func (c *Client) ListTeamWorkspaceAccess(ctx context.Context, teamID string, params ListTeamWorkspaceAccessParams, opts ...RequestOption) (*Page[TeamWorkspaceAccess], error) {
	return send[Page[TeamWorkspaceAccess]](ctx, c, opListTeamWorkspaceAccess, call{ids: []string{teamID}, query: params.query()}, opts)
}

// AllTeamWorkspaceAccess walks every page of [Client.ListTeamWorkspaceAccess] and yields its items one
// by one. An error ends it.
func (c *Client) AllTeamWorkspaceAccess(ctx context.Context, teamID string, params ListTeamWorkspaceAccessParams, opts ...RequestOption) iter.Seq2[TeamWorkspaceAccess, error] {
	return walk[TeamWorkspaceAccess](ctx, c, opListTeamWorkspaceAccess, call{ids: []string{teamID}, query: params.query()}, opts)
}

var opListTeams = operation{name: "ListTeams", method: http.MethodGet, path: "/v1/teams", largestPage: 100}

// ListTeamsParams is the query of [Client.ListTeams]. A field left at its zero value is not sent.
type ListTeamsParams struct {
	// Lists only the items whose name holds every word of the search, in any order, case ignored. A
	// blank search lists every item; one longer than 200 characters is refused.
	Search string
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListTeamsParams) query() url.Values {
	q := url.Values{}
	setText(q, "search", p.Search)
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListTeams returns the organization's teams by name, the Everyone team included.
//
// Needs an organization token with `viewUsers`.
//
// It sends `GET /v1/teams`.
func (c *Client) ListTeams(ctx context.Context, params ListTeamsParams, opts ...RequestOption) (*Page[Team], error) {
	return send[Page[Team]](ctx, c, opListTeams, call{query: params.query()}, opts)
}

// AllTeams walks every page of [Client.ListTeams] and yields its items one by one. An error ends it.
func (c *Client) AllTeams(ctx context.Context, params ListTeamsParams, opts ...RequestOption) iter.Seq2[Team, error] {
	return walk[Team](ctx, c, opListTeams, call{query: params.query()}, opts)
}

var opRemoveTeamMember = operation{name: "RemoveTeamMember", method: http.MethodDelete, path: "/v1/teams/{teamId}/members/{userId}"}

// RemoveTeamMember removes a member from a team. Nobody can be removed from the Everyone team.
//
// Needs an organization token with `manageTeam`.
//
// It sends `DELETE /v1/teams/{teamId}/members/{userId}`.
func (c *Client) RemoveTeamMember(ctx context.Context, teamID string, userID string, opts ...RequestOption) error {
	return exec(ctx, c, opRemoveTeamMember, call{ids: []string{teamID, userID}}, opts)
}

var opRemoveTeamWorkspaceAccess = operation{name: "RemoveTeamWorkspaceAccess", method: http.MethodDelete, path: "/v1/teams/{teamId}/workspaces/{workspaceId}"}

// RemoveTeamWorkspaceAccess removes a team's access level on a workspace.
//
// Needs an organization token with `manageWorkspaceAccess`.
//
// It sends `DELETE /v1/teams/{teamId}/workspaces/{workspaceId}`.
func (c *Client) RemoveTeamWorkspaceAccess(ctx context.Context, teamID string, workspaceID string, opts ...RequestOption) error {
	return exec(ctx, c, opRemoveTeamWorkspaceAccess, call{ids: []string{teamID, workspaceID}}, opts)
}

var opSetTeamMember = operation{name: "SetTeamMember", method: http.MethodPut, path: "/v1/teams/{teamId}/members/{userId}"}

// SetTeamMember puts a member of the organization on a team with a role, as a manager of the team or
// not, or replaces the role and the flag of one who is on it. The same request again changes nothing.
// The Everyone team takes no members of its own, and a role above the member's role in the
// organization is refused with 400, as is another role for a member whose role follows it
// (`FollowsOrganizationRole`). The answer leaves `Email`, `FirstName` and `LastName` null for a token
// without `viewUsers`. PATCH changes one field and keeps the other. 201 when the request put the
// member on the team, 200 when they were on it.
//
// Needs an organization token with `manageTeam`.
//
// It sends `PUT /v1/teams/{teamId}/members/{userId}`.
func (c *Client) SetTeamMember(ctx context.Context, teamID string, userID string, body SetTeamMemberRequest, opts ...RequestOption) (*TeamMember, error) {
	return send[TeamMember](ctx, c, opSetTeamMember, call{ids: []string{teamID, userID}, body: body}, opts)
}

var opSetTeamWorkspaceAccess = operation{name: "SetTeamWorkspaceAccess", method: http.MethodPut, path: "/v1/teams/{teamId}/workspaces/{workspaceId}"}

// SetTeamWorkspaceAccess gives a team access to a workspace, or replaces the access it has: the level
// its members get, the dashboard they open after signing in, and the saved filter and cost basis their
// new reports open with. A default left out is cleared, except a default dashboard the token may not
// see. PATCH changes one and keeps the rest. A team whose level is noAccess takes no defaults, and the
// Everyone team has none. 201 when the team had no access to the workspace before, 200 when it had
// some.
//
// Needs an organization token with `manageWorkspaceAccess` to set the team's access, `viewDashboards`
// too to change or clear its default dashboard, and `viewCostReports` too to change or clear its
// report defaults.
//
// It sends `PUT /v1/teams/{teamId}/workspaces/{workspaceId}`.
func (c *Client) SetTeamWorkspaceAccess(ctx context.Context, teamID string, workspaceID string, body SetTeamWorkspaceAccessRequest, opts ...RequestOption) (*TeamWorkspaceAccess, error) {
	return send[TeamWorkspaceAccess](ctx, c, opSetTeamWorkspaceAccess, call{ids: []string{teamID, workspaceID}, body: body}, opts)
}

var opUpdateTeam = operation{name: "UpdateTeam", method: http.MethodPatch, path: "/v1/teams/{teamId}", ifMatch: true}

// UpdateTeam changes the fields the body names. A field left out keeps its value, a null description
// removes it and an empty anomalyChannelIds removes every channel. The Everyone team cannot be
// changed. The answer is the team as Get team returns it.
//
// Needs an organization token with `manageTeam`.
//
// It sends `PATCH /v1/teams/{teamId}` and takes [IfMatch].
func (c *Client) UpdateTeam(ctx context.Context, teamID string, body UpdateTeamRequest, opts ...RequestOption) (*Team, error) {
	return send[Team](ctx, c, opUpdateTeam, call{ids: []string{teamID}, body: body}, opts)
}

var opUpdateTeamMember = operation{name: "UpdateTeamMember", method: http.MethodPatch, path: "/v1/teams/{teamId}/members/{userId}"}

// UpdateTeamMember changes the fields the body names: the member's role on the team, and whether they
// manage it. A field left out keeps its value, and null is refused. A role that follows the member's
// role in the organization (`FollowsOrganizationRole`) is taken as it is and refused with 400
// otherwise, and so is one above it. The answer leaves `Email`, `FirstName` and `LastName` null for a
// token without `viewUsers`.
//
// Needs an organization token with `manageTeam`.
//
// It sends `PATCH /v1/teams/{teamId}/members/{userId}`.
func (c *Client) UpdateTeamMember(ctx context.Context, teamID string, userID string, body UpdateTeamMemberRequest, opts ...RequestOption) (*TeamMember, error) {
	return send[TeamMember](ctx, c, opUpdateTeamMember, call{ids: []string{teamID, userID}, body: body}, opts)
}

var opUpdateTeamWorkspaceAccess = operation{name: "UpdateTeamWorkspaceAccess", method: http.MethodPatch, path: "/v1/teams/{teamId}/workspaces/{workspaceId}"}

// UpdateTeamWorkspaceAccess changes the fields the body names of the access a team has to a workspace:
// the level, the dashboard its members open after signing in, and the saved filter and cost basis
// their new reports open with. A field left out keeps its value, and a null default clears it. A team
// without access to the workspace answers 404, and PUT gives it one. A team whose level is noAccess
// takes no defaults, and the Everyone team has none.
//
// Needs an organization token with `manageWorkspaceAccess` to change the team's access,
// `viewDashboards` too to change its default dashboard, and `viewCostReports` too to change its report
// defaults.
//
// It sends `PATCH /v1/teams/{teamId}/workspaces/{workspaceId}`.
func (c *Client) UpdateTeamWorkspaceAccess(ctx context.Context, teamID string, workspaceID string, body UpdateTeamWorkspaceAccessRequest, opts ...RequestOption) (*TeamWorkspaceAccess, error) {
	return send[TeamWorkspaceAccess](ctx, c, opUpdateTeamWorkspaceAccess, call{ids: []string{teamID, workspaceID}, body: body}, opts)
}

// Users

var opGetUser = operation{name: "GetUser", method: http.MethodGet, path: "/v1/users/{userId}"}

// GetUser returns a member of the organization, or a pending invitation.
//
// Needs an organization token with `viewUsers`.
//
// It sends `GET /v1/users/{userId}`.
func (c *Client) GetUser(ctx context.Context, userID string, opts ...RequestOption) (*User, error) {
	return send[User](ctx, c, opGetUser, call{ids: []string{userID}}, opts)
}

var opInviteUser = operation{name: "InviteUser", method: http.MethodPost, path: "/v1/users", idempotencyKey: true}

// InviteUser invites a person to the organization by email as a viewer, editor or integration owner;
// the invitation stands for seven days. Owner is granted in the product, not by invitation. A person
// who is already a member, or suspended, is a conflict. The answer is the invited member, saved
// whether or not the email went out: invitationEmailStatus says sent or failed, and after failed the
// console can send the invitation again, while repeating this call is a conflict. Without viewUsers it
// holds the names the request gave, no lastLoginAt and, for a person invited back, the time of this
// invitation as createdAt. An organization sends at most 100 invitations in 24 hours, and one address
// at most 3; past either the call is refused with 429 and Retry-After.
//
// Needs an organization token with `inviteUser`.
//
// It sends `POST /v1/users` and takes [IdempotencyKey].
func (c *Client) InviteUser(ctx context.Context, body InviteUserRequest, opts ...RequestOption) (*User, error) {
	return send[User](ctx, c, opInviteUser, call{body: body}, opts)
}

var opListUsers = operation{name: "ListUsers", method: http.MethodGet, path: "/v1/users", largestPage: 100}

// ListUsersParams is the query of [Client.ListUsers]. A field left at its zero value is not sent.
type ListUsersParams struct {
	// Also list people removed from the organization; false when omitted.
	IncludeRemoved *bool
	// Lists only the items whose name or email address holds every word of the search, in any order,
	// case ignored. A blank search lists every item; one longer than 200 characters is refused.
	Search string
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListUsersParams) query() url.Values {
	q := url.Values{}
	setValue(q, "includeRemoved", p.IncludeRemoved)
	setText(q, "search", p.Search)
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListUsers returns the organization's members and pending invitations, in the order they joined or
// were invited, earliest first.
//
// Needs an organization token with `viewUsers`.
//
// It sends `GET /v1/users`.
func (c *Client) ListUsers(ctx context.Context, params ListUsersParams, opts ...RequestOption) (*Page[User], error) {
	return send[Page[User]](ctx, c, opListUsers, call{query: params.query()}, opts)
}

// AllUsers walks every page of [Client.ListUsers] and yields its items one by one. An error ends it.
func (c *Client) AllUsers(ctx context.Context, params ListUsersParams, opts ...RequestOption) iter.Seq2[User, error] {
	return walk[User](ctx, c, opListUsers, call{query: params.query()}, opts)
}

// Virtual tags

var opCreateVirtualTag = operation{name: "CreateVirtualTag", method: http.MethodPost, path: "/v1/virtual-tags", idempotencyKey: true}

// CreateVirtualTag creates a virtual tag. Refused with 409 conflict when the workspace has a virtual
// tag with the key. A workspace holds at most 50 virtual tags.
//
// Needs a token with `manageTags` on the workspace.
//
// It sends `POST /v1/virtual-tags` and takes [IdempotencyKey].
func (c *Client) CreateVirtualTag(ctx context.Context, body CreateVirtualTagRequest, opts ...RequestOption) (*VirtualTag, error) {
	workspaceID, err := c.requireWorkspace(body.WorkspaceID)
	if err != nil {
		return nil, err
	}
	body.WorkspaceID = workspaceID
	return send[VirtualTag](ctx, c, opCreateVirtualTag, call{body: body}, opts)
}

var opDeleteVirtualTag = operation{name: "DeleteVirtualTag", method: http.MethodDelete, path: "/v1/virtual-tags/{virtualTagId}", ifMatch: true}

// DeleteVirtualTag deletes a virtual tag. Refused with 409 in_use, naming them, while allocation
// rules, cost reports, dashboards, budgets, cost alerts, report schedules, saved filters, calculations
// or other virtual tags use it.
//
// Needs a token with `manageTags` on the workspace.
//
// It sends `DELETE /v1/virtual-tags/{virtualTagId}` and takes [IfMatch].
func (c *Client) DeleteVirtualTag(ctx context.Context, virtualTagID string, opts ...RequestOption) error {
	return exec(ctx, c, opDeleteVirtualTag, call{ids: []string{virtualTagID}}, opts)
}

var opGetVirtualTag = operation{name: "GetVirtualTag", method: http.MethodGet, path: "/v1/virtual-tags/{virtualTagId}"}

// GetVirtualTag returns a specific virtual tag.
//
// Needs a token with `viewTags` on the workspace.
//
// It sends `GET /v1/virtual-tags/{virtualTagId}`.
func (c *Client) GetVirtualTag(ctx context.Context, virtualTagID string, opts ...RequestOption) (*VirtualTag, error) {
	return send[VirtualTag](ctx, c, opGetVirtualTag, call{ids: []string{virtualTagID}}, opts)
}

var opListVirtualTags = operation{name: "ListVirtualTags", method: http.MethodGet, path: "/v1/virtual-tags", defaultWorkspace: true, needsWorkspace: true, largestPage: 100}

// ListVirtualTagsParams is the query of [Client.ListVirtualTags]. A field left at its zero value is
// not sent.
type ListVirtualTagsParams struct {
	// The workspace whose virtual tags are listed. Empty, it is the client's default workspace
	// ([WithWorkspaceID]). Required.
	WorkspaceID string
	// Lists only the items whose key holds every word of the search, in any order, case ignored. A
	// blank search lists every item; one longer than 200 characters is refused.
	Search string
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListVirtualTagsParams) query() url.Values {
	q := url.Values{}
	setText(q, "workspaceId", p.WorkspaceID)
	setText(q, "search", p.Search)
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListVirtualTags returns the workspace's virtual tags, by key. A template the workspace was created
// with is left out until a member turns it on in the console or a virtual tag is created under its
// key.
//
// Needs a token with `viewTags` on the workspace.
//
// It sends `GET /v1/virtual-tags`.
func (c *Client) ListVirtualTags(ctx context.Context, params ListVirtualTagsParams, opts ...RequestOption) (*Page[VirtualTag], error) {
	return send[Page[VirtualTag]](ctx, c, opListVirtualTags, call{query: params.query()}, opts)
}

// AllVirtualTags walks every page of [Client.ListVirtualTags] and yields its items one by one. An
// error ends it.
func (c *Client) AllVirtualTags(ctx context.Context, params ListVirtualTagsParams, opts ...RequestOption) iter.Seq2[VirtualTag, error] {
	return walk[VirtualTag](ctx, c, opListVirtualTags, call{query: params.query()}, opts)
}

var opPreviewVirtualTag = operation{name: "PreviewVirtualTag", method: http.MethodPost, path: "/v1/virtual-tags/preview"}

// PreviewVirtualTag groups the workspace's cost by an unsaved virtual tag over a window, by default
// the 30 days ending on the workspace's today, and returns the cost per value the tag would assign,
// largest first, with the cost of the values past the 50 largest in `OtherCost`. Cost no tag key or
// rule matched has a null `value`. The definition is validated as a create would validate it, and
// nothing is saved. It reads cost by filters the caller writes, so it needs `viewCosts` beside
// `manageTags`.
//
// Needs a token with `viewCosts` and `manageTags` on the workspace.
//
// It sends `POST /v1/virtual-tags/preview`.
func (c *Client) PreviewVirtualTag(ctx context.Context, body PreviewVirtualTagRequest, opts ...RequestOption) (*VirtualTagPreview, error) {
	workspaceID, err := c.requireWorkspace(body.WorkspaceID)
	if err != nil {
		return nil, err
	}
	body.WorkspaceID = workspaceID
	return send[VirtualTagPreview](ctx, c, opPreviewVirtualTag, call{body: body}, opts)
}

var opUpdateVirtualTag = operation{name: "UpdateVirtualTag", method: http.MethodPatch, path: "/v1/virtual-tags/{virtualTagId}", ifMatch: true}

// UpdateVirtualTag changes the fields the body names. A field left out keeps its value, and null
// empties a field that can be empty. providerTagKeys, rules and valueMappings are replaced whole, and
// an empty list removes them. Refused with 409 conflict when another virtual tag of the workspace has
// the new key.
//
// Needs a token with `manageTags` on the workspace.
//
// It sends `PATCH /v1/virtual-tags/{virtualTagId}` and takes [IfMatch].
func (c *Client) UpdateVirtualTag(ctx context.Context, virtualTagID string, body UpdateVirtualTagRequest, opts ...RequestOption) (*VirtualTag, error) {
	return send[VirtualTag](ctx, c, opUpdateVirtualTag, call{ids: []string{virtualTagID}, body: body}, opts)
}

// Workspace connections

var opCreateWorkspaceConnection = operation{name: "CreateWorkspaceConnection", method: http.MethodPost, path: "/v1/workspace-connections", idempotencyKey: true}

// CreateWorkspaceConnection enables a connection in a workspace, for all its accounts or for the
// accounts listed. One connection can be enabled in several workspaces, each for its own accounts.
// Which accounts a workspace reads is the organization's to decide, so a workspace token cannot enable
// one. One the workspace already has is refused with 409.
//
// Needs an organization token with `addWorkspaceConnection` for every request, `manageConnections` for
// every request, and `removeWorkspaceConnection` to add the connection switched off.
//
// It sends `POST /v1/workspace-connections` and takes [IdempotencyKey].
func (c *Client) CreateWorkspaceConnection(ctx context.Context, body CreateWorkspaceConnectionRequest, opts ...RequestOption) (*WorkspaceConnection, error) {
	workspaceID, err := c.requireWorkspace(body.WorkspaceID)
	if err != nil {
		return nil, err
	}
	body.WorkspaceID = workspaceID
	return send[WorkspaceConnection](ctx, c, opCreateWorkspaceConnection, call{body: body}, opts)
}

var opDeleteWorkspaceConnection = operation{name: "DeleteWorkspaceConnection", method: http.MethodDelete, path: "/v1/workspace-connections/{workspaceConnectionId}"}

// DeleteWorkspaceConnection stops a workspace reading a connection. The connection and its cost stay;
// other workspaces that enable it are unaffected.
//
// Needs a token with `removeWorkspaceConnection` on the workspace.
//
// It sends `DELETE /v1/workspace-connections/{workspaceConnectionId}`.
func (c *Client) DeleteWorkspaceConnection(ctx context.Context, workspaceConnectionID string, opts ...RequestOption) error {
	return exec(ctx, c, opDeleteWorkspaceConnection, call{ids: []string{workspaceConnectionID}}, opts)
}

var opGetWorkspaceConnection = operation{name: "GetWorkspaceConnection", method: http.MethodGet, path: "/v1/workspace-connections/{workspaceConnectionId}"}

// GetWorkspaceConnection returns one connection enabled in a workspace and the accounts it reads.
//
// Needs a token with `viewWorkspace` on the workspace.
//
// It sends `GET /v1/workspace-connections/{workspaceConnectionId}`.
func (c *Client) GetWorkspaceConnection(ctx context.Context, workspaceConnectionID string, opts ...RequestOption) (*WorkspaceConnection, error) {
	return send[WorkspaceConnection](ctx, c, opGetWorkspaceConnection, call{ids: []string{workspaceConnectionID}}, opts)
}

var opListWorkspaceConnections = operation{name: "ListWorkspaceConnections", method: http.MethodGet, path: "/v1/workspace-connections", defaultWorkspace: true, needsWorkspace: true, largestPage: 100}

// ListWorkspaceConnectionsParams is the query of [Client.ListWorkspaceConnections]. A field left at
// its zero value is not sent.
type ListWorkspaceConnectionsParams struct {
	// The workspace whose connections are listed. Empty, it is the client's default workspace
	// ([WithWorkspaceID]). Required.
	WorkspaceID string
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListWorkspaceConnectionsParams) query() url.Values {
	q := url.Values{}
	setText(q, "workspaceId", p.WorkspaceID)
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListWorkspaceConnections returns the connections enabled in a workspace and the accounts it reads of
// each, the oldest connection first.
//
// Needs a token with `viewWorkspace` on the workspace.
//
// It sends `GET /v1/workspace-connections`.
func (c *Client) ListWorkspaceConnections(ctx context.Context, params ListWorkspaceConnectionsParams, opts ...RequestOption) (*Page[WorkspaceConnection], error) {
	return send[Page[WorkspaceConnection]](ctx, c, opListWorkspaceConnections, call{query: params.query()}, opts)
}

// AllWorkspaceConnections walks every page of [Client.ListWorkspaceConnections] and yields its items
// one by one. An error ends it.
func (c *Client) AllWorkspaceConnections(ctx context.Context, params ListWorkspaceConnectionsParams, opts ...RequestOption) iter.Seq2[WorkspaceConnection, error] {
	return walk[WorkspaceConnection](ctx, c, opListWorkspaceConnections, call{query: params.query()}, opts)
}

var opUpdateWorkspaceConnection = operation{name: "UpdateWorkspaceConnection", method: http.MethodPatch, path: "/v1/workspace-connections/{workspaceConnectionId}"}

// UpdateWorkspaceConnection changes the fields the body names. A field left out keeps its value, and a
// null accountIds reads the whole connection. Which accounts and connections a workspace reads is the
// organization's to decide, so a workspace token cannot choose a link's accounts or turn a
// switched-off link back on.
//
// Needs a token with `addWorkspaceConnection` on the workspace unless the request only turns the link
// off, and `removeWorkspaceConnection` to turn it off. It also needs an organization token with
// `manageConnections` to send `AccountIDs` or turn a switched-off link back on.
//
// It sends `PATCH /v1/workspace-connections/{workspaceConnectionId}`.
func (c *Client) UpdateWorkspaceConnection(ctx context.Context, workspaceConnectionID string, body UpdateWorkspaceConnectionRequest, opts ...RequestOption) (*WorkspaceConnection, error) {
	return send[WorkspaceConnection](ctx, c, opUpdateWorkspaceConnection, call{ids: []string{workspaceConnectionID}, body: body}, opts)
}

// Workspaces

var opCreateWorkspace = operation{name: "CreateWorkspace", method: http.MethodPost, path: "/v1/workspaces", idempotencyKey: true}

// CreateWorkspace creates a new workspace for organizing cost data.
//
// Needs an organization token with `createWorkspace`.
//
// It sends `POST /v1/workspaces` and takes [IdempotencyKey].
func (c *Client) CreateWorkspace(ctx context.Context, body CreateWorkspaceRequest, opts ...RequestOption) (*Workspace, error) {
	return send[Workspace](ctx, c, opCreateWorkspace, call{body: body}, opts)
}

var opDeleteWorkspace = operation{name: "DeleteWorkspace", method: http.MethodDelete, path: "/v1/workspaces/{workspaceId}", ifMatch: true}

// DeleteWorkspace deletes a workspace; its reports, dashboards, budgets and everything else in it go
// with it and cannot be restored. The connections it used belong to the organization and keep their
// cost data.
//
// Needs an organization token with `deleteWorkspace`.
//
// It sends `DELETE /v1/workspaces/{workspaceId}` and takes [IfMatch].
func (c *Client) DeleteWorkspace(ctx context.Context, workspaceID string, opts ...RequestOption) error {
	return exec(ctx, c, opDeleteWorkspace, call{ids: []string{workspaceID}}, opts)
}

var opGetWorkspace = operation{name: "GetWorkspace", method: http.MethodGet, path: "/v1/workspaces/{workspaceId}"}

// GetWorkspace returns details of a specific workspace.
//
// Needs a token with `viewWorkspace` on the workspace.
//
// It sends `GET /v1/workspaces/{workspaceId}`.
func (c *Client) GetWorkspace(ctx context.Context, workspaceID string, opts ...RequestOption) (*Workspace, error) {
	return send[Workspace](ctx, c, opGetWorkspace, call{ids: []string{workspaceID}}, opts)
}

var opListWorkspaces = operation{name: "ListWorkspaces", method: http.MethodGet, path: "/v1/workspaces", largestPage: 100}

// ListWorkspacesParams is the query of [Client.ListWorkspaces]. A field left at its zero value is not
// sent.
type ListWorkspacesParams struct {
	// Lists only the items whose name holds every word of the search, in any order, case ignored. A
	// blank search lists every item; one longer than 200 characters is refused.
	Search string
	// The page to return, counted from 1. A page below 1 is refused; one past the last returns no
	// items.
	Page int
	// Items per page, from 1 to 100. A value outside that range is refused.
	Limit int
}

func (p ListWorkspacesParams) query() url.Values {
	q := url.Values{}
	setText(q, "search", p.Search)
	setCount(q, "page", p.Page)
	setCount(q, "limit", p.Limit)
	return q
}

// ListWorkspaces returns all workspaces for the authenticated organization, by name.
//
// Needs a token with `viewWorkspace`; a workspace token lists its own workspace only.
//
// It sends `GET /v1/workspaces`.
func (c *Client) ListWorkspaces(ctx context.Context, params ListWorkspacesParams, opts ...RequestOption) (*Page[Workspace], error) {
	return send[Page[Workspace]](ctx, c, opListWorkspaces, call{query: params.query()}, opts)
}

// AllWorkspaces walks every page of [Client.ListWorkspaces] and yields its items one by one. An error
// ends it.
func (c *Client) AllWorkspaces(ctx context.Context, params ListWorkspacesParams, opts ...RequestOption) iter.Seq2[Workspace, error] {
	return walk[Workspace](ctx, c, opListWorkspaces, call{query: params.query()}, opts)
}

var opUpdateWorkspace = operation{name: "UpdateWorkspace", method: http.MethodPatch, path: "/v1/workspaces/{workspaceId}", ifMatch: true}

// UpdateWorkspace changes the settings the body names. A field left out keeps its value, down to one
// part of reportDefaults, and null is refused but for defaultDashboardId and
// reportDefaults.savedFilterId, which it empties. An empty channel list removes its channels. The
// currency changes in place, whether conversion is on or off.
//
// Needs an organization token with `updateWorkspace` to change the workspace, `updateDashboard` too to
// change its default dashboard, and `updateSavedFilter` too to change the saved filter its new reports
// open with.
//
// It sends `PATCH /v1/workspaces/{workspaceId}` and takes [IfMatch].
func (c *Client) UpdateWorkspace(ctx context.Context, workspaceID string, body UpdateWorkspaceRequest, opts ...RequestOption) (*Workspace, error) {
	return send[Workspace](ctx, c, opUpdateWorkspace, call{ids: []string{workspaceID}, body: body}, opts)
}

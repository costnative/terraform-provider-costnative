// Code generated from the Public API document. DO NOT EDIT.

package costnative

// APITokenCapability is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type APITokenCapability string

// The values of [APITokenCapability].
const (
	APITokenCapabilityViewOrganization          APITokenCapability = "viewOrganization"
	APITokenCapabilityViewSubscription          APITokenCapability = "viewSubscription"
	APITokenCapabilityProvisionIdentities       APITokenCapability = "provisionIdentities"
	APITokenCapabilityCreateWorkspace           APITokenCapability = "createWorkspace"
	APITokenCapabilityViewWorkspace             APITokenCapability = "viewWorkspace"
	APITokenCapabilityUpdateWorkspace           APITokenCapability = "updateWorkspace"
	APITokenCapabilityDeleteWorkspace           APITokenCapability = "deleteWorkspace"
	APITokenCapabilityManageWorkspaceAccess     APITokenCapability = "manageWorkspaceAccess"
	APITokenCapabilityInviteUser                APITokenCapability = "inviteUser"
	APITokenCapabilityViewUsers                 APITokenCapability = "viewUsers"
	APITokenCapabilityCreateTeam                APITokenCapability = "createTeam"
	APITokenCapabilityManageTeam                APITokenCapability = "manageTeam"
	APITokenCapabilityDeleteTeam                APITokenCapability = "deleteTeam"
	APITokenCapabilityViewConnections           APITokenCapability = "viewConnections"
	APITokenCapabilityManageConnections         APITokenCapability = "manageConnections"
	APITokenCapabilitySyncConnections           APITokenCapability = "syncConnections"
	APITokenCapabilityReportKubernetesUsage     APITokenCapability = "reportKubernetesUsage"
	APITokenCapabilityViewCosts                 APITokenCapability = "viewCosts"
	APITokenCapabilitySubmitCostEstimates       APITokenCapability = "submitCostEstimates"
	APITokenCapabilitySendAIUsage               APITokenCapability = "sendAiUsage"
	APITokenCapabilityViewBudgets               APITokenCapability = "viewBudgets"
	APITokenCapabilityCreateBudget              APITokenCapability = "createBudget"
	APITokenCapabilityUpdateBudget              APITokenCapability = "updateBudget"
	APITokenCapabilityDeleteBudget              APITokenCapability = "deleteBudget"
	APITokenCapabilityViewCostReports           APITokenCapability = "viewCostReports"
	APITokenCapabilityCreateCostReport          APITokenCapability = "createCostReport"
	APITokenCapabilityUpdateCostReport          APITokenCapability = "updateCostReport"
	APITokenCapabilityDeleteCostReport          APITokenCapability = "deleteCostReport"
	APITokenCapabilityViewDashboards            APITokenCapability = "viewDashboards"
	APITokenCapabilityCreateDashboard           APITokenCapability = "createDashboard"
	APITokenCapabilityUpdateDashboard           APITokenCapability = "updateDashboard"
	APITokenCapabilityDeleteDashboard           APITokenCapability = "deleteDashboard"
	APITokenCapabilityViewAnomalies             APITokenCapability = "viewAnomalies"
	APITokenCapabilityAcknowledgeAnomaly        APITokenCapability = "acknowledgeAnomaly"
	APITokenCapabilityAddWorkspaceConnection    APITokenCapability = "addWorkspaceConnection"
	APITokenCapabilityRemoveWorkspaceConnection APITokenCapability = "removeWorkspaceConnection"
	APITokenCapabilityCreateSavedFilter         APITokenCapability = "createSavedFilter"
	APITokenCapabilityUpdateSavedFilter         APITokenCapability = "updateSavedFilter"
	APITokenCapabilityDeleteSavedFilter         APITokenCapability = "deleteSavedFilter"
	APITokenCapabilityCreateFolder              APITokenCapability = "createFolder"
	APITokenCapabilityUpdateFolder              APITokenCapability = "updateFolder"
	APITokenCapabilityDeleteFolder              APITokenCapability = "deleteFolder"
	APITokenCapabilityCreateNotificationChannel APITokenCapability = "createNotificationChannel"
	APITokenCapabilityUpdateNotificationChannel APITokenCapability = "updateNotificationChannel"
	APITokenCapabilityDeleteNotificationChannel APITokenCapability = "deleteNotificationChannel"
	APITokenCapabilityManageCostAlerts          APITokenCapability = "manageCostAlerts"
	APITokenCapabilityViewReportSchedules       APITokenCapability = "viewReportSchedules"
	APITokenCapabilityManageReportSchedules     APITokenCapability = "manageReportSchedules"
	APITokenCapabilityViewTags                  APITokenCapability = "viewTags"
	APITokenCapabilityManageTags                APITokenCapability = "manageTags"
	APITokenCapabilityManageTagKeys             APITokenCapability = "manageTagKeys"
	APITokenCapabilityViewAuditLog              APITokenCapability = "viewAuditLog"
	APITokenCapabilityViewSavingsFindings       APITokenCapability = "viewSavingsFindings"
	APITokenCapabilityManageSavingsFindings     APITokenCapability = "manageSavingsFindings"
	APITokenCapabilityRespondToSavingsFinding   APITokenCapability = "respondToSavingsFinding"
	APITokenCapabilityViewCostAllocation        APITokenCapability = "viewCostAllocation"
	APITokenCapabilityManageCostAllocation      APITokenCapability = "manageCostAllocation"
	APITokenCapabilityManageBusinessMetrics     APITokenCapability = "manageBusinessMetrics"
)

// APITokenType is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type APITokenType string

// The values of [APITokenType].
const (
	APITokenTypeOrganization APITokenType = "organization"
	APITokenTypeWorkspace    APITokenType = "workspace"
	APITokenTypeCluster      APITokenType = "cluster"
)

// AWSMetricFilterOperator is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type AWSMetricFilterOperator string

// The values of [AWSMetricFilterOperator].
const (
	AWSMetricFilterOperatorEquals    AWSMetricFilterOperator = "="
	AWSMetricFilterOperatorNotEquals AWSMetricFilterOperator = "!="
)

// AWSMetricFunction is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type AWSMetricFunction string

// The values of [AWSMetricFunction].
const (
	AWSMetricFunctionSUM   AWSMetricFunction = "SUM"
	AWSMetricFunctionAVG   AWSMetricFunction = "AVG"
	AWSMetricFunctionMIN   AWSMetricFunction = "MIN"
	AWSMetricFunctionMAX   AWSMetricFunction = "MAX"
	AWSMetricFunctionCOUNT AWSMetricFunction = "COUNT"
)

// AWSMetricQueryType is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type AWSMetricQueryType string

// The values of [AWSMetricQueryType].
const (
	AWSMetricQueryTypeMetric   AWSMetricQueryType = "metric"
	AWSMetricQueryTypeInsights AWSMetricQueryType = "insights"
)

// AWSMetricStat is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type AWSMetricStat string

// The values of [AWSMetricStat].
const (
	AWSMetricStatSum         AWSMetricStat = "Sum"
	AWSMetricStatAverage     AWSMetricStat = "Average"
	AWSMetricStatMinimum     AWSMetricStat = "Minimum"
	AWSMetricStatMaximum     AWSMetricStat = "Maximum"
	AWSMetricStatSampleCount AWSMetricStat = "SampleCount"
)

// AmountsWithheldReason is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type AmountsWithheldReason string

// The values of [AmountsWithheldReason].
const (
	AmountsWithheldReasonMissingCapability AmountsWithheldReason = "missingCapability"
	AmountsWithheldReasonRestrictedTagKey  AmountsWithheldReason = "restrictedTagKey"
	AmountsWithheldReasonPartOfConnection  AmountsWithheldReason = "partOfConnection"
)

// AmplitudeMetricMeasure is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type AmplitudeMetricMeasure string

// The values of [AmplitudeMetricMeasure].
const (
	AmplitudeMetricMeasureActive  AmplitudeMetricMeasure = "active"
	AmplitudeMetricMeasureNew     AmplitudeMetricMeasure = "new"
	AmplitudeMetricMeasureUniques AmplitudeMetricMeasure = "uniques"
	AmplitudeMetricMeasureTotals  AmplitudeMetricMeasure = "totals"
)

// AmplitudeMetricQueryType is one of the values below. The list is open: a later API can answer a
// value this package does not name.
type AmplitudeMetricQueryType string

// The values of [AmplitudeMetricQueryType].
const (
	AmplitudeMetricQueryTypeUsers AmplitudeMetricQueryType = "users"
	AmplitudeMetricQueryTypeEvent AmplitudeMetricQueryType = "event"
)

// AnomalySeverity is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type AnomalySeverity string

// The values of [AnomalySeverity].
const (
	AnomalySeverityLow      AnomalySeverity = "low"
	AnomalySeverityMedium   AnomalySeverity = "medium"
	AnomalySeverityHigh     AnomalySeverity = "high"
	AnomalySeverityCritical AnomalySeverity = "critical"
)

// AnomalyStatus is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type AnomalyStatus string

// The values of [AnomalyStatus].
const (
	AnomalyStatusOpen         AnomalyStatus = "open"
	AnomalyStatusAcknowledged AnomalyStatus = "acknowledged"
	AnomalyStatusArchived     AnomalyStatus = "archived"
	AnomalyStatusIgnored      AnomalyStatus = "ignored"
)

// AnomalyStatusReason is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type AnomalyStatusReason string

// The values of [AnomalyStatusReason].
const (
	AnomalyStatusReasonExpired  AnomalyStatusReason = "expired"
	AnomalyStatusReasonRestated AnomalyStatusReason = "restated"
	AnomalyStatusReasonEnded    AnomalyStatusReason = "ended"
)

// AnomalyType is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type AnomalyType string

// The values of [AnomalyType].
const (
	AnomalyTypeSpike           AnomalyType = "spike"
	AnomalyTypeNewSpend        AnomalyType = "newSpend"
	AnomalyTypeLastingIncrease AnomalyType = "lastingIncrease"
)

// AuditLogActorType is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type AuditLogActorType string

// The values of [AuditLogActorType].
const (
	AuditLogActorTypeMember     AuditLogActorType = "member"
	AuditLogActorTypeAPIToken   AuditLogActorType = "apiToken"
	AuditLogActorTypePartner    AuditLogActorType = "partner"
	AuditLogActorTypeCostnative AuditLogActorType = "costnative"
	AuditLogActorTypeSystem     AuditLogActorType = "system"
	AuditLogActorTypeAnonymous  AuditLogActorType = "anonymous"
)

// AuditLogEventName is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type AuditLogEventName string

// The values of [AuditLogEventName].
const (
	AuditLogEventNameAgentRevoked                            AuditLogEventName = "agent.revoked"
	AuditLogEventNameAIUsageDeleted                          AuditLogEventName = "ai_usage.deleted"
	AuditLogEventNameAIUsageUserIDsChanged                   AuditLogEventName = "ai_usage.user_ids_changed"
	AuditLogEventNameAllocationRuleCreated                   AuditLogEventName = "allocation_rule.created"
	AuditLogEventNameAllocationRuleDeleted                   AuditLogEventName = "allocation_rule.deleted"
	AuditLogEventNameAllocationRuleUpdated                   AuditLogEventName = "allocation_rule.updated"
	AuditLogEventNameAnomalyUpdated                          AuditLogEventName = "anomaly.updated"
	AuditLogEventNameAPITokenCreated                         AuditLogEventName = "api_token.created"
	AuditLogEventNameAPITokenRevoked                         AuditLogEventName = "api_token.revoked"
	AuditLogEventNameAuthEmailChanged                        AuditLogEventName = "auth.email.changed"
	AuditLogEventNameAuthEmailUnsubscribed                   AuditLogEventName = "auth.email.unsubscribed"
	AuditLogEventNameAuthEmailVerified                       AuditLogEventName = "auth.email.verified"
	AuditLogEventNameAuthEmailCodeChallengeFailed            AuditLogEventName = "auth.email_code.challenge.failed"
	AuditLogEventNameAuthEmailCodeChallengeSucceeded         AuditLogEventName = "auth.email_code.challenge.succeeded"
	AuditLogEventNameAuthLoginFailed                         AuditLogEventName = "auth.login.failed"
	AuditLogEventNameAuthLoginLocked                         AuditLogEventName = "auth.login.locked"
	AuditLogEventNameAuthLoginSucceeded                      AuditLogEventName = "auth.login.succeeded"
	AuditLogEventNameAuthLogout                              AuditLogEventName = "auth.logout"
	AuditLogEventNameAuthMfaChallengeFailed                  AuditLogEventName = "auth.mfa.challenge.failed"
	AuditLogEventNameAuthMfaChallengeSucceeded               AuditLogEventName = "auth.mfa.challenge.succeeded"
	AuditLogEventNameAuthMfaDisabled                         AuditLogEventName = "auth.mfa.disabled"
	AuditLogEventNameAuthMfaEnabled                          AuditLogEventName = "auth.mfa.enabled"
	AuditLogEventNameAuthMfaEnrolmentFailed                  AuditLogEventName = "auth.mfa.enrolment.failed"
	AuditLogEventNameAuthMfaEnrolmentSucceeded               AuditLogEventName = "auth.mfa.enrolment.succeeded"
	AuditLogEventNameAuthMfaRecoveryCodeUsed                 AuditLogEventName = "auth.mfa.recovery_code_used"
	AuditLogEventNameAuthPasskeyLoginFailed                  AuditLogEventName = "auth.passkey.login.failed"
	AuditLogEventNameAuthPasskeyLoginSucceeded               AuditLogEventName = "auth.passkey.login.succeeded"
	AuditLogEventNameAuthPasskeyRegistered                   AuditLogEventName = "auth.passkey.registered"
	AuditLogEventNameAuthPasskeyRemoved                      AuditLogEventName = "auth.passkey.removed"
	AuditLogEventNameAuthPasskeyRenamed                      AuditLogEventName = "auth.passkey.renamed"
	AuditLogEventNameAuthPasswordChanged                     AuditLogEventName = "auth.password.changed"
	AuditLogEventNameAuthPasswordResetCompleted              AuditLogEventName = "auth.password_reset.completed"
	AuditLogEventNameAuthPasswordResetRequested              AuditLogEventName = "auth.password_reset.requested"
	AuditLogEventNameAuthReauthenticationFailed              AuditLogEventName = "auth.reauthentication.failed"
	AuditLogEventNameAuthReauthenticationSucceeded           AuditLogEventName = "auth.reauthentication.succeeded"
	AuditLogEventNameAuthRefreshReused                       AuditLogEventName = "auth.refresh.reused"
	AuditLogEventNameAuthRefreshRotated                      AuditLogEventName = "auth.refresh.rotated"
	AuditLogEventNameAuthSessionRevoked                      AuditLogEventName = "auth.session.revoked"
	AuditLogEventNameAuthSignup                              AuditLogEventName = "auth.signup"
	AuditLogEventNameAuthSocialAccountLinked                 AuditLogEventName = "auth.social.account_linked"
	AuditLogEventNameAuthSocialAccountUnlinked               AuditLogEventName = "auth.social.account_unlinked"
	AuditLogEventNameAuthSocialLoginFailed                   AuditLogEventName = "auth.social.login.failed"
	AuditLogEventNameAuthSocialLoginSucceeded                AuditLogEventName = "auth.social.login.succeeded"
	AuditLogEventNameAuthSocialStateReplayBlocked            AuditLogEventName = "auth.social.state_replay_blocked"
	AuditLogEventNameAuthSocialUserProvisioned               AuditLogEventName = "auth.social.user_provisioned"
	AuditLogEventNameAuthSSOBreakGlassChanged                AuditLogEventName = "auth.sso.break_glass_changed"
	AuditLogEventNameAuthSSOCertificatesChanged              AuditLogEventName = "auth.sso.certificates_changed"
	AuditLogEventNameAuthSSOClientSecretRotated              AuditLogEventName = "auth.sso.client_secret_rotated"
	AuditLogEventNameAuthSSOConfigured                       AuditLogEventName = "auth.sso.configured"
	AuditLogEventNameAuthSSODisabled                         AuditLogEventName = "auth.sso.disabled"
	AuditLogEventNameAuthSSODomainJoinChanged                AuditLogEventName = "auth.sso.domain_join_changed"
	AuditLogEventNameAuthSSODomainLapsed                     AuditLogEventName = "auth.sso.domain_lapsed"
	AuditLogEventNameAuthSSODomainProofFailing               AuditLogEventName = "auth.sso.domain_proof_failing"
	AuditLogEventNameAuthSSODomainVerified                   AuditLogEventName = "auth.sso.domain_verified"
	AuditLogEventNameAuthSSOEnabled                          AuditLogEventName = "auth.sso.enabled"
	AuditLogEventNameAuthSSOEnforcementChanged               AuditLogEventName = "auth.sso.enforcement_changed"
	AuditLogEventNameAuthSSOLoginFailed                      AuditLogEventName = "auth.sso.login.failed"
	AuditLogEventNameAuthSSOLoginSucceeded                   AuditLogEventName = "auth.sso.login.succeeded"
	AuditLogEventNameAuthSSOStateReplayBlocked               AuditLogEventName = "auth.sso.state_replay_blocked"
	AuditLogEventNameAuthSSOUserProvisioned                  AuditLogEventName = "auth.sso.user_provisioned"
	AuditLogEventNameBillingCheckoutStarted                  AuditLogEventName = "billing.checkout.started"
	AuditLogEventNameBillingCollectionPaused                 AuditLogEventName = "billing.collection.paused"
	AuditLogEventNameBillingCollectionResumed                AuditLogEventName = "billing.collection.resumed"
	AuditLogEventNameBillingInvoiceDownloaded                AuditLogEventName = "billing.invoice.downloaded"
	AuditLogEventNameBillingInvoiceIssued                    AuditLogEventName = "billing.invoice.issued"
	AuditLogEventNameBillingInvoicePaid                      AuditLogEventName = "billing.invoice.paid"
	AuditLogEventNameBillingInvoiceRefunded                  AuditLogEventName = "billing.invoice.refunded"
	AuditLogEventNameBillingInvoiceUncollectible             AuditLogEventName = "billing.invoice.uncollectible"
	AuditLogEventNameBillingInvoiceVoided                    AuditLogEventName = "billing.invoice.voided"
	AuditLogEventNameBillingPlanChangeScheduled              AuditLogEventName = "billing.plan.change_scheduled"
	AuditLogEventNameBillingPlanChangeWithdrawn              AuditLogEventName = "billing.plan.change_withdrawn"
	AuditLogEventNameBillingPlanChanged                      AuditLogEventName = "billing.plan.changed"
	AuditLogEventNameBillingPlanUpgradeWithdrawn             AuditLogEventName = "billing.plan.upgrade_withdrawn"
	AuditLogEventNameBillingPortalOpened                     AuditLogEventName = "billing.portal.opened"
	AuditLogEventNameBillingSubscriptionCancelScheduled      AuditLogEventName = "billing.subscription.cancel_scheduled"
	AuditLogEventNameBillingSubscriptionDuplicateCanceled    AuditLogEventName = "billing.subscription.duplicate_canceled"
	AuditLogEventNameBillingSubscriptionPastDue              AuditLogEventName = "billing.subscription.past_due"
	AuditLogEventNameBillingSubscriptionResyncRequested      AuditLogEventName = "billing.subscription.resync_requested"
	AuditLogEventNameBucketExportDestinationCreated          AuditLogEventName = "bucket_export_destination.created"
	AuditLogEventNameBucketExportDestinationDeleted          AuditLogEventName = "bucket_export_destination.deleted"
	AuditLogEventNameBucketExportDestinationUpdated          AuditLogEventName = "bucket_export_destination.updated"
	AuditLogEventNameBudgetCreated                           AuditLogEventName = "budget.created"
	AuditLogEventNameBudgetDeleted                           AuditLogEventName = "budget.deleted"
	AuditLogEventNameBudgetUpdated                           AuditLogEventName = "budget.updated"
	AuditLogEventNameBusinessMetricCreated                   AuditLogEventName = "business_metric.created"
	AuditLogEventNameBusinessMetricDeleted                   AuditLogEventName = "business_metric.deleted"
	AuditLogEventNameBusinessMetricSourceRemoved             AuditLogEventName = "business_metric.source_removed"
	AuditLogEventNameBusinessMetricSourceSet                 AuditLogEventName = "business_metric.source_set"
	AuditLogEventNameBusinessMetricUpdated                   AuditLogEventName = "business_metric.updated"
	AuditLogEventNameBusinessMetricValuesDeleted             AuditLogEventName = "business_metric.values_deleted"
	AuditLogEventNameBusinessMetricValuesImported            AuditLogEventName = "business_metric.values_imported"
	AuditLogEventNameCalculationCreated                      AuditLogEventName = "calculation.created"
	AuditLogEventNameCalculationDeleted                      AuditLogEventName = "calculation.deleted"
	AuditLogEventNameCalculationUpdated                      AuditLogEventName = "calculation.updated"
	AuditLogEventNameCarbonDataExported                      AuditLogEventName = "carbon_data.exported"
	AuditLogEventNameCommitmentCoverageExported              AuditLogEventName = "commitment_coverage.exported"
	AuditLogEventNameCommitmentsExported                     AuditLogEventName = "commitments.exported"
	AuditLogEventNameConnectedAppConnected                   AuditLogEventName = "connected_app.connected"
	AuditLogEventNameConnectedAppDenied                      AuditLogEventName = "connected_app.denied"
	AuditLogEventNameConnectedAppRevoked                     AuditLogEventName = "connected_app.revoked"
	AuditLogEventNameConnectionAIMemberErased                AuditLogEventName = "connection.ai_member_erased"
	AuditLogEventNameConnectionCreated                       AuditLogEventName = "connection.created"
	AuditLogEventNameConnectionDeleted                       AuditLogEventName = "connection.deleted"
	AuditLogEventNameConnectionQuarantineRetryTriggered      AuditLogEventName = "connection.quarantine_retry_triggered"
	AuditLogEventNameConnectionReconciliationTriggered       AuditLogEventName = "connection.reconciliation_triggered"
	AuditLogEventNameConnectionReplayTriggered               AuditLogEventName = "connection.replay_triggered"
	AuditLogEventNameConnectionSyncTriggered                 AuditLogEventName = "connection.sync_triggered"
	AuditLogEventNameConnectionUpdated                       AuditLogEventName = "connection.updated"
	AuditLogEventNameContractAccepted                        AuditLogEventName = "contract.accepted"
	AuditLogEventNameContractBusinessCorrected               AuditLogEventName = "contract.business_corrected"
	AuditLogEventNameContractBusinessDeclared                AuditLogEventName = "contract.business_declared"
	AuditLogEventNameCostAdjustmentCreated                   AuditLogEventName = "cost_adjustment.created"
	AuditLogEventNameCostAdjustmentDeleted                   AuditLogEventName = "cost_adjustment.deleted"
	AuditLogEventNameCostAdjustmentUpdated                   AuditLogEventName = "cost_adjustment.updated"
	AuditLogEventNameCostAlertCreated                        AuditLogEventName = "cost_alert.created"
	AuditLogEventNameCostAlertDeleted                        AuditLogEventName = "cost_alert.deleted"
	AuditLogEventNameCostAlertFiringMarkedExpected           AuditLogEventName = "cost_alert.firing_marked_expected"
	AuditLogEventNameCostAlertUpdated                        AuditLogEventName = "cost_alert.updated"
	AuditLogEventNameCostDataExported                        AuditLogEventName = "cost_data.exported"
	AuditLogEventNameCostReportCreated                       AuditLogEventName = "cost_report.created"
	AuditLogEventNameCostReportDeleted                       AuditLogEventName = "cost_report.deleted"
	AuditLogEventNameCostReportUpdated                       AuditLogEventName = "cost_report.updated"
	AuditLogEventNameCreditGrantCreated                      AuditLogEventName = "credit_grant.created"
	AuditLogEventNameCreditGrantDeleted                      AuditLogEventName = "credit_grant.deleted"
	AuditLogEventNameCreditGrantUpdated                      AuditLogEventName = "credit_grant.updated"
	AuditLogEventNameCustomCostUploadDeleted                 AuditLogEventName = "custom_cost_upload.deleted"
	AuditLogEventNameDashboardCreated                        AuditLogEventName = "dashboard.created"
	AuditLogEventNameDashboardDeleted                        AuditLogEventName = "dashboard.deleted"
	AuditLogEventNameDashboardUpdated                        AuditLogEventName = "dashboard.updated"
	AuditLogEventNameDashboardWidgetCreated                  AuditLogEventName = "dashboard_widget.created"
	AuditLogEventNameDashboardWidgetDeleted                  AuditLogEventName = "dashboard_widget.deleted"
	AuditLogEventNameDashboardWidgetUpdated                  AuditLogEventName = "dashboard_widget.updated"
	AuditLogEventNameDataProcessingAgreementRecorded         AuditLogEventName = "data_processing_agreement.recorded"
	AuditLogEventNameDataProcessingAgreementSuperseded       AuditLogEventName = "data_processing_agreement.superseded"
	AuditLogEventNameErasureReplayed                         AuditLogEventName = "erasure.replayed"
	AuditLogEventNameExchangeRatePolicySet                   AuditLogEventName = "exchange_rate_policy.set"
	AuditLogEventNameExplanationInstructionsCreated          AuditLogEventName = "explanation_instructions.created"
	AuditLogEventNameExplanationInstructionsDeleted          AuditLogEventName = "explanation_instructions.deleted"
	AuditLogEventNameExplanationInstructionsUpdated          AuditLogEventName = "explanation_instructions.updated"
	AuditLogEventNameExplanationMemoryCleared                AuditLogEventName = "explanation_memory.cleared"
	AuditLogEventNameFeatureFlagChanged                      AuditLogEventName = "feature_flag.changed"
	AuditLogEventNameFeatureFlagDeleted                      AuditLogEventName = "feature_flag.deleted"
	AuditLogEventNameFeatureFlagOverrideChanged              AuditLogEventName = "feature_flag.override_changed"
	AuditLogEventNameFolderCreated                           AuditLogEventName = "folder.created"
	AuditLogEventNameFolderDeleted                           AuditLogEventName = "folder.deleted"
	AuditLogEventNameFolderUpdated                           AuditLogEventName = "folder.updated"
	AuditLogEventNameInvoiceAddressCreated                   AuditLogEventName = "invoice_address.created"
	AuditLogEventNameInvoiceAddressInvoiceImported           AuditLogEventName = "invoice_address.invoice_imported"
	AuditLogEventNameInvoiceAddressRotated                   AuditLogEventName = "invoice_address.rotated"
	AuditLogEventNameInvoiceAddressSendersUpdated            AuditLogEventName = "invoice_address.senders_updated"
	AuditLogEventNameIssueCreated                            AuditLogEventName = "issue.created"
	AuditLogEventNameKubernetesEfficiencyExported            AuditLogEventName = "kubernetes_efficiency.exported"
	AuditLogEventNameLookupTableCreated                      AuditLogEventName = "lookup_table.created"
	AuditLogEventNameLookupTableDeleted                      AuditLogEventName = "lookup_table.deleted"
	AuditLogEventNameLookupTableUpdated                      AuditLogEventName = "lookup_table.updated"
	AuditLogEventNameNoteCreated                             AuditLogEventName = "note.created"
	AuditLogEventNameNoteDeleted                             AuditLogEventName = "note.deleted"
	AuditLogEventNameNoteReopened                            AuditLogEventName = "note.reopened"
	AuditLogEventNameNoteResolved                            AuditLogEventName = "note.resolved"
	AuditLogEventNameNoteUpdated                             AuditLogEventName = "note.updated"
	AuditLogEventNameNotificationChannelCreated              AuditLogEventName = "notification_channel.created"
	AuditLogEventNameNotificationChannelDeleted              AuditLogEventName = "notification_channel.deleted"
	AuditLogEventNameNotificationChannelSavingsFindingSent   AuditLogEventName = "notification_channel.savings_finding_sent"
	AuditLogEventNameNotificationChannelSigningSecretRotated AuditLogEventName = "notification_channel.signing_secret_rotated"
	AuditLogEventNameNotificationChannelUpdated              AuditLogEventName = "notification_channel.updated"
	AuditLogEventNameObjectAccessChanged                     AuditLogEventName = "object_access.changed"
	AuditLogEventNameOrganizationAgentWritePolicyChanged     AuditLogEventName = "organization.agent_write_policy_changed"
	AuditLogEventNameOrganizationAnomalyDetectionPaused      AuditLogEventName = "organization.anomaly_detection_paused"
	AuditLogEventNameOrganizationAnomalyDetectionResumed     AuditLogEventName = "organization.anomaly_detection_resumed"
	AuditLogEventNameOrganizationAssistantChanged            AuditLogEventName = "organization.assistant_changed"
	AuditLogEventNameOrganizationCreated                     AuditLogEventName = "organization.created"
	AuditLogEventNameOrganizationExported                    AuditLogEventName = "organization.exported"
	AuditLogEventNameOrganizationManagementEnded             AuditLogEventName = "organization.management_ended"
	AuditLogEventNameOrganizationMfaPolicyChanged            AuditLogEventName = "organization.mfa_policy_changed"
	AuditLogEventNameOrganizationNamedEngineerAssigned       AuditLogEventName = "organization.named_engineer_assigned"
	AuditLogEventNameOrganizationNamedEngineerCleared        AuditLogEventName = "organization.named_engineer_cleared"
	AuditLogEventNameOrganizationOperatorTagsChanged         AuditLogEventName = "organization.operator_tags_changed"
	AuditLogEventNameOrganizationUpdated                     AuditLogEventName = "organization.updated"
	AuditLogEventNameOrganizationWorkspacesRestricted        AuditLogEventName = "organization.workspaces_restricted"
	AuditLogEventNamePartnerManagedOrganizationAccessChanged AuditLogEventName = "partner.managed_organization_access_changed"
	AuditLogEventNamePartnerManagedOrganizationCreated       AuditLogEventName = "partner.managed_organization_created"
	AuditLogEventNamePartnerManagedOrganizationEntered       AuditLogEventName = "partner.managed_organization_entered"
	AuditLogEventNamePartnerManagementEnded                  AuditLogEventName = "partner.management_ended"
	AuditLogEventNamePlanCollectionPauseChanged              AuditLogEventName = "plan.collection_pause_changed"
	AuditLogEventNamePlanFeatureGrantChanged                 AuditLogEventName = "plan.feature_grant_changed"
	AuditLogEventNamePlanLimitOverrideChanged                AuditLogEventName = "plan.limit_override_changed"
	AuditLogEventNameProviderInvoiceDeleted                  AuditLogEventName = "provider_invoice.deleted"
	AuditLogEventNameProviderInvoiceExported                 AuditLogEventName = "provider_invoice.exported"
	AuditLogEventNameProviderInvoiceImported                 AuditLogEventName = "provider_invoice.imported"
	AuditLogEventNameRecurringCostCreated                    AuditLogEventName = "recurring_cost.created"
	AuditLogEventNameRecurringCostDeleted                    AuditLogEventName = "recurring_cost.deleted"
	AuditLogEventNameRecurringCostRevised                    AuditLogEventName = "recurring_cost.revised"
	AuditLogEventNameRecurringCostUpdated                    AuditLogEventName = "recurring_cost.updated"
	AuditLogEventNameReportScheduleActivated                 AuditLogEventName = "report_schedule.activated"
	AuditLogEventNameReportScheduleCreated                   AuditLogEventName = "report_schedule.created"
	AuditLogEventNameReportScheduleDeactivated               AuditLogEventName = "report_schedule.deactivated"
	AuditLogEventNameReportScheduleDeleted                   AuditLogEventName = "report_schedule.deleted"
	AuditLogEventNameReportScheduleUpdated                   AuditLogEventName = "report_schedule.updated"
	AuditLogEventNameSavedFilterCreated                      AuditLogEventName = "saved_filter.created"
	AuditLogEventNameSavedFilterDeleted                      AuditLogEventName = "saved_filter.deleted"
	AuditLogEventNameSavedFilterUpdated                      AuditLogEventName = "saved_filter.updated"
	AuditLogEventNameSavingsDeclineRuleCreated               AuditLogEventName = "savings_decline_rule.created"
	AuditLogEventNameSavingsDeclineRuleDeleted               AuditLogEventName = "savings_decline_rule.deleted"
	AuditLogEventNameSavingsFindingCreated                   AuditLogEventName = "savings_finding.created"
	AuditLogEventNameSavingsFindingCurated                   AuditLogEventName = "savings_finding.curated"
	AuditLogEventNameSavingsFindingDeleted                   AuditLogEventName = "savings_finding.deleted"
	AuditLogEventNameSavingsFindingUpdated                   AuditLogEventName = "savings_finding.updated"
	AuditLogEventNameSavingsFindingsExported                 AuditLogEventName = "savings_findings.exported"
	AuditLogEventNameSavingsVerificationRecorded             AuditLogEventName = "savings_verification.recorded"
	AuditLogEventNameSavingsViewCreated                      AuditLogEventName = "savings_view.created"
	AuditLogEventNameSavingsViewDeleted                      AuditLogEventName = "savings_view.deleted"
	AuditLogEventNameSavingsViewUpdated                      AuditLogEventName = "savings_view.updated"
	AuditLogEventNameScimGroupLinked                         AuditLogEventName = "scim.group_linked"
	AuditLogEventNameScimGroupMemberAdded                    AuditLogEventName = "scim.group_member_added"
	AuditLogEventNameScimGroupMemberRemoved                  AuditLogEventName = "scim.group_member_removed"
	AuditLogEventNameScimGroupUnlinked                       AuditLogEventName = "scim.group_unlinked"
	AuditLogEventNameScimUserCreated                         AuditLogEventName = "scim.user_created"
	AuditLogEventNameScimUserReactivated                     AuditLogEventName = "scim.user_reactivated"
	AuditLogEventNameScimUserRemoved                         AuditLogEventName = "scim.user_removed"
	AuditLogEventNameScimUserSuspended                       AuditLogEventName = "scim.user_suspended"
	AuditLogEventNameScimUserUpdated                         AuditLogEventName = "scim.user_updated"
	AuditLogEventNameSegmentCreated                          AuditLogEventName = "segment.created"
	AuditLogEventNameSegmentDeleted                          AuditLogEventName = "segment.deleted"
	AuditLogEventNameSegmentUpdated                          AuditLogEventName = "segment.updated"
	AuditLogEventNameShareLinkCreated                        AuditLogEventName = "share_link.created"
	AuditLogEventNameShareLinkRevoked                        AuditLogEventName = "share_link.revoked"
	AuditLogEventNameSlackAppDisabled                        AuditLogEventName = "slack_app.disabled"
	AuditLogEventNameSlackAppInstallRefused                  AuditLogEventName = "slack_app.install_refused"
	AuditLogEventNameSlackUserLinkRefused                    AuditLogEventName = "slack_user.link_refused"
	AuditLogEventNameSlackUserLinked                         AuditLogEventName = "slack_user.linked"
	AuditLogEventNameSlackUserUnlinked                       AuditLogEventName = "slack_user.unlinked"
	AuditLogEventNameSupportAccessEntered                    AuditLogEventName = "support_access.entered"
	AuditLogEventNameSupportRequestCreated                   AuditLogEventName = "support_request.created"
	AuditLogEventNameSupportRequestMessageAdded              AuditLogEventName = "support_request.message_added"
	AuditLogEventNameSupportRequestResolved                  AuditLogEventName = "support_request.resolved"
	AuditLogEventNameSupportSessionEnded                     AuditLogEventName = "support_session.ended"
	AuditLogEventNameSupportSessionOpened                    AuditLogEventName = "support_session.opened"
	AuditLogEventNameTagKeyDeleted                           AuditLogEventName = "tag_key.deleted"
	AuditLogEventNameTagKeyUpdated                           AuditLogEventName = "tag_key.updated"
	AuditLogEventNameTagKeysExported                         AuditLogEventName = "tag_keys.exported"
	AuditLogEventNameTagPolicyUpdated                        AuditLogEventName = "tag_policy.updated"
	AuditLogEventNameTeamCreated                             AuditLogEventName = "team.created"
	AuditLogEventNameTeamDeleted                             AuditLogEventName = "team.deleted"
	AuditLogEventNameTeamMemberAdded                         AuditLogEventName = "team.member_added"
	AuditLogEventNameTeamMemberRemoved                       AuditLogEventName = "team.member_removed"
	AuditLogEventNameTeamMemberRoleChanged                   AuditLogEventName = "team.member_role_changed"
	AuditLogEventNameTeamUpdated                             AuditLogEventName = "team.updated"
	AuditLogEventNameTeamWorkspaceAccessChanged              AuditLogEventName = "team.workspace_access_changed"
	AuditLogEventNameUnitRateDeleted                         AuditLogEventName = "unit_rate.deleted"
	AuditLogEventNameUnitRateSet                             AuditLogEventName = "unit_rate.set"
	AuditLogEventNameUserActivated                           AuditLogEventName = "user.activated"
	AuditLogEventNameUserCreated                             AuditLogEventName = "user.created"
	AuditLogEventNameUserDeleted                             AuditLogEventName = "user.deleted"
	AuditLogEventNameUserDisabled                            AuditLogEventName = "user.disabled"
	AuditLogEventNameUserEmailChangeRequested                AuditLogEventName = "user.email_change_requested"
	AuditLogEventNameUserEmailChanged                        AuditLogEventName = "user.email_changed"
	AuditLogEventNameUserEnabled                             AuditLogEventName = "user.enabled"
	AuditLogEventNameUserInviteResent                        AuditLogEventName = "user.invite_resent"
	AuditLogEventNameUserInviteRevoked                       AuditLogEventName = "user.invite_revoked"
	AuditLogEventNameUserInvited                             AuditLogEventName = "user.invited"
	AuditLogEventNameUserJoinedByDomain                      AuditLogEventName = "user.joined_by_domain"
	AuditLogEventNameUserLeft                                AuditLogEventName = "user.left"
	AuditLogEventNameUserOperatorTagsChanged                 AuditLogEventName = "user.operator_tags_changed"
	AuditLogEventNameUserProfileUpdated                      AuditLogEventName = "user.profile_updated"
	AuditLogEventNameUserRemoved                             AuditLogEventName = "user.removed"
	AuditLogEventNameUserRoleChanged                         AuditLogEventName = "user.role_changed"
	AuditLogEventNameUserSuspended                           AuditLogEventName = "user.suspended"
	AuditLogEventNameVirtualTagCreated                       AuditLogEventName = "virtual_tag.created"
	AuditLogEventNameVirtualTagDeleted                       AuditLogEventName = "virtual_tag.deleted"
	AuditLogEventNameVirtualTagUpdated                       AuditLogEventName = "virtual_tag.updated"
	AuditLogEventNameWorkspaceAssistantTermsChanged          AuditLogEventName = "workspace.assistant_terms_changed"
	AuditLogEventNameWorkspaceConnectionAdded                AuditLogEventName = "workspace.connection_added"
	AuditLogEventNameWorkspaceConnectionRemoved              AuditLogEventName = "workspace.connection_removed"
	AuditLogEventNameWorkspaceConnectionUpdated              AuditLogEventName = "workspace.connection_updated"
	AuditLogEventNameWorkspaceCreated                        AuditLogEventName = "workspace.created"
	AuditLogEventNameWorkspaceDeleted                        AuditLogEventName = "workspace.deleted"
	AuditLogEventNameWorkspaceUpdated                        AuditLogEventName = "workspace.updated"
)

// AuditLogObjectType is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type AuditLogObjectType string

// The values of [AuditLogObjectType].
const (
	AuditLogObjectTypeCostReport              AuditLogObjectType = "costReport"
	AuditLogObjectTypeDashboard               AuditLogObjectType = "dashboard"
	AuditLogObjectTypeDashboardWidget         AuditLogObjectType = "dashboardWidget"
	AuditLogObjectTypeBudget                  AuditLogObjectType = "budget"
	AuditLogObjectTypeCostAlert               AuditLogObjectType = "costAlert"
	AuditLogObjectTypeSegment                 AuditLogObjectType = "segment"
	AuditLogObjectTypeAllocationRule          AuditLogObjectType = "allocationRule"
	AuditLogObjectTypeLookupTable             AuditLogObjectType = "lookupTable"
	AuditLogObjectTypeVirtualTag              AuditLogObjectType = "virtualTag"
	AuditLogObjectTypeSavedFilter             AuditLogObjectType = "savedFilter"
	AuditLogObjectTypeFolder                  AuditLogObjectType = "folder"
	AuditLogObjectTypeBusinessMetric          AuditLogObjectType = "businessMetric"
	AuditLogObjectTypeCalculation             AuditLogObjectType = "calculation"
	AuditLogObjectTypeTagKey                  AuditLogObjectType = "tagKey"
	AuditLogObjectTypeTagPolicy               AuditLogObjectType = "tagPolicy"
	AuditLogObjectTypeNotificationChannel     AuditLogObjectType = "notificationChannel"
	AuditLogObjectTypeIssue                   AuditLogObjectType = "issue"
	AuditLogObjectTypeReportSchedule          AuditLogObjectType = "reportSchedule"
	AuditLogObjectTypeSavingsFinding          AuditLogObjectType = "savingsFinding"
	AuditLogObjectTypeSavingsView             AuditLogObjectType = "savingsView"
	AuditLogObjectTypeAnomaly                 AuditLogObjectType = "anomaly"
	AuditLogObjectTypeNote                    AuditLogObjectType = "note"
	AuditLogObjectTypeConnection              AuditLogObjectType = "connection"
	AuditLogObjectTypeCreditGrant             AuditLogObjectType = "creditGrant"
	AuditLogObjectTypeUnitRate                AuditLogObjectType = "unitRate"
	AuditLogObjectTypeRecurringCost           AuditLogObjectType = "recurringCost"
	AuditLogObjectTypeCostAdjustment          AuditLogObjectType = "costAdjustment"
	AuditLogObjectTypeInvoiceAddress          AuditLogObjectType = "invoiceAddress"
	AuditLogObjectTypeForwardedInvoiceMail    AuditLogObjectType = "forwardedInvoiceMail"
	AuditLogObjectTypeCustomCostUpload        AuditLogObjectType = "customCostUpload"
	AuditLogObjectTypeBucketExportDestination AuditLogObjectType = "bucketExportDestination"
	AuditLogObjectTypeAPIToken                AuditLogObjectType = "apiToken"
	AuditLogObjectTypeShareLink               AuditLogObjectType = "shareLink"
	AuditLogObjectTypeTeam                    AuditLogObjectType = "team"
	AuditLogObjectTypeUser                    AuditLogObjectType = "user"
	AuditLogObjectTypeWorkspace               AuditLogObjectType = "workspace"
	AuditLogObjectTypeOrganization            AuditLogObjectType = "organization"
	AuditLogObjectTypeSupportRequest          AuditLogObjectType = "supportRequest"
	AuditLogObjectTypeSavingsDeclineRule      AuditLogObjectType = "savingsDeclineRule"
)

// BigQueryJobSort is one of the values below.
type BigQueryJobSort string

// The values of [BigQueryJobSort].
const (
	BigQueryJobSortCost             BigQueryJobSort = "cost"
	BigQueryJobSortComputeIntensity BigQueryJobSort = "computeIntensity"
)

// BigQueryLiveJobOutcome is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type BigQueryLiveJobOutcome string

// The values of [BigQueryLiveJobOutcome].
const (
	BigQueryLiveJobOutcomeRead        BigQueryLiveJobOutcome = "read"
	BigQueryLiveJobOutcomeOff         BigQueryLiveJobOutcome = "off"
	BigQueryLiveJobOutcomeRefused     BigQueryLiveJobOutcome = "refused"
	BigQueryLiveJobOutcomeNotFound    BigQueryLiveJobOutcome = "notFound"
	BigQueryLiveJobOutcomeUnavailable BigQueryLiveJobOutcome = "unavailable"
)

// BigQueryProjectOutcome is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type BigQueryProjectOutcome string

// The values of [BigQueryProjectOutcome].
const (
	BigQueryProjectOutcomeCollected     BigQueryProjectOutcome = "collected"
	BigQueryProjectOutcomeNotConfigured BigQueryProjectOutcome = "notConfigured"
	BigQueryProjectOutcomeRefused       BigQueryProjectOutcome = "refused"
)

// BillingInterval is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type BillingInterval string

// The values of [BillingInterval].
const (
	BillingIntervalMonth BillingInterval = "month"
	BillingIntervalYear  BillingInterval = "year"
)

// BudgetAlertBasis is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type BudgetAlertBasis string

// The values of [BudgetAlertBasis].
const (
	BudgetAlertBasisActual   BudgetAlertBasis = "actual"
	BudgetAlertBasisForecast BudgetAlertBasis = "forecast"
)

// BudgetGridRowType is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type BudgetGridRowType string

// The values of [BudgetGridRowType].
const (
	BudgetGridRowTypeTotal          BudgetGridRowType = "total"
	BudgetGridRowTypeLine           BudgetGridRowType = "line"
	BudgetGridRowTypeEverythingElse BudgetGridRowType = "everythingElse"
)

// BudgetIntervalUnit is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type BudgetIntervalUnit string

// The values of [BudgetIntervalUnit].
const (
	BudgetIntervalUnitDay   BudgetIntervalUnit = "day"
	BudgetIntervalUnitWeek  BudgetIntervalUnit = "week"
	BudgetIntervalUnitMonth BudgetIntervalUnit = "month"
	BudgetIntervalUnitYear  BudgetIntervalUnit = "year"
)

// BudgetMeasure is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type BudgetMeasure string

// The values of [BudgetMeasure].
const (
	BudgetMeasureCost  BudgetMeasure = "cost"
	BudgetMeasureUsage BudgetMeasure = "usage"
)

// BudgetStatus is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type BudgetStatus string

// The values of [BudgetStatus].
const (
	BudgetStatusOnTrack    BudgetStatus = "onTrack"
	BudgetStatusAtRisk     BudgetStatus = "atRisk"
	BudgetStatusOver       BudgetStatus = "over"
	BudgetStatusNotStarted BudgetStatus = "notStarted"
	BudgetStatusUnknown    BudgetStatus = "unknown"
	BudgetStatusEnded      BudgetStatus = "ended"
)

// BusinessMetricSourceErrorCode is one of the values below. The list is open: a later API can answer a
// value this package does not name.
type BusinessMetricSourceErrorCode string

// The values of [BusinessMetricSourceErrorCode].
const (
	BusinessMetricSourceErrorCodeConnectionRefused BusinessMetricSourceErrorCode = "connection_refused"
	BusinessMetricSourceErrorCodeScopeMissing      BusinessMetricSourceErrorCode = "scope_missing"
	BusinessMetricSourceErrorCodeQueryRefused      BusinessMetricSourceErrorCode = "query_refused"
	BusinessMetricSourceErrorCodeAnswerUnreadable  BusinessMetricSourceErrorCode = "answer_unreadable"
	BusinessMetricSourceErrorCodeLabelNotAColumn   BusinessMetricSourceErrorCode = "label_not_a_column"
	BusinessMetricSourceErrorCodeValueRefused      BusinessMetricSourceErrorCode = "value_refused"
	BusinessMetricSourceErrorCodeTooManyValues     BusinessMetricSourceErrorCode = "too_many_values"
	BusinessMetricSourceErrorCodeValueCap          BusinessMetricSourceErrorCode = "value_cap"
	BusinessMetricSourceErrorCodeThrottled         BusinessMetricSourceErrorCode = "throttled"
	BusinessMetricSourceErrorCodeUnavailable       BusinessMetricSourceErrorCode = "unavailable"
	BusinessMetricSourceErrorCodeSourceMissing     BusinessMetricSourceErrorCode = "source_missing"
	BusinessMetricSourceErrorCodeQueryUnreadable   BusinessMetricSourceErrorCode = "query_unreadable"
	BusinessMetricSourceErrorCodeReadFailed        BusinessMetricSourceErrorCode = "read_failed"
)

// BusinessMetricSourceStatus is one of the values below. The list is open: a later API can answer a
// value this package does not name.
type BusinessMetricSourceStatus string

// The values of [BusinessMetricSourceStatus].
const (
	BusinessMetricSourceStatusPending BusinessMetricSourceStatus = "pending"
	BusinessMetricSourceStatusCurrent BusinessMetricSourceStatus = "current"
	BusinessMetricSourceStatusFailed  BusinessMetricSourceStatus = "failed"
)

// BusinessMetricSourceType is one of the values below. The list is open: a later API can answer a
// value this package does not name.
type BusinessMetricSourceType string

// The values of [BusinessMetricSourceType].
const (
	BusinessMetricSourceTypeConnection BusinessMetricSourceType = "connection"
	BusinessMetricSourceTypeAIUsage    BusinessMetricSourceType = "aiUsage"
)

// CSVDateFormat is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type CSVDateFormat string

// The values of [CSVDateFormat].
const (
	CSVDateFormatYearMonthDayDashes  CSVDateFormat = "yyyy-MM-dd"
	CSVDateFormatDayMonthYearDots    CSVDateFormat = "dd.MM.yyyy"
	CSVDateFormatDayMonthYearSlashes CSVDateFormat = "dd/MM/yyyy"
	CSVDateFormatMonthDayYearSlashes CSVDateFormat = "MM/dd/yyyy"
	CSVDateFormatYearMonthDaySlashes CSVDateFormat = "yyyy/MM/dd"
	CSVDateFormatYearMonthDay        CSVDateFormat = "yyyyMMdd"
	CSVDateFormatIso8601             CSVDateFormat = "iso8601"
)

// CSVEncoding is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type CSVEncoding string

// The values of [CSVEncoding].
const (
	CSVEncodingUtf8        CSVEncoding = "utf-8"
	CSVEncodingWindows1252 CSVEncoding = "windows-1252"
)

// CalculationDisplay is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type CalculationDisplay string

// The values of [CalculationDisplay].
const (
	CalculationDisplayNumber  CalculationDisplay = "number"
	CalculationDisplayPercent CalculationDisplay = "percent"
)

// ChangeDirection is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type ChangeDirection string

// The values of [ChangeDirection].
const (
	ChangeDirectionBoth      ChangeDirection = "both"
	ChangeDirectionIncreases ChangeDirection = "increases"
	ChangeDirectionDecreases ChangeDirection = "decreases"
)

// ChangeEventType is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type ChangeEventType string

// The values of [ChangeEventType].
const (
	ChangeEventTypeDeployment        ChangeEventType = "deployment"
	ChangeEventTypePullRequestMerged ChangeEventType = "pullRequestMerged"
	ChangeEventTypeCommitmentStarted ChangeEventType = "commitmentStarted"
	ChangeEventTypeCommitmentEnded   ChangeEventType = "commitmentEnded"
)

// ChangeLayout is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type ChangeLayout string

// The values of [ChangeLayout].
const (
	ChangeLayoutTree  ChangeLayout = "tree"
	ChangeLayoutTable ChangeLayout = "table"
)

// ChartAxis is one of the values below. The list is open: a later API can answer a value this package
// does not name.
type ChartAxis string

// The values of [ChartAxis].
const (
	ChartAxisDate  ChartAxis = "date"
	ChartAxisGroup ChartAxis = "group"
)

// ChartPalette is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type ChartPalette string

// The values of [ChartPalette].
const (
	ChartPaletteDefault    ChartPalette = "default"
	ChartPaletteMuted      ChartPalette = "muted"
	ChartPaletteVivid      ChartPalette = "vivid"
	ChartPaletteMonochrome ChartPalette = "monochrome"
)

// ChartType is one of the values below. The list is open: a later API can answer a value this package
// does not name.
type ChartType string

// The values of [ChartType].
const (
	ChartTypeLine       ChartType = "line"
	ChartTypeBar        ChartType = "bar"
	ChartTypeStackedBar ChartType = "stackedBar"
	ChartTypeArea       ChartType = "area"
	ChartTypePie        ChartType = "pie"
	ChartTypeTable      ChartType = "table"
	ChartTypeWaterfall  ChartType = "waterfall"
)

// ChartValues is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type ChartValues string

// The values of [ChartValues].
const (
	ChartValuesAmount         ChartValues = "amount"
	ChartValuesPercentOfTotal ChartValues = "percentOfTotal"
)

// CollectionPauseReason is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type CollectionPauseReason string

// The values of [CollectionPauseReason].
const (
	CollectionPauseReasonCostnative            CollectionPauseReason = "costnative"
	CollectionPauseReasonUnpaid                CollectionPauseReason = "unpaid"
	CollectionPauseReasonTrackedSpendAbovePlan CollectionPauseReason = "trackedSpendAbovePlan"
)

// CommitmentDiscountPlacement is one of the values below. The list is open: a later API can answer a
// value this package does not name.
type CommitmentDiscountPlacement string

// The values of [CommitmentDiscountPlacement].
const (
	CommitmentDiscountPlacementAsApplied CommitmentDiscountPlacement = "asApplied"
	CommitmentDiscountPlacementSpread    CommitmentDiscountPlacement = "spread"
)

// CommitmentExpiryStatus is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type CommitmentExpiryStatus string

// The values of [CommitmentExpiryStatus].
const (
	CommitmentExpiryStatusActive   CommitmentExpiryStatus = "active"
	CommitmentExpiryStatusExpiring CommitmentExpiryStatus = "expiring"
	CommitmentExpiryStatusExpired  CommitmentExpiryStatus = "expired"
	CommitmentExpiryStatusUnknown  CommitmentExpiryStatus = "unknown"
)

// CommitmentGrouping is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type CommitmentGrouping string

// The values of [CommitmentGrouping].
const (
	CommitmentGroupingProvider       CommitmentGrouping = "provider"
	CommitmentGroupingSubAccount     CommitmentGrouping = "subAccount"
	CommitmentGroupingServiceName    CommitmentGrouping = "serviceName"
	CommitmentGroupingRegion         CommitmentGrouping = "region"
	CommitmentGroupingCommitmentType CommitmentGrouping = "commitmentType"
	CommitmentGroupingCommitmentID   CommitmentGrouping = "commitmentId"
)

// CommitmentPaymentOption is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type CommitmentPaymentOption string

// The values of [CommitmentPaymentOption].
const (
	CommitmentPaymentOptionAllUpfront     CommitmentPaymentOption = "allUpfront"
	CommitmentPaymentOptionPartialUpfront CommitmentPaymentOption = "partialUpfront"
	CommitmentPaymentOptionNoUpfront      CommitmentPaymentOption = "noUpfront"
)

// CommitmentType is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type CommitmentType string

// The values of [CommitmentType].
const (
	CommitmentTypeReservation           CommitmentType = "reservation"
	CommitmentTypeSavingsPlan           CommitmentType = "savingsPlan"
	CommitmentTypeCommittedUseDiscount  CommitmentType = "committedUseDiscount"
	CommitmentTypeConsumptionCommitment CommitmentType = "consumptionCommitment"
)

// ComparisonMode is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type ComparisonMode string

// The values of [ComparisonMode].
const (
	ComparisonModeNone               ComparisonMode = "none"
	ComparisonModePreviousPeriod     ComparisonMode = "previousPeriod"
	ComparisonModeSamePeriodLastYear ComparisonMode = "samePeriodLastYear"
	ComparisonModeCustom             ComparisonMode = "custom"
)

// ConnectionAuthenticationMethod is one of the values below. The list is open: a later API can answer
// a value this package does not name.
type ConnectionAuthenticationMethod string

// The values of [ConnectionAuthenticationMethod].
const (
	ConnectionAuthenticationMethodProviderDefault ConnectionAuthenticationMethod = "providerDefault"
	ConnectionAuthenticationMethodFederated       ConnectionAuthenticationMethod = "federated"
)

// ConnectionCredentialStatus is one of the values below. The list is open: a later API can answer a
// value this package does not name.
type ConnectionCredentialStatus string

// The values of [ConnectionCredentialStatus].
const (
	ConnectionCredentialStatusUnchecked ConnectionCredentialStatus = "unchecked"
	ConnectionCredentialStatusWorking   ConnectionCredentialStatus = "working"
	ConnectionCredentialStatusDegraded  ConnectionCredentialStatus = "degraded"
	ConnectionCredentialStatusFailed    ConnectionCredentialStatus = "failed"
)

// ConnectionStatus is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type ConnectionStatus string

// The values of [ConnectionStatus].
const (
	ConnectionStatusPending    ConnectionStatus = "pending"
	ConnectionStatusConnecting ConnectionStatus = "connecting"
	ConnectionStatusActive     ConnectionStatus = "active"
	ConnectionStatusSyncing    ConnectionStatus = "syncing"
	ConnectionStatusError      ConnectionStatus = "error"
	ConnectionStatusDisabled   ConnectionStatus = "disabled"
)

// ConnectionSyncStatus is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type ConnectionSyncStatus string

// The values of [ConnectionSyncStatus].
const (
	ConnectionSyncStatusPending            ConnectionSyncStatus = "pending"
	ConnectionSyncStatusCompleted          ConnectionSyncStatus = "completed"
	ConnectionSyncStatusPartiallyCompleted ConnectionSyncStatus = "partiallyCompleted"
	ConnectionSyncStatusFailed             ConnectionSyncStatus = "failed"
)

// CostAlertComparisonMode is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type CostAlertComparisonMode string

// The values of [CostAlertComparisonMode].
const (
	CostAlertComparisonModeNone             CostAlertComparisonMode = "none"
	CostAlertComparisonModeShiftDays        CostAlertComparisonMode = "shiftDays"
	CostAlertComparisonModePreviousPeriod   CostAlertComparisonMode = "previousPeriod"
	CostAlertComparisonModeFilter           CostAlertComparisonMode = "filter"
	CostAlertComparisonModeSameDayLastMonth CostAlertComparisonMode = "sameDayLastMonth"
)

// CostAlertFiringStatus is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type CostAlertFiringStatus string

// The values of [CostAlertFiringStatus].
const (
	CostAlertFiringStatusOpen         CostAlertFiringStatus = "open"
	CostAlertFiringStatusAcknowledged CostAlertFiringStatus = "acknowledged"
	CostAlertFiringStatusResolved     CostAlertFiringStatus = "resolved"
)

// CostAlertMeasure is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type CostAlertMeasure string

// The values of [CostAlertMeasure].
const (
	CostAlertMeasureCost               CostAlertMeasure = "cost"
	CostAlertMeasureUnitCost           CostAlertMeasure = "unitCost"
	CostAlertMeasureGrossMargin        CostAlertMeasure = "grossMargin"
	CostAlertMeasureCommitmentCoverage CostAlertMeasure = "commitmentCoverage"
	CostAlertMeasureUsage              CostAlertMeasure = "usage"
)

// CostAlertMessageBlockType is one of the values below. The list is open: a later API can answer a
// value this package does not name.
type CostAlertMessageBlockType string

// The values of [CostAlertMessageBlockType].
const (
	CostAlertMessageBlockTypeTopGroups CostAlertMessageBlockType = "topGroups"
	CostAlertMessageBlockTypeChanges   CostAlertMessageBlockType = "changes"
)

// CostAlertNotEvaluatedReason is one of the values below. The list is open: a later API can answer a
// value this package does not name.
type CostAlertNotEvaluatedReason string

// The values of [CostAlertNotEvaluatedReason].
const (
	CostAlertNotEvaluatedReasonTooManyRows            CostAlertNotEvaluatedReason = "tooManyRows"
	CostAlertNotEvaluatedReasonScopeUnresolved        CostAlertNotEvaluatedReason = "scopeUnresolved"
	CostAlertNotEvaluatedReasonFilterTooLarge         CostAlertNotEvaluatedReason = "filterTooLarge"
	CostAlertNotEvaluatedReasonMetricHasNoValue       CostAlertNotEvaluatedReason = "metricHasNoValue"
	CostAlertNotEvaluatedReasonMetricDeleted          CostAlertNotEvaluatedReason = "metricDeleted"
	CostAlertNotEvaluatedReasonCurrencyNotConvertible CostAlertNotEvaluatedReason = "currencyNotConvertible"
	CostAlertNotEvaluatedReasonNoEligibleCost         CostAlertNotEvaluatedReason = "noEligibleCost"
	CostAlertNotEvaluatedReasonHistoryTooShort        CostAlertNotEvaluatedReason = "historyTooShort"
	CostAlertNotEvaluatedReasonNewValuesNotRead       CostAlertNotEvaluatedReason = "newValuesNotRead"
	CostAlertNotEvaluatedReasonNoUsageInUnit          CostAlertNotEvaluatedReason = "noUsageInUnit"
)

// CostAlertSeverity is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type CostAlertSeverity string

// The values of [CostAlertSeverity].
const (
	CostAlertSeverityInfo     CostAlertSeverity = "info"
	CostAlertSeverityWarning  CostAlertSeverity = "warning"
	CostAlertSeverityCritical CostAlertSeverity = "critical"
)

// CostAlertStatus is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type CostAlertStatus string

// The values of [CostAlertStatus].
const (
	CostAlertStatusArmed    CostAlertStatus = "armed"
	CostAlertStatusPaused   CostAlertStatus = "paused"
	CostAlertStatusFiring   CostAlertStatus = "firing"
	CostAlertStatusWithheld CostAlertStatus = "withheld"
)

// CostAlertToDate is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type CostAlertToDate string

// The values of [CostAlertToDate].
const (
	CostAlertToDateWeek    CostAlertToDate = "week"
	CostAlertToDateMonth   CostAlertToDate = "month"
	CostAlertToDateQuarter CostAlertToDate = "quarter"
)

// CostAlertType is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type CostAlertType string

// The values of [CostAlertType].
const (
	CostAlertTypeCost        CostAlertType = "cost"
	CostAlertTypeTagCoverage CostAlertType = "tagCoverage"
	CostAlertTypeAnomaly     CostAlertType = "anomaly"
)

// CostBasis is one of the values below. The list is open: a later API can answer a value this package
// does not name.
type CostBasis string

// The values of [CostBasis].
const (
	CostBasisBilled     CostBasis = "billed"
	CostBasisEffective  CostBasis = "effective"
	CostBasisList       CostBasis = "list"
	CostBasisContracted CostBasis = "contracted"
)

// CostChangeDimension is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type CostChangeDimension string

// The values of [CostChangeDimension].
const (
	CostChangeDimensionServiceName  CostChangeDimension = "serviceName"
	CostChangeDimensionResourceName CostChangeDimension = "resourceName"
	CostChangeDimensionSubAccount   CostChangeDimension = "subAccount"
	CostChangeDimensionSegment      CostChangeDimension = "segment"
)

// CostChangePart is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type CostChangePart string

// The values of [CostChangePart].
const (
	CostChangePartUsage         CostChangePart = "usage"
	CostChangePartRate          CostChangePart = "rate"
	CostChangePartRateWithUsage CostChangePart = "rateWithUsage"
	CostChangePartMove          CostChangePart = "move"
	CostChangePartNew           CostChangePart = "new"
)

// CostChangeType is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type CostChangeType string

// The values of [CostChangeType].
const (
	CostChangeTypeAdded     CostChangeType = "added"
	CostChangeTypeRemoved   CostChangeType = "removed"
	CostChangeTypeIncreased CostChangeType = "increased"
	CostChangeTypeDecreased CostChangeType = "decreased"
	CostChangeTypeUnchanged CostChangeType = "unchanged"
)

// CostEstimateChange is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type CostEstimateChange string

// The values of [CostEstimateChange].
const (
	CostEstimateChangeCreate  CostEstimateChange = "create"
	CostEstimateChangeUpdate  CostEstimateChange = "update"
	CostEstimateChangeReplace CostEstimateChange = "replace"
	CostEstimateChangeDelete  CostEstimateChange = "delete"
)

// CostEstimateOutcome is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type CostEstimateOutcome string

// The values of [CostEstimateOutcome].
const (
	CostEstimateOutcomeReconciled               CostEstimateOutcome = "reconciled"
	CostEstimateOutcomeUnmatchedResources       CostEstimateOutcome = "unmatchedResources"
	CostEstimateOutcomeMixedCurrencies          CostEstimateOutcome = "mixedCurrencies"
	CostEstimateOutcomeMissingExchangeRate      CostEstimateOutcome = "missingExchangeRate"
	CostEstimateOutcomeInsufficientCoverage     CostEstimateOutcome = "insufficientCoverage"
	CostEstimateOutcomeAccountsStoppedReporting CostEstimateOutcome = "accountsStoppedReporting"
	CostEstimateOutcomeDataNeverCovered         CostEstimateOutcome = "dataNeverCovered"
)

// CostEstimateResourceMatch is one of the values below. The list is open: a later API can answer a
// value this package does not name.
type CostEstimateResourceMatch string

// The values of [CostEstimateResourceMatch].
const (
	CostEstimateResourceMatchMatched   CostEstimateResourceMatch = "matched"
	CostEstimateResourceMatchUnmatched CostEstimateResourceMatch = "unmatched"
	CostEstimateResourceMatchNoCost    CostEstimateResourceMatch = "noCost"
)

// CostEstimateStatus is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type CostEstimateStatus string

// The values of [CostEstimateStatus].
const (
	CostEstimateStatusProposed     CostEstimateStatus = "proposed"
	CostEstimateStatusApplied      CostEstimateStatus = "applied"
	CostEstimateStatusReconciled   CostEstimateStatus = "reconciled"
	CostEstimateStatusInconclusive CostEstimateStatus = "inconclusive"
	CostEstimateStatusExpired      CostEstimateStatus = "expired"
)

// CostForecastMethod is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type CostForecastMethod string

// The values of [CostForecastMethod].
const (
	CostForecastMethodSeasonalBaseline CostForecastMethod = "seasonalBaseline"
)

// CostGroupDimension is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type CostGroupDimension string

// The values of [CostGroupDimension].
const (
	CostGroupDimensionProvider           CostGroupDimension = "provider"
	CostGroupDimensionProviderName       CostGroupDimension = "providerName"
	CostGroupDimensionSubAccount         CostGroupDimension = "subAccount"
	CostGroupDimensionServiceName        CostGroupDimension = "serviceName"
	CostGroupDimensionRegion             CostGroupDimension = "region"
	CostGroupDimensionResourceName       CostGroupDimension = "resourceName"
	CostGroupDimensionChargeCategory     CostGroupDimension = "chargeCategory"
	CostGroupDimensionTag                CostGroupDimension = "tag"
	CostGroupDimensionVirtualTag         CostGroupDimension = "virtualTag"
	CostGroupDimensionSegment            CostGroupDimension = "segment"
	CostGroupDimensionCluster            CostGroupDimension = "cluster"
	CostGroupDimensionNamespace          CostGroupDimension = "namespace"
	CostGroupDimensionBillingAccount     CostGroupDimension = "billingAccount"
	CostGroupDimensionServiceCategory    CostGroupDimension = "serviceCategory"
	CostGroupDimensionServiceSubcategory CostGroupDimension = "serviceSubcategory"
	CostGroupDimensionUsageUnit          CostGroupDimension = "usageUnit"
	CostGroupDimensionChargeClass        CostGroupDimension = "chargeClass"
	CostGroupDimensionTagged             CostGroupDimension = "tagged"
	CostGroupDimensionResourceID         CostGroupDimension = "resourceId"
	CostGroupDimensionCommitmentStatus   CostGroupDimension = "commitmentStatus"
	CostGroupDimensionCommitmentType     CostGroupDimension = "commitmentType"
	CostGroupDimensionPricingCategory    CostGroupDimension = "pricingCategory"
	CostGroupDimensionSKU                CostGroupDimension = "sku"
	CostGroupDimensionCommitmentID       CostGroupDimension = "commitmentId"
	CostGroupDimensionOperation          CostGroupDimension = "operation"
	CostGroupDimensionChargeDescription  CostGroupDimension = "chargeDescription"
	CostGroupDimensionResourceType       CostGroupDimension = "resourceType"
	CostGroupDimensionProductFamily      CostGroupDimension = "productFamily"
	CostGroupDimensionSKUID              CostGroupDimension = "skuId"
	CostGroupDimensionInvoiceID          CostGroupDimension = "invoiceId"
	CostGroupDimensionInvoiceIssuer      CostGroupDimension = "invoiceIssuer"
	CostGroupDimensionBillingPeriod      CostGroupDimension = "billingPeriod"
	CostGroupDimensionResourceGroup      CostGroupDimension = "resourceGroup"
	CostGroupDimensionAvailabilityZone   CostGroupDimension = "availabilityZone"
	CostGroupDimensionChargeFrequency    CostGroupDimension = "chargeFrequency"
	CostGroupDimensionMarketplace        CostGroupDimension = "marketplace"
	CostGroupDimensionRegionCountry      CostGroupDimension = "regionCountry"
	CostGroupDimensionWorkload           CostGroupDimension = "workload"
	CostGroupDimensionNodePool           CostGroupDimension = "nodePool"
	CostGroupDimensionMachineType        CostGroupDimension = "machineType"
	CostGroupDimensionMachineFamily      CostGroupDimension = "machineFamily"
	CostGroupDimensionLookupColumn       CostGroupDimension = "lookupColumn"
	CostGroupDimensionPurchaseOption     CostGroupDimension = "purchaseOption"
	CostGroupDimensionConnection         CostGroupDimension = "connection"
)

// CostMeasure is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type CostMeasure string

// The values of [CostMeasure].
const (
	CostMeasureCost            CostMeasure = "cost"
	CostMeasureUsage           CostMeasure = "usage"
	CostMeasureCount           CostMeasure = "count"
	CostMeasureNormalizedUsage CostMeasure = "normalizedUsage"
)

// CostRunRateMethod is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type CostRunRateMethod string

// The values of [CostRunRateMethod].
const (
	CostRunRateMethodSustainedDailyMean CostRunRateMethod = "sustainedDailyMean"
)

// CustomCostErrorCode is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type CustomCostErrorCode string

// The values of [CustomCostErrorCode].
const (
	CustomCostErrorCodeInvalidValue                           CustomCostErrorCode = "invalid_value"
	CustomCostErrorCodeConflictingLines                       CustomCostErrorCode = "conflicting_lines"
	CustomCostErrorCodeCustomCostUploadMissingRequiredColumns CustomCostErrorCode = "custom_cost_upload_missing_required_columns"
	CustomCostErrorCodeCustomCostUploadMissingMappedColumns   CustomCostErrorCode = "custom_cost_upload_missing_mapped_columns"
)

// CustomCostUploadFormat is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type CustomCostUploadFormat string

// The values of [CustomCostUploadFormat].
const (
	CustomCostUploadFormatFocusCSV         CustomCostUploadFormat = "focusCsv"
	CustomCostUploadFormatEInvoice         CustomCostUploadFormat = "eInvoice"
	CustomCostUploadFormatHetznerStatement CustomCostUploadFormat = "hetznerStatement"
	CustomCostUploadFormatMappedCSV        CustomCostUploadFormat = "mappedCsv"
)

// CustomCostUploadStatus is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type CustomCostUploadStatus string

// The values of [CustomCostUploadStatus].
const (
	CustomCostUploadStatusPending            CustomCostUploadStatus = "pending"
	CustomCostUploadStatusRunning            CustomCostUploadStatus = "running"
	CustomCostUploadStatusCompleted          CustomCostUploadStatus = "completed"
	CustomCostUploadStatusPartiallyCompleted CustomCostUploadStatus = "partiallyCompleted"
	CustomCostUploadStatusFailed             CustomCostUploadStatus = "failed"
)

// DatadogMetricQueryType is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type DatadogMetricQueryType string

// The values of [DatadogMetricQueryType].
const (
	DatadogMetricQueryTypeMetrics     DatadogMetricQueryType = "metrics"
	DatadogMetricQueryTypeCiPipelines DatadogMetricQueryType = "ciPipelines"
)

// DateRange is one of the values below. The list is open: a later API can answer a value this package
// does not name.
type DateRange string

// The values of [DateRange].
const (
	DateRangeThisMonth            DateRange = "thisMonth"
	DateRangeLastMonth            DateRange = "lastMonth"
	DateRangeLast7Days            DateRange = "last7Days"
	DateRangeLast30Days           DateRange = "last30Days"
	DateRangeLast90Days           DateRange = "last90Days"
	DateRangeYearToDate           DateRange = "yearToDate"
	DateRangeCustom               DateRange = "custom"
	DateRangeThisQuarter          DateRange = "thisQuarter"
	DateRangeLastQuarter          DateRange = "lastQuarter"
	DateRangeThisYear             DateRange = "thisYear"
	DateRangeLastYear             DateRange = "lastYear"
	DateRangeLast3Days            DateRange = "last3Days"
	DateRangeLast14Days           DateRange = "last14Days"
	DateRangeLast3Months          DateRange = "last3Months"
	DateRangeLast6Months          DateRange = "last6Months"
	DateRangeLast12Months         DateRange = "last12Months"
	DateRangeLast24Months         DateRange = "last24Months"
	DateRangeLast36Months         DateRange = "last36Months"
	DateRangeLast3CompleteMonths  DateRange = "last3CompleteMonths"
	DateRangeLast6CompleteMonths  DateRange = "last6CompleteMonths"
	DateRangeLast12CompleteMonths DateRange = "last12CompleteMonths"
	DateRangeLast24CompleteMonths DateRange = "last24CompleteMonths"
	DateRangeLast36CompleteMonths DateRange = "last36CompleteMonths"
	DateRangeThroughMonthEnd      DateRange = "throughMonthEnd"
	DateRangeThroughNextMonth     DateRange = "throughNextMonth"
	DateRangeThroughNext3Months   DateRange = "throughNext3Months"
	DateRangeThroughNext6Months   DateRange = "throughNext6Months"
	DateRangeThisWeek             DateRange = "thisWeek"
	DateRangeLastWeek             DateRange = "lastWeek"
	DateRangeLast4Weeks           DateRange = "last4Weeks"
	DateRangeLast12Weeks          DateRange = "last12Weeks"
	DateRangeLast4CompleteWeeks   DateRange = "last4CompleteWeeks"
	DateRangeLast12CompleteWeeks  DateRange = "last12CompleteWeeks"
	DateRangeThroughQuarterEnd    DateRange = "throughQuarterEnd"
	DateRangeThroughYearEnd       DateRange = "throughYearEnd"
)

// DayOfWeek is one of the values below. The list is open: a later API can answer a value this package
// does not name.
type DayOfWeek string

// The values of [DayOfWeek].
const (
	DayOfWeekSunday    DayOfWeek = "sunday"
	DayOfWeekMonday    DayOfWeek = "monday"
	DayOfWeekTuesday   DayOfWeek = "tuesday"
	DayOfWeekWednesday DayOfWeek = "wednesday"
	DayOfWeekThursday  DayOfWeek = "thursday"
	DayOfWeekFriday    DayOfWeek = "friday"
	DayOfWeekSaturday  DayOfWeek = "saturday"
)

// DeliveryCadence is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type DeliveryCadence string

// The values of [DeliveryCadence].
const (
	DeliveryCadenceHourly         DeliveryCadence = "hourly"
	DeliveryCadenceDaily          DeliveryCadence = "daily"
	DeliveryCadenceMonthToDate    DeliveryCadence = "monthToDate"
	DeliveryCadenceMonthlyInvoice DeliveryCadence = "monthlyInvoice"
	DeliveryCadenceOnUpload       DeliveryCadence = "onUpload"
)

// DeliveryPeriod is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type DeliveryPeriod string

// The values of [DeliveryPeriod].
const (
	DeliveryPeriodDay   DeliveryPeriod = "day"
	DeliveryPeriodMonth DeliveryPeriod = "month"
)

// EInvoiceType is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type EInvoiceType string

// The values of [EInvoiceType].
const (
	EInvoiceTypeInvoice          EInvoiceType = "invoice"
	EInvoiceTypeCreditNote       EInvoiceType = "creditNote"
	EInvoiceTypeCorrectedInvoice EInvoiceType = "correctedInvoice"
)

// EventType is one of the values below. The list is open: a later API can answer a value this package
// does not name.
type EventType string

// The values of [EventType].
const (
	EventTypeBudgetAlert           EventType = "budget_alert"
	EventTypeCostAlert             EventType = "cost_alert"
	EventTypeCostAlertNotEvaluated EventType = "cost_alert_not_evaluated"
	EventTypeCostAlertRecovered    EventType = "cost_alert_recovered"
	EventTypeAnomaly               EventType = "anomaly"
	EventTypeAnomalyStatus         EventType = "anomaly_status"
	EventTypeConnectionStale       EventType = "connection_stale"
	EventTypeConnectionImported    EventType = "connection_imported"
	EventTypeConnectionHealth      EventType = "connection_health"
	EventTypeCommitmentExpiry      EventType = "commitment_expiry"
	EventTypeCreditRunway          EventType = "credit_runway"
	EventTypeSavingsFindingStatus  EventType = "savings_finding_status"
	EventTypeTrackedSpendAbovePlan EventType = "tracked_spend_above_plan"
	EventTypeSubscriptionStatus    EventType = "subscription_status"
)

// ExchangeRateMethod is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type ExchangeRateMethod string

// The values of [ExchangeRateMethod].
const (
	ExchangeRateMethodMonthEndRate    ExchangeRateMethod = "monthEndRate"
	ExchangeRateMethodMonthlyAverage  ExchangeRateMethod = "monthlyAverage"
	ExchangeRateMethodTransactionDate ExchangeRateMethod = "transactionDate"
)

// GCPMetricAligner is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type GCPMetricAligner string

// The values of [GCPMetricAligner].
const (
	GCPMetricAlignerDelta GCPMetricAligner = "delta"
	GCPMetricAlignerSum   GCPMetricAligner = "sum"
	GCPMetricAlignerMean  GCPMetricAligner = "mean"
	GCPMetricAlignerMin   GCPMetricAligner = "min"
	GCPMetricAlignerMax   GCPMetricAligner = "max"
	GCPMetricAlignerCount GCPMetricAligner = "count"
)

// GCPMetricQueryType is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type GCPMetricQueryType string

// The values of [GCPMetricQueryType].
const (
	GCPMetricQueryTypeTimeSeries GCPMetricQueryType = "timeSeries"
	GCPMetricQueryTypePromql     GCPMetricQueryType = "promql"
)

// GCPMetricReducer is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type GCPMetricReducer string

// The values of [GCPMetricReducer].
const (
	GCPMetricReducerSum   GCPMetricReducer = "sum"
	GCPMetricReducerMean  GCPMetricReducer = "mean"
	GCPMetricReducerMin   GCPMetricReducer = "min"
	GCPMetricReducerMax   GCPMetricReducer = "max"
	GCPMetricReducerCount GCPMetricReducer = "count"
)

// Granularity is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type Granularity string

// The values of [Granularity].
const (
	GranularityDay        Granularity = "day"
	GranularityWeek       Granularity = "week"
	GranularityMonth      Granularity = "month"
	GranularityQuarter    Granularity = "quarter"
	GranularityCumulative Granularity = "cumulative"
	GranularityHour       Granularity = "hour"
)

// IdleCapacitySpread is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type IdleCapacitySpread string

// The values of [IdleCapacitySpread].
const (
	IdleCapacitySpreadOff       IdleCapacitySpread = "off"
	IdleCapacitySpreadByCluster IdleCapacitySpread = "byCluster"
	IdleCapacitySpreadByNode    IdleCapacitySpread = "byNode"
)

// InvitationEmailStatus is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type InvitationEmailStatus string

// The values of [InvitationEmailStatus].
const (
	InvitationEmailStatusSent   InvitationEmailStatus = "sent"
	InvitationEmailStatusFailed InvitationEmailStatus = "failed"
)

// InvitationRole is one of the values below.
type InvitationRole string

// The values of [InvitationRole].
const (
	InvitationRoleViewer           InvitationRole = "viewer"
	InvitationRoleEditor           InvitationRole = "editor"
	InvitationRoleIntegrationOwner InvitationRole = "integrationOwner"
)

// KPIFigure is one of the values below. The list is open: a later API can answer a value this package
// does not name.
type KPIFigure string

// The values of [KPIFigure].
const (
	KPIFigureTotal       KPIFigure = "total"
	KPIFigureAverage     KPIFigure = "average"
	KPIFigureFormula     KPIFigure = "formula"
	KPIFigureUnitCost    KPIFigure = "unitCost"
	KPIFigureCalculation KPIFigure = "calculation"
	KPIFigureForecast    KPIFigure = "forecast"
)

// LangfuseMetricFeature is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type LangfuseMetricFeature string

// The values of [LangfuseMetricFeature].
const (
	LangfuseMetricFeatureTraceName  LangfuseMetricFeature = "traceName"
	LangfuseMetricFeaturePromptName LangfuseMetricFeature = "promptName"
	LangfuseMetricFeatureTag        LangfuseMetricFeature = "tag"
)

// LangfuseMetricMeasure is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type LangfuseMetricMeasure string

// The values of [LangfuseMetricMeasure].
const (
	LangfuseMetricMeasureTokens LangfuseMetricMeasure = "tokens"
	LangfuseMetricMeasureCost   LangfuseMetricMeasure = "cost"
)

// LookupTableKeyField is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type LookupTableKeyField string

// The values of [LookupTableKeyField].
const (
	LookupTableKeyFieldSubAccount      LookupTableKeyField = "subAccount"
	LookupTableKeyFieldBillingAccount  LookupTableKeyField = "billingAccount"
	LookupTableKeyFieldServiceName     LookupTableKeyField = "serviceName"
	LookupTableKeyFieldServiceCategory LookupTableKeyField = "serviceCategory"
	LookupTableKeyFieldRegion          LookupTableKeyField = "region"
	LookupTableKeyFieldResourceGroup   LookupTableKeyField = "resourceGroup"
	LookupTableKeyFieldCluster         LookupTableKeyField = "cluster"
	LookupTableKeyFieldNamespace       LookupTableKeyField = "namespace"
	LookupTableKeyFieldTag             LookupTableKeyField = "tag"
)

// LookupTableValueSource is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type LookupTableValueSource string

// The values of [LookupTableValueSource].
const (
	LookupTableValueSourceDefault LookupTableValueSource = "default"
	LookupTableValueSourceEntry   LookupTableValueSource = "entry"
	LookupTableValueSourcePattern LookupTableValueSource = "pattern"
	LookupTableValueSourceTag     LookupTableValueSource = "tag"
)

// MessageLanguage is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type MessageLanguage string

// The values of [MessageLanguage].
const (
	MessageLanguageEn MessageLanguage = "en"
	MessageLanguageDe MessageLanguage = "de"
)

// MetricGapFill is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type MetricGapFill string

// The values of [MetricGapFill].
const (
	MetricGapFillNone         MetricGapFill = "none"
	MetricGapFillZero         MetricGapFill = "zero"
	MetricGapFillCarryForward MetricGapFill = "carryForward"
)

// MetricGranularity is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type MetricGranularity string

// The values of [MetricGranularity].
const (
	MetricGranularityDay  MetricGranularity = "day"
	MetricGranularityHour MetricGranularity = "hour"
)

// MetricRollUp is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type MetricRollUp string

// The values of [MetricRollUp].
const (
	MetricRollUpSum     MetricRollUp = "sum"
	MetricRollUpAverage MetricRollUp = "average"
	MetricRollUpMaximum MetricRollUp = "maximum"
	MetricRollUpMinimum MetricRollUp = "minimum"
	MetricRollUpLast    MetricRollUp = "last"
)

// MetricSourceAggregation is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type MetricSourceAggregation string

// The values of [MetricSourceAggregation].
const (
	MetricSourceAggregationSum     MetricSourceAggregation = "sum"
	MetricSourceAggregationAverage MetricSourceAggregation = "average"
	MetricSourceAggregationMinimum MetricSourceAggregation = "minimum"
	MetricSourceAggregationMaximum MetricSourceAggregation = "maximum"
	MetricSourceAggregationCount   MetricSourceAggregation = "count"
)

// MetronomeMetricGroupBy is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type MetronomeMetricGroupBy string

// The values of [MetronomeMetricGroupBy].
const (
	MetronomeMetricGroupByCustomer MetronomeMetricGroupBy = "customer"
)

// MetronomeMetricQueryType is one of the values below. The list is open: a later API can answer a
// value this package does not name.
type MetronomeMetricQueryType string

// The values of [MetronomeMetricQueryType].
const (
	MetronomeMetricQueryTypeRevenue MetronomeMetricQueryType = "revenue"
	MetronomeMetricQueryTypeUsage   MetronomeMetricQueryType = "usage"
)

// NotCollectingReason is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type NotCollectingReason string

// The values of [NotCollectingReason].
const (
	NotCollectingReasonConnectionLimit              NotCollectingReason = "connectionLimit"
	NotCollectingReasonAutomaticSyncOffInWorkspaces NotCollectingReason = "automaticSyncOffInWorkspaces"
)

// NoteCategory is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type NoteCategory string

// The values of [NoteCategory].
const (
	NoteCategoryBusiness  NoteCategory = "business"
	NoteCategoryTechnical NoteCategory = "technical"
	NoteCategoryProvider  NoteCategory = "provider"
)

// NoteSource is one of the values below. The list is open: a later API can answer a value this package
// does not name.
type NoteSource string

// The values of [NoteSource].
const (
	NoteSourceManual      NoteSource = "manual"
	NoteSourceBudgetAlert NoteSource = "budgetAlert"
	NoteSourceCostAlert   NoteSource = "costAlert"
)

// NotificationChannelType is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type NotificationChannelType string

// The values of [NotificationChannelType].
const (
	NotificationChannelTypeEmail   NotificationChannelType = "email"
	NotificationChannelTypeSlack   NotificationChannelType = "slack"
	NotificationChannelTypeTeams   NotificationChannelType = "teams"
	NotificationChannelTypeWebhook NotificationChannelType = "webhook"
)

// NotificationDeliveryStatus is one of the values below. The list is open: a later API can answer a
// value this package does not name.
type NotificationDeliveryStatus string

// The values of [NotificationDeliveryStatus].
const (
	NotificationDeliveryStatusPending   NotificationDeliveryStatus = "pending"
	NotificationDeliveryStatusRunning   NotificationDeliveryStatus = "running"
	NotificationDeliveryStatusCompleted NotificationDeliveryStatus = "completed"
	NotificationDeliveryStatusFailed    NotificationDeliveryStatus = "failed"
	NotificationDeliveryStatusSkipped   NotificationDeliveryStatus = "skipped"
)

// ObjectAccessLevel is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type ObjectAccessLevel string

// The values of [ObjectAccessLevel].
const (
	ObjectAccessLevelCanView   ObjectAccessLevel = "canView"
	ObjectAccessLevelCanEdit   ObjectAccessLevel = "canEdit"
	ObjectAccessLevelCanManage ObjectAccessLevel = "canManage"
)

// ObjectGrantPrincipalType is one of the values below. The list is open: a later API can answer a
// value this package does not name.
type ObjectGrantPrincipalType string

// The values of [ObjectGrantPrincipalType].
const (
	ObjectGrantPrincipalTypeUser         ObjectGrantPrincipalType = "user"
	ObjectGrantPrincipalTypeTeam         ObjectGrantPrincipalType = "team"
	ObjectGrantPrincipalTypeOrganization ObjectGrantPrincipalType = "organization"
)

// OnDemandScope is one of the values below.
type OnDemandScope string

// The values of [OnDemandScope].
const (
	OnDemandScopeEligible OnDemandScope = "eligible"
	OnDemandScopeAll      OnDemandScope = "all"
)

// OrganizationRole is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type OrganizationRole string

// The values of [OrganizationRole].
const (
	OrganizationRoleViewer           OrganizationRole = "viewer"
	OrganizationRoleEditor           OrganizationRole = "editor"
	OrganizationRoleIntegrationOwner OrganizationRole = "integrationOwner"
	OrganizationRoleOwner            OrganizationRole = "owner"
)

// PlanCode is one of the values below. The list is open: a later API can answer a value this package
// does not name.
type PlanCode string

// The values of [PlanCode].
const (
	PlanCodeFree     PlanCode = "free"
	PlanCodePro      PlanCode = "pro"
	PlanCodeBusiness PlanCode = "business"
	PlanCodeScale    PlanCode = "scale"
	PlanCodeCustom   PlanCode = "custom"
)

// PlanFeature is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type PlanFeature string

// The values of [PlanFeature].
const (
	PlanFeatureEmailChannel            PlanFeature = "emailChannel"
	PlanFeatureSlackChannel            PlanFeature = "slackChannel"
	PlanFeatureTeamsChannel            PlanFeature = "teamsChannel"
	PlanFeatureWebhookChannel          PlanFeature = "webhookChannel"
	PlanFeatureShareLinks              PlanFeature = "shareLinks"
	PlanFeatureAuditExport             PlanFeature = "auditExport"
	PlanFeatureBucketExport            PlanFeature = "bucketExport"
	PlanFeatureAPITokens               PlanFeature = "apiTokens"
	PlanFeatureIssueTrackers           PlanFeature = "issueTrackers"
	PlanFeatureChangeInvestigation     PlanFeature = "changeInvestigation"
	PlanFeatureCuratedSavings          PlanFeature = "curatedSavings"
	PlanFeatureExchangeRatePolicy      PlanFeature = "exchangeRatePolicy"
	PlanFeatureInvoiceReconciliation   PlanFeature = "invoiceReconciliation"
	PlanFeatureSavingsVerification     PlanFeature = "savingsVerification"
	PlanFeatureDataProcessingAgreement PlanFeature = "dataProcessingAgreement"
	PlanFeatureSSO                     PlanFeature = "sso"
)

// PlanLimit is one of the values below. The list is open: a later API can answer a value this package
// does not name.
type PlanLimit string

// The values of [PlanLimit].
const (
	PlanLimitSpendCeiling       PlanLimit = "spendCeiling"
	PlanLimitHistoryDays        PlanLimit = "historyDays"
	PlanLimitMaxConnections     PlanLimit = "maxConnections"
	PlanLimitMaxAllocationRules PlanLimit = "maxAllocationRules"
	PlanLimitMaxBackfillMonths  PlanLimit = "maxBackfillMonths"
	PlanLimitMaxRecordsPerMonth PlanLimit = "maxRecordsPerMonth"
	PlanLimitMaxBytesPerMonth   PlanLimit = "maxBytesPerMonth"
)

// ProviderCategory is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type ProviderCategory string

// The values of [ProviderCategory].
const (
	ProviderCategoryCloud    ProviderCategory = "cloud"
	ProviderCategoryPlatform ProviderCategory = "platform"
	ProviderCategorySaas     ProviderCategory = "saas"
	ProviderCategoryCustom   ProviderCategory = "custom"
)

// ProviderKey is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type ProviderKey string

// The values of [ProviderKey].
const (
	ProviderKeyAWS             ProviderKey = "aws"
	ProviderKeyAzure           ProviderKey = "azure"
	ProviderKeyGCP             ProviderKey = "gcp"
	ProviderKeyOracle          ProviderKey = "oracle"
	ProviderKeyAlibaba         ProviderKey = "alibaba"
	ProviderKeyIBM             ProviderKey = "ibm"
	ProviderKeyDigitalOcean    ProviderKey = "digitalOcean"
	ProviderKeyLinode          ProviderKey = "linode"
	ProviderKeyVultr           ProviderKey = "vultr"
	ProviderKeyHetzner         ProviderKey = "hetzner"
	ProviderKeyTCloudPublic    ProviderKey = "tCloudPublic"
	ProviderKeyUpCloud         ProviderKey = "upCloud"
	ProviderKeyGcore           ProviderKey = "gcore"
	ProviderKeyLeaseweb        ProviderKey = "leaseweb"
	ProviderKeyOVH             ProviderKey = "ovh"
	ProviderKeyScaleway        ProviderKey = "scaleway"
	ProviderKeyIonos           ProviderKey = "ionos"
	ProviderKeyCoreWeave       ProviderKey = "coreWeave"
	ProviderKeyKubernetes      ProviderKey = "kubernetes"
	ProviderKeyOpenShift       ProviderKey = "openShift"
	ProviderKeyRancher         ProviderKey = "rancher"
	ProviderKeyDatabricks      ProviderKey = "databricks"
	ProviderKeySnowflake       ProviderKey = "snowflake"
	ProviderKeySnowflakeFocus  ProviderKey = "snowflakeFocus"
	ProviderKeyBigQuery        ProviderKey = "bigQuery"
	ProviderKeyRedshift        ProviderKey = "redshift"
	ProviderKeyFirebolt        ProviderKey = "firebolt"
	ProviderKeyStarburst       ProviderKey = "starburst"
	ProviderKeyMongoDBAtlas    ProviderKey = "mongoDbAtlas"
	ProviderKeyPlanetScale     ProviderKey = "planetScale"
	ProviderKeyCockroachDB     ProviderKey = "cockroachDb"
	ProviderKeyRedis           ProviderKey = "redis"
	ProviderKeySupabase        ProviderKey = "supabase"
	ProviderKeyNeon            ProviderKey = "neon"
	ProviderKeyFauna           ProviderKey = "fauna"
	ProviderKeyTimescale       ProviderKey = "timescale"
	ProviderKeyClickHouseCloud ProviderKey = "clickHouseCloud"
	ProviderKeyAiven           ProviderKey = "aiven"
	ProviderKeyDatadog         ProviderKey = "datadog"
	ProviderKeyNewRelic        ProviderKey = "newRelic"
	ProviderKeySplunk          ProviderKey = "splunk"
	ProviderKeyElastic         ProviderKey = "elastic"
	ProviderKeyGrafana         ProviderKey = "grafana"
	ProviderKeyDynatrace       ProviderKey = "dynatrace"
	ProviderKeyHoneycomb       ProviderKey = "honeycomb"
	ProviderKeyCoralogix       ProviderKey = "coralogix"
	ProviderKeyConfluent       ProviderKey = "confluent"
	ProviderKeyKafka           ProviderKey = "kafka"
	ProviderKeyPulsar          ProviderKey = "pulsar"
	ProviderKeyTemporalCloud   ProviderKey = "temporalCloud"
	ProviderKeyCloudflare      ProviderKey = "cloudflare"
	ProviderKeyFastly          ProviderKey = "fastly"
	ProviderKeyAkamai          ProviderKey = "akamai"
	ProviderKeyCloudFront      ProviderKey = "cloudFront"
	ProviderKeyBunny           ProviderKey = "bunny"
	ProviderKeyGitHub          ProviderKey = "gitHub"
	ProviderKeyGitLab          ProviderKey = "gitLab"
	ProviderKeyCircleCi        ProviderKey = "circleCi"
	ProviderKeyBuildkite       ProviderKey = "buildkite"
	ProviderKeyCodefresh       ProviderKey = "codefresh"
	ProviderKeyVercel          ProviderKey = "vercel"
	ProviderKeyNetlify         ProviderKey = "netlify"
	ProviderKeyRailway         ProviderKey = "railway"
	ProviderKeyRender          ProviderKey = "render"
	ProviderKeyFly             ProviderKey = "fly"
	ProviderKeyHeroku          ProviderKey = "heroku"
	ProviderKeyCleverCloud     ProviderKey = "cleverCloud"
	ProviderKeyScalingo        ProviderKey = "scalingo"
	ProviderKeyUpsun           ProviderKey = "upsun"
	ProviderKeyOpenAI          ProviderKey = "openAi"
	ProviderKeyAnthropic       ProviderKey = "anthropic"
	ProviderKeyHuggingFace     ProviderKey = "huggingFace"
	ProviderKeyCohere          ProviderKey = "cohere"
	ProviderKeyReplicate       ProviderKey = "replicate"
	ProviderKeyAzureOpenAI     ProviderKey = "azureOpenAi"
	ProviderKeyAWSBedrock      ProviderKey = "awsBedrock"
	ProviderKeyVertexAI        ProviderKey = "vertexAi"
	ProviderKeyCursor          ProviderKey = "cursor"
	ProviderKeyOpenRouter      ProviderKey = "openRouter"
	ProviderKeyMistral         ProviderKey = "mistral"
	ProviderKeyDeepl           ProviderKey = "deepl"
	ProviderKeyTwilio          ProviderKey = "twilio"
	ProviderKeySendGrid        ProviderKey = "sendGrid"
	ProviderKeyMailgun         ProviderKey = "mailgun"
	ProviderKeySalesforce      ProviderKey = "salesforce"
	ProviderKeyAtlassian       ProviderKey = "atlassian"
	ProviderKeySlack           ProviderKey = "slack"
	ProviderKeyZoom            ProviderKey = "zoom"
	ProviderKeyRamp            ProviderKey = "ramp"
	ProviderKeyElevenLabs      ProviderKey = "elevenLabs"
	ProviderKeyFireworksAI     ProviderKey = "fireworksAi"
	ProviderKeyTogetherAI      ProviderKey = "togetherAi"
	ProviderKeyXAI             ProviderKey = "xAi"
	ProviderKeyDeepgram        ProviderKey = "deepgram"
	ProviderKeyBaseten         ProviderKey = "baseten"
	ProviderKeyCartesia        ProviderKey = "cartesia"
	ProviderKeyBytePlus        ProviderKey = "bytePlus"
	ProviderKeyKlingAI         ProviderKey = "klingAi"
	ProviderKeyLiteLlm         ProviderKey = "liteLlm"
	ProviderKeyMetronome       ProviderKey = "metronome"
	ProviderKeyAmplitude       ProviderKey = "amplitude"
	ProviderKeyGoogleSheets    ProviderKey = "googleSheets"
	ProviderKeyTsuga           ProviderKey = "tsuga"
	ProviderKeyBigQueryTable   ProviderKey = "bigQueryTable"
	ProviderKeyParquetFiles    ProviderKey = "parquetFiles"
	ProviderKeyLangfuse        ProviderKey = "langfuse"
	ProviderKeyCustom          ProviderKey = "custom"
	ProviderKeyFocusExport     ProviderKey = "focusExport"
	ProviderKeyCloudKitty      ProviderKey = "cloudKitty"
)

// ProviderTotalStatus is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type ProviderTotalStatus string

// The values of [ProviderTotalStatus].
const (
	ProviderTotalStatusAgrees          ProviderTotalStatus = "agrees"
	ProviderTotalStatusDiffers         ProviderTotalStatus = "differs"
	ProviderTotalStatusNoData          ProviderTotalStatus = "noData"
	ProviderTotalStatusNotCompared     ProviderTotalStatus = "notCompared"
	ProviderTotalStatusNoProviderTotal ProviderTotalStatus = "noProviderTotal"
)

// ProviderType is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type ProviderType string

// The values of [ProviderType].
const (
	ProviderTypeNativeConnector ProviderType = "nativeConnector"
	ProviderTypeFileUpload      ProviderType = "fileUpload"
	ProviderTypeUnsupported     ProviderType = "unsupported"
	ProviderTypeAgent           ProviderType = "agent"
	ProviderTypeMetricSource    ProviderType = "metricSource"
)

// RemediationAction is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type RemediationAction string

// The values of [RemediationAction].
const (
	RemediationActionOpenConsole         RemediationAction = "openConsole"
	RemediationActionStop                RemediationAction = "stop"
	RemediationActionResize              RemediationAction = "resize"
	RemediationActionStart               RemediationAction = "start"
	RemediationActionCheckArm64          RemediationAction = "checkArm64"
	RemediationActionChangeVolumeType    RemediationAction = "changeVolumeType"
	RemediationActionChangeMemory        RemediationAction = "changeMemory"
	RemediationActionSnapshot            RemediationAction = "snapshot"
	RemediationActionDelete              RemediationAction = "delete"
	RemediationActionSetRequests         RemediationAction = "setRequests"
	RemediationActionSetRequestsLive     RemediationAction = "setRequestsLive"
	RemediationActionReviewCommitment    RemediationAction = "reviewCommitment"
	RemediationActionEditTerraform       RemediationAction = "editTerraform"
	RemediationActionRemoveFromTerraform RemediationAction = "removeFromTerraform"
	RemediationActionInspect             RemediationAction = "inspect"
	RemediationActionRestore             RemediationAction = "restore"
	RemediationActionCheckNodeDrain      RemediationAction = "checkNodeDrain"
	RemediationActionResizeNodePool      RemediationAction = "resizeNodePool"
	RemediationActionSetConsolidation    RemediationAction = "setConsolidation"
	RemediationActionCreateSchedule      RemediationAction = "createSchedule"
	RemediationActionAttachSchedule      RemediationAction = "attachSchedule"
	RemediationActionCheckSchedule       RemediationAction = "checkSchedule"
	RemediationActionRemoveSchedule      RemediationAction = "removeSchedule"
)

// RemediationFamily is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type RemediationFamily string

// The values of [RemediationFamily].
const (
	RemediationFamilyAWSEc2            RemediationFamily = "awsEc2"
	RemediationFamilyAWSEbs            RemediationFamily = "awsEbs"
	RemediationFamilyAWSLambda         RemediationFamily = "awsLambda"
	RemediationFamilyAzureVM           RemediationFamily = "azureVm"
	RemediationFamilyGCPCompute        RemediationFamily = "gcpCompute"
	RemediationFamilyGCPCloudSQL       RemediationFamily = "gcpCloudSql"
	RemediationFamilyKubernetes        RemediationFamily = "kubernetes"
	RemediationFamilyCommitment        RemediationFamily = "commitment"
	RemediationFamilyGeneric           RemediationFamily = "generic"
	RemediationFamilyAzureIdleResource RemediationFamily = "azureIdleResource"
	RemediationFamilyGCPCluster        RemediationFamily = "gcpCluster"
	RemediationFamilyOffHoursSchedule  RemediationFamily = "offHoursSchedule"
)

// RemediationStepType is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type RemediationStepType string

// The values of [RemediationStepType].
const (
	RemediationStepTypeCli       RemediationStepType = "cli"
	RemediationStepTypeTerraform RemediationStepType = "terraform"
	RemediationStepTypeManifest  RemediationStepType = "manifest"
	RemediationStepTypeConsole   RemediationStepType = "console"
	RemediationStepTypeCheck     RemediationStepType = "check"
)

// ReportChangesUnavailableReason is one of the values below. The list is open: a later API can answer
// a value this package does not name.
type ReportChangesUnavailableReason string

// The values of [ReportChangesUnavailableReason].
const (
	ReportChangesUnavailableReasonNotCompared ReportChangesUnavailableReason = "notCompared"
	ReportChangesUnavailableReasonNotCost     ReportChangesUnavailableReason = "notCost"
	ReportChangesUnavailableReasonNotInPlan   ReportChangesUnavailableReason = "notInPlan"
)

// ReportRuleType is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type ReportRuleType string

// The values of [ReportRuleType].
const (
	ReportRuleTypeAllocationRule ReportRuleType = "allocationRule"
	ReportRuleTypeSegment        ReportRuleType = "segment"
	ReportRuleTypeVirtualTag     ReportRuleType = "virtualTag"
	ReportRuleTypeCostAdjustment ReportRuleType = "costAdjustment"
)

// ReportScheduleBlockType is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type ReportScheduleBlockType string

// The values of [ReportScheduleBlockType].
const (
	ReportScheduleBlockTypeSummary   ReportScheduleBlockType = "summary"
	ReportScheduleBlockTypeTopGroups ReportScheduleBlockType = "topGroups"
	ReportScheduleBlockTypeChanges   ReportScheduleBlockType = "changes"
	ReportScheduleBlockTypeAlerts    ReportScheduleBlockType = "alerts"
	ReportScheduleBlockTypeText      ReportScheduleBlockType = "text"
	ReportScheduleBlockTypeDivider   ReportScheduleBlockType = "divider"
	ReportScheduleBlockTypeSavings   ReportScheduleBlockType = "savings"
)

// ReportScheduleFrequency is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type ReportScheduleFrequency string

// The values of [ReportScheduleFrequency].
const (
	ReportScheduleFrequencyDaily    ReportScheduleFrequency = "daily"
	ReportScheduleFrequencyWeekly   ReportScheduleFrequency = "weekly"
	ReportScheduleFrequencyMonthly  ReportScheduleFrequency = "monthly"
	ReportScheduleFrequencyWeekdays ReportScheduleFrequency = "weekdays"
	ReportScheduleFrequencyOnDemand ReportScheduleFrequency = "onDemand"
)

// ReportSchedulePreviewBlockType is one of the values below. The list is open: a later API can answer
// a value this package does not name.
type ReportSchedulePreviewBlockType string

// The values of [ReportSchedulePreviewBlockType].
const (
	ReportSchedulePreviewBlockTypeSummary   ReportSchedulePreviewBlockType = "summary"
	ReportSchedulePreviewBlockTypeTopGroups ReportSchedulePreviewBlockType = "topGroups"
	ReportSchedulePreviewBlockTypeChanges   ReportSchedulePreviewBlockType = "changes"
	ReportSchedulePreviewBlockTypeAlerts    ReportSchedulePreviewBlockType = "alerts"
	ReportSchedulePreviewBlockTypeText      ReportSchedulePreviewBlockType = "text"
	ReportSchedulePreviewBlockTypeDivider   ReportSchedulePreviewBlockType = "divider"
	ReportSchedulePreviewBlockTypeSavings   ReportSchedulePreviewBlockType = "savings"
	ReportSchedulePreviewBlockTypeWidget    ReportSchedulePreviewBlockType = "widget"
)

// ReportSeriesType is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type ReportSeriesType string

// The values of [ReportSeriesType].
const (
	ReportSeriesTypeCost           ReportSeriesType = "cost"
	ReportSeriesTypeBusinessMetric ReportSeriesType = "businessMetric"
	ReportSeriesTypeBudget         ReportSeriesType = "budget"
)

// SQLDialect is one of the values below. The list is open: a later API can answer a value this package
// does not name.
type SQLDialect string

// The values of [SQLDialect].
const (
	SQLDialectBigQuery   SQLDialect = "bigQuery"
	SQLDialectSnowflake  SQLDialect = "snowflake"
	SQLDialectAthena     SQLDialect = "athena"
	SQLDialectDuckDB     SQLDialect = "duckDb"
	SQLDialectClickHouse SQLDialect = "clickHouse"
)

// SavedDateRange is one of the values below.
type SavedDateRange string

// The values of [SavedDateRange].
const (
	SavedDateRangeThisMonth            SavedDateRange = "thisMonth"
	SavedDateRangeLastMonth            SavedDateRange = "lastMonth"
	SavedDateRangeLast7Days            SavedDateRange = "last7Days"
	SavedDateRangeLast30Days           SavedDateRange = "last30Days"
	SavedDateRangeLast90Days           SavedDateRange = "last90Days"
	SavedDateRangeYearToDate           SavedDateRange = "yearToDate"
	SavedDateRangeThisQuarter          SavedDateRange = "thisQuarter"
	SavedDateRangeLastQuarter          SavedDateRange = "lastQuarter"
	SavedDateRangeThisYear             SavedDateRange = "thisYear"
	SavedDateRangeLastYear             SavedDateRange = "lastYear"
	SavedDateRangeLast3Days            SavedDateRange = "last3Days"
	SavedDateRangeLast14Days           SavedDateRange = "last14Days"
	SavedDateRangeLast3Months          SavedDateRange = "last3Months"
	SavedDateRangeLast6Months          SavedDateRange = "last6Months"
	SavedDateRangeLast12Months         SavedDateRange = "last12Months"
	SavedDateRangeLast24Months         SavedDateRange = "last24Months"
	SavedDateRangeLast36Months         SavedDateRange = "last36Months"
	SavedDateRangeLast3CompleteMonths  SavedDateRange = "last3CompleteMonths"
	SavedDateRangeLast6CompleteMonths  SavedDateRange = "last6CompleteMonths"
	SavedDateRangeLast12CompleteMonths SavedDateRange = "last12CompleteMonths"
	SavedDateRangeLast24CompleteMonths SavedDateRange = "last24CompleteMonths"
	SavedDateRangeLast36CompleteMonths SavedDateRange = "last36CompleteMonths"
	SavedDateRangeThroughMonthEnd      SavedDateRange = "throughMonthEnd"
	SavedDateRangeThroughNextMonth     SavedDateRange = "throughNextMonth"
	SavedDateRangeThroughNext3Months   SavedDateRange = "throughNext3Months"
	SavedDateRangeThroughNext6Months   SavedDateRange = "throughNext6Months"
	SavedDateRangeThisWeek             SavedDateRange = "thisWeek"
	SavedDateRangeLastWeek             SavedDateRange = "lastWeek"
	SavedDateRangeLast4Weeks           SavedDateRange = "last4Weeks"
	SavedDateRangeLast12Weeks          SavedDateRange = "last12Weeks"
	SavedDateRangeLast4CompleteWeeks   SavedDateRange = "last4CompleteWeeks"
	SavedDateRangeLast12CompleteWeeks  SavedDateRange = "last12CompleteWeeks"
	SavedDateRangeThroughQuarterEnd    SavedDateRange = "throughQuarterEnd"
	SavedDateRangeThroughYearEnd       SavedDateRange = "throughYearEnd"
)

// SavingsFindingRating is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type SavingsFindingRating string

// The values of [SavingsFindingRating].
const (
	SavingsFindingRatingLow    SavingsFindingRating = "low"
	SavingsFindingRatingMedium SavingsFindingRating = "medium"
	SavingsFindingRatingHigh   SavingsFindingRating = "high"
)

// SavingsFindingSort is one of the values below.
type SavingsFindingSort string

// The values of [SavingsFindingSort].
const (
	SavingsFindingSortNewest        SavingsFindingSort = "newest"
	SavingsFindingSortLargestSaving SavingsFindingSort = "largestSaving"
)

// SavingsFindingSource is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type SavingsFindingSource string

// The values of [SavingsFindingSource].
const (
	SavingsFindingSourceManual                 SavingsFindingSource = "manual"
	SavingsFindingSourceAWSCostOptimizationHub SavingsFindingSource = "awsCostOptimizationHub"
	SavingsFindingSourceAzureAdvisor           SavingsFindingSource = "azureAdvisor"
	SavingsFindingSourceGCPRecommender         SavingsFindingSource = "gcpRecommender"
	SavingsFindingSourceCurated                SavingsFindingSource = "curated"
	SavingsFindingSourceBillingAnalysis        SavingsFindingSource = "billingAnalysis"
	SavingsFindingSourceKubernetesAnalysis     SavingsFindingSource = "kubernetesAnalysis"
	SavingsFindingSourceAWSCostExplorer        SavingsFindingSource = "awsCostExplorer"
	SavingsFindingSourceAzureResourceGraph     SavingsFindingSource = "azureResourceGraph"
	SavingsFindingSourceGCPClusterRecommender  SavingsFindingSource = "gcpClusterRecommender"
	SavingsFindingSourceSnowflakeUsage         SavingsFindingSource = "snowflakeUsage"
	SavingsFindingSourceDatabricksUsage        SavingsFindingSource = "databricksUsage"
	SavingsFindingSourceGitHubCopilotSeats     SavingsFindingSource = "gitHubCopilotSeats"
)

// SavingsFindingStage is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type SavingsFindingStage string

// The values of [SavingsFindingStage].
const (
	SavingsFindingStageToReview   SavingsFindingStage = "toReview"
	SavingsFindingStageInProgress SavingsFindingStage = "inProgress"
	SavingsFindingStageVerified   SavingsFindingStage = "verified"
	SavingsFindingStageClosed     SavingsFindingStage = "closed"
)

// SavingsFindingStatus is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type SavingsFindingStatus string

// The values of [SavingsFindingStatus].
const (
	SavingsFindingStatusOpen        SavingsFindingStatus = "open"
	SavingsFindingStatusAccepted    SavingsFindingStatus = "accepted"
	SavingsFindingStatusImplemented SavingsFindingStatus = "implemented"
	SavingsFindingStatusVerified    SavingsFindingStatus = "verified"
	SavingsFindingStatusDeclined    SavingsFindingStatus = "declined"
	SavingsFindingStatusWithdrawn   SavingsFindingStatus = "withdrawn"
)

// SavingsFindingType is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type SavingsFindingType string

// The values of [SavingsFindingType].
const (
	SavingsFindingTypeRightsizing        SavingsFindingType = "rightsizing"
	SavingsFindingTypeIdle               SavingsFindingType = "idle"
	SavingsFindingTypeGenerational       SavingsFindingType = "generational"
	SavingsFindingTypeStorage            SavingsFindingType = "storage"
	SavingsFindingTypeCommitmentPurchase SavingsFindingType = "commitmentPurchase"
	SavingsFindingTypeExtendedSupport    SavingsFindingType = "extendedSupport"
	SavingsFindingTypePricingTier        SavingsFindingType = "pricingTier"
	SavingsFindingTypeDataTransfer       SavingsFindingType = "dataTransfer"
	SavingsFindingTypeOther              SavingsFindingType = "other"
)

// SavingsVerificationOutcome is one of the values below. The list is open: a later API can answer a
// value this package does not name.
type SavingsVerificationOutcome string

// The values of [SavingsVerificationOutcome].
const (
	SavingsVerificationOutcomeRealized     SavingsVerificationOutcome = "realized"
	SavingsVerificationOutcomePartial      SavingsVerificationOutcome = "partial"
	SavingsVerificationOutcomeNotRealized  SavingsVerificationOutcome = "notRealized"
	SavingsVerificationOutcomeInconclusive SavingsVerificationOutcome = "inconclusive"
)

// SegmentSplitJoinField is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type SegmentSplitJoinField string

// The values of [SegmentSplitJoinField].
const (
	SegmentSplitJoinFieldSubAccount      SegmentSplitJoinField = "subAccount"
	SegmentSplitJoinFieldBillingAccount  SegmentSplitJoinField = "billingAccount"
	SegmentSplitJoinFieldServiceName     SegmentSplitJoinField = "serviceName"
	SegmentSplitJoinFieldServiceCategory SegmentSplitJoinField = "serviceCategory"
	SegmentSplitJoinFieldRegion          SegmentSplitJoinField = "region"
	SegmentSplitJoinFieldResourceGroup   SegmentSplitJoinField = "resourceGroup"
	SegmentSplitJoinFieldCluster         SegmentSplitJoinField = "cluster"
	SegmentSplitJoinFieldNamespace       SegmentSplitJoinField = "namespace"
	SegmentSplitJoinFieldNodePool        SegmentSplitJoinField = "nodePool"
	SegmentSplitJoinFieldWorkload        SegmentSplitJoinField = "workload"
	SegmentSplitJoinFieldUsageUnit       SegmentSplitJoinField = "usageUnit"
	SegmentSplitJoinFieldTag             SegmentSplitJoinField = "tag"
)

// SegmentSplitMethod is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type SegmentSplitMethod string

// The values of [SegmentSplitMethod].
const (
	SegmentSplitMethodProportional   SegmentSplitMethod = "proportional"
	SegmentSplitMethodEven           SegmentSplitMethod = "even"
	SegmentSplitMethodPercent        SegmentSplitMethod = "percent"
	SegmentSplitMethodBusinessMetric SegmentSplitMethod = "businessMetric"
)

// SharedCostDisplay is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type SharedCostDisplay string

// The values of [SharedCostDisplay].
const (
	SharedCostDisplayShownOnItsOwn SharedCostDisplay = "shownOnItsOwn"
	SharedCostDisplaySplit         SharedCostDisplay = "split"
)

// SortDirection is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type SortDirection string

// The values of [SortDirection].
const (
	SortDirectionAscending  SortDirection = "ascending"
	SortDirectionDescending SortDirection = "descending"
)

// SpendAvailability is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type SpendAvailability string

// The values of [SpendAvailability].
const (
	SpendAvailabilityComputed    SpendAvailability = "computed"
	SpendAvailabilityUnavailable SpendAvailability = "unavailable"
	SpendAvailabilityOutsidePlan SpendAvailability = "outsidePlan"
	SpendAvailabilityNoUsage     SpendAvailability = "noUsage"
	SpendAvailabilityRestricted  SpendAvailability = "restricted"
)

// SubscriptionStatus is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type SubscriptionStatus string

// The values of [SubscriptionStatus].
const (
	SubscriptionStatusFree     SubscriptionStatus = "free"
	SubscriptionStatusActive   SubscriptionStatus = "active"
	SubscriptionStatusPastDue  SubscriptionStatus = "pastDue"
	SubscriptionStatusCanceled SubscriptionStatus = "canceled"
)

// SyncFailureReason is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type SyncFailureReason string

// The values of [SyncFailureReason].
const (
	SyncFailureReasonThrottled          SyncFailureReason = "throttled"
	SyncFailureReasonQuotaExceeded      SyncFailureReason = "quotaExceeded"
	SyncFailureReasonRestatementRefused SyncFailureReason = "restatementRefused"
	SyncFailureReasonCollectionStopped  SyncFailureReason = "collectionStopped"
	SyncFailureReasonProcessingFailed   SyncFailureReason = "processingFailed"
)

// SyncRunStatus is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type SyncRunStatus string

// The values of [SyncRunStatus].
const (
	SyncRunStatusCompleted          SyncRunStatus = "completed"
	SyncRunStatusPartiallyCompleted SyncRunStatus = "partiallyCompleted"
	SyncRunStatusFailed             SyncRunStatus = "failed"
)

// TagKeyVisibility is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type TagKeyVisibility string

// The values of [TagKeyVisibility].
const (
	TagKeyVisibilityShown     TagKeyVisibility = "shown"
	TagKeyVisibilityPreferred TagKeyVisibility = "preferred"
	TagKeyVisibilityHidden    TagKeyVisibility = "hidden"
)

// TeamRole is one of the values below. The list is open: a later API can answer a value this package
// does not name.
type TeamRole string

// The values of [TeamRole].
const (
	TeamRoleViewer TeamRole = "viewer"
	TeamRoleEditor TeamRole = "editor"
)

// TeamVisibility is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type TeamVisibility string

// The values of [TeamVisibility].
const (
	TeamVisibilityOrganization TeamVisibility = "organization"
	TeamVisibilityMembers      TeamVisibility = "members"
)

// TracedMetricPoolReason is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type TracedMetricPoolReason string

// The values of [TracedMetricPoolReason].
const (
	TracedMetricPoolReasonEmptyJoinValue TracedMetricPoolReason = "emptyJoinValue"
	TracedMetricPoolReasonNoUsage        TracedMetricPoolReason = "noUsage"
	TracedMetricPoolReasonBeyondCap      TracedMetricPoolReason = "beyondCap"
	TracedMetricPoolReasonUnmeasured     TracedMetricPoolReason = "unmeasured"
)

// TsugaMetricAggregate is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type TsugaMetricAggregate string

// The values of [TsugaMetricAggregate].
const (
	TsugaMetricAggregateCount       TsugaMetricAggregate = "count"
	TsugaMetricAggregateUniqueCount TsugaMetricAggregate = "uniqueCount"
	TsugaMetricAggregateSum         TsugaMetricAggregate = "sum"
	TsugaMetricAggregateAverage     TsugaMetricAggregate = "average"
	TsugaMetricAggregateMin         TsugaMetricAggregate = "min"
	TsugaMetricAggregateMax         TsugaMetricAggregate = "max"
	TsugaMetricAggregatePercentile  TsugaMetricAggregate = "percentile"
)

// TsugaMetricSignal is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type TsugaMetricSignal string

// The values of [TsugaMetricSignal].
const (
	TsugaMetricSignalMetrics TsugaMetricSignal = "metrics"
	TsugaMetricSignalLogs    TsugaMetricSignal = "logs"
	TsugaMetricSignalTraces  TsugaMetricSignal = "traces"
)

// TsugaMetricTimeAggregate is one of the values below. The list is open: a later API can answer a
// value this package does not name.
type TsugaMetricTimeAggregate string

// The values of [TsugaMetricTimeAggregate].
const (
	TsugaMetricTimeAggregateAvg  TsugaMetricTimeAggregate = "avg"
	TsugaMetricTimeAggregateSum  TsugaMetricTimeAggregate = "sum"
	TsugaMetricTimeAggregateMin  TsugaMetricTimeAggregate = "min"
	TsugaMetricTimeAggregateMax  TsugaMetricTimeAggregate = "max"
	TsugaMetricTimeAggregateLast TsugaMetricTimeAggregate = "last"
)

// UnitCostMethod is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type UnitCostMethod string

// The values of [UnitCostMethod].
const (
	UnitCostMethodPerUnit     UnitCostMethod = "perUnit"
	UnitCostMethodGrossMargin UnitCostMethod = "grossMargin"
	UnitCostMethodMetricValue UnitCostMethod = "metricValue"
)

// UnitCostTargetStatus is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type UnitCostTargetStatus string

// The values of [UnitCostTargetStatus].
const (
	UnitCostTargetStatusWithin UnitCostTargetStatus = "within"
	UnitCostTargetStatusAbove  UnitCostTargetStatus = "above"
	UnitCostTargetStatusBelow  UnitCostTargetStatus = "below"
)

// UserStatus is one of the values below. The list is open: a later API can answer a value this package
// does not name.
type UserStatus string

// The values of [UserStatus].
const (
	UserStatusInvited   UserStatus = "invited"
	UserStatusActive    UserStatus = "active"
	UserStatusSuspended UserStatus = "suspended"
	UserStatusRemoved   UserStatus = "removed"
)

// VirtualTagValueSource is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type VirtualTagValueSource string

// The values of [VirtualTagValueSource].
const (
	VirtualTagValueSourceProviderTagKey VirtualTagValueSource = "providerTagKey"
	VirtualTagValueSourceRule           VirtualTagValueSource = "rule"
	VirtualTagValueSourceDefault        VirtualTagValueSource = "default"
)

// WeekOfMonth is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type WeekOfMonth string

// The values of [WeekOfMonth].
const (
	WeekOfMonthFirst  WeekOfMonth = "first"
	WeekOfMonthSecond WeekOfMonth = "second"
	WeekOfMonthThird  WeekOfMonth = "third"
	WeekOfMonthFourth WeekOfMonth = "fourth"
	WeekOfMonthLast   WeekOfMonth = "last"
)

// WidgetDisplay is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type WidgetDisplay string

// The values of [WidgetDisplay].
const (
	WidgetDisplayChart   WidgetDisplay = "chart"
	WidgetDisplayTable   WidgetDisplay = "table"
	WidgetDisplayKPI     WidgetDisplay = "kpi"
	WidgetDisplayChanges WidgetDisplay = "changes"
)

// WidgetSkipReason is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type WidgetSkipReason string

// The values of [WidgetSkipReason].
const (
	WidgetSkipReasonSourceDeleted WidgetSkipReason = "sourceDeleted"
)

// WidgetTableSort is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type WidgetTableSort string

// The values of [WidgetTableSort].
const (
	WidgetTableSortCost          WidgetTableSort = "cost"
	WidgetTableSortChange        WidgetTableSort = "change"
	WidgetTableSortChangePercent WidgetTableSort = "changePercent"
	WidgetTableSortName          WidgetTableSort = "name"
)

// WidgetTableView is one of the values below. The list is open: a later API can answer a value this
// package does not name.
type WidgetTableView string

// The values of [WidgetTableView].
const (
	WidgetTableViewRows   WidgetTableView = "rows"
	WidgetTableViewGroup  WidgetTableView = "group"
	WidgetTableViewPeriod WidgetTableView = "period"
)

// WidgetType is one of the values below. The list is open: a later API can answer a value this package
// does not name.
type WidgetType string

// The values of [WidgetType].
const (
	WidgetTypeCostReport  WidgetType = "costReport"
	WidgetTypeText        WidgetType = "text"
	WidgetTypeBudget      WidgetType = "budget"
	WidgetTypeSavingsView WidgetType = "savingsView"
)

// WidgetUnavailableReason is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type WidgetUnavailableReason string

// The values of [WidgetUnavailableReason].
const (
	WidgetUnavailableReasonSourceDeleted WidgetUnavailableReason = "sourceDeleted"
	WidgetUnavailableReasonNotShared     WidgetUnavailableReason = "notShared"
)

// WorkspaceAccessLevel is one of the values below. The list is open: a later API can answer a value
// this package does not name.
type WorkspaceAccessLevel string

// The values of [WorkspaceAccessLevel].
const (
	WorkspaceAccessLevelNoAccess WorkspaceAccessLevel = "noAccess"
	WorkspaceAccessLevelCanView  WorkspaceAccessLevel = "canView"
	WorkspaceAccessLevelCanEdit  WorkspaceAccessLevel = "canEdit"
)

// WorkspaceComparisonMode is one of the values below.
type WorkspaceComparisonMode string

// The values of [WorkspaceComparisonMode].
const (
	WorkspaceComparisonModeNone               WorkspaceComparisonMode = "none"
	WorkspaceComparisonModePreviousPeriod     WorkspaceComparisonMode = "previousPeriod"
	WorkspaceComparisonModeSamePeriodLastYear WorkspaceComparisonMode = "samePeriodLastYear"
)

// WorkspaceConversionMethod is one of the values below.
type WorkspaceConversionMethod string

// The values of [WorkspaceConversionMethod].
const (
	WorkspaceConversionMethodMonthlyAverage  WorkspaceConversionMethod = "monthlyAverage"
	WorkspaceConversionMethodTransactionDate WorkspaceConversionMethod = "transactionDate"
)

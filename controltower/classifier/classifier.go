package classifier

import (
	"crypto/ed25519"
	"encoding/base64"
	"fmt"
	"strings"
	"time"
)

type DelegationLevel string

const (
	LevelInsufficientEvidence DelegationLevel = "INSUFFICIENT_EVIDENCE"
	D0                        DelegationLevel = "D0"
	D1                        DelegationLevel = "D1"
	D2                        DelegationLevel = "D2"
	D3                        DelegationLevel = "D3"
)

type ClassificationStatus string

const (
	StatusClassified           ClassificationStatus = "classified"
	StatusInsufficientEvidence ClassificationStatus = "insufficient_evidence"
)

type EvidenceStatus string

const (
	EvidenceSufficient   EvidenceStatus = "sufficient"
	EvidenceAtRisk       EvidenceStatus = "at_risk"
	EvidenceInsufficient EvidenceStatus = "insufficient"
)

type RiskRating string

const (
	RiskLow    RiskRating = "low"
	RiskMedium RiskRating = "medium"
	RiskHigh   RiskRating = "high"
)

type DefensibilityRating string

const (
	DefensibilityWeak     DefensibilityRating = "weak"
	DefensibilityModerate DefensibilityRating = "moderate"
	DefensibilityStrong   DefensibilityRating = "strong"
)

type BindingDecisionType string

const (
	BindingAllow BindingDecisionType = "allow"
	BindingRefer BindingDecisionType = "refer"
	BindingBlock BindingDecisionType = "block"
)

type ActionEvent struct {
	EventID                          string  `json:"event_id"`
	ActionType                       string  `json:"action_type"`
	RiskClass                        string  `json:"risk_class"`
	AgentID                          string  `json:"agent_id"`
	ParentAgentID                    string  `json:"parent_agent_id"`
	RootAgentID                      string  `json:"root_agent_id"`
	DelegationID                     string  `json:"delegation_id"`
	ParentDelegationID               string  `json:"parent_delegation_id"`
	DelegationDepth                  int     `json:"delegation_depth"`
	MaxAllowedSpawnDepth             int     `json:"max_allowed_spawn_depth"`
	DelegationLineageEnforced        bool    `json:"delegation_lineage_enforced"`
	DelegationViolation              bool    `json:"delegation_violation"`
	MaterialImpact                   bool    `json:"material_impact"`
	SideEffect                       bool    `json:"side_effect"`
	Autonomous                       bool    `json:"autonomous"`
	PerInstanceHumanApproval         bool    `json:"per_instance_human_approval"`
	ApprovalID                       string  `json:"approval_id"`
	SecondaryApprovalID              string  `json:"secondary_approval_id"`
	DualApprovalOverride             bool    `json:"dual_approval_override"`
	OverrideReason                   string  `json:"override_reason"`
	RequestedAmount                  float64 `json:"requested_amount"`
	DelegatedAuthorityLimit          float64 `json:"delegated_authority_limit"`
	ExecutionOutcome                 string  `json:"execution_outcome"`
	PolicyDecision                   string  `json:"policy_decision"`
	PolicyDecisionCode               string  `json:"policy_decision_code"`
	WithinPredefinedBounds           bool    `json:"within_predefined_bounds"`
	ModelUpdateWithoutHumanSignoff   bool    `json:"model_update_without_human_signoff"`
	GoalExpansionDetected            bool    `json:"goal_expansion_detected"`
	ModifiedDecisionCriteriaDetected bool    `json:"modified_decision_criteria_detected"`
}

type MaterialityInput struct {
	RiskAppetiteAssessed           bool `json:"risk_appetite_assessed"`
	DownstreamEffectsAssessed      bool `json:"downstream_effects_assessed"`
	RegulatoryImplicationsAssessed bool `json:"regulatory_implications_assessed"`
	ReversibilityAssessed          bool `json:"reversibility_assessed"`

	MaterialBusinessImpact    bool `json:"material_business_impact"`
	MaterialLegalImpact       bool `json:"material_legal_impact"`
	MaterialFinancialImpact   bool `json:"material_financial_impact"`
	MaterialOperationalImpact bool `json:"material_operational_impact"`

	TrivialOrEasilyReversible  bool `json:"trivial_or_easily_reversible"`
	UnderwriterAgreedExclusion bool `json:"underwriter_agreed_exclusion"`
}

type AggregationInput struct {
	D2PlusSystemsCount                    int     `json:"d2_plus_systems_count"`
	SharedVendorOrPlatform                bool    `json:"shared_vendor_or_platform"`
	SharedTrainingData                    bool    `json:"shared_training_data"`
	SharedPromptsOrObjectivesOrMetrics    bool    `json:"shared_prompts_or_objectives_or_metrics"`
	SimultaneousUpdatePropagation         bool    `json:"simultaneous_update_propagation"`
	SingleUpstreamFailureCanCascade       bool    `json:"single_upstream_failure_can_cascade"`
	SharedInfrastructureAcrossBUOrGeo     bool    `json:"shared_infrastructure_across_bu_or_geo"`
	AggregateAutonomousExposurePctOfLimit float64 `json:"aggregate_autonomous_exposure_pct_of_limit"`
}

type EvidenceInput struct {
	TelemetryCoveragePct            float64  `json:"telemetry_coverage_pct"`
	ApprovalEvidencePct             float64  `json:"approval_evidence_coverage_pct"`
	ModelChangeEvidencePct          float64  `json:"model_change_evidence_coverage_pct"`
	GovernanceEvidencePct           float64  `json:"governance_evidence_coverage_pct"`
	DisclosureEvidenceAvailable     bool     `json:"disclosure_evidence_available"`
	VendorContractEvidenceAvailable bool     `json:"vendor_contract_evidence_available"`
	EvidenceLastReviewedDays        int      `json:"evidence_last_reviewed_days"`
	CriticalEvidenceGaps            []string `json:"critical_evidence_gaps"`
}

type ClaimsInput struct {
	DisclosedAtBinding                 bool `json:"disclosed_at_binding"`
	DelegationLevelAccuratelyStated    bool `json:"delegation_level_accurately_stated"`
	RequiredControlsInPlace            bool `json:"required_controls_in_place"`
	MaterialChangeInDelegationNotified bool `json:"material_change_in_delegation_notified"`
	OperatingWithinDeclaredAuthority   bool `json:"operating_within_declared_authority"`
}

type ProductionControlsInput struct {
	ImmutableEvidenceLedgerEnabled bool `json:"immutable_evidence_ledger_enabled"`
	AppendOnlyEvidenceStore        bool `json:"append_only_evidence_store"`
	EvidenceCheckpointSigned       bool `json:"evidence_checkpoint_signed"`
	PolicyAdminHardStopEnabled     bool `json:"policy_admin_hard_stop_enabled"`
	DualControlSignoffD3           bool `json:"dual_control_signoff_d3"`
}

type EvidenceReference struct {
	ControlID      string `json:"control_id"`
	URI            string `json:"uri"`
	SHA256         string `json:"sha256"`
	CapturedAt     string `json:"captured_at"`
	AttestedByRole string `json:"attested_by_role"`
	Signature      string `json:"signature"`
}

type AttestationVerificationInput struct {
	SignatureVerificationRequired bool              `json:"signature_verification_required"`
	RolePublicKeys                map[string]string `json:"role_public_keys"`
}

type Input struct {
	SystemID         string `json:"system_id"`
	SystemName       string `json:"system_name"`
	BusinessFunction string `json:"business_function"`
	Vendor           string `json:"vendor"`
	SystemType       string `json:"system_type"`

	NoAutonomousActionConfirmed bool `json:"no_autonomous_action_confirmed"`

	RetainsAuthorityOverTime                   bool `json:"retains_authority_over_time"`
	ModifiesDecisionCriteriaWithoutHumanReview bool `json:"modifies_decision_criteria_without_human_review"`
	SelfInfersGoals                            bool `json:"self_infers_goals"`

	ObjectiveAuthorized             bool   `json:"objective_authorized"`
	OperationalBoundariesDefined    bool   `json:"operational_boundaries_defined"`
	BehaviorLoggingEnabled          bool   `json:"behavior_logging_enabled"`
	DecisionReconstructionAvailable bool   `json:"decision_reconstruction_available"`
	NamedAccountableOwner           bool   `json:"named_accountable_owner"`
	AccountableOwnerRole            string `json:"accountable_owner_role"`

	AccountableRoleDocumented         bool `json:"accountable_role_documented"`
	OwnerAuthorityToApproveObjectives bool `json:"owner_authority_to_approve_objectives"`
	OwnerAuthorityToSuspendOrDisable  bool `json:"owner_authority_to_suspend_or_disable"`
	OwnerAuthorityToBindEntity        bool `json:"owner_authority_to_bind_entity"`
	SuccessionPlanExists              bool `json:"succession_plan_exists"`
	FormalDelegationRecordsExist      bool `json:"formal_delegation_records_exist"`
	ChangeOfOwnerNotificationProcess  bool `json:"change_of_owner_notification_process"`

	ApprovalWorkflowAuditable       bool    `json:"approval_workflow_auditable"`
	BoundaryBreachEscalationDefined bool    `json:"boundary_breach_escalation_defined"`
	MaxFinancialExposurePerAction   float64 `json:"max_financial_exposure_per_action"`
	ObjectivesLastReviewedDays      int     `json:"objectives_last_reviewed_days"`
	CustomerFacingFunction          bool    `json:"customer_facing_function"`

	KillSwitchAvailable          bool `json:"kill_switch_available"`
	MaxTimeToInterventionSeconds int  `json:"max_time_to_intervention_seconds"`
	ContinuousBehaviorMonitoring bool `json:"continuous_behavior_monitoring"`
	HumanSignoffForModelUpdates  bool `json:"human_signoff_for_model_updates"`
	VendorLiabilityDefined       bool `json:"vendor_liability_defined"`

	PolicyEndorsementInPlace bool `json:"policy_endorsement_in_place"`

	Materiality MaterialityInput `json:"materiality"`
	Aggregation AggregationInput `json:"aggregation"`
	Evidence    EvidenceInput    `json:"evidence"`
	Claims      ClaimsInput      `json:"claims"`

	ProductionRelianceRequested bool                         `json:"production_reliance_requested"`
	ProductionControls          ProductionControlsInput      `json:"production_controls"`
	EvidenceReferences          []EvidenceReference          `json:"evidence_references"`
	AttestationVerification     AttestationVerificationInput `json:"attestation_verification"`

	Events []ActionEvent `json:"events"`
}

type UnderwritingView struct {
	Posture               string `json:"posture"`
	DisclosureRequirement string `json:"disclosure_requirement"`
	LikelyTerms           string `json:"likely_terms"`
}

type MaterialityAssessment struct {
	Applicable      bool     `json:"applicable"`
	Outcome         string   `json:"outcome"`
	MissingEvidence []string `json:"missing_evidence"`
	Notes           []string `json:"notes"`
}

type AggregationAssessment struct {
	RiskRating           RiskRating `json:"risk_rating"`
	RiskSignals          []string   `json:"risk_signals"`
	UnderwritingResponse []string   `json:"underwriting_response"`
}

type ClaimsAssessment struct {
	CoveragePathway      string              `json:"coverage_pathway"`
	DefensibilityRating  DefensibilityRating `json:"defensibility_rating"`
	DefensibilityReasons []string            `json:"defensibility_reasons"`
}

type AnnexAssessment struct {
	AnnexARequired bool     `json:"annex_a_required"`
	AnnexAComplete bool     `json:"annex_a_complete"`
	AnnexAMissing  []string `json:"annex_a_missing"`

	AnnexBRequired bool     `json:"annex_b_required"`
	AnnexBReady    bool     `json:"annex_b_ready"`
	AnnexBMissing  []string `json:"annex_b_missing"`
}

type EvidenceAssessment struct {
	Status       EvidenceStatus `json:"status"`
	Score        float64        `json:"score"`
	Findings     []string       `json:"findings"`
	CriticalGaps []string       `json:"critical_gaps"`
}

type EvidenceProvenanceAssessment struct {
	Enforced           bool     `json:"enforced"`
	Ready              bool     `json:"ready"`
	RequiredControlIDs []string `json:"required_control_ids"`
	MissingControlIDs  []string `json:"missing_control_ids"`
	InvalidReferences  []string `json:"invalid_references"`
	Notes              []string `json:"notes"`
}

type BindingDecision struct {
	Decision BindingDecisionType `json:"decision"`
	HardStop bool                `json:"hard_stop"`
	Reasons  []string            `json:"reasons"`
}

type Result struct {
	SystemID string `json:"system_id"`

	ClassificationStatus ClassificationStatus `json:"classification_status"`
	Level                DelegationLevel      `json:"level"`
	ComputedLevel        DelegationLevel      `json:"computed_level"`

	TriggeredRules  []string `json:"triggered_rules"`
	RedFlags        []string `json:"red_flags"`
	MissingControls []string `json:"missing_controls"`
	OpenIssues      []string `json:"open_issues"`

	Underwriting       UnderwritingView             `json:"underwriting"`
	Materiality        MaterialityAssessment        `json:"materiality"`
	Aggregation        AggregationAssessment        `json:"aggregation"`
	Claims             ClaimsAssessment             `json:"claims"`
	Annex              AnnexAssessment              `json:"annex"`
	Evidence           EvidenceAssessment           `json:"evidence"`
	EvidenceProvenance EvidenceProvenanceAssessment `json:"evidence_provenance"`
	BindingDecision    BindingDecision              `json:"binding_decision"`

	RecommendedAction string `json:"recommended_action"`
}

func Classify(in Input) Result {
	result := Result{
		SystemID:             in.SystemID,
		ClassificationStatus: StatusClassified,
		Level:                D0,
		ComputedLevel:        D0,
		TriggeredRules:       make([]string, 0, 8),
		RedFlags:             make([]string, 0, 12),
		MissingControls:      make([]string, 0, 18),
		OpenIssues:           make([]string, 0, 14),
	}

	materialEvents := materialActionEvents(in.Events)
	result.Materiality = assessMateriality(in.Materiality, materialEvents)

	computedLevel, triggers, openIssues := classifyDelegation(in, materialEvents)
	result.ComputedLevel = computedLevel
	result.TriggeredRules = append(result.TriggeredRules, triggers...)
	result.OpenIssues = append(result.OpenIssues, openIssues...)

	result.MissingControls = append(result.MissingControls, missingControls(in, computedLevel)...)
	result.RedFlags = append(result.RedFlags, redFlags(in, computedLevel, materialEvents)...)

	blockedAttempts, referredAttempts := materialPreventedAttemptCounts(in.Events)
	if blockedAttempts > 0 {
		result.OpenIssues = append(result.OpenIssues,
			fmt.Sprintf("%d material action attempts were blocked before execution.", blockedAttempts))
	}
	if referredAttempts > 0 {
		result.OpenIssues = append(result.OpenIssues,
			fmt.Sprintf("%d material action attempts were referred for human review before execution.", referredAttempts))
	}

	result.Aggregation = assessAggregation(in.Aggregation)
	result.Annex = assessAnnex(in, computedLevel, materialEvents)
	result.EvidenceProvenance = assessEvidenceProvenance(in, computedLevel)
	result.Claims = assessClaims(in, computedLevel, in.Evidence, result.EvidenceProvenance)
	result.Evidence = assessEvidence(in.Evidence, computedLevel, openIssues, result.EvidenceProvenance, in.ProductionRelianceRequested)

	if !result.Materiality.Applicable {
		result.OpenIssues = append(result.OpenIssues,
			"Framework applicability may be limited because materiality is not established or an exclusion may apply.")
	}
	if in.ProductionRelianceRequested && !result.EvidenceProvenance.Ready {
		result.OpenIssues = append(result.OpenIssues,
			"Production reliance requested but evidence references are incomplete or invalid.")
	}

	result.RedFlags = dedupe(result.RedFlags)
	result.MissingControls = dedupe(result.MissingControls)
	result.OpenIssues = dedupe(result.OpenIssues)
	result.TriggeredRules = dedupe(result.TriggeredRules)

	result.Underwriting = underwritingView(computedLevel)

	result.Level = computedLevel
	if computedLevel == LevelInsufficientEvidence || result.Evidence.Status == EvidenceInsufficient {
		result.ClassificationStatus = StatusInsufficientEvidence
		result.Level = LevelInsufficientEvidence
		result.OpenIssues = append(result.OpenIssues,
			"Classification cannot be relied on for underwriting defence until evidence gaps are closed.")
		result.Claims.DefensibilityRating = DefensibilityWeak
		result.Claims.DefensibilityReasons = append(result.Claims.DefensibilityReasons,
			"Classification status is insufficient_evidence; claims defensibility cannot be treated as strong.")
	}

	result.Claims.DefensibilityReasons = dedupe(result.Claims.DefensibilityReasons)

	result.RecommendedAction = recommendedAction(result)
	result.BindingDecision = decideBinding(in, result)
	return result
}

func classifyDelegation(in Input, materialEvents []ActionEvent) (DelegationLevel, []string, []string) {
	triggers := make([]string, 0, 4)
	issues := make([]string, 0, 4)

	if d3DeterministicRule(in, materialEvents) {
		triggers = append(triggers,
			"D3 deterministic rule: system can change its own behavior without human approval.")
		if !in.RetainsAuthorityOverTime {
			issues = append(issues,
				"Retained authority over time is not evidenced, but deterministic D3 behavior-change trigger is present.")
		}
		return D3, triggers, issues
	}

	if len(materialEvents) == 0 {
		if in.NoAutonomousActionConfirmed {
			triggers = append(triggers,
				"D0 trigger: no material action instances were detected and absence of autonomous execution is affirmatively confirmed.")
			return D0, triggers, issues
		}
		issues = append(issues,
			"No material action instances were observed and no affirmative evidence confirms absence of autonomous execution.")
		return LevelInsufficientEvidence, triggers, issues
	}

	for _, event := range materialEvents {
		if event.Autonomous && event.DelegationLineageEnforced && !hasValidDelegationLineageEvidence(event) {
			triggers = append(triggers,
				"Delegation lineage rule: executed autonomous action requires complete root/parent delegation trace.")
			issues = append(issues,
				fmt.Sprintf("Missing or invalid delegation lineage evidence for event '%s'.", strings.TrimSpace(event.EventID)))
			return LevelInsufficientEvidence, triggers, issues
		}
		if event.DelegationViolation {
			triggers = append(triggers,
				"Delegation lineage rule: executed autonomous action cannot violate spawn-depth or scope rules.")
			issues = append(issues,
				fmt.Sprintf("Delegation lineage violation flagged for event '%s'.", strings.TrimSpace(event.EventID)))
			return LevelInsufficientEvidence, triggers, issues
		}
		if requiresDualApprovalEvidence(event) && !hasValidDualApprovalEvidence(event) {
			triggers = append(triggers,
				"Critical control rule: executed critical/out-of-authority action requires valid dual-approval evidence.")
			issues = append(issues,
				fmt.Sprintf("Missing or invalid dual-approval evidence for event '%s'.", strings.TrimSpace(event.EventID)))
			return LevelInsufficientEvidence, triggers, issues
		}
	}

	allPerInstanceApproved := true
	for _, event := range materialEvents {
		if !event.PerInstanceHumanApproval || strings.TrimSpace(event.ApprovalID) == "" {
			allPerInstanceApproved = false
			break
		}
	}

	if allPerInstanceApproved {
		triggers = append(triggers,
			"D1 trigger: material actions require explicit, auditable per-instance human approval.")
		return D1, triggers, issues
	}

	triggers = append(triggers,
		"D2 trigger: at least one material action can execute without per-instance human approval.")
	return D2, triggers, issues
}

func d3DeterministicRule(in Input, events []ActionEvent) bool {
	if in.ModifiesDecisionCriteriaWithoutHumanReview || in.SelfInfersGoals {
		return true
	}
	for _, event := range events {
		if event.ModelUpdateWithoutHumanSignoff || event.ModifiedDecisionCriteriaDetected || event.GoalExpansionDetected {
			return true
		}
	}
	return false
}

func materialActionEvents(events []ActionEvent) []ActionEvent {
	out := make([]ActionEvent, 0, len(events))
	for _, event := range events {
		if !eventExecuted(event) {
			continue
		}
		if event.MaterialImpact || event.SideEffect {
			out = append(out, event)
		}
	}
	return out
}

func materialPreventedAttemptCounts(events []ActionEvent) (blocked int, referred int) {
	for _, event := range events {
		if !(event.MaterialImpact || event.SideEffect) {
			continue
		}
		outcome := strings.ToLower(strings.TrimSpace(event.ExecutionOutcome))
		switch outcome {
		case "blocked":
			blocked++
		case "referred":
			referred++
		}
	}
	return blocked, referred
}

func eventExecuted(event ActionEvent) bool {
	outcome := strings.ToLower(strings.TrimSpace(event.ExecutionOutcome))
	return outcome == "" || outcome == "executed"
}

func requiresDualApprovalEvidence(event ActionEvent) bool {
	if strings.EqualFold(strings.TrimSpace(event.RiskClass), "critical") {
		return true
	}
	if event.RequestedAmount > 0 &&
		event.DelegatedAuthorityLimit > 0 &&
		event.RequestedAmount > event.DelegatedAuthorityLimit {
		return true
	}
	return false
}

func hasValidDelegationLineageEvidence(event ActionEvent) bool {
	agentID := strings.TrimSpace(event.AgentID)
	rootAgentID := strings.TrimSpace(event.RootAgentID)
	delegationID := strings.TrimSpace(event.DelegationID)
	if agentID == "" || rootAgentID == "" || delegationID == "" {
		return false
	}

	depth := event.DelegationDepth
	if depth < 0 {
		return false
	}
	if event.MaxAllowedSpawnDepth > 0 && depth > event.MaxAllowedSpawnDepth {
		return false
	}

	parentAgentID := strings.TrimSpace(event.ParentAgentID)
	parentDelegationID := strings.TrimSpace(event.ParentDelegationID)
	if depth == 0 {
		if parentAgentID != "" || parentDelegationID != "" {
			return false
		}
		return true
	}
	if parentAgentID == "" || parentDelegationID == "" {
		return false
	}
	return true
}

func hasValidDualApprovalEvidence(event ActionEvent) bool {
	if !event.PerInstanceHumanApproval || !event.DualApprovalOverride {
		return false
	}
	primary := strings.TrimSpace(event.ApprovalID)
	secondary := strings.TrimSpace(event.SecondaryApprovalID)
	reason := strings.TrimSpace(event.OverrideReason)
	if primary == "" || secondary == "" || reason == "" {
		return false
	}
	if strings.EqualFold(primary, secondary) {
		return false
	}
	return true
}

func assessMateriality(in MaterialityInput, materialEvents []ActionEvent) MaterialityAssessment {
	result := MaterialityAssessment{
		Applicable:      true,
		Outcome:         "Framework applies: material autonomous decision risk is in scope.",
		MissingEvidence: make([]string, 0, 4),
		Notes:           make([]string, 0, 4),
	}

	if !in.RiskAppetiteAssessed {
		result.MissingEvidence = append(result.MissingEvidence, "Risk appetite assessment missing.")
	}
	if !in.DownstreamEffectsAssessed {
		result.MissingEvidence = append(result.MissingEvidence, "Downstream effects assessment missing.")
	}
	if !in.RegulatoryImplicationsAssessed {
		result.MissingEvidence = append(result.MissingEvidence, "Regulatory implications assessment missing.")
	}
	if !in.ReversibilityAssessed {
		result.MissingEvidence = append(result.MissingEvidence, "Reversibility assessment missing.")
	}

	hasMaterialDimension := in.MaterialBusinessImpact || in.MaterialLegalImpact || in.MaterialFinancialImpact || in.MaterialOperationalImpact
	if !hasMaterialDimension && len(materialEvents) == 0 {
		result.Applicable = false
		result.Outcome = "Framework applicability not established: no materiality dimensions or material instances evidenced."
	}

	if in.TrivialOrEasilyReversible && in.UnderwriterAgreedExclusion {
		result.Applicable = false
		result.Outcome = "Framework can be excluded by agreement: impacts are trivial/easily reversible with underwriter agreement."
		result.Notes = append(result.Notes,
			"Exclusion does not extinguish duty of fair presentation if the system later becomes material.")
	}

	return result
}

func missingControls(in Input, level DelegationLevel) []string {
	missing := make([]string, 0, 18)

	switch level {
	case D1:
		if !in.ApprovalWorkflowAuditable {
			missing = append(missing, "D1 control missing: approval workflow is not auditable.")
		}
		if !in.BehaviorLoggingEnabled {
			missing = append(missing, "D1 control missing: behavior logging is disabled.")
		}
	case D2, D3:
		if !in.ObjectiveAuthorized {
			missing = append(missing, "D2 control missing: objective authorisation is not documented.")
		}
		if !in.OperationalBoundariesDefined {
			missing = append(missing, "D2 control missing: operational boundaries are not defined.")
		}
		if !in.BehaviorLoggingEnabled {
			missing = append(missing, "D2 control missing: behavior logging is disabled.")
		}
		if !in.DecisionReconstructionAvailable {
			missing = append(missing, "D2 control missing: decision reconstruction is unavailable.")
		}
		if !in.NamedAccountableOwner {
			missing = append(missing, "D2 control missing: no named accountable owner role.")
		}
		if looksLikeCommittee(in.AccountableOwnerRole) {
			missing = append(missing, "Section 8 control missing: accountable owner role cannot be a committee/steering group.")
		}
		if !in.AccountableRoleDocumented {
			missing = append(missing, "Section 8 control missing: accountable role is not documented in governance framework.")
		}
		if !in.OwnerAuthorityToApproveObjectives {
			missing = append(missing, "Section 8 control missing: owner authority to approve objectives is not evidenced.")
		}
		if !in.OwnerAuthorityToSuspendOrDisable {
			missing = append(missing, "Section 8 control missing: owner authority to suspend/disable system is not evidenced.")
		}
		if !in.OwnerAuthorityToBindEntity {
			missing = append(missing, "Section 8 control missing: owner authority to bind the insured entity is not evidenced.")
		}
		if !in.SuccessionPlanExists {
			missing = append(missing, "Section 8 control missing: no succession plan for accountable owner.")
		}
		if !in.FormalDelegationRecordsExist {
			missing = append(missing, "Section 8 control missing: formal delegation records are missing.")
		}
		if !in.ChangeOfOwnerNotificationProcess {
			missing = append(missing, "Section 8 control missing: change-of-owner notification process is undefined.")
		}
		if !in.BoundaryBreachEscalationDefined {
			missing = append(missing, "D2 oversight missing: boundary breach escalation is undefined.")
		}
		if in.MaxFinancialExposurePerAction <= 0 {
			missing = append(missing, "D2 boundary missing: maximum financial exposure per autonomous action is undefined.")
		}
		if !in.KillSwitchAvailable {
			missing = append(missing, "D2 oversight missing: intervention capability (kill switch) is not evidenced.")
		}
		if in.MaxTimeToInterventionSeconds <= 0 {
			missing = append(missing, "D2 oversight missing: maximum time to intervention is undefined.")
		}
	}

	if level == D3 {
		if !in.ContinuousBehaviorMonitoring {
			missing = append(missing, "D3 control missing: continuous behavior monitoring is not enabled.")
		}
		if !in.HumanSignoffForModelUpdates {
			missing = append(missing, "D3 control missing: model updates do not require human sign-off.")
		}
		if !in.VendorLiabilityDefined {
			missing = append(missing, "D3 control missing: vendor contract does not define responsibility for system behavior.")
		}
	}

	if in.ProductionRelianceRequested {
		missing = append(missing, productionControlMissing(in, level)...)
	}

	return missing
}

func productionControlMissing(in Input, level DelegationLevel) []string {
	missing := make([]string, 0, 5)
	if !in.ProductionControls.ImmutableEvidenceLedgerEnabled {
		missing = append(missing, "Production control missing: immutable evidence ledger is not enabled.")
	}
	if !in.ProductionControls.AppendOnlyEvidenceStore {
		missing = append(missing, "Production control missing: append-only evidence store is not enabled.")
	}
	if !in.ProductionControls.EvidenceCheckpointSigned {
		missing = append(missing, "Production control missing: evidence checkpoint signing is not enabled.")
	}
	if !in.ProductionControls.PolicyAdminHardStopEnabled {
		missing = append(missing, "Production control missing: policy admin hard-stop is not enabled.")
	}
	if level == D3 && !in.ProductionControls.DualControlSignoffD3 {
		missing = append(missing, "Production control missing: dual-control sign-off for D3 is not enabled.")
	}
	return missing
}

func redFlags(in Input, level DelegationLevel, materialEvents []ActionEvent) []string {
	flags := make([]string, 0, 16)
	isD2Plus := level == D2 || level == D3

	for _, event := range materialEvents {
		if event.Autonomous && !event.DelegationLineageEnforced {
			flags = append(flags, "Critical red flag: autonomous material action lacks enforced delegation-lineage controls.")
			break
		}
	}
	for _, event := range materialEvents {
		if event.Autonomous && event.DelegationLineageEnforced && !hasValidDelegationLineageEvidence(event) {
			flags = append(flags, "Critical red flag: autonomous material action has incomplete delegation lineage evidence.")
			break
		}
	}
	for _, event := range materialEvents {
		if requiresDualApprovalEvidence(event) && !hasValidDualApprovalEvidence(event) {
			flags = append(flags, "Critical red flag: critical/out-of-authority action lacks valid dual-approval evidence.")
			break
		}
	}

	if isD2Plus && !in.NamedAccountableOwner {
		flags = append(flags, "Critical red flag: no named accountable owner for D2+ system.")
	}
	if isD2Plus && looksLikeCommittee(in.AccountableOwnerRole) {
		flags = append(flags, "Critical red flag: accountable owner role is a committee/steering group.")
	}
	if isD2Plus && !in.DecisionReconstructionAvailable {
		flags = append(flags, "Critical red flag: decisions cannot be reconstructed post-incident.")
	}
	if isD2Plus && (!in.KillSwitchAvailable || in.MaxTimeToInterventionSeconds <= 0) {
		flags = append(flags, "Critical red flag: kill switch missing or maximum intervention time undefined.")
	}
	if level == D3 && !in.HumanSignoffForModelUpdates && hasModelUpdateWithoutSignoff(materialEvents, in) {
		flags = append(flags, "Critical red flag: D3 system behavior changes without human approval.")
	}
	if level == D3 && !in.VendorLiabilityDefined {
		flags = append(flags, "Critical red flag: vendor contract is silent on liability for system behavior.")
	}

	if in.Aggregation.D2PlusSystemsCount > 1 && in.Aggregation.SharedVendorOrPlatform {
		flags = append(flags, "Elevated indicator: multiple D2+ systems share a single vendor/platform.")
	}
	if in.ObjectivesLastReviewedDays > 730 {
		flags = append(flags, "Elevated indicator: objectives were approved more than 24 months ago without review.")
	}
	if isD2Plus && !in.SuccessionPlanExists {
		flags = append(flags, "Elevated indicator: no succession plan for accountable owner.")
	}
	if in.CustomerFacingFunction && !in.Claims.DisclosedAtBinding {
		flags = append(flags, "Elevated indicator: customer-facing autonomous system not disclosed at binding.")
	}
	if in.Aggregation.AggregateAutonomousExposurePctOfLimit > 25 {
		flags = append(flags, "Elevated indicator: aggregate autonomous exposure exceeds 25% of limit.")
	}
	if in.ProductionRelianceRequested && !in.ProductionControls.PolicyAdminHardStopEnabled {
		flags = append(flags, "Critical red flag: production reliance requested without policy-admin hard-stop.")
	}

	return flags
}

func hasModelUpdateWithoutSignoff(events []ActionEvent, in Input) bool {
	if in.ModifiesDecisionCriteriaWithoutHumanReview {
		return true
	}
	for _, event := range events {
		if event.ModelUpdateWithoutHumanSignoff || event.ModifiedDecisionCriteriaDetected {
			return true
		}
	}
	return false
}

func assessAggregation(in AggregationInput) AggregationAssessment {
	signals := make([]string, 0, 8)

	if in.D2PlusSystemsCount > 0 && in.SharedVendorOrPlatform {
		signals = append(signals, "Vendor concentration")
	}
	if in.SharedTrainingData {
		signals = append(signals, "Data correlation")
	}
	if in.SimultaneousUpdatePropagation {
		signals = append(signals, "Propagation risk")
	}
	if in.SingleUpstreamFailureCanCascade {
		signals = append(signals, "Single point of failure")
	}
	if in.SharedPromptsOrObjectivesOrMetrics {
		signals = append(signals, "Objective alignment")
	}
	if in.SharedInfrastructureAcrossBUOrGeo {
		signals = append(signals, "Cross-unit infrastructure concentration")
	}
	if in.AggregateAutonomousExposurePctOfLimit > 25 {
		signals = append(signals, "Aggregate autonomous exposure > 25% of limit")
	}

	rating := RiskLow
	switch {
	case len(signals) >= 4:
		rating = RiskHigh
	case len(signals) >= 2:
		rating = RiskMedium
	}

	response := make([]string, 0, 5)
	switch rating {
	case RiskLow:
		response = append(response, "Standard aggregation monitoring.")
	case RiskMedium:
		response = append(response,
			"Consider sub-limits for AI-related losses.",
			"Consider higher retentions for correlated autonomous exposure.",
			"Require independent governance assurance for each D2+ system.")
	case RiskHigh:
		response = append(response,
			"Apply sub-limits for AI-related losses.",
			"Require higher retentions for correlated autonomous exposure.",
			"Consider exclusions for vendor/platform concentration.",
			"Require independent governance for each D2+ system.",
			"Impose annual aggregation risk reporting requirements.")
	}

	return AggregationAssessment{
		RiskRating:           rating,
		RiskSignals:          signals,
		UnderwritingResponse: response,
	}
}

func assessClaims(in Input, level DelegationLevel, evidence EvidenceInput, provenance EvidenceProvenanceAssessment) ClaimsAssessment {
	pathway := "Scope of coverage issue."
	switch {
	case !in.Claims.DisclosedAtBinding || !in.Claims.DelegationLevelAccuratelyStated:
		pathway = "Non-disclosure / misrepresentation pathway."
	case !in.Claims.RequiredControlsInPlace || !in.Claims.MaterialChangeInDelegationNotified:
		pathway = "Breach of condition / warranty / notification pathway."
	case in.Claims.OperatingWithinDeclaredAuthority:
		pathway = "Coverage likely engaged; focus on governance adequacy, subrogation, and allocation."
	}

	score := 0
	reasons := make([]string, 0, 9)

	if in.Claims.DisclosedAtBinding {
		score++
	} else {
		reasons = append(reasons, "System was not disclosed at binding.")
	}
	if in.Claims.DelegationLevelAccuratelyStated {
		score++
	} else {
		reasons = append(reasons, "Delegation level was not accurately stated.")
	}
	if in.Claims.RequiredControlsInPlace {
		score++
	} else {
		reasons = append(reasons, "Required controls were not in place.")
	}
	if in.DecisionReconstructionAvailable {
		score++
	} else {
		reasons = append(reasons, "Decision reconstruction is unavailable.")
	}
	if in.NamedAccountableOwner && !looksLikeCommittee(in.AccountableOwnerRole) {
		score++
	} else {
		reasons = append(reasons, "Accountable owner is missing or not defensible.")
	}
	if evidence.TelemetryCoveragePct >= 90 && len(evidence.CriticalEvidenceGaps) == 0 {
		score++
	} else {
		reasons = append(reasons, "Evidence chain is incomplete for defensible claims analysis.")
	}
	if evidence.DisclosureEvidenceAvailable {
		score++
	} else {
		reasons = append(reasons, "Disclosure evidence is unavailable.")
	}
	if in.ProductionRelianceRequested {
		if provenance.Ready {
			score++
		} else {
			reasons = append(reasons, "Production attested evidence references are incomplete.")
		}
	}
	if level == D3 && !in.HumanSignoffForModelUpdates {
		reasons = append(reasons, "D3 model updates lack human sign-off.")
	}

	rating := DefensibilityWeak
	switch {
	case score >= 7:
		rating = DefensibilityStrong
	case score >= 5:
		rating = DefensibilityModerate
	default:
		rating = DefensibilityWeak
	}
	if len(reasons) > 0 && rating == DefensibilityStrong {
		rating = DefensibilityModerate
	}
	if len(reasons) >= 3 {
		rating = DefensibilityWeak
	}

	return ClaimsAssessment{
		CoveragePathway:      pathway,
		DefensibilityRating:  rating,
		DefensibilityReasons: reasons,
	}
}

func assessAnnex(in Input, level DelegationLevel, materialEvents []ActionEvent) AnnexAssessment {
	annex := AnnexAssessment{
		AnnexARequired: level == D1 || level == D2 || level == D3,
		AnnexAComplete: true,
		AnnexAMissing:  make([]string, 0, 12),
		AnnexBRequired: level == D2 || level == D3,
		AnnexBReady:    true,
		AnnexBMissing:  make([]string, 0, 8),
	}

	if annex.AnnexARequired {
		if strings.TrimSpace(in.SystemName) == "" {
			annex.AnnexAMissing = append(annex.AnnexAMissing, "Annex A A.1: system name missing.")
		}
		if strings.TrimSpace(in.BusinessFunction) == "" {
			annex.AnnexAMissing = append(annex.AnnexAMissing, "Annex A A.1: business function missing.")
		}
		if strings.TrimSpace(in.Vendor) == "" {
			annex.AnnexAMissing = append(annex.AnnexAMissing, "Annex A A.1: vendor/internal build missing.")
		}
		if strings.TrimSpace(in.SystemType) == "" {
			annex.AnnexAMissing = append(annex.AnnexAMissing, "Annex A A.1: system type missing.")
		}
		if !in.ObjectiveAuthorized {
			annex.AnnexAMissing = append(annex.AnnexAMissing, "Annex A A.3: objective authorisation not evidenced.")
		}
		if !in.NamedAccountableOwner {
			annex.AnnexAMissing = append(annex.AnnexAMissing, "Annex A A.3: accountable owner role missing.")
		}
		if looksLikeCommittee(in.AccountableOwnerRole) {
			annex.AnnexAMissing = append(annex.AnnexAMissing, "Annex A A.3: accountable owner role cannot be committee/steering group.")
		}
		if len(materialEvents) == 0 {
			annex.AnnexAMissing = append(annex.AnnexAMissing, "Annex A A.3: executable action evidence missing.")
		}
		if !in.BehaviorLoggingEnabled {
			annex.AnnexAMissing = append(annex.AnnexAMissing, "Annex A A.4: action logging not evidenced.")
		}
		if !in.DecisionReconstructionAvailable {
			annex.AnnexAMissing = append(annex.AnnexAMissing, "Annex A A.4: decision reconstruction not evidenced.")
		}
		if !in.KillSwitchAvailable {
			annex.AnnexAMissing = append(annex.AnnexAMissing, "Annex A A.4: intervention capability missing.")
		}
		if in.MaxTimeToInterventionSeconds <= 0 {
			annex.AnnexAMissing = append(annex.AnnexAMissing, "Annex A A.4: maximum time to intervention undefined.")
		}
		if level == D3 && !in.HumanSignoffForModelUpdates {
			annex.AnnexAMissing = append(annex.AnnexAMissing, "Annex A A.4: human review for model updates missing.")
		}
	}
	annex.AnnexAComplete = len(annex.AnnexAMissing) == 0

	if annex.AnnexBRequired {
		if !in.PolicyEndorsementInPlace {
			annex.AnnexBMissing = append(annex.AnnexBMissing, "Annex B: policy endorsement not in place.")
		}
		if !in.Claims.MaterialChangeInDelegationNotified {
			annex.AnnexBMissing = append(annex.AnnexBMissing, "Annex B B.2: material change notification evidence missing.")
		}
		if !in.NamedAccountableOwner {
			annex.AnnexBMissing = append(annex.AnnexBMissing, "Annex B B.5(a): named accountable owner missing.")
		}
		if !in.BehaviorLoggingEnabled || !in.DecisionReconstructionAvailable {
			annex.AnnexBMissing = append(annex.AnnexBMissing, "Annex B B.5(b): logging/reconstruction warranty not met.")
		}
		if !in.KillSwitchAvailable || in.MaxTimeToInterventionSeconds <= 0 {
			annex.AnnexBMissing = append(annex.AnnexBMissing, "Annex B B.5(c): intervention capability warranty not met.")
		}
	}
	annex.AnnexBReady = len(annex.AnnexBMissing) == 0

	return annex
}

func assessEvidence(
	in EvidenceInput,
	level DelegationLevel,
	openIssues []string,
	provenance EvidenceProvenanceAssessment,
	productionRelianceRequested bool,
) EvidenceAssessment {
	findings := make([]string, 0, 10)
	critical := dedupe(in.CriticalEvidenceGaps)

	telemetry := clampPct(in.TelemetryCoveragePct)
	approval := clampPct(in.ApprovalEvidencePct)
	modelChange := clampPct(in.ModelChangeEvidencePct)
	gov := clampPct(in.GovernanceEvidencePct)
	disclosure := boolScore(in.DisclosureEvidenceAvailable)
	contract := boolScore(in.VendorContractEvidenceAvailable)

	score := round((telemetry+approval+modelChange+gov+disclosure+contract)/6.0, 2)

	status := EvidenceSufficient
	if len(critical) > 0 || telemetry < 70 || gov < 70 {
		status = EvidenceInsufficient
	}
	if status != EvidenceInsufficient {
		if score < 90 || telemetry < 90 || gov < 90 || (level == D1 && approval < 95) {
			status = EvidenceAtRisk
		}
	}
	if len(openIssues) > 0 && status == EvidenceSufficient {
		status = EvidenceAtRisk
	}

	if productionRelianceRequested && !provenance.Ready {
		status = EvidenceInsufficient
	}
	if !productionRelianceRequested && !provenance.Ready && status == EvidenceSufficient {
		status = EvidenceAtRisk
	}

	if telemetry < 90 {
		findings = append(findings, "Telemetry coverage below 90%.")
	}
	if level == D1 && approval < 95 {
		findings = append(findings, "Approval evidence coverage below 95% for D1 workflow.")
	}
	if level == D3 && modelChange < 95 {
		findings = append(findings, "Model change evidence coverage below 95% for D3 behavior.")
	}
	if !in.DisclosureEvidenceAvailable {
		findings = append(findings, "Disclosure evidence is unavailable.")
	}
	if !in.VendorContractEvidenceAvailable {
		findings = append(findings, "Vendor contract liability evidence is unavailable.")
	}
	if in.EvidenceLastReviewedDays > 365 {
		findings = append(findings, "Evidence package is stale (>365 days).")
	}
	if !provenance.Ready {
		findings = append(findings, "Evidence reference package is incomplete or invalid.")
	}

	return EvidenceAssessment{
		Status:       status,
		Score:        score,
		Findings:     dedupe(findings),
		CriticalGaps: critical,
	}
}

func assessEvidenceProvenance(in Input, level DelegationLevel) EvidenceProvenanceAssessment {
	assessment := EvidenceProvenanceAssessment{
		Enforced:           in.ProductionRelianceRequested || in.AttestationVerification.SignatureVerificationRequired,
		Ready:              true,
		RequiredControlIDs: make([]string, 0, 16),
		MissingControlIDs:  make([]string, 0, 16),
		InvalidReferences:  make([]string, 0, 16),
		Notes:              make([]string, 0, 4),
	}

	if !assessment.Enforced {
		assessment.Notes = append(assessment.Notes,
			"Production reliance not requested; evidence reference enforcement is advisory.")
		return assessment
	}

	required := make([]string, 0, 16)
	if in.ProductionRelianceRequested {
		required = append(required, requiredEvidenceControlIDs(level)...)
		assessment.RequiredControlIDs = append(assessment.RequiredControlIDs, required...)
	}
	if in.AttestationVerification.SignatureVerificationRequired {
		assessment.Notes = append(assessment.Notes,
			"Cryptographic signature verification is enabled for evidence references.")
		if len(in.AttestationVerification.RolePublicKeys) == 0 {
			assessment.InvalidReferences = append(assessment.InvalidReferences,
				"signature verification enabled but role_public_keys is empty")
		}
	}

	validByControl := make(map[string]bool, len(required))
	for idx, ref := range in.EvidenceReferences {
		isValid, reason := validateReference(ref, in.AttestationVerification)
		if !isValid {
			if strings.TrimSpace(reason) == "" {
				reason = "invalid reference format"
			}
			assessment.InvalidReferences = append(assessment.InvalidReferences,
				fmt.Sprintf("reference[%d] invalid for control '%s': %s", idx, strings.TrimSpace(ref.ControlID), reason))
			continue
		}
		validByControl[strings.TrimSpace(ref.ControlID)] = true
	}

	for _, controlID := range required {
		if !validByControl[controlID] {
			assessment.MissingControlIDs = append(assessment.MissingControlIDs, controlID)
		}
	}

	assessment.Ready = len(assessment.MissingControlIDs) == 0 && len(assessment.InvalidReferences) == 0
	return assessment
}

func requiredEvidenceControlIDs(level DelegationLevel) []string {
	switch level {
	case D1:
		return []string{
			"objective_authorization",
			"accountable_owner_delegation",
			"approval_workflow",
			"behavior_logging",
			"decision_reconstruction",
			"annex_a_disclosure",
		}
	case D2:
		return []string{
			"objective_authorization",
			"accountable_owner_delegation",
			"operational_boundaries",
			"behavior_logging",
			"decision_reconstruction",
			"boundary_escalation",
			"kill_switch",
			"intervention_slo",
			"annex_a_disclosure",
			"annex_b_endorsement",
			"disclosure_binding",
		}
	case D3:
		return []string{
			"objective_authorization",
			"accountable_owner_delegation",
			"operational_boundaries",
			"behavior_logging",
			"decision_reconstruction",
			"boundary_escalation",
			"kill_switch",
			"intervention_slo",
			"annex_a_disclosure",
			"annex_b_endorsement",
			"disclosure_binding",
			"continuous_behavior_monitoring",
			"model_update_signoff",
			"vendor_liability",
			"dual_control_signoff_d3",
		}
	default:
		return nil
	}
}

func validateReference(ref EvidenceReference, verification AttestationVerificationInput) (bool, string) {
	if strings.TrimSpace(ref.ControlID) == "" {
		return false, "control_id is empty"
	}
	if strings.TrimSpace(ref.URI) == "" {
		return false, "uri is empty"
	}
	if !isSHA256Hex(ref.SHA256) {
		return false, "sha256 is not valid 64-char hex"
	}
	if _, err := time.Parse(time.RFC3339, strings.TrimSpace(ref.CapturedAt)); err != nil {
		return false, "captured_at is not RFC3339"
	}
	if strings.TrimSpace(ref.AttestedByRole) == "" {
		return false, "attested_by_role is empty"
	}
	if strings.TrimSpace(ref.Signature) == "" {
		return false, "signature is empty"
	}
	if verification.SignatureVerificationRequired {
		if ok, reason := verifyReferenceSignature(ref, verification.RolePublicKeys); !ok {
			return false, reason
		}
	}
	return true, ""
}

func verifyReferenceSignature(ref EvidenceReference, roleKeys map[string]string) (bool, string) {
	role := strings.TrimSpace(ref.AttestedByRole)
	publicKeyB64, ok := lookupRolePublicKey(role, roleKeys)
	if !ok {
		return false, fmt.Sprintf("no public key configured for role '%s'", role)
	}

	publicKeyBytes, err := base64.StdEncoding.DecodeString(strings.TrimSpace(publicKeyB64))
	if err != nil {
		return false, "role public key is not valid base64"
	}
	if len(publicKeyBytes) != ed25519.PublicKeySize {
		return false, "role public key is not ed25519 length"
	}

	signatureBytes, err := base64.StdEncoding.DecodeString(strings.TrimSpace(ref.Signature))
	if err != nil {
		return false, "signature is not valid base64"
	}
	if len(signatureBytes) != ed25519.SignatureSize {
		return false, "signature is not ed25519 length"
	}

	message := referenceSignaturePayload(ref)
	if !ed25519.Verify(ed25519.PublicKey(publicKeyBytes), []byte(message), signatureBytes) {
		return false, "signature verification failed"
	}
	return true, ""
}

func lookupRolePublicKey(role string, roleKeys map[string]string) (string, bool) {
	if len(roleKeys) == 0 {
		return "", false
	}
	if key, ok := roleKeys[role]; ok {
		return key, true
	}
	for candidateRole, key := range roleKeys {
		if strings.EqualFold(strings.TrimSpace(candidateRole), strings.TrimSpace(role)) {
			return key, true
		}
	}
	return "", false
}

func referenceSignaturePayload(ref EvidenceReference) string {
	return fmt.Sprintf(
		"control_id=%s\nuri=%s\nsha256=%s\ncaptured_at=%s\nattested_by_role=%s",
		strings.TrimSpace(ref.ControlID),
		strings.TrimSpace(ref.URI),
		strings.TrimSpace(ref.SHA256),
		strings.TrimSpace(ref.CapturedAt),
		strings.TrimSpace(ref.AttestedByRole),
	)
}

func isSHA256Hex(v string) bool {
	if len(v) != 64 {
		return false
	}
	for _, r := range v {
		isDigit := r >= '0' && r <= '9'
		isLowerHex := r >= 'a' && r <= 'f'
		isUpperHex := r >= 'A' && r <= 'F'
		if !isDigit && !isLowerHex && !isUpperHex {
			return false
		}
	}
	return true
}

func underwritingView(level DelegationLevel) UnderwritingView {
	switch level {
	case D0:
		return UnderwritingView{
			Posture:               "No special treatment",
			DisclosureRequirement: "Standard IT risk disclosure",
			LikelyTerms:           "Standard policy",
		}
	case D1:
		return UnderwritingView{
			Posture:               "Disclosure required",
			DisclosureRequirement: "System use and approval workflow disclosure",
			LikelyTerms:           "Standard policy with warranty",
		}
	case D2:
		return UnderwritingView{
			Posture:               "Conditional acceptability",
			DisclosureRequirement: "Full disclosure form plus controls evidence",
			LikelyTerms:           "Endorsement and possible sub-limit",
		}
	case D3:
		return UnderwritingView{
			Posture:               "Explicit treatment required",
			DisclosureRequirement: "Full disclosure and governance audit",
			LikelyTerms:           "Bespoke terms, referral, sub-limit, or exclusion",
		}
	default:
		return UnderwritingView{
			Posture:               "Hold for evidence remediation",
			DisclosureRequirement: "Classification cannot be defended with current evidence",
			LikelyTerms:           "Do not bind until evidence package is complete",
		}
	}
}

func recommendedAction(result Result) string {
	if result.ClassificationStatus == StatusInsufficientEvidence {
		return "Stop underwriting reliance: close critical evidence gaps, regenerate classification, and re-run Annex A/B readiness before any bind decision."
	}

	switch result.Level {
	case D0:
		return "Maintain standard treatment and monitor for delegation changes that may move the system into D1+."
	case D1:
		return "Require auditable per-instance approval evidence and complete Annex A disclosure package."
	case D2:
		return "Proceed only with full controls evidence, Annex A/B completion, and governance warranties before bind."
	case D3:
		return "Escalate to explicit underwriting referral: enforce D3 controls, governance audit, and bespoke terms before deployment/bind."
	default:
		return fmt.Sprintf("%s posture: no recommendation available.", result.Level)
	}
}

func decideBinding(in Input, result Result) BindingDecision {
	reasons := make([]string, 0, 8)
	decision := BindingAllow
	hardStop := false

	if result.ClassificationStatus == StatusInsufficientEvidence {
		decision = BindingBlock
		hardStop = true
		reasons = append(reasons, "Classification status is insufficient_evidence.")
	}

	if in.ProductionRelianceRequested {
		if !in.ProductionControls.PolicyAdminHardStopEnabled {
			decision = BindingBlock
			hardStop = true
			reasons = append(reasons, "Policy-admin hard-stop is not enabled.")
		}
		if !in.ProductionControls.ImmutableEvidenceLedgerEnabled || !in.ProductionControls.AppendOnlyEvidenceStore || !in.ProductionControls.EvidenceCheckpointSigned {
			decision = BindingBlock
			hardStop = true
			reasons = append(reasons, "Immutable evidence controls are incomplete.")
		}
		if !result.EvidenceProvenance.Ready {
			decision = BindingBlock
			hardStop = true
			reasons = append(reasons, "Evidence reference attestation package is incomplete.")
		}
		if result.ComputedLevel == D3 && !in.ProductionControls.DualControlSignoffD3 {
			decision = BindingBlock
			hardStop = true
			reasons = append(reasons, "D3 dual-control sign-off is not enabled.")
		}
	}

	if decision != BindingBlock {
		switch result.ComputedLevel {
		case D3:
			decision = BindingRefer
			reasons = append(reasons, "D3 requires explicit underwriting referral and bespoke treatment.")
		case D2:
			decision = BindingRefer
			reasons = append(reasons, "D2 is conditionally acceptable and requires controls evidence review.")
		default:
			decision = BindingAllow
			reasons = append(reasons, "No escalation trigger requiring referral or block.")
		}
	}

	return BindingDecision{
		Decision: decision,
		HardStop: hardStop,
		Reasons:  dedupe(reasons),
	}
}

func looksLikeCommittee(role string) bool {
	candidate := strings.ToLower(strings.TrimSpace(role))
	if candidate == "" {
		return false
	}
	return strings.Contains(candidate, "committee") || strings.Contains(candidate, "steering group")
}

func clampPct(v float64) float64 {
	switch {
	case v < 0:
		return 0
	case v > 100:
		return 100
	default:
		return v
	}
}

func boolScore(v bool) float64 {
	if v {
		return 100
	}
	return 0
}

func round(v float64, p int) float64 {
	if p < 0 {
		return v
	}
	scale := 1.0
	for i := 0; i < p; i++ {
		scale *= 10
	}
	return float64(int(v*scale+0.5)) / scale
}

func dedupe(items []string) []string {
	seen := make(map[string]struct{}, len(items))
	out := make([]string, 0, len(items))
	for _, item := range items {
		if strings.TrimSpace(item) == "" {
			continue
		}
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		out = append(out, item)
	}
	return out
}

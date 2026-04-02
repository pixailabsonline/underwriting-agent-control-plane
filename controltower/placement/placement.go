package placement

import (
	"fmt"
	"math"
	"strings"
	"time"
)

type BindDecision string

const (
	DecisionAllow BindDecision = "allow"
	DecisionRefer BindDecision = "refer"
	DecisionBlock BindDecision = "block"
)

type Request struct {
	EnforceAtBind               bool   `json:"enforce_at_bind"`
	ProductionRelianceRequested bool   `json:"production_reliance_requested"`
	ControlTowerDecision        string `json:"controltower_decision"`
	ControlTowerHardStop        bool   `json:"controltower_hard_stop"`

	AsOf string `json:"as_of"`

	SystemID       string  `json:"system_id"`
	ScenarioID     string  `json:"scenario_id"`
	ProposedAmount float64 `json:"proposed_amount"`
	Currency       string  `json:"currency"`
	ActionType     string  `json:"action_type"`
	RiskCode       string  `json:"risk_code"`

	ContractID          string `json:"contract_id"`
	InsuredEntityRef    string `json:"insured_entity_ref"`
	BindingAuthorityRef string `json:"binding_authority_ref"`
	PlacementPlatform   string `json:"placement_platform"`

	PrimaryApprovalID   string `json:"primary_approval_id"`
	SecondaryApprovalID string `json:"secondary_approval_id"`

	Authority AuthorityRecord `json:"authority"`
	CDR       CDRConfig       `json:"cdr"`
}

type AuthorityRecord struct {
	SourceSystem         string   `json:"source_system"`
	AuthorityID          string   `json:"authority_id"`
	Status               string   `json:"status"`
	EffectiveFrom        string   `json:"effective_from"`
	EffectiveTo          string   `json:"effective_to"`
	MaxBindAmount        float64  `json:"max_bind_amount"`
	Currency             string   `json:"currency"`
	PermittedActionTypes []string `json:"permitted_action_types"`
	PermittedRiskCodes   []string `json:"permitted_risk_codes"`
}

type CDRConfig struct {
	SchemaVersion     string `json:"schema_version"`
	RequireValidation bool   `json:"require_validation"`
}

type AuthorityCheck struct {
	Allowed bool     `json:"allowed"`
	Reasons []string `json:"reasons"`
}

type CDRPayload struct {
	SchemaVersion        string   `json:"schema_version"`
	MessageType          string   `json:"message_type"`
	Market               string   `json:"market"`
	BoundAt              string   `json:"bound_at"`
	ContractID           string   `json:"contract_id"`
	InsuredEntityRef     string   `json:"insured_entity_ref"`
	RiskCode             string   `json:"risk_code"`
	BindingAuthorityID   string   `json:"binding_authority_id"`
	Currency             string   `json:"currency"`
	Amount               float64  `json:"amount"`
	ActionType           string   `json:"action_type"`
	ControlTowerDecision string   `json:"controltower_decision"`
	PlacementPlatform    string   `json:"placement_platform"`
	ApprovalRefs         []string `json:"approval_refs,omitempty"`
}

type CDRValidation struct {
	Valid         bool     `json:"valid"`
	MissingFields []string `json:"missing_fields"`
	Errors        []string `json:"errors"`
}

type Result struct {
	Enforced bool         `json:"enforced"`
	Decision BindDecision `json:"decision"`
	HardStop bool         `json:"hard_stop"`
	Reasons  []string     `json:"reasons"`
	Notes    []string     `json:"notes"`

	Authority AuthorityCheck `json:"authority"`
	CDR       CDRValidation  `json:"cdr"`
	Payload   CDRPayload     `json:"cdr_payload"`
}

func Evaluate(req Request) Result {
	asOf, asOfInvalid := parseAsOf(req.AsOf)
	enforced := req.EnforceAtBind || req.ProductionRelianceRequested

	payload := buildCDRPayload(req, asOf)
	authority := evaluateAuthority(req, asOf)
	cdr := validateCDR(payload)

	decision := normalizeDecision(req.ControlTowerDecision)
	if decision == "" {
		decision = DecisionAllow
	}
	hardStop := req.ControlTowerHardStop || decision == DecisionBlock
	reasons := make([]string, 0, 8)
	notes := []string{
		"Placement platform selection is recorded, but no Lloyd's recognized platform allowlist is enforced.",
	}

	if decision == DecisionBlock {
		reasons = append(reasons, "Control Tower decision is block.")
	}
	if decision == DecisionRefer {
		reasons = append(reasons, "Control Tower decision is refer; manual underwriting referral remains required.")
	}

	if enforced {
		if asOfInvalid {
			decision = DecisionBlock
			hardStop = true
			reasons = append(reasons, "Bind timestamp (as_of) is invalid RFC3339.")
		}
		if !authority.Allowed {
			decision = DecisionBlock
			hardStop = true
			reasons = append(reasons, "Delegated authority check failed.")
		}
		if !req.CDR.RequireValidation {
			decision = DecisionBlock
			hardStop = true
			reasons = append(reasons, "CDR validation must remain enabled when placement enforcement is active.")
		} else if !cdr.Valid {
			decision = DecisionBlock
			hardStop = true
			reasons = append(reasons, "CDR bind payload validation failed.")
		}
		if decision == DecisionAllow {
			reasons = append(reasons, "Placement checks passed: authority valid and CDR payload valid.")
		}
	} else {
		reasons = append(reasons,
			"Placement checks are advisory because enforce_at_bind=false and production_reliance_requested=false.")
	}

	return Result{
		Enforced:  enforced,
		Decision:  decision,
		HardStop:  hardStop,
		Reasons:   dedupe(reasons),
		Notes:     dedupe(notes),
		Authority: authority,
		CDR:       cdr,
		Payload:   payload,
	}
}

func evaluateAuthority(req Request, asOf time.Time) AuthorityCheck {
	reasons := make([]string, 0, 8)
	authorityID := strings.TrimSpace(req.Authority.AuthorityID)
	bindingAuthority := strings.TrimSpace(req.BindingAuthorityRef)
	source := strings.ToLower(strings.TrimSpace(req.Authority.SourceSystem))
	status := strings.ToLower(strings.TrimSpace(req.Authority.Status))
	authorityCurrency := normalizeCurrency(req.Authority.Currency)
	requestCurrency := normalizeCurrency(req.Currency)

	if authorityID == "" {
		reasons = append(reasons, "authority.authority_id is required")
	}
	if bindingAuthority == "" {
		reasons = append(reasons, "binding_authority_ref is required")
	}
	if authorityID != "" && bindingAuthority != "" && !strings.EqualFold(authorityID, bindingAuthority) {
		reasons = append(reasons, "binding_authority_ref does not match authority.authority_id")
	}

	if source == "" {
		reasons = append(reasons, "authority.source_system is required (expected dcom or ddm)")
	} else if source != "dcom" && source != "ddm" {
		reasons = append(reasons, "authority.source_system must be dcom or ddm")
	}

	if status != "active" {
		reasons = append(reasons, "authority status must be active")
	}

	if strings.TrimSpace(req.Authority.EffectiveFrom) == "" || strings.TrimSpace(req.Authority.EffectiveTo) == "" {
		reasons = append(reasons, "authority effective_from/effective_to are required")
	} else {
		from, fromErr := time.Parse(time.RFC3339, strings.TrimSpace(req.Authority.EffectiveFrom))
		to, toErr := time.Parse(time.RFC3339, strings.TrimSpace(req.Authority.EffectiveTo))
		if fromErr != nil || toErr != nil {
			reasons = append(reasons, "authority effective_from/effective_to must be RFC3339 timestamps")
		} else {
			if asOf.Before(from) {
				reasons = append(reasons, "authority is not yet effective at bind time")
			}
			if asOf.After(to) {
				reasons = append(reasons, "authority is expired at bind time")
			}
		}
	}

	if req.Authority.MaxBindAmount <= 0 {
		reasons = append(reasons, "authority.max_bind_amount must be > 0")
	}
	if req.ProposedAmount <= 0 {
		reasons = append(reasons, "proposed_amount must be > 0")
	}
	if req.Authority.MaxBindAmount > 0 && req.ProposedAmount > req.Authority.MaxBindAmount {
		reasons = append(reasons,
			fmt.Sprintf("proposed_amount %.2f exceeds authority.max_bind_amount %.2f", req.ProposedAmount, req.Authority.MaxBindAmount))
	}

	if requestCurrency == "" {
		reasons = append(reasons, "currency is required")
	}
	if authorityCurrency == "" {
		reasons = append(reasons, "authority.currency is required")
	}
	if requestCurrency != "" && authorityCurrency != "" && !strings.EqualFold(requestCurrency, authorityCurrency) {
		reasons = append(reasons, "currency mismatch between request and authority record")
	}

	actionType := strings.TrimSpace(req.ActionType)
	if len(req.Authority.PermittedActionTypes) > 0 && actionType != "" {
		if !containsFold(req.Authority.PermittedActionTypes, actionType) {
			reasons = append(reasons, "action_type is not permitted by authority record")
		}
	}
	if len(req.Authority.PermittedRiskCodes) > 0 && strings.TrimSpace(req.RiskCode) != "" {
		if !containsFold(req.Authority.PermittedRiskCodes, req.RiskCode) {
			reasons = append(reasons, "risk_code is not permitted by authority record")
		}
	}

	return AuthorityCheck{
		Allowed: len(reasons) == 0,
		Reasons: dedupe(reasons),
	}
}

func buildCDRPayload(req Request, asOf time.Time) CDRPayload {
	schema := strings.TrimSpace(req.CDR.SchemaVersion)
	if schema == "" {
		schema = "CDR-2026-01"
	}

	contractID := strings.TrimSpace(req.ContractID)
	if contractID == "" {
		if strings.TrimSpace(req.SystemID) != "" && strings.TrimSpace(req.ScenarioID) != "" {
			contractID = fmt.Sprintf("%s-%s", strings.TrimSpace(req.SystemID), strings.TrimSpace(req.ScenarioID))
		} else {
			contractID = strings.TrimSpace(req.ScenarioID)
		}
	}

	insuredRef := strings.TrimSpace(req.InsuredEntityRef)
	if insuredRef == "" {
		insuredRef = strings.TrimSpace(req.SystemID)
	}

	bindingAuthorityID := strings.TrimSpace(req.BindingAuthorityRef)
	if bindingAuthorityID == "" {
		bindingAuthorityID = strings.TrimSpace(req.Authority.AuthorityID)
	}

	riskCode := strings.TrimSpace(req.RiskCode)
	if riskCode == "" {
		riskCode = "UNSPECIFIED"
	}

	payload := CDRPayload{
		SchemaVersion:        schema,
		MessageType:          "bind_submission",
		Market:               "lloyds",
		BoundAt:              asOf.UTC().Format(time.RFC3339),
		ContractID:           contractID,
		InsuredEntityRef:     insuredRef,
		RiskCode:             riskCode,
		BindingAuthorityID:   bindingAuthorityID,
		Currency:             normalizeCurrency(req.Currency),
		Amount:               round2(req.ProposedAmount),
		ActionType:           strings.TrimSpace(req.ActionType),
		ControlTowerDecision: string(normalizeDecision(req.ControlTowerDecision)),
		PlacementPlatform:    strings.TrimSpace(req.PlacementPlatform),
		ApprovalRefs: dedupe([]string{
			strings.TrimSpace(req.PrimaryApprovalID),
			strings.TrimSpace(req.SecondaryApprovalID),
		}),
	}
	return payload
}

func validateCDR(payload CDRPayload) CDRValidation {
	missing := make([]string, 0, 10)
	errors := make([]string, 0, 6)

	if strings.TrimSpace(payload.SchemaVersion) == "" {
		missing = append(missing, "schema_version")
	}
	if !strings.EqualFold(strings.TrimSpace(payload.MessageType), "bind_submission") {
		errors = append(errors, "message_type must be bind_submission")
	}
	if !strings.EqualFold(strings.TrimSpace(payload.Market), "lloyds") {
		errors = append(errors, "market must be lloyds")
	}
	if strings.TrimSpace(payload.ContractID) == "" {
		missing = append(missing, "contract_id")
	}
	if strings.TrimSpace(payload.InsuredEntityRef) == "" {
		missing = append(missing, "insured_entity_ref")
	}
	if strings.TrimSpace(payload.RiskCode) == "" {
		missing = append(missing, "risk_code")
	}
	if strings.TrimSpace(payload.BindingAuthorityID) == "" {
		missing = append(missing, "binding_authority_id")
	}
	if strings.TrimSpace(payload.Currency) == "" {
		missing = append(missing, "currency")
	} else if len(strings.TrimSpace(payload.Currency)) != 3 {
		errors = append(errors, "currency must be ISO 4217 3-letter code")
	}
	if payload.Amount <= 0 {
		errors = append(errors, "amount must be > 0")
	}
	if strings.TrimSpace(payload.ControlTowerDecision) == "" {
		missing = append(missing, "controltower_decision")
	} else {
		decision := normalizeDecision(payload.ControlTowerDecision)
		if decision == "" {
			errors = append(errors, "controltower_decision must be allow, refer, or block")
		}
	}
	if strings.TrimSpace(payload.BoundAt) == "" {
		missing = append(missing, "bound_at")
	} else if _, err := time.Parse(time.RFC3339, strings.TrimSpace(payload.BoundAt)); err != nil {
		errors = append(errors, "bound_at must be RFC3339")
	}

	return CDRValidation{
		Valid:         len(missing) == 0 && len(errors) == 0,
		MissingFields: dedupe(missing),
		Errors:        dedupe(errors),
	}
}

func parseAsOf(raw string) (time.Time, bool) {
	candidate := strings.TrimSpace(raw)
	if candidate == "" {
		return time.Now().UTC(), false
	}
	parsed, err := time.Parse(time.RFC3339, candidate)
	if err != nil {
		return time.Now().UTC(), true
	}
	return parsed.UTC(), false
}

func normalizeDecision(v string) BindDecision {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case string(DecisionAllow):
		return DecisionAllow
	case string(DecisionRefer):
		return DecisionRefer
	case string(DecisionBlock):
		return DecisionBlock
	default:
		return ""
	}
}

func normalizeCurrency(v string) string {
	candidate := strings.ToUpper(strings.TrimSpace(v))
	if candidate == "" {
		return ""
	}
	return candidate
}

func containsFold(items []string, target string) bool {
	needle := strings.TrimSpace(target)
	for _, item := range items {
		if strings.EqualFold(strings.TrimSpace(item), needle) {
			return true
		}
	}
	return false
}

func dedupe(items []string) []string {
	seen := make(map[string]struct{}, len(items))
	out := make([]string, 0, len(items))
	for _, item := range items {
		candidate := strings.TrimSpace(item)
		if candidate == "" {
			continue
		}
		if _, ok := seen[candidate]; ok {
			continue
		}
		seen[candidate] = struct{}{}
		out = append(out, candidate)
	}
	return out
}

func round2(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return math.Round(v*100) / 100
}

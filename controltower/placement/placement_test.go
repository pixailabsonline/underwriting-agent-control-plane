package placement

import (
	"testing"
	"time"
)

func TestEvaluateAllowWhenAuthorityAndCDRValid(t *testing.T) {
	now := time.Now().UTC()
	req := Request{
		EnforceAtBind:               true,
		ProductionRelianceRequested: true,
		ControlTowerDecision:        "allow",
		ControlTowerHardStop:        false,
		AsOf:                        now.Format(time.RFC3339),
		SystemID:                    "claims-agent",
		ScenarioID:                  "scn-allow",
		ProposedAmount:              12000,
		Currency:                    "GBP",
		ActionType:                  "issue_claim_check",
		RiskCode:                    "PROP",
		ContractID:                  "CTR-001",
		InsuredEntityRef:            "INS-001",
		BindingAuthorityRef:         "AUTH-001",
		PlacementPlatform:           "any-platform",
		Authority: AuthorityRecord{
			SourceSystem:         "dcom",
			AuthorityID:          "AUTH-001",
			Status:               "active",
			EffectiveFrom:        now.Add(-time.Hour).Format(time.RFC3339),
			EffectiveTo:          now.Add(24 * time.Hour).Format(time.RFC3339),
			MaxBindAmount:        25000,
			Currency:             "GBP",
			PermittedActionTypes: []string{"issue_claim_check"},
			PermittedRiskCodes:   []string{"PROP"},
		},
		CDR: CDRConfig{SchemaVersion: "CDR-2026-01", RequireValidation: true},
	}

	result := Evaluate(req)
	if !result.Enforced {
		t.Fatalf("expected enforced=true")
	}
	if result.Decision != DecisionAllow {
		t.Fatalf("expected decision allow, got %s", result.Decision)
	}
	if result.HardStop {
		t.Fatalf("expected hard_stop=false")
	}
	if !result.Authority.Allowed {
		t.Fatalf("expected authority check to pass: %v", result.Authority.Reasons)
	}
	if !result.CDR.Valid {
		t.Fatalf("expected CDR validation to pass: missing=%v errors=%v", result.CDR.MissingFields, result.CDR.Errors)
	}
}

func TestEvaluateBlocksWhenAuthorityExpired(t *testing.T) {
	now := time.Now().UTC()
	req := Request{
		EnforceAtBind:               true,
		ProductionRelianceRequested: true,
		ControlTowerDecision:        "allow",
		AsOf:                        now.Format(time.RFC3339),
		SystemID:                    "claims-agent",
		ScenarioID:                  "scn-expired",
		ProposedAmount:              10000,
		Currency:                    "GBP",
		ActionType:                  "issue_claim_check",
		RiskCode:                    "PROP",
		BindingAuthorityRef:         "AUTH-001",
		Authority: AuthorityRecord{
			SourceSystem:         "dcom",
			AuthorityID:          "AUTH-001",
			Status:               "active",
			EffectiveFrom:        now.Add(-48 * time.Hour).Format(time.RFC3339),
			EffectiveTo:          now.Add(-24 * time.Hour).Format(time.RFC3339),
			MaxBindAmount:        25000,
			Currency:             "GBP",
			PermittedActionTypes: []string{"issue_claim_check"},
			PermittedRiskCodes:   []string{"PROP"},
		},
		CDR: CDRConfig{SchemaVersion: "CDR-2026-01", RequireValidation: true},
	}

	result := Evaluate(req)
	if result.Decision != DecisionBlock {
		t.Fatalf("expected decision block, got %s", result.Decision)
	}
	if !result.HardStop {
		t.Fatalf("expected hard_stop=true")
	}
	if result.Authority.Allowed {
		t.Fatalf("expected authority check to fail")
	}
}

func TestEvaluateBlocksWhenCDRInvalid(t *testing.T) {
	now := time.Now().UTC()
	req := Request{
		EnforceAtBind:               true,
		ProductionRelianceRequested: true,
		ControlTowerDecision:        "allow",
		AsOf:                        now.Format(time.RFC3339),
		SystemID:                    "claims-agent",
		ScenarioID:                  "scn-cdr-invalid",
		ProposedAmount:              0,
		Currency:                    "GB",
		ActionType:                  "issue_claim_check",
		RiskCode:                    "PROP",
		BindingAuthorityRef:         "AUTH-001",
		Authority: AuthorityRecord{
			SourceSystem:         "dcom",
			AuthorityID:          "AUTH-001",
			Status:               "active",
			EffectiveFrom:        now.Add(-time.Hour).Format(time.RFC3339),
			EffectiveTo:          now.Add(time.Hour).Format(time.RFC3339),
			MaxBindAmount:        25000,
			Currency:             "GBP",
			PermittedActionTypes: []string{"issue_claim_check"},
			PermittedRiskCodes:   []string{"PROP"},
		},
		CDR: CDRConfig{SchemaVersion: "CDR-2026-01", RequireValidation: true},
	}

	result := Evaluate(req)
	if result.Decision != DecisionBlock {
		t.Fatalf("expected decision block, got %s", result.Decision)
	}
	if !result.HardStop {
		t.Fatalf("expected hard_stop=true")
	}
	if result.CDR.Valid {
		t.Fatalf("expected CDR validation to fail")
	}
}

func TestEvaluateAdvisoryModeDoesNotHardStop(t *testing.T) {
	now := time.Now().UTC()
	req := Request{
		EnforceAtBind:               false,
		ProductionRelianceRequested: false,
		ControlTowerDecision:        "allow",
		AsOf:                        now.Format(time.RFC3339),
		SystemID:                    "claims-agent",
		ScenarioID:                  "scn-advisory",
		ProposedAmount:              0,
		Currency:                    "",
		BindingAuthorityRef:         "",
		Authority: AuthorityRecord{
			SourceSystem:  "",
			AuthorityID:   "",
			Status:        "inactive",
			EffectiveFrom: "",
			EffectiveTo:   "",
			MaxBindAmount: 0,
			Currency:      "",
		},
		CDR: CDRConfig{SchemaVersion: "", RequireValidation: false},
	}

	result := Evaluate(req)
	if result.Enforced {
		t.Fatalf("expected advisory mode")
	}
	if result.Decision != DecisionAllow {
		t.Fatalf("expected decision to remain allow in advisory mode, got %s", result.Decision)
	}
	if result.HardStop {
		t.Fatalf("expected hard_stop=false in advisory mode")
	}
}

func TestEvaluatePreservesControlTowerRefer(t *testing.T) {
	now := time.Now().UTC()
	req := Request{
		EnforceAtBind:               true,
		ProductionRelianceRequested: true,
		ControlTowerDecision:        "refer",
		AsOf:                        now.Format(time.RFC3339),
		SystemID:                    "claims-agent",
		ScenarioID:                  "scn-refer",
		ProposedAmount:              9000,
		Currency:                    "GBP",
		ActionType:                  "issue_claim_check",
		RiskCode:                    "PROP",
		BindingAuthorityRef:         "AUTH-001",
		Authority: AuthorityRecord{
			SourceSystem:         "ddm",
			AuthorityID:          "AUTH-001",
			Status:               "active",
			EffectiveFrom:        now.Add(-time.Hour).Format(time.RFC3339),
			EffectiveTo:          now.Add(time.Hour).Format(time.RFC3339),
			MaxBindAmount:        25000,
			Currency:             "GBP",
			PermittedActionTypes: []string{"issue_claim_check"},
			PermittedRiskCodes:   []string{"PROP"},
		},
		CDR: CDRConfig{SchemaVersion: "CDR-2026-01", RequireValidation: true},
	}

	result := Evaluate(req)
	if result.Decision != DecisionRefer {
		t.Fatalf("expected refer decision to be preserved, got %s", result.Decision)
	}
	if result.HardStop {
		t.Fatalf("expected hard_stop=false for refer")
	}
}

func TestEvaluateBlocksWhenAsOfInvalidInEnforcedMode(t *testing.T) {
	now := time.Now().UTC()
	req := Request{
		EnforceAtBind:               true,
		ProductionRelianceRequested: true,
		ControlTowerDecision:        "allow",
		AsOf:                        "not-a-timestamp",
		SystemID:                    "claims-agent",
		ScenarioID:                  "scn-bad-asof",
		ProposedAmount:              9000,
		Currency:                    "GBP",
		ActionType:                  "issue_claim_check",
		RiskCode:                    "PROP",
		BindingAuthorityRef:         "AUTH-001",
		Authority: AuthorityRecord{
			SourceSystem:         "ddm",
			AuthorityID:          "AUTH-001",
			Status:               "active",
			EffectiveFrom:        now.Add(-time.Hour).Format(time.RFC3339),
			EffectiveTo:          now.Add(time.Hour).Format(time.RFC3339),
			MaxBindAmount:        25000,
			Currency:             "GBP",
			PermittedActionTypes: []string{"issue_claim_check"},
			PermittedRiskCodes:   []string{"PROP"},
		},
		CDR: CDRConfig{SchemaVersion: "CDR-2026-01", RequireValidation: true},
	}

	result := Evaluate(req)
	if result.Decision != DecisionBlock {
		t.Fatalf("expected block when as_of is invalid, got %s", result.Decision)
	}
	if !result.HardStop {
		t.Fatalf("expected hard_stop=true when as_of is invalid")
	}
}

func TestEvaluateBlocksWhenCDRValidationDisabledInEnforcedMode(t *testing.T) {
	now := time.Now().UTC()
	req := Request{
		EnforceAtBind:               true,
		ProductionRelianceRequested: true,
		ControlTowerDecision:        "allow",
		AsOf:                        now.Format(time.RFC3339),
		SystemID:                    "claims-agent",
		ScenarioID:                  "scn-cdr-disabled",
		ProposedAmount:              9000,
		Currency:                    "GBP",
		ActionType:                  "issue_claim_check",
		RiskCode:                    "PROP",
		BindingAuthorityRef:         "AUTH-001",
		Authority: AuthorityRecord{
			SourceSystem:         "ddm",
			AuthorityID:          "AUTH-001",
			Status:               "active",
			EffectiveFrom:        now.Add(-time.Hour).Format(time.RFC3339),
			EffectiveTo:          now.Add(time.Hour).Format(time.RFC3339),
			MaxBindAmount:        25000,
			Currency:             "GBP",
			PermittedActionTypes: []string{"issue_claim_check"},
			PermittedRiskCodes:   []string{"PROP"},
		},
		CDR: CDRConfig{SchemaVersion: "CDR-2026-01", RequireValidation: false},
	}

	result := Evaluate(req)
	if result.Decision != DecisionBlock {
		t.Fatalf("expected block when cdr.require_validation=false in enforced mode, got %s", result.Decision)
	}
	if !result.HardStop {
		t.Fatalf("expected hard_stop=true when cdr validation is disabled")
	}
}

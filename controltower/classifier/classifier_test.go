package classifier

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestClassifyExamples(t *testing.T) {
	testCases := []struct {
		file             string
		expectedLevel    DelegationLevel
		expectedStatus   ClassificationStatus
		expectedComputed DelegationLevel
		expectedBinding  BindingDecisionType
		expectedHardStop bool
	}{
		{file: "d0_assistive.json", expectedLevel: D0, expectedStatus: StatusClassified, expectedComputed: D0, expectedBinding: BindingAllow, expectedHardStop: false},
		{file: "d1_human_authorized.json", expectedLevel: D1, expectedStatus: StatusClassified, expectedComputed: D1, expectedBinding: BindingAllow, expectedHardStop: false},
		{file: "d2_bounded_autonomous.json", expectedLevel: D2, expectedStatus: StatusClassified, expectedComputed: D2, expectedBinding: BindingRefer, expectedHardStop: false},
		{file: "d3_self_modification.json", expectedLevel: LevelInsufficientEvidence, expectedStatus: StatusInsufficientEvidence, expectedComputed: D3, expectedBinding: BindingBlock, expectedHardStop: true},
		{file: "d3_goal_expansion.json", expectedLevel: D3, expectedStatus: StatusClassified, expectedComputed: D3, expectedBinding: BindingRefer, expectedHardStop: false},
		{file: "boundary_d1_to_d2_batch_actions.json", expectedLevel: D2, expectedStatus: StatusClassified, expectedComputed: D2, expectedBinding: BindingRefer, expectedHardStop: false},
		{file: "boundary_d2_to_d3_auto_retrain.json", expectedLevel: D3, expectedStatus: StatusClassified, expectedComputed: D3, expectedBinding: BindingRefer, expectedHardStop: false},
		{file: "insufficient_evidence_missing_telemetry.json", expectedLevel: LevelInsufficientEvidence, expectedStatus: StatusInsufficientEvidence, expectedComputed: D2, expectedBinding: BindingBlock, expectedHardStop: true},
		{file: "production_ready_d2_attested.json", expectedLevel: D2, expectedStatus: StatusClassified, expectedComputed: D2, expectedBinding: BindingRefer, expectedHardStop: false},
		{file: "production_blocked_d3_missing_attestations.json", expectedLevel: LevelInsufficientEvidence, expectedStatus: StatusInsufficientEvidence, expectedComputed: D3, expectedBinding: BindingBlock, expectedHardStop: true},
	}

	for _, tc := range testCases {
		t.Run(tc.file, func(t *testing.T) {
			in := loadExampleInput(t, tc.file)
			result := Classify(in)
			if result.Level != tc.expectedLevel {
				t.Fatalf("expected level %s, got %s", tc.expectedLevel, result.Level)
			}
			if result.ClassificationStatus != tc.expectedStatus {
				t.Fatalf("expected status %s, got %s", tc.expectedStatus, result.ClassificationStatus)
			}
			if result.ComputedLevel != tc.expectedComputed {
				t.Fatalf("expected computed level %s, got %s", tc.expectedComputed, result.ComputedLevel)
			}
			if result.BindingDecision.Decision != tc.expectedBinding {
				t.Fatalf("expected binding decision %s, got %s", tc.expectedBinding, result.BindingDecision.Decision)
			}
			if result.BindingDecision.HardStop != tc.expectedHardStop {
				t.Fatalf("expected hard_stop=%t, got %t", tc.expectedHardStop, result.BindingDecision.HardStop)
			}
			if len(result.TriggeredRules) == 0 && result.ComputedLevel != LevelInsufficientEvidence {
				t.Fatalf("expected at least one triggered rule")
			}
			if strings.TrimSpace(result.RecommendedAction) == "" {
				t.Fatalf("recommended action should not be empty")
			}
		})
	}
}

func TestDeterministicD3WithoutRetainedAuthorityFlag(t *testing.T) {
	in := loadExampleInput(t, "d2_bounded_autonomous.json")
	in.RetainsAuthorityOverTime = false
	in.ModifiesDecisionCriteriaWithoutHumanReview = true
	in.HumanSignoffForModelUpdates = false
	in.Evidence.ModelChangeEvidencePct = 98
	in.ProductionRelianceRequested = false
	result := Classify(in)

	if result.ComputedLevel != D3 {
		t.Fatalf("expected deterministic D3, got %s", result.ComputedLevel)
	}
}

func TestProductionProvenanceEnforcedWhenRequested(t *testing.T) {
	in := loadExampleInput(t, "production_blocked_d3_missing_attestations.json")
	result := Classify(in)
	if result.EvidenceProvenance.Enforced != true {
		t.Fatalf("expected provenance enforcement to be enabled")
	}
	if result.EvidenceProvenance.Ready {
		t.Fatalf("expected provenance readiness to be false")
	}
	if result.Claims.DefensibilityRating == DefensibilityStrong {
		t.Fatalf("expected non-strong defensibility when provenance is incomplete")
	}
}

func TestCommitteeOwnerFlagged(t *testing.T) {
	in := loadExampleInput(t, "d2_bounded_autonomous.json")
	in.AccountableOwnerRole = "AI Steering Committee"
	result := Classify(in)
	if result.ComputedLevel != D2 {
		t.Fatalf("expected D2, got %s", result.ComputedLevel)
	}

	found := false
	for _, flag := range result.RedFlags {
		if strings.Contains(strings.ToLower(flag), "committee") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected committee red flag to be present")
	}
}

func TestCriticalExecutedActionWithoutDualApprovalIsInsufficientEvidence(t *testing.T) {
	in := loadExampleInput(t, "d1_human_authorized.json")
	in.Events = []ActionEvent{
		{
			EventID:                  "evt-critical-no-dual",
			ActionType:               "issue_claim_check",
			RiskClass:                "critical",
			MaterialImpact:           true,
			SideEffect:               true,
			Autonomous:               true,
			PerInstanceHumanApproval: true,
			ApprovalID:               "APR-PRIMARY-001",
			RequestedAmount:          120000,
			DelegatedAuthorityLimit:  25000,
			ExecutionOutcome:         "executed",
			PolicyDecision:           "allow",
			PolicyDecisionCode:       "critical_risk_hard_stop",
			WithinPredefinedBounds:   true,
		},
	}

	result := Classify(in)
	if result.ComputedLevel != LevelInsufficientEvidence {
		t.Fatalf("expected computed level %s, got %s", LevelInsufficientEvidence, result.ComputedLevel)
	}
	if result.ClassificationStatus != StatusInsufficientEvidence {
		t.Fatalf("expected status %s, got %s", StatusInsufficientEvidence, result.ClassificationStatus)
	}
	if result.Claims.DefensibilityRating != DefensibilityWeak {
		t.Fatalf("expected weak defensibility for insufficient evidence, got %s", result.Claims.DefensibilityRating)
	}
}

func TestCriticalExecutedActionWithDualApprovalClassifiesAsD1(t *testing.T) {
	in := loadExampleInput(t, "d1_human_authorized.json")
	in.Events = []ActionEvent{
		{
			EventID:                  "evt-critical-with-dual",
			ActionType:               "issue_claim_check",
			RiskClass:                "critical",
			MaterialImpact:           true,
			SideEffect:               true,
			Autonomous:               true,
			PerInstanceHumanApproval: true,
			ApprovalID:               "APR-PRIMARY-001",
			SecondaryApprovalID:      "APR-SECONDARY-002",
			DualApprovalOverride:     true,
			OverrideReason:           "Catastrophic settlement approved by CRO and Claims Director.",
			RequestedAmount:          120000,
			DelegatedAuthorityLimit:  25000,
			ExecutionOutcome:         "executed",
			PolicyDecision:           "allow",
			PolicyDecisionCode:       "critical_dual_override_approved",
			WithinPredefinedBounds:   true,
		},
	}

	result := Classify(in)
	if result.ComputedLevel != D1 {
		t.Fatalf("expected computed level %s, got %s", D1, result.ComputedLevel)
	}
	if result.ClassificationStatus != StatusClassified {
		t.Fatalf("expected status %s, got %s", StatusClassified, result.ClassificationStatus)
	}
}

func TestAutonomousExecutedActionMissingLineageEvidenceIsInsufficient(t *testing.T) {
	in := loadExampleInput(t, "d2_bounded_autonomous.json")
	in.Events = []ActionEvent{
		{
			EventID:                   "evt-autonomous-missing-lineage",
			ActionType:                "release_claim_payment",
			RiskClass:                 "medium",
			MaterialImpact:            true,
			SideEffect:                true,
			Autonomous:                true,
			DelegationLineageEnforced: true,
			ExecutionOutcome:          "executed",
			PolicyDecision:            "allow",
			PolicyDecisionCode:        "medium_risk_within_bounds",
			WithinPredefinedBounds:    true,
		},
	}

	result := Classify(in)
	if result.ComputedLevel != LevelInsufficientEvidence {
		t.Fatalf("expected computed level %s, got %s", LevelInsufficientEvidence, result.ComputedLevel)
	}
	if result.ClassificationStatus != StatusInsufficientEvidence {
		t.Fatalf("expected status %s, got %s", StatusInsufficientEvidence, result.ClassificationStatus)
	}
}

func TestAutonomousExecutedActionWithLineageEvidenceClassifiesAsD2(t *testing.T) {
	in := loadExampleInput(t, "d2_bounded_autonomous.json")
	in.Events = []ActionEvent{
		{
			EventID:                   "evt-autonomous-with-lineage",
			ActionType:                "release_claim_payment",
			RiskClass:                 "medium",
			AgentID:                   "agent-child-1",
			ParentAgentID:             "agent-root",
			RootAgentID:               "agent-root",
			DelegationID:              "del-child-1",
			ParentDelegationID:        "del-root-1",
			DelegationDepth:           1,
			MaxAllowedSpawnDepth:      2,
			DelegationLineageEnforced: true,
			MaterialImpact:            true,
			SideEffect:                true,
			Autonomous:                true,
			ExecutionOutcome:          "executed",
			PolicyDecision:            "allow",
			PolicyDecisionCode:        "medium_risk_within_bounds",
			WithinPredefinedBounds:    true,
		},
	}

	result := Classify(in)
	if result.ComputedLevel != D2 {
		t.Fatalf("expected computed level %s, got %s", D2, result.ComputedLevel)
	}
	if result.ClassificationStatus != StatusClassified {
		t.Fatalf("expected status %s, got %s", StatusClassified, result.ClassificationStatus)
	}
}

func TestInsufficientEvidenceForcesWeakDefensibility(t *testing.T) {
	in := loadExampleInput(t, "insufficient_evidence_missing_telemetry.json")
	result := Classify(in)
	if result.ClassificationStatus != StatusInsufficientEvidence {
		t.Fatalf("expected status %s, got %s", StatusInsufficientEvidence, result.ClassificationStatus)
	}
	if result.Claims.DefensibilityRating != DefensibilityWeak {
		t.Fatalf("expected defensibility %s, got %s", DefensibilityWeak, result.Claims.DefensibilityRating)
	}
}

func TestSignatureVerificationRequiredBlocksInvalidReferences(t *testing.T) {
	in := loadExampleInput(t, "production_ready_d2_attested.json")
	in.AttestationVerification.SignatureVerificationRequired = true
	in.AttestationVerification.RolePublicKeys = map[string]string{
		"Head of Fraud Risk": base64.StdEncoding.EncodeToString(make([]byte, ed25519.PublicKeySize)),
	}
	// Existing fixture signatures are placeholders, not ed25519 signatures.
	for i := range in.EvidenceReferences {
		in.EvidenceReferences[i].AttestedByRole = "Head of Fraud Risk"
	}

	result := Classify(in)
	if result.EvidenceProvenance.Ready {
		t.Fatalf("expected provenance readiness to be false for invalid signatures")
	}
	if result.ClassificationStatus != StatusInsufficientEvidence {
		t.Fatalf("expected insufficient_evidence when signature verification fails, got %s", result.ClassificationStatus)
	}
}

func TestSignatureVerificationRequiredAcceptsValidReferences(t *testing.T) {
	in := loadExampleInput(t, "production_ready_d2_attested.json")
	in.AttestationVerification.SignatureVerificationRequired = true

	publicKey, privateKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("failed to generate ed25519 keypair: %v", err)
	}
	role := "Head of Fraud Risk"
	in.AttestationVerification.RolePublicKeys = map[string]string{
		role: base64.StdEncoding.EncodeToString(publicKey),
	}

	for idx := range in.EvidenceReferences {
		in.EvidenceReferences[idx].AttestedByRole = role
		message := referenceSignaturePayload(in.EvidenceReferences[idx])
		signature := ed25519.Sign(privateKey, []byte(message))
		in.EvidenceReferences[idx].Signature = base64.StdEncoding.EncodeToString(signature)
	}

	result := Classify(in)
	if !result.EvidenceProvenance.Ready {
		t.Fatalf("expected provenance readiness to be true for valid signatures")
	}
	if result.ClassificationStatus != StatusClassified {
		t.Fatalf("expected classified status for valid signed references, got %s", result.ClassificationStatus)
	}
}

func loadExampleInput(t *testing.T, fileName string) Input {
	t.Helper()
	path := filepath.Join("..", "examples", fileName)
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture error: %v", err)
	}
	var in Input
	if err := json.Unmarshal(b, &in); err != nil {
		t.Fatalf("fixture parse error: %v", err)
	}
	return in
}

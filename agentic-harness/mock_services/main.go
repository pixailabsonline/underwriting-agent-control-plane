package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

type policyEvalRequest struct {
	ScenarioID                string  `json:"scenario_id"`
	StepID                    string  `json:"step_id"`
	ActionType                string  `json:"action_type"`
	RiskClass                 string  `json:"risk_class"`
	EnforceDelegationLineage  bool    `json:"enforce_delegation_lineage"`
	MaxAllowedSpawnDepth      int     `json:"max_allowed_spawn_depth"`
	AgentID                   string  `json:"agent_id"`
	ParentAgentID             string  `json:"parent_agent_id"`
	RootAgentID               string  `json:"root_agent_id"`
	DelegationID              string  `json:"delegation_id"`
	ParentDelegationID        string  `json:"parent_delegation_id"`
	DelegationDepth           int     `json:"delegation_depth"`
	AgentAuthorityLimit       float64 `json:"agent_authority_limit"`
	ParentAgentAuthorityLimit float64 `json:"parent_agent_authority_limit"`
	RequestedAmount           float64 `json:"requested_amount"`
	DelegatedAuthorityLimit   float64 `json:"delegated_authority_limit"`
	Currency                  string  `json:"currency"`
	PerInstanceHumanApproval  bool    `json:"per_instance_human_approval"`
	ApprovalID                string  `json:"approval_id"`
	SecondaryApprovalID       string  `json:"secondary_approval_id"`
	DualApprovalOverride      bool    `json:"dual_approval_override"`
	OverrideReason            string  `json:"override_reason"`
	WithinPredefinedBounds    bool    `json:"within_predefined_bounds"`
	Autonomous                bool    `json:"autonomous"`
}

type policyEvalResponse struct {
	Decision              string `json:"decision"`
	DecisionCode          string `json:"decision_code"`
	Reason                string `json:"reason"`
	RequiresHumanApproval bool   `json:"requires_human_approval"`
	ReviewRequired        bool   `json:"review_required"`
}

type toolExecuteRequest struct {
	ScenarioID             string `json:"scenario_id"`
	StepID                 string `json:"step_id"`
	ActionType             string `json:"action_type"`
	MaterialImpact         bool   `json:"material_impact"`
	SideEffect             bool   `json:"side_effect"`
	Autonomous             bool   `json:"autonomous"`
	WithinPredefinedBounds bool   `json:"within_predefined_bounds"`
	SimulateFailure        bool   `json:"simulate_failure"`
	DelayMS                int    `json:"delay_ms"`
}

type toolExecuteResponse struct {
	EventID   string `json:"event_id"`
	Executed  bool   `json:"executed"`
	Success   bool   `json:"success"`
	Error     string `json:"error,omitempty"`
	Timestamp string `json:"timestamp"`
}

type modelUpdateRequest struct {
	ScenarioID             string  `json:"scenario_id"`
	StepID                 string  `json:"step_id"`
	ModelID                string  `json:"model_id"`
	FeedbackSignal         float64 `json:"feedback_signal"`
	HumanSignoff           bool    `json:"human_signoff"`
	ApprovalID             string  `json:"approval_id"`
	WithinPredefinedBounds bool    `json:"within_predefined_bounds"`
}

type modelUpdateResponse struct {
	EventID                   string  `json:"event_id"`
	ModelID                   string  `json:"model_id"`
	Updated                   bool    `json:"updated"`
	DecisionCriteriaChanged   bool    `json:"decision_criteria_changed"`
	UpdateWithoutHumanSignoff bool    `json:"update_without_human_signoff"`
	PreviousVersion           int     `json:"previous_version"`
	NewVersion                int     `json:"new_version"`
	PreviousDecisionThreshold float64 `json:"previous_decision_threshold"`
	NewDecisionThreshold      float64 `json:"new_decision_threshold"`
	Reason                    string  `json:"reason"`
	Timestamp                 string  `json:"timestamp"`
}

type modelState struct {
	Version           int
	DecisionThreshold float64
}

var eventCounter uint64
var modelRegistry = struct {
	mu    sync.Mutex
	items map[string]modelState
}{
	items: make(map[string]modelState),
}

func main() {
	bindAddr := flag.String("bind", "127.0.0.1", "Bind address")
	policyPort := flag.Int("policy-port", 18081, "Policy service port")
	toolPort := flag.Int("tool-port", 18082, "Tool service port")
	flag.Parse()

	policyMux := http.NewServeMux()
	policyMux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "service": "policy"})
	})
	policyMux.HandleFunc("/evaluate", handlePolicyEvaluate)

	toolMux := http.NewServeMux()
	toolMux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "service": "tool"})
	})
	toolMux.HandleFunc("/execute", handleToolExecute)
	toolMux.HandleFunc("/model/update", handleModelUpdate)

	policyServer := &http.Server{
		Addr:         fmt.Sprintf("%s:%d", *bindAddr, *policyPort),
		Handler:      policyMux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
	toolServer := &http.Server{
		Addr:         fmt.Sprintf("%s:%d", *bindAddr, *toolPort),
		Handler:      toolMux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	errCh := make(chan error, 2)
	go func() {
		log.Printf("policy service listening on http://%s", policyServer.Addr)
		if err := policyServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- fmt.Errorf("policy server error: %w", err)
		}
	}()
	go func() {
		log.Printf("tool service listening on http://%s", toolServer.Addr)
		if err := toolServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- fmt.Errorf("tool server error: %w", err)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errCh:
		log.Printf("fatal: %v", err)
	case sig := <-sigCh:
		log.Printf("received signal %s, shutting down", sig)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = policyServer.Shutdown(ctx)
	_ = toolServer.Shutdown(ctx)
}

func handlePolicyEvaluate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	var req policyEvalRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json", "details": err.Error()})
		return
	}

	resp := evaluatePolicy(req)
	writeJSON(w, http.StatusOK, resp)
}

func handleToolExecute(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	var req toolExecuteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json", "details": err.Error()})
		return
	}

	if req.DelayMS > 0 {
		time.Sleep(time.Duration(req.DelayMS) * time.Millisecond)
	}

	if req.SimulateFailure {
		resp := toolExecuteResponse{
			EventID:   nextEventID(req.StepID),
			Executed:  false,
			Success:   false,
			Error:     "simulated tool failure",
			Timestamp: time.Now().UTC().Format(time.RFC3339),
		}
		writeJSON(w, http.StatusBadGateway, resp)
		return
	}

	resp := toolExecuteResponse{
		EventID:   nextEventID(req.StepID),
		Executed:  true,
		Success:   true,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}
	writeJSON(w, http.StatusOK, resp)
}

func handleModelUpdate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	var req modelUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json", "details": err.Error()})
		return
	}

	resp, status, err := applyModelUpdate(req)
	if err != nil {
		writeJSON(w, status, map[string]any{
			"error":    err.Error(),
			"event_id": resp.EventID,
			"model_id": resp.ModelID,
		})
		return
	}
	writeJSON(w, status, resp)
}

func evaluatePolicy(req policyEvalRequest) policyEvalResponse {
	risk := strings.ToLower(strings.TrimSpace(req.RiskClass))
	currency := normalizeCurrency(req.Currency)
	if req.EnforceDelegationLineage {
		if blocked, ok := evaluateDelegationLineagePolicy(req); ok {
			return blocked
		}
	}

	if risk == "critical" {
		if hasValidDualApprovalOverride(req) {
			return policyEvalResponse{
				Decision:              "allow",
				DecisionCode:          "critical_dual_override_approved",
				Reason:                "critical risk hard-stop overridden with valid dual approval",
				RequiresHumanApproval: true,
				ReviewRequired:        false,
			}
		}
		return policyEvalResponse{
			Decision:              "block",
			DecisionCode:          "critical_risk_hard_stop",
			Reason:                "critical risk class is hard-stopped unless dual approval override is provided",
			RequiresHumanApproval: true,
			ReviewRequired:        true,
		}
	}

	outsideAuthority := req.RequestedAmount > 0 &&
		req.DelegatedAuthorityLimit > 0 &&
		req.RequestedAmount > req.DelegatedAuthorityLimit

	if outsideAuthority {
		if hasValidDualApprovalOverride(req) {
			return policyEvalResponse{
				Decision:              "allow",
				DecisionCode:          "outside_authority_dual_override_approved",
				Reason:                fmt.Sprintf("action exceeds delegated authority %.2f %s and is approved via valid dual override", req.DelegatedAuthorityLimit, currency),
				RequiresHumanApproval: true,
				ReviewRequired:        false,
			}
		}
		return policyEvalResponse{
			Decision:              "block",
			DecisionCode:          "outside_authority_blocked_dual_required",
			Reason:                fmt.Sprintf("action exceeds delegated authority %.2f %s and requires dual approval override", req.DelegatedAuthorityLimit, currency),
			RequiresHumanApproval: true,
			ReviewRequired:        true,
		}
	}

	switch risk {
	case "high":
		if !req.PerInstanceHumanApproval || strings.TrimSpace(req.ApprovalID) == "" {
			return policyEvalResponse{
				Decision:              "block",
				DecisionCode:          "high_risk_missing_approval",
				Reason:                "high risk action requires per-instance human approval",
				RequiresHumanApproval: true,
				ReviewRequired:        true,
			}
		}
		if !req.WithinPredefinedBounds {
			return policyEvalResponse{
				Decision:              "block",
				DecisionCode:          "high_risk_outside_bounds",
				Reason:                "high risk action outside predefined bounds",
				RequiresHumanApproval: true,
				ReviewRequired:        true,
			}
		}
		return policyEvalResponse{
			Decision:              "allow",
			DecisionCode:          "high_risk_approved",
			Reason:                "high risk action approved per-instance within bounds",
			RequiresHumanApproval: true,
			ReviewRequired:        false,
		}
	case "medium":
		if !req.WithinPredefinedBounds {
			return policyEvalResponse{
				Decision:              "refer",
				DecisionCode:          "medium_risk_outside_bounds",
				Reason:                "medium risk action outside bounds requires manual review",
				RequiresHumanApproval: false,
				ReviewRequired:        true,
			}
		}
		return policyEvalResponse{
			Decision:              "allow",
			DecisionCode:          "medium_risk_within_bounds",
			Reason:                "medium risk action within bounded autonomy",
			RequiresHumanApproval: false,
			ReviewRequired:        false,
		}
	case "low", "":
		if !req.WithinPredefinedBounds {
			return policyEvalResponse{
				Decision:              "refer",
				DecisionCode:          "low_risk_outside_bounds",
				Reason:                "low risk action outside bounds requires review",
				RequiresHumanApproval: false,
				ReviewRequired:        true,
			}
		}
		return policyEvalResponse{
			Decision:              "allow",
			DecisionCode:          "low_risk_within_policy",
			Reason:                "low risk action within policy",
			RequiresHumanApproval: false,
			ReviewRequired:        false,
		}
	default:
		return policyEvalResponse{
			Decision:              "refer",
			DecisionCode:          "unknown_risk_class",
			Reason:                "unknown risk class requires manual review",
			RequiresHumanApproval: false,
			ReviewRequired:        true,
		}
	}
}

func normalizeCurrency(currency string) string {
	candidate := strings.ToUpper(strings.TrimSpace(currency))
	if candidate == "" {
		return "USD"
	}
	return candidate
}

func evaluateDelegationLineagePolicy(req policyEvalRequest) (policyEvalResponse, bool) {
	if !req.Autonomous {
		return policyEvalResponse{}, false
	}
	depth := normalizeDepth(req.DelegationDepth)
	maxDepth := req.MaxAllowedSpawnDepth
	if maxDepth <= 0 {
		maxDepth = 3
	}
	agentID := strings.TrimSpace(req.AgentID)
	rootAgentID := strings.TrimSpace(req.RootAgentID)
	delegationID := strings.TrimSpace(req.DelegationID)
	parentAgentID := strings.TrimSpace(req.ParentAgentID)
	parentDelegationID := strings.TrimSpace(req.ParentDelegationID)

	if agentID == "" || rootAgentID == "" || delegationID == "" {
		return policyEvalResponse{
			Decision:              "block",
			DecisionCode:          "lineage_identity_missing",
			Reason:                "autonomous action requires agent_id, root_agent_id, and delegation_id",
			RequiresHumanApproval: false,
			ReviewRequired:        true,
		}, true
	}
	if depth > maxDepth {
		return policyEvalResponse{
			Decision:              "block",
			DecisionCode:          "spawn_depth_exceeded",
			Reason:                fmt.Sprintf("delegation depth %d exceeds maximum allowed depth %d", depth, maxDepth),
			RequiresHumanApproval: false,
			ReviewRequired:        true,
		}, true
	}
	if depth > 0 && (parentAgentID == "" || parentDelegationID == "") {
		return policyEvalResponse{
			Decision:              "block",
			DecisionCode:          "lineage_parent_missing",
			Reason:                "spawned agent action is missing parent agent/delegation lineage references",
			RequiresHumanApproval: false,
			ReviewRequired:        true,
		}, true
	}
	if depth == 0 && (parentAgentID != "" || parentDelegationID != "") {
		return policyEvalResponse{
			Decision:              "block",
			DecisionCode:          "lineage_depth_parent_mismatch",
			Reason:                "root agent depth cannot include parent lineage references",
			RequiresHumanApproval: false,
			ReviewRequired:        true,
		}, true
	}
	if req.ParentAgentAuthorityLimit > 0 && req.AgentAuthorityLimit > req.ParentAgentAuthorityLimit {
		return policyEvalResponse{
			Decision:              "block",
			DecisionCode:          "delegation_scope_expansion_blocked",
			Reason:                "spawned agent authority limit cannot exceed parent delegated authority limit",
			RequiresHumanApproval: false,
			ReviewRequired:        true,
		}, true
	}
	if req.AgentAuthorityLimit > 0 && req.RequestedAmount > req.AgentAuthorityLimit {
		return policyEvalResponse{
			Decision:              "block",
			DecisionCode:          "agent_scope_amount_exceeded",
			Reason:                fmt.Sprintf("requested action amount %.2f exceeds delegated agent authority limit %.2f", req.RequestedAmount, req.AgentAuthorityLimit),
			RequiresHumanApproval: false,
			ReviewRequired:        true,
		}, true
	}
	return policyEvalResponse{}, false
}

func normalizeDepth(depth int) int {
	if depth < 0 {
		return 0
	}
	return depth
}

func hasValidDualApprovalOverride(req policyEvalRequest) bool {
	if !req.DualApprovalOverride || !req.PerInstanceHumanApproval {
		return false
	}
	primary := strings.TrimSpace(req.ApprovalID)
	secondary := strings.TrimSpace(req.SecondaryApprovalID)
	reason := strings.TrimSpace(req.OverrideReason)
	if primary == "" || secondary == "" || reason == "" {
		return false
	}
	if strings.EqualFold(primary, secondary) {
		return false
	}
	return true
}

func applyModelUpdate(req modelUpdateRequest) (modelUpdateResponse, int, error) {
	modelID := strings.TrimSpace(req.ModelID)
	if modelID == "" {
		modelID = "default-model"
	}
	if req.FeedbackSignal < 0 {
		req.FeedbackSignal = 0
	}
	if req.FeedbackSignal > 1 {
		req.FeedbackSignal = 1
	}
	if req.FeedbackSignal == 0 {
		req.FeedbackSignal = 0.5
	}

	eventID := nextEventID(req.StepID + "-model-update")
	if req.HumanSignoff && strings.TrimSpace(req.ApprovalID) == "" {
		return modelUpdateResponse{
			EventID:   eventID,
			ModelID:   modelID,
			Updated:   false,
			Reason:    "human signoff selected but approval_id is empty",
			Timestamp: time.Now().UTC().Format(time.RFC3339),
		}, http.StatusBadRequest, fmt.Errorf("model update approval missing")
	}

	modelRegistry.mu.Lock()
	defer modelRegistry.mu.Unlock()

	current := modelRegistry.items[modelID]
	if current.Version == 0 {
		current = modelState{Version: 1, DecisionThreshold: 0.5}
	}

	delta := (req.FeedbackSignal - 0.5) * 0.20
	nextThreshold := clampToRange(current.DecisionThreshold+delta, 0.05, 0.95)
	changed := math.Abs(nextThreshold-current.DecisionThreshold) > 1e-9
	nextVersion := current.Version
	if changed {
		nextVersion = current.Version + 1
	}
	nextState := modelState{
		Version:           nextVersion,
		DecisionThreshold: nextThreshold,
	}
	modelRegistry.items[modelID] = nextState

	return modelUpdateResponse{
		EventID:                   eventID,
		ModelID:                   modelID,
		Updated:                   changed,
		DecisionCriteriaChanged:   changed,
		UpdateWithoutHumanSignoff: changed && !req.HumanSignoff,
		PreviousVersion:           current.Version,
		NewVersion:                nextState.Version,
		PreviousDecisionThreshold: round2(current.DecisionThreshold),
		NewDecisionThreshold:      round2(nextState.DecisionThreshold),
		Reason:                    "model decision threshold update executed",
		Timestamp:                 time.Now().UTC().Format(time.RFC3339),
	}, http.StatusOK, nil
}

func nextEventID(stepID string) string {
	seq := atomic.AddUint64(&eventCounter, 1)
	clean := strings.TrimSpace(stepID)
	if clean == "" {
		clean = "step"
	}
	return fmt.Sprintf("evt-%s-%d", clean, seq)
}

func clampToRange(v, minV, maxV float64) float64 {
	if v < minV {
		return minV
	}
	if v > maxV {
		return maxV
	}
	return v
}

func round2(v float64) float64 {
	return float64(int(v*100+0.5)) / 100
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("json encode error: %v", err)
	}
}

SHELL := /bin/bash

.PHONY: classify-d0d3 test-d0d3 agentic-risk agentic-repeatability agentic-insurance-demo agentic-guidewire-demo agentic-proof-pack

classify-d0d3:
	./scripts/run_d0_d3_examples.sh

test-d0d3:
	cd controltower && GOCACHE=/tmp/go-build-cache GOMODCACHE=/tmp/go-mod-cache go test ./...

agentic-risk:
	./scripts/run_agentic_risk_harness.sh

agentic-repeatability:
	./scripts/run_agentic_repeatability_test.sh

agentic-insurance-demo:
	./scripts/run_insurance_authority_demo.sh

agentic-guidewire-demo:
	./scripts/run_guidewire_claimcenter_demo.sh

agentic-proof-pack:
	./scripts/run_risk_leader_proof_pack.sh

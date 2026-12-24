.PHONY: test-collector demo run build server cli mcp operator ui test test-providers test-integration test-mimir test-victoriametrics test-prometheus test-ceph test-operator test-helm test-alerting check-helm test-upgrade test-identity test-dependencies test-topology intent-eval intent-workflow-eval template-eval selection-eval check release-check public-source release site site-check check-dependencies lint lint-go lint-python check-api test-e2e test-fuzz
VERSION ?= dev
RELEASE_TARGETS ?= linux/amd64,linux/arm64,darwin/amd64,darwin/arm64,windows/amd64,windows/arm64
ui:
	cd web && npm ci --no-audit --no-fund && npm run build
build: server cli mcp operator
server:
	go build -trimpath -o bin/nines-server ./cmd/server
cli:
	go build -trimpath -o bin/nines ./cmd/nines
operator:
	go build -trimpath -o bin/nines-operator ./cmd/operator
mcp:
	go build -trimpath -o bin/nines-mcp ./cmd/mcp
demo:
	go run ./cmd/server -demo
run:
	go run ./cmd/server
test:
	go test -race ./...
	npm test --prefix web
# Synthetic provider/API/MCP contracts only. Paid-provider credentials are never required.
test-providers:
	env -u DD_API_KEY -u DD_APP_KEY -u NEWRELIC_API_KEY -u NEWRELIC_INGEST_KEY -u NEWRELIC_ACCOUNT_ID -u GOOGLE_APPLICATION_CREDENTIALS -u GOOGLE_OAUTH_ACCESS_TOKEN -u MIMIR_TEST_URL -u PROMETHEUS_TEST_URL -u VICTORIAMETRICS_TEST_URL -u TEST_DATABASE_URL NINES_LIVE_NATIVE_READ=0 go test -race -count=1 ./internal/datadog ./internal/newrelic ./internal/dash0 ./internal/googlecloud ./internal/victoriametrics ./internal/providers ./internal/queryspec ./internal/rules ./internal/datasources ./internal/mcpserver ./client ./cmd/nines ./cmd/mcp ./api/openapi ./api/mcp

test-integration:
	@test -n "$$TEST_DATABASE_URL" || (echo 'Set TEST_DATABASE_URL to a dedicated test database'; exit 1)
	go test -race -count=1 $(if $(COVERPROFILE),-covermode=atomic -coverpkg=./... -coverprofile=$(COVERPROFILE)) -json ./... > database-test-results.json || { python3 scripts/release/check-tests.py database-test-results.json --required database; exit 1; }
	python3 scripts/release/check-tests.py database-test-results.json --required database
# Search for inputs that crash the parsers, or that the API answers with an
# internal error. FUZZTIME bounds each target. Go saves a failing input under
# testdata/fuzz: commit it with the fix, and every later test run repeats it.
FUZZTIME ?= 30s
test-fuzz:
	go test ./internal/service -run '^$$' -fuzz '^FuzzDefinitionYAML$$' -fuzztime $(FUZZTIME) -fuzzminimizetime 20x
	go test ./internal/rules -run '^$$' -fuzz '^FuzzQueryValidation$$' -fuzztime $(FUZZTIME) -fuzzminimizetime 20x
	go test ./internal/migrate -run '^$$' -fuzz '^FuzzConvert$$' -fuzztime $(FUZZTIME) -fuzzminimizetime 20x
	go test ./internal/httpapi -run '^$$' -fuzz '^FuzzAPIRequest$$' -fuzztime $(FUZZTIME) -fuzzminimizetime 20x
test-e2e:
	@test -n "$$TEST_DATABASE_URL" || (echo 'Set TEST_DATABASE_URL to a PostgreSQL server where the suite may create and drop a database'; exit 1)
	npm run build --prefix web
	npm run e2e --prefix web
intent-eval:
	@go run ./integration/intent-eval
intent-workflow-eval:
	@go run ./integration/intent-eval --suite workflow
selection-eval:
	@go run ./integration/intent-eval --suite template-selection
template-eval:
	@go run ./integration/intent-eval --suite templates
test-prometheus:
	sh integration/prometheus/run.sh
test-victoriametrics:
	sh integration/victoriametrics/run.sh
test-mimir:
	sh integration/mimir/run.sh
test-ceph:
	sh integration/ceph/run.sh
test-identity:
	sh integration/identity/run.sh
test-topology:
	sh integration/topology/run.sh
test-dependencies:
	sh integration/dependencies/run.sh
test-operator:
	sh integration/operator/run.sh
# Lint and render the Helm chart in each configuration; no cluster.
check-helm:
	python3 integration/helm/static.py
# Install the Helm chart on a disposable kind cluster and check it end to end.
test-helm: check-helm
	sh integration/helm/run.sh
# The alerting path on kind: portal SLO, operator, Prometheus Operator,
# Alertmanager and a burn in Nines.
test-alerting:
	sh integration/alerting/run.sh
# Upgrade databases created by every published release with this build.
test-upgrade:
	sh integration/upgrade/run.sh
check:
	go vet ./...
release-check:
	python3 -m unittest discover -s scripts/release -p 'test_*.py'
	python3 -m unittest discover -s scripts/ci -p 'test_*.py'
	python3 scripts/release/changelog.py check
	python3 scripts/release/source.py
public-source:
	python3 scripts/release/source.py --out dist/public-source
release:
	python3 scripts/release/build.py --version "$(VERSION)" --targets "$(RELEASE_TARGETS)"

site:
	npm run build:site --prefix web
	python3 scripts/site/check.py
site-check:
	python3 scripts/site/check.py

# Known vulnerabilities in Go and npm dependencies, and a reviewed license
# notice for every dependency the release images ship, as their build checks.
check-dependencies:
	npm audit --prefix web --audit-level=high
	go run golang.org/x/vuln/cmd/govulncheck@v1.9.0 ./...
	GOOS=linux GOARCH=amd64 python3 scripts/release/licenses.py --check

# Run before committing: the checks of CI's lint, test and browser-journey
# jobs and its dependency checks, against a disposable database. Provider,
# container and upgrade suites stay separate. Needs TEST_DATABASE_URL, the
# development tools and network access.
verify:
	@test -n "$$TEST_DATABASE_URL" || (echo 'Set TEST_DATABASE_URL to a disposable PostgreSQL database'; exit 1)
	$(MAKE) lint check-api check-dependencies
	npm test --prefix web
	npm run test:charts --prefix web
	npm run build --prefix web
	@git diff --quiet -- internal/httpapi/web || (echo 'The portal build differs from the index: stage internal/httpapi/web'; exit 1)
	$(MAKE) test-integration check build release-check site
	npm run e2e --prefix web

# Development tools: golangci-lint v2.15.0 and requirements-lint.txt.
lint: lint-go lint-python
lint-go:
	golangci-lint run
	golangci-lint fmt --diff api client cmd examples integration internal provider reviewskills skills
lint-python:
	ruff check .
	ruff format --check .

# Validate the versioned HTTP contract with the pinned development tool.
check-api:
	python3 -m openapi_spec_validator api/openapi/v1alpha1.yaml
	python3 -c 'import json,jsonschema; jsonschema.Draft202012Validator.check_schema(json.load(open("api/mcp/v1alpha1.schema.json")))'
	go test ./api/openapi ./api/mcp

test-collector:
	./integration/collector/run.sh

.PHONY: test-intent-context
test-intent-context:
	go test -race ./internal/service ./internal/httpapi ./client ./cmd/nines ./internal/mcpserver ./api/openapi -run 'IntentContext|ContractStructure|CriticalSchemaFields' -count=1

.PHONY: test-intent-candidates
test-intent-candidates:
	go test -race ./internal/service ./internal/httpapi ./client ./cmd/nines ./internal/mcpserver ./internal/intentflow ./api/openapi -run 'IntentCandidates|IntentCandidate|ContractStructure|CriticalSchemaFields' -count=1

.PHONY: test-intent-evidence
test-intent-evidence:
	go test -race ./internal/service ./client ./cmd/nines ./internal/mcpserver ./api/openapi -run 'IntentEvidence|Backtest|ContractStructure|CriticalSchemaFields' -count=1

.PHONY: test-intent-attachments
test-intent-attachments:
	go test -race ./internal/intentflow ./client ./cmd/nines ./internal/mcpserver ./api/openapi -run 'PreparationEvidence|IntentEvidenceAttachment|ContractStructure|CriticalSchemaFields' -count=1

.PHONY: test-intent-review-packet
test-intent-review-packet:
	go test -race ./internal/intentflow ./client ./cmd/nines ./internal/mcpserver ./api/openapi -run 'IntentReviewPacket|ReviewArtifact|IntentReviewMarkdown|IntentEvidenceAttachmentClient|ContractStructure|CriticalSchemaFields' -count=1

.PHONY: test-intent-proposals
test-intent-proposals:
	go test -race ./internal/model ./internal/service ./internal/intentflow ./client ./cmd/nines ./internal/mcpserver ./api/openapi -count=1

.PHONY: test-intent-activation
test-intent-activation:
	go test -race ./internal/intentflow ./internal/httpapi ./client ./cmd/nines ./internal/mcpserver ./api/openapi -run 'IntentActivation|IntentConversationAPI|HeadlessCLI|ContractStructure|CriticalSchema' -count=1
